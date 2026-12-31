package assistant

import (
	"strings"
	"testing"
)

func TestSystemPrompts(t *testing.T) {
	seen := map[int]bool{}
	for _, p := range systemPrompts {
		if seen[p.Version] {
			t.Errorf("version %d is used twice", p.Version)
		}
		seen[p.Version] = true
		if strings.TrimSpace(p.Text) == "" {
			t.Errorf("version %d is empty", p.Version)
		}
	}
	if !seen[SystemPromptVersion] {
		t.Errorf("the version in use, %d, does not exist", SystemPromptVersion)
	}
}
