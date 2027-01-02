// Package assistant answers a user's questions using Claude and the MCP tools.
package assistant

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptrace"
	"strings"
	"time"

	"mcp-server-one/internal/api/mcpclient"
	"mcp-server-one/internal/logging"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const model = "claude-opus-5-6"

// Limits for one question. They keep the AI to general questions about customers
// and orders: the support team handles anything more complex.
const (
	// maxTokens limits what Claude writes in one call, including its thinking.
	maxTokens = 4_000
	maxCalls  = 5
	// maxTotalTokens limits input and output over all calls. It is checked between
	// calls, so a question can go over by one call.
	maxTotalTokens = 40_000
)

const (
	tooComplex = "That question is too complex for me to answer here. Please contact the support team."
	// checkOrders is added if an order may have been placed or cancelled before the
	// limit was reached, so that the user doesn't repeat it.
	checkOrders = " Your orders may already have changed, so check them before trying again."
)

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

type Message struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type Assistant struct {
	client anthropic.Client
	mcp    *mcpclient.Client
}

// New takes credentials from the environment. opts are for tests.
func New(mcp *mcpclient.Client, opts ...option.RequestOption) *Assistant {
	return &Assistant{client: anthropic.NewClient(opts...), mcp: mcp}
}

// Reply answers the last message in the conversation, on behalf of id.
func (a *Assistant) Reply(ctx context.Context, id mcpclient.Identity, conversation []Message) (string, error) {
	tools, err := a.mcp.ToolsFor(ctx, id)
	if err != nil {
		return "", err
	}
	// Claude can't read MCP resources itself, so give it the policies up front.
	policies, err := a.mcp.Policies(ctx)
	if err != nil {
		return "", err
	}
	system := []anthropic.BetaTextBlockParam{{Text: systemPrompt(SystemPromptVersion)}}
	for _, text := range policies {
		system = append(system, anthropic.BetaTextBlockParam{Text: text})
	}
	// Policies can have time limits.
	system = append(system, anthropic.BetaTextBlockParam{Text: "Today's date is " + time.Now().Format(time.DateOnly) + "."})

	messages := make([]anthropic.BetaMessageParam, 0, len(conversation))
	for _, m := range conversation {
		text := anthropic.NewBetaTextBlock(m.Text)
		if m.Role == RoleAssistant {
			messages = append(messages, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{
				Content: []anthropic.BetaContentBlockParamUnion{text},
			}})
			continue
		}
		messages = append(messages, anthropic.NewBetaUserMessage(text))
	}

	var response *http.Response // from the latest call
	// NextMessage runs tools before it calls Claude, so time the call from when its
	// request is sent. Retries of the same call don't restart the clock. This isn't
	// SDK middleware, because adding any turns off the SDK's credentials check.
	var started time.Time
	timedCtx := httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GetConn: func(string) {
		if started.IsZero() {
			started = time.Now()
		}
	}})
	runner := a.client.Beta.Messages.NewToolRunner(tools, anthropic.BetaToolRunnerParams{
		BetaMessageNewParams: anthropic.BetaMessageNewParams{
			Model:        model,
			MaxTokens:    maxTokens,
			System:       system,
			Messages:     messages,
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
			// If a safety check declines a request by mistake, retry it on another model.
			Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
			Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		},
		MaxIterations: maxCalls,
		DisableThread: true, // conversations are short, so send them whole each time
	}, option.WithResponseInto(&response))
	var used usage
	defer func() { used.log(ctx) }() // even if a later call fails
	var reply *anthropic.BetaMessage
	changing := false
	for {
		started = time.Time{}
		message, err := runner.NextMessage(timedCtx)
		if err != nil {
			return "", err
		}
		if message == nil {
			break
		}
		input, output := used.add(message)
		logging.From(ctx).Info("ai call", "call", used.calls, "model", message.Model, "durationMs", time.Since(started).Milliseconds(),
			"inputTokens", input, "outputTokens", output, "stopReason", message.StopReason)
		used.addRateLimits(response)
		reply = message
		if limit := limitReached(message, used); limit != "" {
			logging.From(ctx).Warn("ai limit reached", "limit", limit, "incompleteText", replyText(message))
			if changing {
				return tooComplex + checkOrders, nil
			}
			return tooComplex, nil
		}
		// The next call to NextMessage runs the tools that this message asks for.
		for _, tool := range []string{"create_order", "check_refund", "cancel_order"} {
			changing = changing || usesTool(message, tool)
		}
	}
	if reply == nil {
		return "", errors.New("no reply from Claude")
	}

	if reply.StopReason == anthropic.BetaStopReasonRefusal {
		return "Sorry, I can't help with that request.", nil
	}

	text := replyText(reply)
	if text == "" {
		return "", errors.New("Claude returned no text, stop reason " + string(reply.StopReason))
	}
	return text, nil
}

func replyText(m *anthropic.BetaMessage) string {
	var text strings.Builder
	for _, block := range m.Content {
		if b, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(b.Text)
		}
	}
	return text.String()
}

// limitReached returns the limit that stops Claude from finishing its answer, or
// "". A finished answer is always used, even if it went over the total.
func limitReached(m *anthropic.BetaMessage, used usage) string {
	switch {
	case m.StopReason == anthropic.BetaStopReasonMaxTokens:
		return "tokens per call"
	case m.StopReason != anthropic.BetaStopReasonToolUse:
		return ""
	case used.calls >= maxCalls:
		return "calls"
	case used.input+used.output >= maxTotalTokens:
		return "total tokens"
	}
	return ""
}

func usesTool(m *anthropic.BetaMessage, name string) bool {
	for _, block := range m.Content {
		if b, ok := block.AsAny().(anthropic.BetaToolUseBlock); ok && b.Name == name {
			return true
		}
	}
	return false
}
