package tools

import (
	"context"

	"mcp-server-one/internal/logging"
	"mcp-server-one/internal/mcp-server/dataLayer/users"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// LogCalls logs each tool call with the user's ID and the caller's request ID.
// Callers that send no request ID, such as Claude Desktop, get a new one.
func LogCalls(next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var id string
		if meta := request.Params.Meta; meta != nil {
			id, _ = meta.AdditionalFields[logging.RequestIDMeta].(string)
		}
		ctx = logging.WithRequestID(ctx, id)
		userID := "unknown"
		if user, ok := users.Find(request.GetString("username", "")); ok {
			userID = user.ID
		}
		ctx = logging.WithUserID(ctx, userID)
		logger := logging.From(ctx)

		logger.Info("tool call received", "tool", request.Params.Name, "args", logging.WithoutUsername(request.GetArguments()))
		result, err := next(ctx, request)
		if err != nil {
			logger.Error("tool call failed", "tool", request.Params.Name, "error", err)
		}
		return result, err
	}
}
