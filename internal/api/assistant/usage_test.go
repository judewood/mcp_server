package assistant

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func TestUsage(t *testing.T) {
	var u usage
	var calls [][2]int64
	for _, s := range []string{
		`{"model":"a","usage":{"input_tokens":100,"cache_read_input_tokens":20,"cache_creation_input_tokens":3,"output_tokens":10}}`,
		// declined by a, then answered by b
		`{"model":"b","usage":{"input_tokens":200,"output_tokens":30,"iterations":[
			{"type":"message","model":"a","input_tokens":200,"output_tokens":5},
			{"type":"fallback_message","model":"b","input_tokens":200,"output_tokens":30}]}}`,
	} {
		var m anthropic.BetaMessage
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			t.Fatal(err)
		}
		input, output := u.add(&m)
		calls = append(calls, [2]int64{input, output})
	}
	if want := [][2]int64{{123, 10}, {400, 35}}; !slices.Equal(calls, want) {
		t.Errorf("tokens per call: got %v, want %v", calls, want)
	}
	if u.calls != 2 || u.input != 523 || u.output != 45 || !slices.Equal(u.models, []string{"a", "b"}) {
		t.Errorf("got %+v", u)
	}
}
