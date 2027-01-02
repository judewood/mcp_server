// Package mcpclient runs the MCP server as a subprocess and calls its tools on
// behalf of a user.
package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"strings"

	"mcp-server-one/internal/logging"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/mcp"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Identity is the user a request is made for.
type Identity struct {
	Username string
}

type CustomerSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Customer struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	ContactEmail    string   `json:"contactEmail"`
	AccountManagers []string `json:"accountManagers,omitempty"` // staff only
	Orders          []Order  `json:"orders"`
}

type Order struct {
	ID            string      `json:"id"`
	OrderDate     string      `json:"orderDate"`
	DispatchDate  *string     `json:"dispatchDate"`  // null if not dispatched yet
	PaymentDate   *string     `json:"paymentDate"`   // null if not paid yet
	CancelledDate *string     `json:"cancelledDate"` // null unless cancelled
	Items         []OrderItem `json:"items"`
	Total         int         `json:"total"` // pence
}

type OrderItem struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Price     int    `json:"price"` // pence
	Quantity  int    `json:"quantity"`
}

type Product struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Price   int    `json:"price"` // pence
	Image   string `json:"image"`
	InStock bool   `json:"inStock"`
	Stock   *int   `json:"stock,omitempty"` // staff only
}

type ProductList struct {
	Products []Product `json:"products"`
	CanOrder bool      `json:"canOrder"`
}

// NewItem is a product to order.
type NewItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

// InvalidError means the user may do this, but not with these details.
type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return e.Reason }

// DeniedError means the MCP server refused the request for this user.
type DeniedError struct{ Reason string }

func (e *DeniedError) Error() string { return e.Reason }

type Client struct {
	session *mcpsdk.ClientSession
}

// Connect starts the MCP server binary at path and connects to it over stdio.
// The server logs to stderr.
func Connect(ctx context.Context, path string, stderr io.Writer) (*Client, error) {
	cmd := exec.Command(path)
	cmd.Env = []string{} // the server needs no environment, so don't pass on our API key
	cmd.Stderr = stderr

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "customer-api", Version: "0.1.0"}, nil)
	client.AddSendingMiddleware(sendRequestID)
	session, err := client.Connect(ctx, &mcpsdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		return nil, fmt.Errorf("start MCP server %s: %w", path, err)
	}
	return &Client{session: session}, nil
}

// sendRequestID passes the request ID on to the MCP server with every tool call,
// whether the API or the AI makes it.
func sendRequestID(next mcpsdk.MethodHandler) mcpsdk.MethodHandler {
	return func(ctx context.Context, method string, req mcpsdk.Request) (mcpsdk.Result, error) {
		if params, ok := req.GetParams().(*mcpsdk.CallToolParams); ok {
			meta := map[string]any{}
			maps.Copy(meta, params.GetMeta())
			meta[logging.RequestIDMeta] = logging.RequestID(ctx)
			params.SetMeta(meta)
		}
		return next(ctx, method, req)
	}
}

func (c *Client) Close() error { return c.session.Close() }

// Wait blocks until the MCP server stops.
func (c *Client) Wait() error { return c.session.Wait() }

// ListCustomers returns the customers the user can view.
func (c *Client) ListCustomers(ctx context.Context, id Identity) ([]CustomerSummary, error) {
	customers, _, err := c.listCustomers(ctx, id)
	return customers, err
}

// CheckAccess returns the user's ID, for use in logs, if they can view customers.
func (c *Client) CheckAccess(ctx context.Context, id Identity) (userID string, err error) {
	_, userID, err = c.listCustomers(ctx, id)
	return userID, err
}

func (c *Client) listCustomers(ctx context.Context, id Identity) (customers []CustomerSummary, userID string, err error) {
	var out struct {
		Authorised bool              `json:"authorised"`
		Reason     string            `json:"reason"`
		Customers  []CustomerSummary `json:"customers"`
	}
	meta, err := c.call(ctx, "list_customers", withIdentity(nil, id), &out)
	if err != nil {
		return nil, "", err
	}
	if !out.Authorised {
		return nil, "", &DeniedError{Reason: out.Reason}
	}
	userID, _ = meta[logging.UserIDMeta].(string)
	return out.Customers, userID, nil
}

// ListProducts returns every product, if the user can view them, and whether they
// can order.
func (c *Client) ListProducts(ctx context.Context, id Identity) (*ProductList, error) {
	var out struct {
		Authorised bool   `json:"authorised"`
		Reason     string `json:"reason"`
		ProductList
	}
	if _, err := c.call(ctx, "list_products", withIdentity(nil, id), &out); err != nil {
		return nil, err
	}
	if !out.Authorised {
		return nil, &DeniedError{Reason: out.Reason}
	}
	return &out.ProductList, nil
}

// GetCustomer returns one customer's details, if the user can view them.
func (c *Client) GetCustomer(ctx context.Context, id Identity, customerID string) (*Customer, error) {
	var out struct {
		Authorised bool      `json:"authorised"`
		Reason     string    `json:"reason"`
		Customer   *Customer `json:"customer"`
	}
	args := withIdentity(map[string]any{"customerId": customerID}, id)
	if _, err := c.call(ctx, "get_customer", args, &out); err != nil {
		return nil, err
	}
	if !out.Authorised {
		return nil, &DeniedError{Reason: out.Reason}
	}
	if out.Customer == nil {
		return nil, errors.New("get_customer: authorised but no customer returned")
	}
	return out.Customer, nil
}

// CreateOrder places an order for the customer that the user belongs to.
func (c *Client) CreateOrder(ctx context.Context, id Identity, items []NewItem) (*Order, error) {
	var out struct {
		Authorised bool   `json:"authorised"`
		Reason     string `json:"reason"`
		Order      *Order `json:"order"`
	}
	args := withIdentity(map[string]any{"items": items}, id)
	if _, err := c.call(ctx, "create_order", args, &out); err != nil {
		return nil, err
	}
	if !out.Authorised {
		return nil, &DeniedError{Reason: out.Reason}
	}
	if out.Order == nil {
		return nil, &InvalidError{Reason: out.Reason}
	}
	return out.Order, nil
}

// call calls a tool, decodes its result into out and returns its metadata.
func (c *Client) call(ctx context.Context, tool string, args map[string]any, out any) (mcpsdk.Meta, error) {
	logToolCall(ctx, "api", tool, args)
	result, err := c.session.CallTool(ctx, &mcpsdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tool, err)
	}
	if result.IsError {
		return nil, fmt.Errorf("%s: tool returned an error", tool)
	}
	b, err := json.Marshal(result.StructuredContent)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tool, err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return nil, fmt.Errorf("%s: %w", tool, err)
	}
	return result.Meta, nil
}

// Policies returns the text of every policy the MCP server publishes as a resource.
func (c *Client) Policies(ctx context.Context) ([]string, error) {
	var policies []string
	for r, err := range c.session.Resources(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list resources: %w", err)
		}
		if !strings.HasPrefix(r.URI, "policy://") {
			continue
		}
		result, err := c.session.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: r.URI})
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", r.URI, err)
		}
		for _, content := range result.Contents {
			policies = append(policies, content.Text)
		}
	}
	return policies, nil
}

// ToolsFor returns the MCP server's tools for the AI to use on behalf of one
// user. The AI is not shown the username input and cannot set it: it always
// comes from id.
func (c *Client) ToolsFor(ctx context.Context, id Identity) ([]anthropic.BetaTool, error) {
	var tools []anthropic.BetaTool
	for t, err := range c.session.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list tools: %w", err)
		}
		schema, err := withoutIdentity(t.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("tool %s: %w", t.Name, err)
		}
		visible := *t
		visible.InputSchema = schema
		tool, err := mcp.NewBetaTool(&visible, c.session)
		if err != nil {
			return nil, fmt.Errorf("tool %s: %w", t.Name, err)
		}
		tools = append(tools, &userTool{BetaTool: tool, id: id})
	}
	return tools, nil
}

// userTool fills in the user's identity on every call.
type userTool struct {
	anthropic.BetaTool
	id Identity
}

func (t *userTool) Execute(ctx context.Context, input json.RawMessage) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	var args map[string]any
	if len(input) > 0 {
		if err := json.Unmarshal(input, &args); err != nil {
			return nil, fmt.Errorf("invalid tool input: %w", err)
		}
	}
	args = withIdentity(args, t.id)
	b, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	logToolCall(ctx, "ai", t.Name(), args)
	return t.BetaTool.Execute(ctx, b)
}

// logToolCall logs a tool call and whether the API or the AI made it.
func logToolCall(ctx context.Context, caller, tool string, args map[string]any) {
	logging.From(ctx).Info("tool call", "caller", caller, "tool", tool, "args", logging.WithoutUsername(args))
}

// withIdentity sets the username input, replacing any already in args.
func withIdentity(args map[string]any, id Identity) map[string]any {
	if args == nil {
		args = map[string]any{}
	}
	args["username"] = id.Username
	return args
}

// withoutIdentity returns a copy of a tool's input schema without the username
// input.
func withoutIdentity(schema any) (map[string]any, error) {
	b, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	if props, ok := out["properties"].(map[string]any); ok {
		delete(props, "username")
	}
	if required, ok := out["required"].([]any); ok {
		kept := []any{}
		for _, name := range required {
			if name != "username" {
				kept = append(kept, name)
			}
		}
		out["required"] = kept
	}
	return out, nil
}
