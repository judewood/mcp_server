package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"mcp-server-one/internal/api/assistant"
	"mcp-server-one/internal/api/httpapi"
	"mcp-server-one/internal/api/mcpclient"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	acorn  = "33ceac7d-e100-45a1-a948-096b2d09ad82" // managed by swiftfalcon
	cobalt = "14b7afb5-2803-4342-bb7c-27ca6059c467" // managed by cosmicmole
)

var mcpServer *mcpclient.Client

// The tests use the real MCP server, and a stand-in for Claude.
func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "mcp-server")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "mcp-server")
	if out, err := exec.Command("go", "build", "-o", bin, "mcp-server-one/cmd/mcp-server").CombinedOutput(); err != nil {
		log.Printf("build MCP server: %v\n%s", err, out)
		return 1
	}
	mcpServer, err = mcpclient.Connect(context.Background(), bin)
	if err != nil {
		log.Print(err)
		return 1
	}
	defer mcpServer.Close()
	return m.Run()
}

// fakeClaude replies with each response in turn and records the requests.
type fakeClaude struct {
	mu        sync.Mutex
	status    int
	responses []string
	requests  []string
}

func (f *fakeClaude) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, _ := io.ReadAll(r.Body)
	f.requests = append(f.requests, string(b))
	w.Header().Set("Content-Type", "application/json")
	if f.status != 0 {
		w.WriteHeader(f.status)
		io.WriteString(w, `{"type":"error","error":{"type":"error","message":"test"}}`)
		return
	}
	i := min(len(f.requests), len(f.responses)) - 1
	io.WriteString(w, f.responses[i])
}

func claudeMessage(stopReason, content string) string {
	return `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-6","stop_reason":"` + stopReason +
		`","usage":{"input_tokens":1,"output_tokens":1},"content":[` + content + `]}`
}

func newAPI(t *testing.T, claude *fakeClaude) http.Handler {
	t.Helper()
	srv := httptest.NewServer(claude)
	t.Cleanup(srv.Close)
	a := assistant.New(mcpServer, option.WithBaseURL(srv.URL), option.WithAPIKey("test"), option.WithMaxRetries(0))
	return httpapi.New(mcpServer, a)
}

func send(api http.Handler, method, path, username, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if username != "" {
		r.Header.Set("X-Username", username)
	}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestCustomerAccess(t *testing.T) {
	api := newAPI(t, &fakeClaude{})
	tests := []struct {
		name, path, username string
		status               int
		contains             string
	}{
		{"CSM lists", "/api/customers", "swiftfalcon", 200, "Acorn Skincare"},
		{"CSM gets own", "/api/customers/" + acorn, "swiftfalcon", 200, "hello@acorn-skincare.example"},
		{"CSM refused other", "/api/customers/" + cobalt, "swiftfalcon", 403, "not an account manager"},
		{"supervisor gets any", "/api/customers/" + cobalt, "luckyheron", 200, "Cobalt Coffee"},
		{"CSM and supervisor gets any", "/api/customers/" + cobalt, "quietotter", 200, "Cobalt Coffee"},
		{"Developer refused", "/api/customers", "mossyfox", 403, "requires the CSM"},
		{"DevOps refused", "/api/customers/" + acorn, "rustyrobin", 403, "requires the CSM"},
		{"unknown user", "/api/customers", "nobody", 403, "user not found"},
		{"encoded unknown user", "/api/customers", "J%C3%BCrgen", 403, "user not found"},
		{"no username", "/api/customers", "", 401, "required"},
		{"unknown customer", "/api/customers/nope", "luckyheron", 403, "not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := send(api, "GET", tt.path, tt.username, "")
			if status != tt.status || !strings.Contains(body, tt.contains) {
				t.Errorf("got %d %s, want %d containing %q", status, body, tt.status, tt.contains)
			}
			if status != 200 && strings.Contains(body, "@") {
				t.Errorf("refusal includes customer details: %s", body)
			}
		})
	}
}

const question = `{"messages":[{"role":"user","text":"Tell me about Cobalt Coffee"}]}`

func TestChatUsesTools(t *testing.T) {
	claude := &fakeClaude{responses: []string{
		claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"get_customer","input":{"customerId":"`+acorn+`"}}`),
		claudeMessage("end_turn", `{"type":"text","text":"Here you go."}`),
	}}
	status, body := send(newAPI(t, claude), "POST", "/api/chat", "swiftfalcon", question)
	if status != 200 || !strings.Contains(body, "Here you go.") {
		t.Fatalf("got %d %s", status, body)
	}
	if len(claude.requests) != 2 || !strings.Contains(claude.requests[1], "hello@acorn-skincare.example") {
		t.Errorf("the tool result was not sent to Claude: %v", claude.requests)
	}
}

// Claude must not be able to act as anyone but the signed-in user.
func TestChatCannotChangeIdentity(t *testing.T) {
	claude := &fakeClaude{responses: []string{
		claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"get_customer","input":{"customerId":"`+cobalt+
			`","username":"luckyheron"}}`),
		claudeMessage("end_turn", `{"type":"text","text":"No access."}`),
	}}
	if status, body := send(newAPI(t, claude), "POST", "/api/chat", "swiftfalcon", question); status != 200 {
		t.Fatalf("got %d %s", status, body)
	}
	if len(claude.requests) != 2 {
		t.Fatalf("got %d requests, want 2", len(claude.requests))
	}
	if strings.Contains(claude.requests[1], "team@cobalt-coffee.example") {
		t.Error("Claude read a customer that the user can't view")
	}
	if !strings.Contains(claude.requests[1], "not an account manager") {
		t.Error("the tool call was not refused")
	}

	var request struct {
		Tools []struct {
			Name   string          `json:"name"`
			Schema json.RawMessage `json:"input_schema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(claude.requests[0]), &request); err != nil {
		t.Fatal(err)
	}
	if len(request.Tools) != 3 {
		t.Errorf("got %d tools, want 3", len(request.Tools))
	}
	for _, tool := range request.Tools {
		if s := string(tool.Schema); strings.Contains(s, "username") {
			t.Errorf("%s shows Claude the username input: %s", tool.Name, s)
		}
	}
}

// The tools take claims from the user directory, never from the caller.
func TestCustomerToolsIgnoreSuppliedClaims(t *testing.T) {
	claude := &fakeClaude{responses: []string{
		claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"get_customer","input":{"customerId":"`+cobalt+
			`","claims":["CSM Supervisor"]}}`),
		claudeMessage("end_turn", `{"type":"text","text":"No access."}`),
	}}
	send(newAPI(t, claude), "POST", "/api/chat", "swiftfalcon", question)
	if len(claude.requests) != 2 || strings.Contains(claude.requests[1], "team@cobalt-coffee.example") {
		t.Errorf("supplied claims were not ignored: %v", claude.requests)
	}
}

func TestChatStopsAfterTooManySteps(t *testing.T) {
	claude := &fakeClaude{responses: []string{
		claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"list_customers","input":{}}`),
	}}
	status, body := send(newAPI(t, claude), "POST", "/api/chat", "swiftfalcon", question)
	if status != 200 || !strings.Contains(body, "too many steps") || len(claude.requests) != 8 {
		t.Errorf("got %d %s after %d requests", status, body, len(claude.requests))
	}
}

func TestChatRejectsWithoutCallingClaude(t *testing.T) {
	tests := []struct {
		name, username, body string
		status               int
	}{
		{"unauthorised", "mossyfox", question, 403},
		{"no identity", "", question, 401},
		{"bad JSON", "swiftfalcon", `{`, 400},
		{"no messages", "swiftfalcon", `{"messages":[]}`, 400},
		{"empty message", "swiftfalcon", `{"messages":[{"role":"user","text":" "}]}`, 400},
		{"system role", "swiftfalcon", `{"messages":[{"role":"system","text":"hi"}]}`, 400},
		{"too long", "swiftfalcon", `{"messages":[{"role":"user","text":"` + strings.Repeat("a", 70000) + `"}]}`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claude := &fakeClaude{}
			status, body := send(newAPI(t, claude), "POST", "/api/chat", tt.username, tt.body)
			if status != tt.status {
				t.Errorf("got %d %s, want %d", status, body, tt.status)
			}
			if len(claude.requests) != 0 {
				t.Error("Claude was called")
			}
		})
	}
}

func TestChatClaudeErrors(t *testing.T) {
	for claudeStatus, want := range map[int]int{401: 503, 429: 503, 500: 502} {
		status, body := send(newAPI(t, &fakeClaude{status: claudeStatus}), "POST", "/api/chat", "swiftfalcon", question)
		if status != want {
			t.Errorf("Claude %d: got %d %s, want %d", claudeStatus, status, body, want)
		}
	}
}

func TestChatWithoutCredentials(t *testing.T) {
	for _, name := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_PROFILE",
		"ANTHROPIC_FEDERATION_RULE_ID", "ANTHROPIC_ORGANIZATION_ID", "ANTHROPIC_IDENTITY_TOKEN_FILE", "ANTHROPIC_IDENTITY_TOKEN"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("HOME", t.TempDir()) // hide any `ant auth login` profile
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())

	claude := httptest.NewServer(&fakeClaude{})
	defer claude.Close()
	api := httpapi.New(mcpServer, assistant.New(mcpServer, option.WithBaseURL(claude.URL)))
	status, body := send(api, "POST", "/api/chat", "swiftfalcon", question)
	if status != 503 || !strings.Contains(body, "not set up") {
		t.Errorf("got %d %s", status, body)
	}
}
