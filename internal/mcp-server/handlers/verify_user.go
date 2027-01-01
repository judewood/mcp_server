package handlers

import (
	"context"
	"mcp-server-one/internal/mcp-server/dataLayer/users"

	"github.com/mark3labs/mcp-go/mcp"
)

type VerifyUserResult struct {
	Authorised bool   `json:"authorised"`
	Reason     string `json:"reason,omitempty"`
}

// VerifyUser reports whether the user exists and holds all of the claims. It
// doesn't say which check failed, so callers can't discover usernames.
func VerifyUser(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	claims, err := request.RequireStringSlice("claims")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	found, authorised := users.Authorise(username, claims)
	if !found {
		return mcp.NewToolResultJSON(VerifyUserResult{Reason: deny(ctx, request.Params.Name, username, reasonUserNotFound)})
	}
	if !authorised {
		return mcp.NewToolResultJSON(VerifyUserResult{Reason: deny(ctx, request.Params.Name, username, reasonClaimsNotHeld)})
	}
	return mcp.NewToolResultJSON(VerifyUserResult{Authorised: true})
}
