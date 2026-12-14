// Package research runs the research calls of a report: the news of the week and the
// regulatory radar, one call per point of the brief.
package research

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"text/template"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

//go:embed prompts/*.md
var promptFiles embed.FS

var prompts = template.Must(template.New("prompts").Option("missingkey=error").ParseFS(promptFiles, "prompts/*.md"))

// concurrency bounds the research calls in flight across News and Radar together.
const concurrency = 4

type Researcher struct {
	client anthropic.Client
	model  string
	slots  chan struct{}
}

// New returns a Researcher whose News and Radar share the same 4 slots, so running them
// in parallel still keeps at most 4 calls in flight.
func New(client anthropic.Client, model string) *Researcher {
	return &Researcher{client: client, model: model, slots: make(chan struct{}, concurrency)}
}

// call is one research call: a system prompt, a task and the schema of its findings.
type call struct {
	name   string
	system string
	task   string
	schema map[string]any
}

// call runs c when a slot is free, and decodes its structured output into findings.
func (r *Researcher) call(ctx context.Context, c call, findings any) ([]string, Usage, error) {
	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return nil, Usage{}, fmt.Errorf("ricerca non avviata: %w", ctx.Err())
	}
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(r.model),
		MaxTokens: 16000,
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		// Every step of the server-side search loop re-reads the whole context; with the
		// cache marker it is read back at 5% of the input price instead of paid again.
		CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
		Thinking:     anthropic.BetaThinkingConfigParamUnion{OfAdaptive: &anthropic.BetaThinkingConfigAdaptiveParam{}},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortMedium,
			Format: anthropic.BetaJSONSchemaOutputFormat(c.schema),
		},
		System:   []anthropic.BetaTextBlockParam{{Text: c.system}},
		Messages: []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(c.task))},
		Tools: []anthropic.BetaToolUnionParam{
			{OfWebSearchTool20260318: &anthropic.BetaWebSearchTool20260318Param{
				MaxUses: anthropic.Int(15),
				UserLocation: anthropic.BetaUserLocationParam{
					Country:  anthropic.String("IT"),
					Timezone: anthropic.String("Europe/Rome"),
				},
			}},
			{OfWebFetchTool20260318: &anthropic.BetaWebFetchTool20260318Param{
				MaxUses:          anthropic.Int(15),
				MaxContentTokens: anthropic.Int(8000),
			}},
		},
	}
	t, err := runTurn(ctx, r.client, params, c.name)
	slog.Info("research call done", "call", c.name, "usage", t.usage, "urls", len(t.urls), "error", err)
	if err != nil {
		return t.urls, t.usage, err
	}
	if err := json.Unmarshal([]byte(t.output), findings); err != nil {
		slog.Error("structured output does not match the schema", "call", c.name, "output", t.output)
		return t.urls, t.usage, fmt.Errorf("il risultato della ricerca non rispetta lo schema: %w", err)
	}
	return t.urls, t.usage, nil
}

func render(name string, data any) string {
	var out strings.Builder
	if err := prompts.ExecuteTemplate(&out, name, data); err != nil {
		panic(err)
	}
	return out.String()
}
