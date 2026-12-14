package research

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const maxResumes = 5

// NewClient returns a client that retries a 429, a 529 or another retryable error up to
// 4 times (5 attempts in all) honouring retry-after. Options given here come after
// those defaults and can override them.
func NewClient(apiKey string, opts ...option.RequestOption) anthropic.Client {
	defaults := []option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(4)}
	return anthropic.NewClient(append(defaults, opts...)...)
}

// turn is one request carried to completion, through every pause_turn resume.
type turn struct {
	// output is the text after the last tool block of the final response: with
	// output_config.format that is the structured output, and any earlier text is preamble.
	output string
	// urls are those of every search result and fetched page, in order of appearance,
	// nested calls made from code execution included.
	urls  []string
	usage Usage
}

// runTurn sends params and resumes a pause_turn by sending the response back as it is,
// with the last container id, at most maxResumes times. A server tool error is logged,
// not returned: the model sees it and goes on. urls and usage are filled in on error too.
func runTurn(ctx context.Context, client anthropic.Client, params anthropic.BetaMessageNewParams, call string) (turn, error) {
	var t turn
	seen := map[string]bool{}
	params.Messages = slices.Clone(params.Messages)
	for resume := 0; ; resume++ {
		resp, err := client.Beta.Messages.New(ctx, params)
		if err != nil {
			return t, fmt.Errorf("chiamata all'API di Claude non riuscita: %w", err)
		}
		t.usage.AddResponse(resp.Usage)
		logResponse(call, resume, resp)
		t.urls = collectURLs(call, resp, seen, t.urls)
		switch resp.StopReason {
		case anthropic.BetaStopReasonEndTurn:
			t.output = finalText(resp)
			if t.output == "" {
				return t, errors.New("la risposta non contiene il risultato strutturato")
			}
			return t, nil
		case anthropic.BetaStopReasonPauseTurn:
			if resume == maxResumes {
				return t, fmt.Errorf("la ricerca era ancora in pausa dopo %d riprese", maxResumes)
			}
			params.Messages = append(params.Messages, resp.ToParam())
			if resp.Container.ID != "" {
				params.Container = anthropic.BetaMessageNewParamsContainerUnion{OfString: anthropic.String(resp.Container.ID)}
			}
		case anthropic.BetaStopReasonRefusal:
			return t, fmt.Errorf("il modello ha rifiutato la richiesta (categoria %q)", resp.StopDetails.Category)
		case anthropic.BetaStopReasonMaxTokens:
			return t, fmt.Errorf("la risposta si è fermata al limite di %d token in uscita", params.MaxTokens)
		default:
			return t, fmt.Errorf("la risposta si è fermata per un motivo inatteso (%q)", resp.StopReason)
		}
	}
}

func logResponse(call string, resume int, resp *anthropic.BetaMessage) {
	u := resp.Usage
	slog.Info("research response",
		"call", call,
		"resume", resume,
		"stop_reason", resp.StopReason,
		"model", resp.Model,
		"input_tokens", u.InputTokens,
		"cache_read_tokens", u.CacheReadInputTokens,
		"cache_write_tokens", u.CacheCreationInputTokens,
		"output_tokens", u.OutputTokens,
		"web_searches", u.ServerToolUse.WebSearchRequests,
		"web_fetches", u.ServerToolUse.WebFetchRequests,
	)
	for _, it := range u.Iterations {
		if it.Type == "fallback_message" {
			slog.Warn("a fallback model served the call", "call", call, "model", it.Model)
			break
		}
	}
}

func collectURLs(call string, resp *anthropic.BetaMessage, seen map[string]bool, urls []string) []string {
	add := func(url string) {
		if url != "" && !seen[url] {
			seen[url] = true
			urls = append(urls, url)
		}
	}
	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.BetaWebSearchToolResultBlock:
			if b.Content.JSON.OfBetaWebSearchResultBlockArray.Valid() {
				for _, r := range b.Content.OfBetaWebSearchResultBlockArray {
					add(r.URL)
				}
				continue
			}
			slog.Warn("web search failed", "call", call, "error_code", b.Content.ErrorCode)
		case anthropic.BetaWebFetchToolResultBlock:
			if b.Content.Type == "web_fetch_result" {
				add(b.Content.URL)
				continue
			}
			slog.Warn("web fetch failed", "call", call, "error_code", b.Content.ErrorCode)
		case anthropic.BetaFallbackBlock:
			slog.Warn("fallback", "call", call, "from", b.From.Model, "to", b.To.Model, "trigger", b.Trigger.RawJSON())
		}
	}
	return urls
}

func finalText(resp *anthropic.BetaMessage) string {
	var text strings.Builder
	for _, block := range resp.Content {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "thinking", "redacted_thinking", "fallback":
		default:
			text.Reset()
		}
	}
	return strings.TrimSpace(text.String())
}
