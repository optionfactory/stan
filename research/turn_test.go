package research

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const pausedResponse = `{
 "id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",
 "container":{"id":"container_abc","expires_at":"2026-12-15T10:00:00Z","skills":[]},
 "content":[
  {"type":"text","text":"Cerco le notizie."},
  {"type":"server_tool_use","id":"srvtoolu_1","name":"web_search","input":{"query":"farmacie dicembre 2026"}},
  {"type":"web_search_tool_result","tool_use_id":"srvtoolu_1",
   "content":[{"type":"web_search_result","url":"https://www.example.it/a","title":"A","encrypted_content":"ENC1","page_age":"5 dicembre 2026"}]}
 ],
 "stop_reason":"pause_turn","stop_sequence":null,"stop_details":null,
 "usage":{"input_tokens":1000,"output_tokens":200,"cache_read_input_tokens":0,"cache_creation_input_tokens":0,
  "server_tool_use":{"web_search_requests":1,"web_fetch_requests":0}}
}`

const finishedResponse = `{
 "id":"msg_2","type":"message","role":"assistant","model":"claude-opus-5-5","container":null,
 "content":[{"type":"text","text":"{\"items\":[]}"}],
 "stop_reason":"end_turn","stop_sequence":null,"stop_details":null,
 "usage":{"input_tokens":3000,"output_tokens":400,"cache_read_input_tokens":0,"cache_creation_input_tokens":0,
  "server_tool_use":{"web_search_requests":0,"web_fetch_requests":0}}
}`

func TestPauseTurnIsResumedWithTheResponseAndTheContainer(t *testing.T) {
	var mu sync.Mutex
	var bodies [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, body)
		n := len(bodies)
		mu.Unlock()
		w.Header().Set("content-type", "application/json")
		if n == 1 {
			io.WriteString(w, pausedResponse)
			return
		}
		io.WriteString(w, finishedResponse)
	}))
	t.Cleanup(srv.Close)
	client := NewClient("test-key", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))

	got, err := runTurn(context.Background(), client, anthropic.BetaMessageNewParams{
		Model:     "claude-opus-5-5",
		MaxTokens: 16000,
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("Argomento: farmacie"))},
	}, "test")

	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 {
		t.Fatalf("%d requests, want 2", len(bodies))
	}
	var resumed struct {
		Container string `json:"container"`
		Messages  []struct {
			Role    string           `json:"role"`
			Content []map[string]any `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(bodies[1], &resumed); err != nil {
		t.Fatal(err)
	}
	if resumed.Container != "container_abc" {
		t.Errorf("container = %q, want container_abc", resumed.Container)
	}
	if len(resumed.Messages) != 2 || resumed.Messages[1].Role != "assistant" || len(resumed.Messages[1].Content) != 3 {
		t.Fatalf("the paused response was not appended as an assistant message: %s", bodies[1])
	}
	searchResult := resumed.Messages[1].Content[2]["content"].([]any)[0].(map[string]any)
	if searchResult["encrypted_content"] != "ENC1" {
		t.Errorf("search result sent back without its encrypted content: %v", searchResult)
	}
	if got.output != `{"items":[]}` || got.usage.Requests != 2 || len(got.urls) != 1 {
		t.Errorf("turn = %+v", got)
	}
}

func TestPauseTurnStopsAfterFiveResumes(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		w.Header().Set("content-type", "application/json")
		io.WriteString(w, pausedResponse)
	}))
	t.Cleanup(srv.Close)
	client := NewClient("test-key", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))

	got, err := runTurn(context.Background(), client, anthropic.BetaMessageNewParams{
		Model:     "claude-opus-5-5",
		MaxTokens: 16000,
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("Argomento: farmacie"))},
	}, "test")

	if err == nil || requests != 6 {
		t.Fatalf("want an error after 6 requests (1 + 5 resumes), got %v after %d", err, requests)
	}
	if got.usage.Requests != 6 || got.usage.InputTokens != 6000 {
		t.Errorf("usage of the failed turn = %+v, want the 6 requests counted", got.usage)
	}
}
