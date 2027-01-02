package handlers

import (
	"context"
	"fmt"
	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/dataLayer/products"
	"mcp-server-one/internal/mcp-server/dataLayer/users"

	"github.com/mark3labs/mcp-go/mcp"
)

type CustomerDetails struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ContactEmail    string         `json:"contactEmail"`
	AccountManagers []string       `json:"accountManagers,omitempty"` // usernames, staff only
	Orders          []OrderDetails `json:"orders"`
}

type OrderDetails struct {
	ID            string      `json:"id"`
	OrderDate     string      `json:"orderDate"`
	DispatchDate  *string     `json:"dispatchDate"`  // null if not dispatched yet
	PaymentDate   *string     `json:"paymentDate"`   // null if not paid yet
	CancelledDate *string     `json:"cancelledDate"` // null unless cancelled
	Items         []OrderItem `json:"items"`
	Total         int         `json:"total"`
}

// OrderItem includes the product's details so that callers don't need to look
// them up.
type OrderItem struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Price     int    `json:"price"`
	Quantity  int    `json:"quantity"`
}

type GetCustomerResult struct {
	Authorised bool             `json:"authorised"`
	Reason     string           `json:"reason,omitempty"`
	Customer   *CustomerDetails `json:"customer,omitempty"`
}

// GetCustomer returns a customer's details if canViewCustomer allows it.
func GetCustomer(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	customerID, err := request.RequireString("customerId")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	user, authorised, reason := viewer(username)
	if !authorised {
		return mcp.NewToolResultJSON(GetCustomerResult{Reason: deny(ctx, request.Params.Name, reason)})
	}

	customer, ok := customers.FindByID(customerID)
	if !ok {
		return mcp.NewToolResultJSON(GetCustomerResult{Reason: deny(ctx, request.Params.Name, reasonCustomerNotFound)})
	}
	if !canViewCustomer(user, customer) {
		return mcp.NewToolResultJSON(GetCustomerResult{Reason: deny(ctx, request.Params.Name, reasonNotTheirCustomer)})
	}

	details, err := customerDetails(customer)
	if err != nil {
		return nil, err
	}
	if isStaffViewer(user) { // staff usernames are not for customers
		if details.AccountManagers, err = usernames(customer.AccountManagers); err != nil {
			return nil, err
		}
	}
	return mcp.NewToolResultJSON(GetCustomerResult{
		Authorised: true,
		Customer:   details,
	})
}

// usernames looks up users by ID, so that staff see names they recognise.
func usernames(ids []string) ([]string, error) {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		user, ok := users.FindByID(id)
		if !ok {
			return nil, fmt.Errorf("unknown user %s", id)
		}
		names = append(names, user.Username)
	}
	return names, nil
}

func customerDetails(c customers.Customer) (*CustomerDetails, error) {
	details := &CustomerDetails{
		ID:           c.ID,
		Name:         c.Name,
		ContactEmail: c.ContactEmail,
		Orders:       []OrderDetails{}, // encode as [] rather than null
	}
	for _, o := range orders.ForCustomer(c.ID) {
		order, err := orderDetails(o)
		if err != nil {
			return nil, err
		}
		details.Orders = append(details.Orders, *order)
	}
	return details, nil
}

func orderDetails(o orders.Order) (*OrderDetails, error) {
	total, err := o.Total()
	if err != nil {
		return nil, err
	}
	details := &OrderDetails{
		ID: o.ID, OrderDate: o.OrderDate, DispatchDate: o.DispatchDate, PaymentDate: o.PaymentDate, CancelledDate: o.CancelledDate, Items: []OrderItem{}, Total: total,
	}
	for _, item := range o.Items {
		p, ok := products.FindByID(item.ProductID)
		if !ok {
			return nil, fmt.Errorf("order %s: unknown product %s", o.ID, item.ProductID)
		}
		details.Items = append(details.Items, OrderItem{
			ProductID: p.ID, Name: p.Name, Image: p.Image, Price: p.Price, Quantity: item.Quantity,
		})
	}
	return details, nil
}
