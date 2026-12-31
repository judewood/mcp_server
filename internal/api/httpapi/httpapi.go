// Package httpapi serves the HTTP API that the web UI uses.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mcp-server-one/internal/api/assistant"
	"mcp-server-one/internal/api/mcpclient"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	maxBodyBytes = 64 << 10
	maxMessages  = 40
	chatTimeout  = 2 * time.Minute
)

type handler struct {
	mcp       *mcpclient.Client
	assistant *assistant.Assistant
}

func New(mcp *mcpclient.Client, a *assistant.Assistant) http.Handler {
	h := &handler{mcp: mcp, assistant: a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/customers", h.listCustomers)
	mux.HandleFunc("GET /api/customers/{id}", h.getCustomer)
	mux.HandleFunc("POST /api/chat", h.chat)
	return mux
}

// identity reads who the request is from. The headers are taken on trust: this
// is the place to check a verified login instead.
func identity(r *http.Request) (mcpclient.Identity, bool) {
	username, err := url.PathUnescape(r.Header.Get("X-Username"))
	if err != nil || username == "" {
		return mcpclient.Identity{}, false
	}
	var claims []string
	for _, c := range strings.Split(r.Header.Get("X-Claims"), ",") {
		if c = strings.TrimSpace(c); c != "" {
			claims = append(claims, c)
		}
	}
	return mcpclient.Identity{Username: username, Claims: claims}, len(claims) > 0
}

func (h *handler) listCustomers(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "username and claims are required")
		return
	}
	customers, err := h.mcp.ListCustomers(r.Context(), id)
	if err != nil {
		writeMCPError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"customers": customers})
}

func (h *handler) getCustomer(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "username and claims are required")
		return
	}
	customer, err := h.mcp.GetCustomer(r.Context(), id, r.PathValue("id"))
	if err != nil {
		writeMCPError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"customer": customer})
}

func (h *handler) chat(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "username and claims are required")
		return
	}

	var body struct {
		Messages []assistant.Message `json:"messages"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "the request is not valid, or is too long")
		return
	}
	if !validConversation(body.Messages) {
		writeError(w, http.StatusBadRequest, "messages must alternate between user and assistant, starting and ending with user")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()

	// Check access first, so that unauthorised users can't run up AI costs.
	if _, err := h.mcp.ListCustomers(ctx, id); err != nil {
		writeMCPError(w, err)
		return
	}

	reply, err := h.assistant.Reply(ctx, id, body.Messages)
	if err != nil {
		writeAssistantError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reply": reply})
}

func validConversation(messages []assistant.Message) bool {
	if len(messages) > maxMessages || len(messages)%2 == 0 {
		return false
	}
	for i, m := range messages {
		want := assistant.RoleUser
		if i%2 == 1 {
			want = assistant.RoleAssistant
		}
		if m.Role != want || strings.TrimSpace(m.Text) == "" {
			return false
		}
	}
	return true
}

func writeMCPError(w http.ResponseWriter, err error) {
	var denied *mcpclient.DeniedError
	if errors.As(err, &denied) {
		writeError(w, http.StatusForbidden, denied.Reason)
		return
	}
	log.Printf("MCP server: %v", err)
	writeError(w, http.StatusBadGateway, "the customer service is unavailable")
}

func writeAssistantError(w http.ResponseWriter, err error) {
	log.Printf("assistant: %v", err)
	const notSetUp = "the AI is not set up: the API has no valid Claude credentials"
	// The SDK doesn't export its error for missing credentials.
	if strings.Contains(err.Error(), "no Anthropic credentials found") {
		writeError(w, http.StatusServiceUnavailable, notSetUp)
		return
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			writeError(w, http.StatusServiceUnavailable, notSetUp)
			return
		case http.StatusTooManyRequests:
			writeError(w, http.StatusServiceUnavailable, "the AI is busy, try again shortly")
			return
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, "the AI took too long to reply")
		return
	}
	writeError(w, http.StatusBadGateway, "the AI is unavailable")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}
