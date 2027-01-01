// Package logging gives every app the same JSON logs, tagged with the ID of the
// UI request they belong to.
package logging

import (
	"context"
	"log/slog"
	"maps"
	"os"

	"github.com/google/uuid"
)

// RequestIDMeta is the MCP metadata field that carries the request ID.
const RequestIDMeta = "requestId"

// UserIDMeta is the MCP metadata field in which list_customers returns the user's
// ID, for the API's logs.
const UserIDMeta = "userId"

type (
	contextKey     struct{}
	userContextKey struct{}
)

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

// WithUserID returns a context whose logs include the user's ID. Logs identify
// users by ID, never by username.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userContextKey{}, id)
}

// From returns a logger that includes the context's request ID and, if it is
// known, user ID.
func From(ctx context.Context) *slog.Logger {
	logger := slog.With("requestId", RequestID(ctx))
	if id, ok := ctx.Value(userContextKey{}).(string); ok {
		logger = logger.With("userId", id)
	}
	return logger
}

// WithoutUsername returns a copy of a tool's arguments that is safe to log.
func WithoutUsername(args map[string]any) map[string]any {
	out := maps.Clone(args)
	delete(out, "username")
	return out
}
