# 0003. A pipeline driven by code, not a single agent

Status: accepted

## Context

The report could come from one agent: given the brief and the web tools, it decides
what to search, how long to go on, and writes the report. Its context would then hold
every search result and every article read for every theme, the searches would run one
after another, the code would see only the final text without knowing which call read
which page, and a failure at any point would lose the whole run.

## Decision

The code fixes the steps, and each call to the model has one task:

1. News: one call per point of `Notizie da cercare`, each limited to the
   week before the report date, Monday to Sunday (see 0006). The result is a
   list of news items.
2. Regulatory radar: one call per point of `Normative da seguire` and one per point of
   `Ricerche per scoprire temi nuovi`. The discovery searches look mostly two to five
   years ahead, where the window to build a product is still open.
3. History: the code reads the previous report and passes a compact extract (see 0007).
4. Synthesis: one call, streamed, with effort `high` and `max_tokens` 64000, receives all
   the items and the extract and returns the structured report.
5. Checks in the code: counts, values, dates, verdicts and scores (see 0004), and the
   sources (see 0005).
6. Rendering, archive and publication of the site (see 0014).

Research calls use effort `medium`. Steps 1 and 2 run in parallel, with at most four
research calls in flight across both.

## Consequences

- Each call has a small context, the parallel calls shorten the run, and the code knows
  which call returned which URLs.
- A failed research call drops only its point: the report goes out without it, says so
  in the note at its end, and the run ends with exit code 2 (see 0010). A failed
  synthesis fails the run. A synthesis stopped by `max_tokens` is retried once with the
  limit doubled.
- The number of calls, and so the usage, follows the number of points in the brief. The
  log records the usage of every call.
- The model cannot decide to dig further into a theme it finds promising beyond its own
  call. New themes are found through the points of `Ricerche per scoprire temi nuovi`,
  which the brief controls.
