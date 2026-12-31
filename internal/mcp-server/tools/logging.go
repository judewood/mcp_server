package tools

import (
	"context"

	"mcp-server-one/internal/logging"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// LogCalls logs each tool call with the caller's request ID. Callers that don't
// send one, such as Claude Desktop, get a new ID.
func LogCalls(next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var id string
		if meta := request.Params.Meta; meta != nil {
			id, _ = meta.AdditionalFields[logging.RequestIDMeta].(string)
		}
		ctx = logging.WithRequestID(ctx, id)
		logger := logging.From(ctx)

		logger.Info("tool call received", "tool", request.Params.Name, "args", request.GetArguments())
		result, err := next(ctx, request)
		if err != nil {
			logger.Error("tool call failed", "tool", request.Params.Name, "error", err)
		}
		return result, err
	}
}
