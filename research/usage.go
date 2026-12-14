package research

import (
	"log/slog"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// Usage is what one or more requests consumed, as counted by the API.
type Usage struct {
	Requests         int   `json:"requests"`
	InputTokens      int64 `json:"input_tokens"`
	CacheReadTokens  int64 `json:"cache_read_tokens"`
	CacheWriteTokens int64 `json:"cache_write_tokens"`
	OutputTokens     int64 `json:"output_tokens"`
	WebSearches      int64 `json:"web_searches"`
	WebFetches       int64 `json:"web_fetches"`
}

// AddResponse adds the usage of one response.
//
// The tokens come from usage.iterations when the response has them: the top-level counts
// cover only the attempt that served the call, so after a server-side fallback they leave
// out the attempt that was refused, while every attempt is in the iterations.
func (u *Usage) AddResponse(api anthropic.BetaUsage) {
	u.Requests++
	u.WebSearches += api.ServerToolUse.WebSearchRequests
	u.WebFetches += api.ServerToolUse.WebFetchRequests
	if len(api.Iterations) == 0 {
		u.InputTokens += api.InputTokens
		u.CacheReadTokens += api.CacheReadInputTokens
		u.CacheWriteTokens += api.CacheCreationInputTokens
		u.OutputTokens += api.OutputTokens
		return
	}
	for _, it := range api.Iterations {
		u.InputTokens += it.InputTokens
		u.CacheReadTokens += it.CacheReadInputTokens
		u.CacheWriteTokens += it.CacheCreationInputTokens
		u.OutputTokens += it.OutputTokens
	}
}

func (u Usage) Plus(o Usage) Usage {
	return Usage{
		Requests:         u.Requests + o.Requests,
		InputTokens:      u.InputTokens + o.InputTokens,
		CacheReadTokens:  u.CacheReadTokens + o.CacheReadTokens,
		CacheWriteTokens: u.CacheWriteTokens + o.CacheWriteTokens,
		OutputTokens:     u.OutputTokens + o.OutputTokens,
		WebSearches:      u.WebSearches + o.WebSearches,
		WebFetches:       u.WebFetches + o.WebFetches,
	}
}

func (u Usage) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("requests", u.Requests),
		slog.Int64("input_tokens", u.InputTokens),
		slog.Int64("cache_read_tokens", u.CacheReadTokens),
		slog.Int64("cache_write_tokens", u.CacheWriteTokens),
		slog.Int64("output_tokens", u.OutputTokens),
		slog.Int64("web_searches", u.WebSearches),
		slog.Int64("web_fetches", u.WebFetches),
	)
}
