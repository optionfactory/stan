package report

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/optionfactory/stan/brief"
	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/research"
)

func TestSynthesisStoppedAtMaxTokensIsRetriedWithTheLimitDoubled(t *testing.T) {
	stream := func(stopReason, text string) string {
		var sse strings.Builder
		for _, event := range []string{
			`{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1000,"output_tokens":1}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, text),
			`{"type":"content_block_stop","index":0}`,
			fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null,"stop_details":null},"usage":{"output_tokens":500}}`, stopReason),
			`{"type":"message_stop"}`,
		} {
			var typed struct{ Type string }
			json.Unmarshal([]byte(event), &typed)
			fmt.Fprintf(&sse, "event: %s\ndata: %s\n\n", typed.Type, event)
		}
		return sse.String()
	}
	var mu sync.Mutex
	var maxTokens []int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			MaxTokens int64 `json:"max_tokens"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		maxTokens = append(maxTokens, body.MaxTokens)
		first := len(maxTokens) == 1
		mu.Unlock()
		w.Header().Set("content-type", "text/event-stream")
		if first {
			io.WriteString(w, stream("max_tokens", `{"summary":"tron`))
			return
		}
		io.WriteString(w, stream("end_turn", `{"summary":"Sintesi.","themes":[],"watch":[]}`))
	}))
	t.Cleanup(srv.Close)
	client := research.NewClient("test-key", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))

	d, usage, err := synthesize(context.Background(), client, "claude-opus-5-5", Input{
		Brief: brief.Brief{Indicators: []brief.Indicator{{Name: "Rischio", Favorable: "basso"}}},
		Date:  calendar.NewDate(2026, time.December, 18),
	})

	if err != nil {
		t.Fatal(err)
	}
	if len(maxTokens) != 2 || maxTokens[0] != 64000 || maxTokens[1] != 128000 {
		t.Errorf("max_tokens of the requests %v, want [64000 128000]", maxTokens)
	}
	if d.Summary != "Sintesi." || usage.Requests != 2 || usage.OutputTokens != 1000 {
		t.Errorf("draft %+v, usage %+v", d, usage)
	}
}
