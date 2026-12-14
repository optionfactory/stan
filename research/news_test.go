package research

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/optionfactory/stan/calendar"
)

// Shaped like the real response of the probe: searches and fetches issued from inside
// code execution (dynamic filtering) come back as result blocks with a caller, next to
// a direct search, and the structured output is the last text block.
const newsResponse = `{
 "id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",
 "container":{"id":"container_01","expires_at":"2026-12-15T10:00:00Z","skills":[]},
 "content":[
  {"type":"thinking","thinking":"","signature":"sig"},
  {"type":"server_tool_use","id":"srvtoolu_0","name":"code_execution","input":{"code":"rs=await asyncio.gather(...)"}},
  {"type":"server_tool_use","id":"srvtoolu_1","name":"web_search","input":{"query":"farmacie dicembre 2026"},"caller":{"type":"code_execution_20260120","tool_id":"srvtoolu_0"}},
  {"type":"web_search_tool_result","tool_use_id":"srvtoolu_1","caller":{"type":"code_execution_20260120","tool_id":"srvtoolu_0"},
   "content":[{"type":"web_search_result","url":"https://www.example.it/nested-search","title":"N","encrypted_content":"ENC","page_age":null}]},
  {"type":"server_tool_use","id":"srvtoolu_2","name":"web_fetch","input":{"url":"https://www.example.it/nested-search"},"caller":{"type":"code_execution_20260120","tool_id":"srvtoolu_0"}},
  {"type":"web_fetch_tool_result","tool_use_id":"srvtoolu_2","caller":{"type":"code_execution_20260120","tool_id":"srvtoolu_0"},
   "content":{"type":"web_fetch_result","url":"https://www.example.it/nested-fetch","retrieved_at":"2026-12-15T09:00:00Z",
    "content":{"type":"document","source":{"type":"text","media_type":"text/plain","data":"testo"},"title":"F"}}},
  {"type":"server_tool_use","id":"srvtoolu_3","name":"web_fetch","input":{"url":"https://www.example.it/gone"},"caller":{"type":"code_execution_20260120","tool_id":"srvtoolu_0"}},
  {"type":"web_fetch_tool_result","tool_use_id":"srvtoolu_3","caller":{"type":"code_execution_20260120","tool_id":"srvtoolu_0"},
   "content":{"type":"web_fetch_tool_result_error","error_code":"url_not_accessible"}},
  {"type":"code_execution_tool_result","tool_use_id":"srvtoolu_0",
   "content":{"type":"code_execution_result","stdout":"N | https://www.example.it/nested-search","stderr":"","return_code":0,"content":[]}},
  {"type":"server_tool_use","id":"srvtoolu_4","name":"web_search","input":{"query":"distribuzione farmaco"}},
  {"type":"web_search_tool_result","tool_use_id":"srvtoolu_4",
   "content":[{"type":"web_search_result","url":"https://www.example.it/direct","title":"D","encrypted_content":"ENC","page_age":"10 dicembre 2026"}]},
  {"type":"text","text":"{\"items\":[` +
	`{\"title\":\"Nella settimana\",\"summary\":\"S\",\"relevance\":\"R\",\"sector\":\"farmacie\",\"published_on\":\"2026-12-07\",\"relevant_dates\":[],\"sources\":[{\"title\":\"F\",\"url\":\"https://www.example.it/nested-fetch\"}],\"opportunity_type\":\"mercato\"},` +
	`{\"title\":\"Settimana prima\",\"summary\":\"S\",\"relevance\":\"R\",\"sector\":\"farmacie\",\"published_on\":\"2026-12-06\",\"relevant_dates\":[],\"sources\":[{\"title\":\"D\",\"url\":\"https://www.example.it/direct\"}],\"opportunity_type\":\"normativa\"},` +
	`{\"title\":\"Giorno del report\",\"summary\":\"S\",\"relevance\":\"R\",\"sector\":\"farmacie\",\"published_on\":\"2026-12-14\",\"relevant_dates\":[],\"sources\":[{\"title\":\"D\",\"url\":\"https://www.example.it/direct\"}],\"opportunity_type\":\"mercato\"}` +
	`]}"}
 ],
 "stop_reason":"end_turn","stop_sequence":null,"stop_details":null,
 "usage":{"input_tokens":353731,"output_tokens":5677,"cache_read_input_tokens":0,"cache_creation_input_tokens":0,
  "server_tool_use":{"web_search_requests":2,"web_fetch_requests":2}}
}`

func TestNewsDropsItemsOutsideTheIntervalAndCollectsURLsOfNestedCalls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		io.WriteString(w, newsResponse)
	}))
	t.Cleanup(srv.Close)
	researcher := New(NewClient("test-key", option.WithBaseURL(srv.URL), option.WithMaxRetries(0)), "claude-opus-5-5")

	got := researcher.searchNews(context.Background(), "system", "Farmacie", calendar.NewDate(2026, time.December, 14))

	if got.Err != nil {
		t.Fatal(got.Err)
	}
	if len(got.Items) != 1 || got.Items[0].Title != "Nella settimana" {
		t.Errorf("items = %+v, want only the one published from 7 to 13 December", got.Items)
	}
	if len(got.Dropped) != 2 {
		t.Errorf("dropped = %v, want the items of 6 and 14 December", got.Dropped)
	}
	wantURLs := []string{"https://www.example.it/nested-search", "https://www.example.it/nested-fetch", "https://www.example.it/direct"}
	if !slices.Equal(got.URLs, wantURLs) {
		t.Errorf("urls = %v, want %v", got.URLs, wantURLs)
	}
}
