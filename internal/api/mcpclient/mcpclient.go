// Package mcpclient runs the MCP server as a subprocess and calls its tools on
// behalf of a user.
package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/mcp"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Identity is the user a request is made for.
type Identity struct {
	Username string
	Claims   []string
}

type CustomerSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Customer struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	ContactEmail    string   `json:"contactEmail"`
	AccountManagers []string `json:"accountManagers"`
}

// DeniedError means the MCP server refused the request for this user.
type DeniedError struct{ Reason string }

func (e *DeniedError) Error() string { return e.Reason }

type Client struct {
	session *mcpsdk.ClientSession
}

// Connect starts the MCP server binary at path and connects to it over stdio.
func Connect(ctx context.Context, path string) (*Client, error) {
	cmd := exec.Command(path)
	cmd.Env = []string{} // the server needs no environment, so don't pass on our API key
	cmd.Stderr = os.Stderr

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "customer-api", Version: "0.1.0"}, nil)
	session, err := client.Connect(ctx, &mcpsdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		return nil, fmt.Errorf("start MCP server %s: %w", path, err)
	}
	return &Client{session: session}, nil
}

func (c *Client) Close() error { return c.session.Close() }

// Wait blocks until the MCP server stops.
func (c *Client) Wait() error { return c.session.Wait() }

// ListCustomers returns the customers the user can view.
func (c *Client) ListCustomers(ctx context.Context, id Identity) ([]CustomerSummary, error) {
	var out struct {
		Authorised bool              `json:"authorised"`
		Reason     string            `json:"reason"`
		Customers  []CustomerSummary `json:"customers"`
	}
	if err := c.call(ctx, "list_customers", withIdentity(nil, id), &out); err != nil {
		return nil, err
	}
	if !out.Authorised {
		return nil, &DeniedError{Reason: out.Reason}
	}
	return out.Customers, nil
}

// GetCustomer returns one customer's details, if the user can view them.
func (c *Client) GetCustomer(ctx context.Context, id Identity, customerID string) (*Customer, error) {
	var out struct {
		Authorised bool      `json:"authorised"`
		Reason     string    `json:"reason"`
		Customer   *Customer `json:"customer"`
	}
	args := withIdentity(map[string]any{"customerId": customerID}, id)
	if err := c.call(ctx, "get_customer", args, &out); err != nil {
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

func (c *Client) call(ctx context.Context, tool string, args map[string]any, out any) error {
	result, err := c.session.CallTool(ctx, &mcpsdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return fmt.Errorf("%s: %w", tool, err)
	}
	if result.IsError {
		return fmt.Errorf("%s: tool returned an error", tool)
	}
	b, err := json.Marshal(result.StructuredContent)
	if err != nil {
		return fmt.Errorf("%s: %w", tool, err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("%s: %w", tool, err)
	}
	return nil
}

// ToolsFor returns the MCP server's tools for the AI to use on behalf of one
// user. The AI is not shown the username and claims inputs and cannot set them:
// they always come from id.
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
	b, err := json.Marshal(withIdentity(args, t.id))
	if err != nil {
		return nil, err
	}
	return t.BetaTool.Execute(ctx, b)
}

// withIdentity sets the identity inputs, replacing any already in args.
func withIdentity(args map[string]any, id Identity) map[string]any {
	if args == nil {
		args = map[string]any{}
	}
	args["username"] = id.Username
	args["claims"] = id.Claims
	return args
}

// withoutIdentity returns a copy of a tool's input schema without the identity
// inputs.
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
		delete(props, "claims")
	}
	if required, ok := out["required"].([]any); ok {
		kept := []any{}
		for _, name := range required {
			if name != "username" && name != "claims" {
				kept = append(kept, name)
			}
		}
		out["required"] = kept
	}
	return out, nil
}
