package report

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"text/template"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/invopop/jsonschema"

	"github.com/optionfactory/stan/brief"
	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/research"
)

//go:embed prompts/*.md
var promptFiles embed.FS

var prompts = template.Must(template.New("prompts").Option("missingkey=error").ParseFS(promptFiles, "prompts/*.md"))

const synthesisMaxTokens = 64000

// Input is what the synthesis works from: the research of the week and the previous report.
type Input struct {
	Brief brief.Brief
	Date  calendar.Date
	News  []research.NewsResult
	Radar []research.RadarResult
	// History is the extract of the previous report, nil for the first one.
	History *History
}

// Compose runs the synthesis on the research results and checks its output into the
// report, whose usage is that of the whole run. Any error is a failed run.
func Compose(ctx context.Context, client anthropic.Client, model string, in Input) (Report, error) {
	d, synthesisUsage, err := synthesize(ctx, client, model, in)
	slog.Info("synthesis done", "usage", synthesisUsage, "error", err)
	if err != nil {
		return Report{}, err
	}
	r, err := assemble(d, in)
	if err != nil {
		return Report{}, err
	}
	r.Usage = synthesisUsage
	for _, n := range in.News {
		r.Usage = r.Usage.Plus(n.Usage)
	}
	for _, rr := range in.Radar {
		r.Usage = r.Usage.Plus(rr.Usage)
	}
	slog.Info("report composed", "themes", len(r.Themes), "cards", len(r.Cards()), "watch", len(r.Watch), "note", len(r.Note), "usage", r.Usage)
	return r, nil
}

// synthesize makes the synthesis call. It streams, since the SDK refuses a non-streaming
// request this long. Stopping at max_tokens is retried once with the limit doubled, and an
// error after the stream started once more, since the SDK retries only before it starts.
func synthesize(ctx context.Context, client anthropic.Client, model string, in Input) (Draft, research.Usage, error) {
	var usage research.Usage
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: synthesisMaxTokens,
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Thinking:  anthropic.BetaThinkingConfigParamUnion{OfAdaptive: &anthropic.BetaThinkingConfigAdaptiveParam{}},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortHigh,
			Format: anthropic.BetaJSONSchemaOutputFormat(draftSchema(in.Brief.Indicators)),
		},
		System:   []anthropic.BetaTextBlockParam{{Text: render("synthesis.md", in.Brief)}},
		Messages: []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(synthesisTask(in)))},
	}
	limitRaised, streamRetried := false, false
	for {
		msg, started, err := streamMessage(ctx, client, params)
		if started {
			usage.AddResponse(msg.Usage)
			slog.Info("synthesis response",
				"stop_reason", msg.StopReason,
				"model", msg.Model,
				"input_tokens", msg.Usage.InputTokens,
				"cache_read_tokens", msg.Usage.CacheReadInputTokens,
				"cache_write_tokens", msg.Usage.CacheCreationInputTokens,
				"output_tokens", msg.Usage.OutputTokens,
			)
			for _, it := range msg.Usage.Iterations {
				if it.Type == "fallback_message" {
					slog.Warn("a fallback model served the synthesis", "model", it.Model)
					break
				}
			}
		}
		if err != nil {
			if started && !streamRetried {
				streamRetried = true
				slog.Warn("synthesis stream broken, retrying once", "error", err)
				continue
			}
			return Draft{}, usage, fmt.Errorf("chiamata di sintesi all'API di Claude non riuscita: %w", err)
		}
		switch msg.StopReason {
		case anthropic.BetaStopReasonEndTurn:
			var output strings.Builder
			for _, block := range msg.Content {
				if block.Type == "text" {
					output.WriteString(block.Text)
				}
			}
			var d Draft
			if err := json.Unmarshal([]byte(output.String()), &d); err != nil {
				slog.Error("synthesis output does not match the schema", "output", output.String())
				return Draft{}, usage, fmt.Errorf("il risultato della sintesi non rispetta lo schema: %w", err)
			}
			return d, usage, nil
		case anthropic.BetaStopReasonMaxTokens:
			if limitRaised {
				return Draft{}, usage, fmt.Errorf("la sintesi si è fermata anche al limite di %d token in uscita", params.MaxTokens)
			}
			limitRaised = true
			params.MaxTokens *= 2
			slog.Warn("synthesis stopped at max_tokens, retrying with the limit doubled", "max_tokens", params.MaxTokens)
		case anthropic.BetaStopReasonRefusal:
			return Draft{}, usage, fmt.Errorf("il modello ha rifiutato la sintesi (categoria %q)", msg.StopDetails.Category)
		default:
			return Draft{}, usage, fmt.Errorf("la sintesi si è fermata per un motivo inatteso (%q)", msg.StopReason)
		}
	}
}

// streamMessage accumulates one streamed response. started tells whether any event
// arrived, that is whether the SDK had already done its own retries.
func streamMessage(ctx context.Context, client anthropic.Client, params anthropic.BetaMessageNewParams) (msg anthropic.BetaMessage, started bool, err error) {
	stream := client.Beta.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	for stream.Next() {
		started = true
		if err := msg.Accumulate(stream.Current()); err != nil {
			return msg, started, err
		}
	}
	return msg, started, stream.Err()
}

// draftSchema is the schema of [Draft], with the indicator names restricted to those of the brief.
// It is passed as a map: given a struct pointer, the SDK would also parse the response itself.
func draftSchema(indicators []brief.Indicator) map[string]any {
	reflector := jsonschema.Reflector{
		DoNotReference: true,
		Mapper: func(t reflect.Type) *jsonschema.Schema {
			if t == reflect.TypeFor[calendar.Date]() {
				return &jsonschema.Schema{Type: "string", Format: "date"}
			}
			return nil
		},
	}
	raw, err := json.Marshal(reflector.Reflect(&Draft{}))
	if err != nil {
		panic(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(err)
	}
	delete(schema, "$schema")
	delete(schema, "$id")
	name := schema
	for _, key := range []string{"properties", "themes", "items", "properties", "indicators", "items", "properties", "name"} {
		name = name[key].(map[string]any)
	}
	var names []any
	for _, i := range indicators {
		names = append(names, i.Name)
	}
	name["enum"] = names
	return schema
}

type newsTopic struct {
	Topic string              `json:"topic"`
	Items []research.NewsItem `json:"items"`
}

type radarTopic struct {
	Topic     string                    `json:"topic"`
	Discovery bool                      `json:"discovery"`
	Items     []research.RegulatoryItem `json:"items"`
}

func synthesisTask(in Input) string {
	news := []newsTopic{}
	radar := []radarTopic{}
	var failed []string
	for _, n := range in.News {
		if n.Err != nil {
			failed = append(failed, "notizie: "+n.Topic)
			continue
		}
		news = append(news, newsTopic{Topic: n.Topic, Items: n.Items})
	}
	for _, r := range in.Radar {
		if r.Err != nil {
			failed = append(failed, "normative: "+r.Topic)
			continue
		}
		radar = append(radar, radarTopic{Topic: r.Topic, Discovery: r.Discovery, Items: r.Items})
	}
	newsJSON, err := json.MarshalIndent(news, "", " ")
	if err != nil {
		panic(err)
	}
	radarJSON, err := json.MarshalIndent(radar, "", " ")
	if err != nil {
		panic(err)
	}
	return render("synthesis-task.md", struct {
		Date        calendar.Date
		History     *History
		Failed      []string
		News, Radar string
	}{in.Date, in.History, failed, string(newsJSON), string(radarJSON)})
}

func render(name string, data any) string {
	var out strings.Builder
	if err := prompts.ExecuteTemplate(&out, name, data); err != nil {
		panic(err)
	}
	return out.String()
}
