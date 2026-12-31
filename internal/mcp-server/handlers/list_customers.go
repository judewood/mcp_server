package handlers

import (
	"context"
	"mcp-server-one/internal/mcp-server/customers"

	"github.com/mark3labs/mcp-go/mcp"
)

type CustomerSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ListCustomersResult struct {
	UserFound  bool              `json:"userFound"`
	Authorised bool              `json:"authorised"`
	Reason     string            `json:"reason,omitempty"`
	Customers  []CustomerSummary `json:"customers"`
}

// ListCustomers returns the ID and name of each customer the user may view with
// get_customer.
func ListCustomers(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	claims, err := request.RequireStringSlice("claims")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	found, authorised, reason := checkCustomerAccess(username, claims)
	result := ListCustomersResult{
		UserFound:  found,
		Authorised: authorised,
		Reason:     reason,
		Customers:  []CustomerSummary{}, // encode as [] rather than null
	}
	if authorised {
		for _, c := range customers.All() {
			if canViewCustomer(username, claims, c) {
				result.Customers = append(result.Customers, CustomerSummary{ID: c.ID, Name: c.Name})
			}
		}
	}
	return mcp.NewToolResultJSON(result)
}
