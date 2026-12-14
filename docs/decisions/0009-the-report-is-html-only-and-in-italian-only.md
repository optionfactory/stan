# 0009. The report is HTML only, with no PDF, and in Italian only

Status: accepted

## Context

stan runs once a week, unattended, on the host of whoever uses it, next to the API key.
Readers may want the report on paper or as a PDF. A PDF printed by Chromium on that host
would add hundreds of megabytes and a second security surface: a full browser to keep up
to date, running next to the API key. A PDF library for Go would avoid the browser, but
the report would then be drawn twice, once in HTML and SVG and once in the library's own
layout.

The readers of the report are Italian.

## Decision

- The report is a single self-contained HTML file: styles in the page, cards and
  timeline as inline SVG (see 0008), no external resources, fonts included. It is
  archived and published on the site (see 0014).
- There is no PDF and no browser on the host. Whoever wants one prints the page from a
  browser: the `@media print` rules lay it out on A4 with the body text at 11pt, break
  pages only before the timeline, the table and the sheets, keep cards, sheets and table
  rows whole, and print the colours (`print-color-adjust: exact`).
- The report, its labels and the site are in Italian only. The titles of the brief
  sections are Italian too (see 0002).

## Consequences

- The host needs the binary and nothing else to produce the report: no browser to
  install or keep up to date.
- A printed copy depends on the reader's browser. The print rules are checked in the
  print preview of Chrome on A4, in colour and in black and white.
- Another language would need the labels, the prompts, the templates of the report and
  the site, and the brief titles translated; nothing in the code selects a language.
