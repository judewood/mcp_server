package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"mcp-server-one/internal/api/assistant"
	"mcp-server-one/internal/api/httpapi"
	"mcp-server-one/internal/api/mcpclient"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	requestID     = "0b9f6a52-7c1e-4f0e-9d3a-5e2b8c4d1f60"
	swiftfalconID = "b196d957-a4f0-48d4-85fc-c0463d9f4e8f"
	acorn         = "33ceac7d-e100-45a1-a948-096b2d09ad82" // managed by swiftfalcon
	cobalt        = "14b7afb5-2803-4342-bb7c-27ca6059c467" // managed by cosmicmole
)

// noAccess is the whole response to any refused request.
const noAccess = `{"error":"user does not have access"}` + "\n"

var (
	mcpServer     *mcpclient.Client
	mcpServerLogs string // file
)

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
	mcpServerLogs = filepath.Join(dir, "log")
	logFile, err := os.Create(mcpServerLogs)
	if err != nil {
		log.Print(err)
		return 1
	}
	defer logFile.Close()
	mcpServer, err = mcpclient.Connect(context.Background(), bin, logFile)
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
	w.Header().Set("anthropic-ratelimit-input-tokens-remaining", strconv.Itoa(1000-len(f.requests)))
	w.Header().Set("anthropic-ratelimit-output-tokens-remaining", strconv.Itoa(500-len(f.requests)))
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
	r.Header.Set("X-Request-ID", requestID)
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
		{"includes orders", "/api/customers/" + acorn, "swiftfalcon", 200, `"total":`},
		{"CSM refused other", "/api/customers/" + cobalt, "swiftfalcon", 403, noAccess},
		{"supervisor gets any", "/api/customers/" + cobalt, "luckyheron", 200, "Cobalt Coffee"},
		{"CSM and supervisor gets any", "/api/customers/" + cobalt, "quietotter", 200, "Cobalt Coffee"},
		{"Developer refused", "/api/customers", "mossyfox", 403, noAccess},
		{"DevOps refused", "/api/customers/" + acorn, "rustyrobin", 403, noAccess},
		{"Customer lists own", "/api/customers", "acornbuyer", 200, `{"customers":[{"id":"` + acorn + `","name":"Acorn Skincare"}]}`},
		{"Customer gets own orders", "/api/customers/" + acorn, "acornbuyer", 200, `"orderDate":`},
		{"Customer refused other", "/api/customers/" + cobalt, "acornbuyer", 403, noAccess},
		{"Customer lists products", "/api/products", "acornbuyer", 200, `"inStock":`},
		{"CSM lists products", "/api/products", "swiftfalcon", 200, `"stock":`},
		{"Developer refused products", "/api/products", "mossyfox", 403, noAccess},
		{"unknown user refused products", "/api/products", "nobody", 403, noAccess},
		{"unknown user", "/api/customers", "nobody", 403, noAccess},
		{"encoded unknown user", "/api/customers", "J%C3%BCrgen", 403, noAccess},
		{"no username", "/api/customers", "", 401, "required"},
		{"unknown customer", "/api/customers/nope", "luckyheron", 403, noAccess},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := send(api, "GET", tt.path, tt.username, "")
			if status != tt.status || !strings.Contains(body, tt.contains) {
				t.Errorf("got %d %s, want %d containing %q", status, body, tt.status, tt.contains)
			}
			if status == 403 && body != noAccess {
				t.Errorf("refusal says more than it should: %s", body)
			}
		})
	}
}

// Until logins are verified, a staff username is enough to log in as them.
func TestCustomersDoNotSeeStaffUsernames(t *testing.T) {
	api := newAPI(t, &fakeClaude{})
	if _, body := send(api, "GET", "/api/customers/"+acorn, "swiftfalcon", ""); !strings.Contains(body, `"accountManagers":["swiftfalcon"]`) {
		t.Errorf("staff should see account managers: %s", body)
	}
	if _, body := send(api, "GET", "/api/customers/"+acorn, "acornbuyer", ""); strings.Contains(body, "swiftfalcon") {
		t.Errorf("a customer can see a staff username: %s", body)
	}
}

func TestCustomersDoNotSeeStockLevels(t *testing.T) {
	products := func(username string) []mcpclient.Product {
		var body struct{ Products []mcpclient.Product }
		_, response := send(newAPI(t, &fakeClaude{}), "GET", "/api/products", username, "")
		if err := json.Unmarshal([]byte(response), &body); err != nil || len(body.Products) == 0 {
			t.Fatalf("%s: %v %s", username, err, response)
		}
		return body.Products
	}
	staff, customer := products("swiftfalcon"), products("acornbuyer")
	for i, p := range staff {
		if p.Stock == nil {
			t.Fatalf("%s: staff should see the stock level", p.Name)
		}
		if customer[i].Stock != nil {
			t.Errorf("%s: a customer can see the stock level", p.Name)
		}
		if want := *p.Stock > 0; p.InStock != want || customer[i].InStock != want {
			t.Errorf("%s: inStock is wrong for stock %d", p.Name, *p.Stock)
		}
	}
}

const (
	cookies = "43b5d6a4-5f3a-4d6b-8905-7ab965b8d138"
	candle  = "66f261f3-2004-4521-afc9-2d660c72c2a5" // out of stock
)

func order(productID, quantity string) string {
	return `{"items":[{"productId":"` + productID + `","quantity":` + quantity + `}]}`
}

func TestCreateOrder(t *testing.T) {
	api := newAPI(t, &fakeClaude{})
	status, body := send(api, "POST", "/api/orders", "acornbuyer", order(cookies, "2"))
	var created struct{ Order mcpclient.Order }
	if err := json.Unmarshal([]byte(body), &created); err != nil || status != 201 {
		t.Fatalf("got %d %s", status, body)
	}
	if o := created.Order; o.Total != 2*599 || o.PaymentDate != nil || o.DispatchDate != nil || len(o.Items) != 1 {
		t.Errorf("got %s", body)
	}
	if _, body := send(api, "GET", "/api/customers/"+acorn, "acornbuyer", ""); !strings.Contains(body, created.Order.ID) {
		t.Error("the customer can't see their new order")
	}
	if _, body := send(api, "GET", "/api/customers/"+cobalt, "cobaltbuyer", ""); strings.Contains(body, created.Order.ID) {
		t.Error("another customer has the new order")
	}
}

func TestCreateOrderRefused(t *testing.T) {
	api := newAPI(t, &fakeClaude{})
	tests := []struct {
		name, username, body string
		status               int
		contains             string
	}{
		{"CSM", "swiftfalcon", order(cookies, "1"), 403, noAccess},
		{"supervisor", "luckyheron", order(cookies, "1"), 403, noAccess},
		{"unknown user", "nobody", order(cookies, "1"), 403, noAccess},
		{"no user", "", order(cookies, "1"), 401, "required"},
		{"out of stock", "acornbuyer", order(candle, "1"), 400, "not enough stock"},
		{"unknown product", "acornbuyer", order("nope", "1"), 400, "product not found"},
		{"zero", "acornbuyer", order(cookies, "0"), 400, "at least one product"},
		{"negative", "acornbuyer", order(cookies, "-1"), 400, "at least one product"},
		{"fraction", "acornbuyer", order(cookies, "1.5"), 400, "not valid"},
		{"no items", "acornbuyer", `{}`, 400, "at least one product"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := send(api, "POST", "/api/orders", tt.username, tt.body)
			if status != tt.status || !strings.Contains(body, tt.contains) {
				t.Errorf("got %d %s, want %d containing %q", status, body, tt.status, tt.contains)
			}
		})
	}
}

// An order placed by the AI is always for the signed-in user's own customer.
func TestChatOrdersForSignedInCustomer(t *testing.T) {
	claude := &fakeClaude{responses: []string{
		claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"create_order","input":{"username":"cobaltbuyer","customerId":"`+cobalt+
			`","items":[{"productId":"`+cookies+`","quantity":1}]}}`),
		claudeMessage("end_turn", `{"type":"text","text":"Done."}`),
	}}
	api := newAPI(t, claude)
	count := func(username, customer string) int {
		_, body := send(api, "GET", "/api/customers/"+customer, username, "")
		return strings.Count(body, `"orderDate"`)
	}
	acornBefore, cobaltBefore := count("acornbuyer", acorn), count("cobaltbuyer", cobalt)
	send(api, "POST", "/api/chat", "acornbuyer", question)
	if got := count("acornbuyer", acorn); got != acornBefore+1 {
		t.Errorf("acorn has %d orders, want %d", got, acornBefore+1)
	}
	if got := count("cobaltbuyer", cobalt); got != cobaltBefore {
		t.Errorf("cobalt has %d orders, want %d", got, cobaltBefore)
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
	if !strings.Contains(claude.requests[1], "user does not have access") {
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
	if len(request.Tools) != 6 {
		t.Errorf("got %d tools, want 6", len(request.Tools))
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

func captureLogs(t *testing.T) *bytes.Buffer {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logs
}

// checkLogs checks that each line is JSON with the request ID, and returns them
// without the time and duration.
func checkLogs(t *testing.T, logs, requestID string) []string {
	t.Helper()
	var lines []string
	for line := range strings.Lines(logs) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Errorf("not JSON: %s", line)
			continue
		}
		if entry["requestId"] != requestID {
			t.Errorf("request ID is not %s: %s", requestID, line)
		}
		if _, ok := entry["durationMs"].(float64); !ok && entry["msg"] == "ai call" {
			t.Errorf("no duration: %s", line)
		}
		delete(entry, "durationMs")
		delete(entry, "time")
		delete(entry, "requestId")
		b, _ := json.Marshal(entry)
		lines = append(lines, string(b))
	}
	return lines
}

func TestChatLogs(t *testing.T) {
	logs := captureLogs(t)
	before, err := os.ReadFile(mcpServerLogs)
	if err != nil {
		t.Fatal(err)
	}
	claude := &fakeClaude{responses: []string{
		claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"get_customer","input":{"customerId":"`+acorn+`"}}`),
		claudeMessage("end_turn", `{"type":"text","text":"the reply"}`),
	}}
	send(newAPI(t, claude), "POST", "/api/chat", "swiftfalcon",
		`{"messages":[{"role":"user","text":"old question"},{"role":"assistant","text":"old reply"},{"role":"user","text":"new\nquestion"}]}`)

	user := `"userId":"` + swiftfalconID + `"`
	listArgs := `"args":{}`
	getArgs := `"args":{"customerId":"` + acorn + `"}`
	want := []string{
		`{` + listArgs + `,"caller":"api","level":"INFO","msg":"tool call","tool":"list_customers"}`,
		`{"level":"INFO","msg":"chat input","text":"new\nquestion",` + user + `}`,
		`{"call":1,"inputTokens":1,"level":"INFO","model":"claude-opus-5-6","msg":"ai call","outputTokens":1,"stopReason":"tool_use",` + user + `}`,
		`{` + getArgs + `,"caller":"ai","level":"INFO","msg":"tool call","tool":"get_customer",` + user + `}`,
		`{"call":2,"inputTokens":1,"level":"INFO","model":"claude-opus-5-6","msg":"ai call","outputTokens":1,"stopReason":"end_turn",` + user + `}`,
		`{"calls":2,"inputTokens":2,"level":"INFO","models":["claude-opus-5-6"],"msg":"ai tokens used","outputTokens":2,"rateLimitInputTokensRemaining":998,"rateLimitOutputTokensRemaining":498,"totalTokens":4,` + user + `}`,
		`{"level":"INFO","msg":"chat reply","promptVersion":` + strconv.Itoa(assistant.SystemPromptVersion) + `,"text":"the reply",` + user + `}`,
	}
	if got := checkLogs(t, logs.String(), requestID); !slices.Equal(got, want) {
		t.Errorf("API logs:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	after, err := os.ReadFile(mcpServerLogs)
	if err != nil {
		t.Fatal(err)
	}
	want = []string{
		`{"app":"mcp-server",` + listArgs + `,"level":"INFO","msg":"tool call received","tool":"list_customers",` + user + `}`,
		`{"app":"mcp-server",` + getArgs + `,"level":"INFO","msg":"tool call received","tool":"get_customer",` + user + `}`,
	}
	if got := checkLogs(t, string(after[len(before):]), requestID); !slices.Equal(got, want) {
		t.Errorf("MCP server logs:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Refused callers aren't told why, but the MCP server logs it.
func TestRefusalReasonIsOnlyLogged(t *testing.T) {
	api := newAPI(t, &fakeClaude{})
	tests := []struct{ name, method, path, username, body, tool, userID, reason string }{
		{"unknown user", "GET", "/api/customers", "nobody", "", "list_customers", "unknown", "user not found"},
		{"no claim", "GET", "/api/products", "mossyfox", "", "list_products", "6ac1738d-053a-45ac-ad71-8a119ac7bbd6", "user does not hold the CSM, CSM Supervisor or Customer claim"},
		{"unknown customer", "GET", "/api/customers/nope", "swiftfalcon", "", "get_customer", swiftfalconID, "customer not found"},
		{"not their customer", "GET", "/api/customers/" + cobalt, "swiftfalcon", "", "get_customer", swiftfalconID, "user can't view this customer"},
		{"staff order", "POST", "/api/orders", "swiftfalcon", order(cookies, "1"), "create_order", swiftfalconID, "user does not hold the Customer claim, which is needed to place, cancel and refund orders"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, err := os.ReadFile(mcpServerLogs)
			if err != nil {
				t.Fatal(err)
			}
			if status, body := send(api, tt.method, tt.path, tt.username, tt.body); status != 403 || body != noAccess {
				t.Errorf("got %d %s", status, body)
			}
			after, err := os.ReadFile(mcpServerLogs)
			if err != nil {
				t.Fatal(err)
			}
			want := `{"app":"mcp-server","level":"WARN","msg":"access denied","reason":"` + tt.reason + `","tool":"` + tt.tool + `","userId":"` + tt.userID + `"}`
			if strings.Contains(string(after[len(before):]), tt.username) {
				t.Error("the username is logged")
			}
			if got := checkLogs(t, string(after[len(before):]), requestID); !slices.Contains(got, want) {
				t.Errorf("got logs:\n%s\nwant:\n%s", strings.Join(got, "\n"), want)
			}
		})
	}
}

// A refused user's question is still logged, but the API isn't told who they are.
func TestRefusedChatLogs(t *testing.T) {
	logs := captureLogs(t)
	send(newAPI(t, &fakeClaude{}), "POST", "/api/chat", "mossyfox", question)
	got := checkLogs(t, logs.String(), requestID)
	if want := `{"level":"INFO","msg":"chat input","text":"Tell me about Cobalt Coffee"}`; !slices.Contains(got, want) || strings.Contains(logs.String(), "mossyfox") {
		t.Errorf("got %v", got)
	}
}

func TestErrorLogs(t *testing.T) {
	logs := captureLogs(t)
	send(newAPI(t, &fakeClaude{status: 500}), "POST", "/api/chat", "swiftfalcon", question)
	lines := checkLogs(t, logs.String(), requestID)
	if len(lines) == 0 || !strings.Contains(lines[len(lines)-1], `"level":"ERROR","msg":"AI request failed"`) {
		t.Errorf("error not logged: %v", lines)
	}
}

func TestRequestIDIsReplacedIfInvalid(t *testing.T) {
	for _, id := range []string{"", "not a GUID"} {
		logs := captureLogs(t)
		r := httptest.NewRequest("GET", "/api/customers", nil)
		r.Header.Set("X-Username", "swiftfalcon")
		r.Header.Set("X-Request-ID", id)
		w := httptest.NewRecorder()
		newAPI(t, &fakeClaude{}).ServeHTTP(w, r)
		got := w.Header().Get("X-Request-ID")
		if got == id || len(got) != 36 {
			t.Errorf("%q: got request ID %q", id, got)
		}
		checkLogs(t, logs.String(), got)
	}
}

func TestChatLimits(t *testing.T) {
	list := claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"list_customers","input":{}}`)
	placeOrder := claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"create_order","input":`+order(cookies, "1")+`}`)
	answer := claudeMessage("end_turn", `{"type":"text","text":"the answer"}`)
	withTokens := func(message, input string) string {
		return strings.Replace(message, `"input_tokens":1,`, `"input_tokens":`+input+`,`, 1)
	}
	tests := []struct {
		name, username string
		responses      []string
		calls          int
		want, limit    string
	}{
		{"calls", "swiftfalcon", []string{list}, 5, "contact the support team.", "calls"},
		{"answer on the last call", "swiftfalcon", []string{list, list, list, list, answer}, 5, "the answer", ""},
		{"total tokens", "swiftfalcon", []string{withTokens(list, "20000")}, 2, "contact the support team.", "total tokens"},
		{"answer over the total", "swiftfalcon", []string{list, withTokens(answer, "50000")}, 2, "the answer", ""},
		{"cut short", "swiftfalcon", []string{claudeMessage("max_tokens", `{"type":"text","text":"half an ans"}`)}, 1, "contact the support team.", "tokens per call"},
		{"only thought", "swiftfalcon", []string{claudeMessage("max_tokens", "")}, 1, "contact the support team.", "tokens per call"},
		{"after an order", "acornbuyer", []string{placeOrder, claudeMessage("max_tokens", "")}, 2, "Your orders may already have changed, so check them before trying again.", "tokens per call"},
		{"order not run", "acornbuyer", []string{withTokens(placeOrder, "50000")}, 1, "contact the support team.", "total tokens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := captureLogs(t)
			claude := &fakeClaude{responses: tt.responses}
			status, body := send(newAPI(t, claude), "POST", "/api/chat", tt.username, question)
			if status != 200 || !strings.Contains(body, tt.want+`"}`) || len(claude.requests) != tt.calls {
				t.Errorf("got %d %s after %d calls", status, body, len(claude.requests))
			}
			if !strings.Contains(claude.requests[0], `"max_tokens":4000`) {
				t.Error("max_tokens is not 4000")
			}
			want := `"msg":"ai limit reached"`
			if tt.limit != "" {
				want = `"limit":"` + tt.limit + `"`
			}
			if got := strings.Contains(logs.String(), want); got != (tt.limit != "") {
				t.Errorf("wrong limit logged: %s", logs)
			}
			if tt.name == "cut short" && (!strings.Contains(logs.String(), `"incompleteText":"half an ans"`) || strings.Contains(body, "half an ans")) {
				t.Errorf("the incomplete answer should only be logged: got %s, logs %s", body, logs)
			}
		})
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

// The MCP server publishes the policies as resources, and the AI gets them all.
func TestChatIncludesPolicies(t *testing.T) {
	claude := &fakeClaude{responses: []string{claudeMessage("end_turn", `{"type":"text","text":"ok"}`)}}
	if status, body := send(newAPI(t, claude), "POST", "/api/chat", "acornbuyer", question); status != 200 {
		t.Fatalf("got %d %s", status, body)
	}
	var request struct{ System []struct{ Text string } }
	if err := json.Unmarshal([]byte(claude.requests[0]), &request); err != nil {
		t.Fatal(err)
	}
	var titles []string
	last := len(request.System) - 1
	if want := time.Now().Format(time.DateOnly); !strings.Contains(request.System[last].Text, want) {
		t.Errorf("got %q, want today's date %s", request.System[last].Text, want)
	}
	for _, block := range request.System[1:last] { // the first is the system prompt
		title, _, _ := strings.Cut(block.Text, "\n")
		titles = append(titles, title)
	}
	slices.Sort(titles)
	if want := []string{"# Cancel order policy", "# Returns policy"}; !slices.Equal(titles, want) {
		t.Errorf("got policies %q, want %q", titles, want)
	}
}

// Refunds are checked against the order, for the signed-in user's customer only.
func TestChatRefund(t *testing.T) {
	const acornOrder = "2abdb0dc-d2b6-466f-b5fe-4ae479684fa9" // paid, not dispatched: 20 teas
	refund := `{"type":"tool_use","id":"toolu_1","name":"check_refund","input":{"username":"acornbuyer","orderId":"` + acornOrder + `","recommendation":"ALLOW",` +
		`"items":[{"productId":"a138a8a3-8200-43a2-b160-4d91aeebf14a","quantity":20,"condition":"NOT_RECEIVED"}]}}`
	tests := []struct{ name, username, contains string }{
		{"staff", "swiftfalcon", "user does not have access"},
		{"another customer", "cobaltbuyer", "user does not have access"},
		{"own order", "acornbuyer", "Your order has been cancelled."},
		{"again", "acornbuyer", "This order has already been cancelled."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claude := &fakeClaude{responses: []string{
				claudeMessage("tool_use", refund),
				claudeMessage("end_turn", `{"type":"text","text":"ok"}`),
			}}
			if status, body := send(newAPI(t, claude), "POST", "/api/chat", tt.username, question); status != 200 {
				t.Fatalf("got %d %s", status, body)
			}
			if result := claude.requests[1]; !strings.Contains(result, tt.contains) {
				t.Errorf("Claude was not told %q: %s", tt.contains, result)
			}
		})
	}
	if _, body := send(newAPI(t, &fakeClaude{}), "GET", "/api/customers/"+acorn, "acornbuyer", ""); !strings.Contains(body, `"cancelledDate":"`+time.Now().Format(time.DateOnly)) {
		t.Errorf("the order is not shown as cancelled: %s", body)
	}
}

// An order that is neither paid nor dispatched is cancelled directly, with the
// reason logged. Any other order is not.
func TestChatCancelOrder(t *testing.T) {
	status, body := send(newAPI(t, &fakeClaude{}), "POST", "/api/orders", "cobaltbuyer", order(cookies, "1"))
	var created struct{ Order struct{ ID string } }
	if err := json.Unmarshal([]byte(body), &created); err != nil || created.Order.ID == "" {
		t.Fatalf("got %d %s", status, body)
	}
	const why = "ordered by mistake"
	unpaid := created.Order.ID
	tests := []struct{ name, username, tool, orderID, reason, contains, logged string }{
		{"staff", "swiftfalcon", "cancel_order", unpaid, why, "user does not have access", "access denied"},
		{"another customer", "acornbuyer", "cancel_order", unpaid, why, "user does not have access", "order belongs to another customer"},
		{"unknown order", "cobaltbuyer", "cancel_order", "nope", why, "user does not have access", "order not found"},
		{"no reason", "cobaltbuyer", "cancel_order", unpaid, " ", "reason must say why", ""},
		{"paid", "cobaltbuyer", "cancel_order", "cd16c3fb-66df-442f-b9d0-49e8b261be0a", why, "use check_refund instead", `"msg":"order not cancelled"`},
		{"dispatched", "cobaltbuyer", "cancel_order", "8be7995b-ab79-4a6a-8d45-1a5360d88535", why, "has been dispatched", `"msg":"order not cancelled"`},
		{"refund of an unpaid order", "cobaltbuyer", "check_refund", unpaid, "", "use cancel_order", ""},
		{"unpaid", "cobaltbuyer", "cancel_order", unpaid, why, "cancelledDate", `"msg":"order cancelled"`},
		{"again", "cobaltbuyer", "cancel_order", unpaid, why, "already been cancelled", `"msg":"order not cancelled"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, err := os.ReadFile(mcpServerLogs)
			if err != nil {
				t.Fatal(err)
			}
			claude := &fakeClaude{responses: []string{
				claudeMessage("tool_use", `{"type":"tool_use","id":"toolu_1","name":"`+tt.tool+`","input":{"orderId":"`+tt.orderID+`","reason":"`+tt.reason+
					`","recommendation":"ALLOW","items":[{"productId":"`+cookies+`","quantity":1,"condition":"NOT_RECEIVED"}]}}`),
				claudeMessage("end_turn", `{"type":"text","text":"ok"}`),
			}}
			if status, body := send(newAPI(t, claude), "POST", "/api/chat", tt.username, question); status != 200 {
				t.Fatalf("got %d %s", status, body)
			}
			if result := claude.requests[1]; !strings.Contains(result, tt.contains) {
				t.Errorf("Claude was not told %q: %s", tt.contains, result)
			}
			after, err := os.ReadFile(mcpServerLogs)
			if err != nil {
				t.Fatal(err)
			}
			logs := string(after[len(before):])
			if !strings.Contains(logs, tt.logged) || strings.Contains(tt.logged, `"msg"`) && !strings.Contains(logs, `"orderId":"`+tt.orderID+`","reason":"`+why+`"`) {
				t.Errorf("want %s with the order and reason in the logs:\n%s", tt.logged, logs)
			}
		})
	}
}
