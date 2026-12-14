# 0011. Structured output through `output_config.format`, not a submit tool

Status: accepted

## Context

Each research call (see 0003) must return its findings as data the code can check: news
items with a publication date to filter on, regulatory items with dates and sources. The
same call uses the server-side `web_search` and `web_fetch` tools (see 0001), and the
documentation did not say whether structured output works together with them.

Two ways were possible:

- `output_config.format` with a JSON schema: the model's final text is constrained to
  the schema.
- A client tool `submit_findings` with `strict: true` and that schema as input, which the
  prompt asks the model to call at the end. On Opus 5.5 `tool_choice` cannot force the
  tool (a forced choice is a 400), so it stays `auto`.

Both were tried with one real research call on `claude-opus-5-5`, for the news of one
topic of the example brief over one week, with web search and fetch limited to 10 uses
each, adaptive thinking, effort `medium`, and the server-side fallback on.

With `output_config.format`:

- The call ended with `end_turn` in a single request, without `pause_turn`.
- The JSON came as one text block after the last tool block, and matched the schema.
- It used about 354,000 input tokens and 5,700 output tokens, 10 searches and 7 fetches.
- Many of the searches and fetches were issued from inside code execution (the dynamic
  filtering of the web tools), and they still came back as `web_search_tool_result` and
  `web_fetch_tool_result` blocks with their URLs.
- Every URL cited in the findings was among those collected from the tool result blocks.

With `submit_findings` the findings had fewer items, and one of them had "x" as its title.

## Decision

- Research calls return their findings through `output_config.format`, with a schema
  derived from the Go types of the items (`research/items.go`). No client tool is defined.
- The schema is passed as a map, not as a pointer to a Go struct: with a struct pointer the
  SDK parses the first text block of the response, which after web search can be a
  preamble. The code parses the text after the last tool block of the final response.
- `response_inclusion` of the web tools stays at its default, `full`: with `excluded`
  the search and fetch blocks consumed by code execution would be dropped from the
  response, and their URLs with them.
- Web fetch citations stay off: together with `output_config.format` they are a 400.

## Consequences

- A call has no extra round for a tool call and no way to end without delivering, short
  of a refusal or `max_tokens`, which are errors for that call (see 0010).
- The source check (see 0005) can rely on the tool result blocks, nested calls included.
- One call was about 350,000 input tokens, more than the plan's first estimate of 100,000
  to 250,000: the model goes over search results and whole articles several times while it
  works. 0012 brings most of them back from the prompt cache.
- The probe was one call on one topic. If a later run shows structured output failing with
  the web tools, the fallback is the `submit_findings` tool described above.
