# 0005. Every URL in the report comes from the tool results

Status: accepted

## Context

The report is read to decide where to invest in a product, so every claim has to lead to
a source the reader can open. The model writes the URLs in its structured output, and it
can write one it remembers from training, one that looks plausible but does not exist,
or one a page told it to write. Telling it in the prompt to cite only what it read is a
request, not a check.

## Decision

- The code collects the URLs from the `web_search_tool_result` and
  `web_fetch_tool_result` blocks of the responses of the news and radar calls (see 0003),
  not from the items the model writes.
- Every URL cited in the report must be in that set. The comparison is made after
  normalising both sides: `http` and `https` count as the same, and neither a trailing
  slash nor the case of the host counts.
- A URL not in the set removes the source that cites it. A theme or a
  "da monitorare" item left without sources is dropped.
- Removed sources, dropped items and failed searches go to the log and to the note at
  the end of the report.

## Consequences

- Every link in the report was returned by a search or read by a fetch during this run.
  The synthesis call cannot add a source of its own.
- The check proves that a page was seen, not that it says what the report claims, and a
  URL that appeared only in a list of search results counts as much as one read in full.
- A URL that differs in anything else (a query string, a fragment, `www.`) is treated as
  not found and removed. The check errs on the side of removing a source.
- The themes are counted after the discards (see 0004): a report left with fewer than 6
  still comes out, flagged by its note and by exit code 2.
