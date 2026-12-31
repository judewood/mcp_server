package handlers

import (
	"context"
	"fmt"
	"mcp-server-one/internal/mcp-server/customers"
	"mcp-server-one/internal/mcp-server/orders"
	"mcp-server-one/internal/mcp-server/products"

	"github.com/mark3labs/mcp-go/mcp"
)

type CustomerDetails struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ContactEmail    string         `json:"contactEmail"`
	AccountManagers []string       `json:"accountManagers"`
	Orders          []OrderDetails `json:"orders"`
}

type OrderDetails struct {
	ID    string      `json:"id"`
	Items []OrderItem `json:"items"`
	Total int         `json:"total"`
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

// GetCustomer returns a customer's details only if the user holds the CSM
// Supervisor claim, or holds the CSM claim and is an account manager for that
// customer.
func GetCustomer(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	customerID, err := request.RequireString("customerId")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	user, found, authorised, reason := customerViewer(username)
	if !authorised {
		return mcp.NewToolResultJSON(GetCustomerResult{UserFound: found, Reason: reason})
	}

	customer, ok := customers.FindByID(customerID)
	if !ok || !canViewCustomer(user, customer) {
		// Same response for both cases, so callers can't discover which
		// customers exist.
		return mcp.NewToolResultJSON(GetCustomerResult{
			UserFound: true,
			Reason:    "customer not found, or user is not an account manager for it",
		})
	}

	details, err := customerDetails(customer)
	if err != nil {
		return nil, err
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
		total, err := o.Total()
		if err != nil {
			return nil, err
		}
		order := OrderDetails{ID: o.ID, Items: []OrderItem{}, Total: total}
		for _, item := range o.Items {
			p, ok := products.FindByID(item.ProductID)
			if !ok {
				return nil, fmt.Errorf("order %s: unknown product %s", o.ID, item.ProductID)
			}
			order.Items = append(order.Items, OrderItem{
				ProductID: p.ID, Name: p.Name, Image: p.Image, Price: p.Price, Quantity: item.Quantity,
			})
		}
		details.Orders = append(details.Orders, order)
	}
	return details, nil
}
