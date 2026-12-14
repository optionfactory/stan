package research

import (
	"encoding/json"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func TestUsageSumsRequests(t *testing.T) {
	var direct, fallback anthropic.BetaUsage
	if err := json.Unmarshal([]byte(`{"input_tokens":1000,"output_tokens":200,"cache_read_input_tokens":50,"cache_creation_input_tokens":500,
		"server_tool_use":{"web_search_requests":3,"web_fetch_requests":2}}`), &direct); err != nil {
		t.Fatal(err)
	}
	// After a fallback the top-level counts cover only the serving attempt.
	if err := json.Unmarshal([]byte(`{"input_tokens":3000,"output_tokens":400,"cache_read_input_tokens":900,"cache_creation_input_tokens":0,
		"server_tool_use":{"web_search_requests":1,"web_fetch_requests":0},
		"iterations":[{"type":"message","model":"claude-opus-5-5","input_tokens":3000,"output_tokens":0,"cache_read_input_tokens":900,"cache_creation_input_tokens":0},
		              {"type":"fallback_message","model":"claude-opus-5","input_tokens":3000,"output_tokens":400,"cache_read_input_tokens":0,"cache_creation_input_tokens":100}]}`), &fallback); err != nil {
		t.Fatal(err)
	}
	var first, second Usage
	first.AddResponse(direct)
	first.AddResponse(direct)
	second.AddResponse(fallback)

	got := first.Plus(second)

	want := Usage{
		Requests:         3,
		InputTokens:      2000 + 6000,
		CacheReadTokens:  100 + 900,
		CacheWriteTokens: 1000 + 100,
		OutputTokens:     400 + 400,
		WebSearches:      7,
		WebFetches:       4,
	}
	if got != want {
		t.Errorf("usage = %+v, want %+v", got, want)
	}
}
