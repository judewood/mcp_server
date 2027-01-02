package assistant

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"mcp-server-one/internal/logging"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// usage adds up the tokens used to answer one question, which can take several
// calls to Claude.
type usage struct {
	calls         int
	input, output int64
	models        []string
	rateLimits    []any // log fields
}

// add counts one call to Claude and returns the tokens that call used.
func (u *usage) add(m *anthropic.BetaMessage) (input, output int64) {
	inputBefore, outputBefore := u.input, u.output
	u.calls++
	// Iterations lists every attempt, including any that was declined and retried
	// on another model. The top-level counts cover only the last attempt.
	if len(m.Usage.Iterations) > 0 {
		for _, i := range m.Usage.Iterations {
			model := string(i.Model)
			if model == "" {
				model = string(m.Model)
			}
			u.count(model, i.InputTokens+i.CacheCreationInputTokens+i.CacheReadInputTokens, i.OutputTokens)
		}
		return u.input - inputBefore, u.output - outputBefore
	}
	t := m.Usage
	u.count(string(m.Model), t.InputTokens+t.CacheCreationInputTokens+t.CacheReadInputTokens, t.OutputTokens)
	return u.input - inputBefore, u.output - outputBefore
}

func (u *usage) count(model string, input, output int64) {
	u.input += input
	u.output += output
	if !slices.Contains(u.models, model) {
		u.models = append(u.models, model)
	}
}

// addRateLimits records how many tokens can still be used before Claude refuses
// requests for a while. Every user shares these limits, which refill continually.
func (u *usage) addRateLimits(r *http.Response) {
	u.rateLimits = nil
	if r == nil {
		return
	}
	for _, l := range []struct{ field, header string }{
		{"rateLimitInputTokensRemaining", "anthropic-ratelimit-input-tokens-remaining"},
		{"rateLimitOutputTokensRemaining", "anthropic-ratelimit-output-tokens-remaining"},
	} {
		if n, err := strconv.ParseInt(r.Header.Get(l.header), 10, 64); err == nil {
			u.rateLimits = append(u.rateLimits, l.field, n)
		}
	}
}

// log does nothing if no call to Claude succeeded.
func (u *usage) log(ctx context.Context) {
	if u.calls == 0 {
		return
	}
	logging.From(ctx).With(u.rateLimits...).Info("ai tokens used", "models", u.models, "calls", u.calls,
		"inputTokens", u.input, "outputTokens", u.output, "totalTokens", u.input+u.output)
}
