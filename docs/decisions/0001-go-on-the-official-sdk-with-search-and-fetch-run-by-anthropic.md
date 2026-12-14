# 0001. Go on the official Anthropic SDK, with search and fetch run by Anthropic

Status: accepted

## Context

stan has to search the web for the news of a week and for regulations, read whole
articles and primary sources, and have Claude turn what it read into structured
data. There are two ways to search and read. The program can run its own searches
and download pages, handing their text to the model through a client-side tool: it
then needs a search provider, an HTTP client that follows links to any site, and
code that extracts text from HTML. Or the model can use the server-side
`web_search` and `web_fetch` tools, which Anthropic runs, and the program only
sends requests and reads responses.

The program also has to ship as a single public binary and run unattended
once a week.

## Decision

- stan is written in Go on the official SDK, `github.com/anthropics/anthropic-sdk-go/v2`,
  and built as a static binary (`CGO_ENABLED=0`).
- Searching and reading use only the server-side tools `web_search_20260318` and
  `web_fetch_20260318`. stan has no client-side tool that fetches anything: it never
  downloads a page itself.
- Every call goes through `client.Beta.Messages` with the beta
  `server-side-fallback-2026-07-01` and `fallbacks: "default"`, so a request that a
  classifier refuses is served by another model in the same call.
- A response that stops with `pause_turn` is sent back as it is, with the last
  `container.id`, at most 5 times. A 429 or 529 is retried honouring `retry-after`, up
  to 5 attempts in all (the SDK's own retries raised from 2 to 4). A weekly run starts
  from zero usage, so the sudden increase can itself be answered with 429.
- An error from a server-side tool does not raise an error in the program: a
  `web_search_tool_result` carrying an error object is written to the log.

## Consequences

- At run time stan connects only to the Anthropic API and, when configured, to walt
  (see 0014). The sites
  the report cites are reached by Anthropic, not by the host running stan. There is no
  crawler, no HTML parsing and no search provider to configure in this repository.
- The tool result blocks in the responses are the complete list of what was searched
  and read. The source check relies on that list (see 0005); with client-side fetching
  the list would be whatever the program's own code recorded.
- A page that Anthropic's fetch cannot reach cannot be read. stan has no fallback of
  its own.
- Searches are counted one by one, on top of the tokens, and the pages read enter the
  context as input tokens. Together they are most of the weekly usage (see the
  README).
- The model named in the configuration is not always the one that answers: with the
  fallback, a refused request is served by another model.
