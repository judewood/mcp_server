package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"mcp-server-one/internal/logging"
	"mcp-server-one/internal/mcp-server/resources"
	"mcp-server-one/internal/mcp-server/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	logging.Setup("mcp-server")

	s := server.NewMCPServer("diz-cuts-mcp-1", "0.1.0", server.WithToolHandlerMiddleware(tools.LogCalls))
	tools.Register(s)
	resources.Register(s)

	// serve over stdio for local use
	errorLog := slog.NewLogLogger(slog.Default().Handler(), slog.LevelError)
	err := server.ServeStdio(s, server.WithErrorLogger(errorLog))
	if err != nil && !errors.Is(err, context.Canceled) { // cancelled by Ctrl+C
		slog.Error("MCP server stopped", "error", err)
		os.Exit(1)
	}
}
