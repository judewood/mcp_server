// Package assistant answers a user's questions using Claude and the MCP tools.
package assistant

import (
	"context"
	"errors"
	"strings"

	"mcp-server-one/internal/api/mcpclient"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	model = "claude-opus-5-6"
	// maxSteps limits the calls to Claude for one question, and so its cost.
	maxSteps = 8
)

const systemPrompt = `You help people look up customers, orders and products. The user is either staff, who may view several customers, or a customer, who may view only their own orders.

Use the tools to answer. They run as the signed-in user and return only the customers that user may view. get_customer needs a customer ID, which you can find with list_customers.

Only state facts that came from a tool. Give prices and totals in pounds, such as £8.50. If a tool refuses a request, tell the user what they can't access and why. You can't change anything.

Your reply is shown as plain text, so don't use Markdown. Keep it short.`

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

	runner := a.client.Beta.Messages.NewToolRunner(tools, anthropic.BetaToolRunnerParams{
		BetaMessageNewParams: anthropic.BetaMessageNewParams{
			Model:        model,
			MaxTokens:    16000,
			System:       []anthropic.BetaTextBlockParam{{Text: systemPrompt}},
			Messages:     messages,
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
			// If a safety check declines a request by mistake, retry it on another model.
			Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
			Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		},
		MaxIterations: maxSteps,
		DisableThread: true, // conversations are short, so send them whole each time
	})
	reply, err := runner.RunToCompletion(ctx)
	if err != nil {
		return "", err
	}
	if reply == nil {
		return "", errors.New("no reply from Claude")
	}

	switch reply.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return "Sorry, I can't help with that request.", nil
	case anthropic.BetaStopReasonToolUse:
		return "Sorry, that took too many steps. Try asking for something more specific.", nil
	}

	var text strings.Builder
	for _, block := range reply.Content {
		if b, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(b.Text)
		}
	}
	if text.Len() == 0 {
		return "", errors.New("Claude returned no text, stop reason " + string(reply.StopReason))
	}
	if reply.StopReason == anthropic.BetaStopReasonMaxTokens {
		text.WriteString("\n\n(This reply was cut short.)")
	}
	return text.String(), nil
}
