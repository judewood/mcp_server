// Package logging gives every app the same JSON logs, tagged with the ID of the
// UI request they belong to.
package logging

import (
	"context"
	"log/slog"
	"os"

	"github.com/google/uuid"
)

// RequestIDMeta is the MCP metadata field that carries the request ID.
const RequestIDMeta = "requestId"

type contextKey struct{}

// Setup makes app log JSON to stderr. The MCP server uses stdout for its
// protocol, so it must not log there.
func Setup(app string) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("app", app))
}

// WithRequestID returns a context carrying id, or a new ID if id is not a GUID.
func WithRequestID(ctx context.Context, id string) context.Context {
	if uuid.Validate(id) != nil {
		id = uuid.NewString()
	}
	return context.WithValue(ctx, contextKey{}, id)
}

// RequestID returns the context's request ID, or "" if it has none.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(contextKey{}).(string)
	return id
}

// From returns a logger that includes the context's request ID.
func From(ctx context.Context) *slog.Logger {
	return slog.With("requestId", RequestID(ctx))
}
