package handlers

import (
	"context"
	"mcp-server-one/internal/mcp-server/dataLayer/users"

	"github.com/mark3labs/mcp-go/mcp"
)

type VerifyUserResult struct {
	UserFound  bool `json:"userFound"`
	Authorised bool `json:"authorised"`
}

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
	return mcp.NewToolResultJSON(VerifyUserResult{UserFound: found, Authorised: authorised})
}
