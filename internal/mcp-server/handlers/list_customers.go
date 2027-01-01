package handlers

import (
	"context"
	"mcp-server-one/internal/logging"
	"mcp-server-one/internal/mcp-server/dataLayer/customers"

	"github.com/mark3labs/mcp-go/mcp"
)

type CustomerSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ListCustomersResult struct {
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

	user, authorised, reason := viewer(username)
	result := ListCustomersResult{
		Authorised: authorised,
		Customers:  []CustomerSummary{}, // encode as [] rather than null
	}
	if !authorised {
		result.Reason = deny(ctx, request.Params.Name, reason)
	} else {
		for _, c := range customers.All() {
			if canViewCustomer(user, c) {
				result.Customers = append(result.Customers, CustomerSummary{ID: c.ID, Name: c.Name})
			}
		}
	}
	response, err := mcp.NewToolResultJSON(result)
	if err == nil && authorised {
		// Only once authorised, so that it can't be used to discover usernames.
		response.Meta = mcp.NewMetaFromMap(map[string]any{logging.UserIDMeta: user.ID})
	}
	return response, err
}
