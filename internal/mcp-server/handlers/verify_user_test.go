package handlers

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestVerifyUserDoesNotSayWhy(t *testing.T) {
	refused := VerifyUserResult{Reason: noAccess}
	tests := []struct {
		name, username string
		claims         []any
		want           VerifyUserResult
	}{
		{"holds all", "bluebadger", []any{"Developer", "DevOps"}, VerifyUserResult{Authorised: true}},
		{"lacks one", "bluebadger", []any{"Developer", "CSM"}, refused},
		{"no claims", "bluebadger", []any{}, refused},
		{"unknown claim", "bluebadger", []any{"Admin"}, refused},
		{"unknown user", "nobody", []any{"Developer"}, refused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var request mcp.CallToolRequest
			request.Params.Name = "verify_user"
			request.Params.Arguments = map[string]any{"username": tt.username, "claims": tt.claims}
			result, err := VerifyUser(context.Background(), request)
			if err != nil {
				t.Fatal(err)
			}
			if result.StructuredContent != tt.want {
				t.Errorf("got %+v, want %+v", result.StructuredContent, tt.want)
			}
		})
	}
}
