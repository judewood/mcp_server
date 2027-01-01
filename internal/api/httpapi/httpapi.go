// Package httpapi serves the HTTP API that the web UI uses.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mcp-server-one/internal/api/assistant"
	"mcp-server-one/internal/api/mcpclient"
	"mcp-server-one/internal/logging"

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
	mux.HandleFunc("GET /api/products", h.listProducts)
	mux.HandleFunc("POST /api/orders", h.createOrder)
	mux.HandleFunc("POST /api/chat", h.chat)
	return withRequestID(mux)
}

// withRequestID uses the UI's request ID, so that one ID follows a request
// through every app's logs.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := logging.WithRequestID(r.Context(), r.Header.Get("X-Request-ID"))
		w.Header().Set("X-Request-ID", logging.RequestID(ctx))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// identity reads who the request is from. The username is taken on trust:
// this is the place to check a verified login instead.
func identity(r *http.Request) (mcpclient.Identity, bool) {
	username, err := url.PathUnescape(r.Header.Get("X-Username"))
	if err != nil || username == "" {
		return mcpclient.Identity{}, false
	}
	return mcpclient.Identity{Username: username}, true
}

func (h *handler) listCustomers(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(r.Context(), w, http.StatusUnauthorized, "a username is required")
		return
	}
	customers, err := h.mcp.ListCustomers(r.Context(), id)
	if err != nil {
		writeMCPError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, map[string]any{"customers": customers})
}

func (h *handler) listProducts(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(r.Context(), w, http.StatusUnauthorized, "a username is required")
		return
	}
	products, err := h.mcp.ListProducts(r.Context(), id)
	if err != nil {
		writeMCPError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, products)
}

func (h *handler) getCustomer(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(r.Context(), w, http.StatusUnauthorized, "a username is required")
		return
	}
	customer, err := h.mcp.GetCustomer(r.Context(), id, r.PathValue("id"))
	if err != nil {
		writeMCPError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, map[string]any{"customer": customer})
}

func (h *handler) createOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(r.Context(), w, http.StatusUnauthorized, "a username is required")
		return
	}
	var body struct {
		Items []mcpclient.NewItem `json:"items"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, "the order is not valid")
		return
	}
	order, err := h.mcp.CreateOrder(r.Context(), id, body.Items)
	if err != nil {
		writeMCPError(r.Context(), w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusCreated, map[string]any{"order": order})
}

func (h *handler) chat(w http.ResponseWriter, r *http.Request) {
	id, ok := identity(r)
	if !ok {
		writeError(r.Context(), w, http.StatusUnauthorized, "a username is required")
		return
	}

	var body struct {
		Messages []assistant.Message `json:"messages"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, "the request is not valid, or is too long")
		return
	}
	if !validConversation(body.Messages) {
		writeError(r.Context(), w, http.StatusBadRequest, "messages must alternate between user and assistant, starting and ending with user")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()

	// Check access first, so that unauthorised users can't run up AI costs.
	userID, err := h.mcp.CheckAccess(ctx, id)
	if err == nil {
		ctx = logging.WithUserID(ctx, userID)
	}
	// Only the last message is new: the UI resends the conversation each time.
	logging.From(ctx).Info("chat input", "text", body.Messages[len(body.Messages)-1].Text)
	if err != nil {
		writeMCPError(ctx, w, err)
		return
	}

	reply, err := h.assistant.Reply(ctx, id, body.Messages)
	if err != nil {
		writeAssistantError(ctx, w, err)
		return
	}
	logging.From(ctx).Info("chat reply", "promptVersion", assistant.SystemPromptVersion, "text", reply)
	writeJSON(ctx, w, http.StatusOK, map[string]any{"reply": reply})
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

func writeMCPError(ctx context.Context, w http.ResponseWriter, err error) {
	var denied *mcpclient.DeniedError
	if errors.As(err, &denied) {
		writeError(ctx, w, http.StatusForbidden, denied.Reason)
		return
	}
	var invalid *mcpclient.InvalidError
	if errors.As(err, &invalid) {
		writeError(ctx, w, http.StatusBadRequest, invalid.Reason)
		return
	}
	logging.From(ctx).Error("MCP server request failed", "error", err)
	writeError(ctx, w, http.StatusBadGateway, "the customer service is unavailable")
}

func writeAssistantError(ctx context.Context, w http.ResponseWriter, err error) {
	logging.From(ctx).Error("AI request failed", "error", err)
	const notSetUp = "the AI is not set up: the API has no valid Claude credentials"
	// The SDK doesn't export its error for missing credentials.
	if strings.Contains(err.Error(), "no Anthropic credentials found") {
		writeError(ctx, w, http.StatusServiceUnavailable, notSetUp)
		return
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			writeError(ctx, w, http.StatusServiceUnavailable, notSetUp)
			return
		case http.StatusTooManyRequests:
			writeError(ctx, w, http.StatusServiceUnavailable, "the AI is busy, try again shortly")
			return
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		writeError(ctx, w, http.StatusGatewayTimeout, "the AI took too long to reply")
		return
	}
	writeError(ctx, w, http.StatusBadGateway, "the AI is unavailable")
}

func writeError(ctx context.Context, w http.ResponseWriter, status int, message string) {
	writeJSON(ctx, w, status, map[string]string{"error": message})
}

func writeJSON(ctx context.Context, w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logging.From(ctx).Error("could not write response", "error", err)
	}
}
