package handlers

import (
	"context"
	"fmt"
	"mcp-server-one/internal/mcp-server/dataLayer/customers"
	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/dataLayer/products"

	"github.com/mark3labs/mcp-go/mcp"
)

type CustomerDetails struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ContactEmail    string         `json:"contactEmail"`
	AccountManagers []string       `json:"accountManagers,omitempty"` // staff only
	Orders          []OrderDetails `json:"orders"`
}

type OrderDetails struct {
	ID          string      `json:"id"`
	OrderDate   string      `json:"orderDate"`
	PaymentDate *string     `json:"paymentDate"` // null if not paid yet
	Items       []OrderItem `json:"items"`
	Total       int         `json:"total"`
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
	UserFound  bool             `json:"userFound"`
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

	user, found, authorised, reason := viewer(username)
	if !authorised {
		return mcp.NewToolResultJSON(GetCustomerResult{UserFound: found, Reason: reason})
	}

	customer, ok := customers.FindByID(customerID)
	if !ok || !canViewCustomer(user, customer) {
		// Same response for both cases, so callers can't discover which
		// customers exist.
		return mcp.NewToolResultJSON(GetCustomerResult{
			UserFound: true,
			Reason:    "customer not found, or user can't view it",
		})
	}

	details, err := customerDetails(customer)
	if err != nil {
		return nil, err
	}
	if !isStaffViewer(user) {
		details.AccountManagers = nil // staff usernames are not for customers
	}
	return mcp.NewToolResultJSON(GetCustomerResult{
		UserFound:  true,
		Authorised: true,
		Customer:   details,
	})
}

func customerDetails(c customers.Customer) (*CustomerDetails, error) {
	details := &CustomerDetails{
		ID:              c.ID,
		Name:            c.Name,
		ContactEmail:    c.ContactEmail,
		AccountManagers: c.AccountManagers,
		Orders:          []OrderDetails{}, // encode as [] rather than null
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
		ID: o.ID, OrderDate: o.OrderDate, PaymentDate: o.PaymentDate, Items: []OrderItem{}, Total: total,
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
