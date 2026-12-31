package handlers

import (
	"context"
	"mcp-server-one/internal/mcp-server/customers"

	"github.com/mark3labs/mcp-go/mcp"
)

type GetCustomerResult struct {
	UserFound  bool                `json:"userFound"`
	Authorised bool                `json:"authorised"`
	Reason     string              `json:"reason,omitempty"`
	Customer   *customers.Customer `json:"customer,omitempty"`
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

	return mcp.NewToolResultJSON(GetCustomerResult{
		UserFound:  true,
		Authorised: true,
		Customer:   &customer,
	})
}
