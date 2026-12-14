# 0002. The brief has fixed sections, and unknown sections and keys are rejected

Status: accepted

## Context

The brief is written by people who do not develop, in markdown, and is edited from
time to time. A heading with a typo, a section forgotten, a list point without its
dash: if the program ignored them, the weekly run would still produce a report, and
the report would be wrong without anyone noticing. A misspelled
`# Normative da seguire` would drop every regulation; a misspelled indicator section
would leave the cards with no rows. The same holds for `stan.conf`: a misspelled key
silently falls back to its default.

The structure of the report (cards, timeline, table, one sheet per theme, the
list of themes to monitor, sources) is drawn by the code (see 0008), so the brief
cannot change it and should not look as if it could.

## Decision

- The brief has eight sections with fixed Italian titles, written as `# Titolo`, all
  required:
  - four in prose, passed into the prompts as written: `Chi siamo`, `Punti di forza`,
    `Cosa ci interessa`, `Tempi`;
  - four lists, one point per line starting with `- `: `Notizie da cercare`,
    `Normative da seguire`, `Ricerche per scoprire temi nuovi`, each point of which
    becomes a separate research call, and `Indicatori delle card`, each point of which
    becomes a row on every card, written as `Nome: favorevole se ...`.
- Titles are matched ignoring case and repeated spaces. An unknown or repeated title, a
  missing or empty section, text before the first title, a line in a list that is not
  a point, an indicator without its colon or listed twice: each stops the program with a
  message that names the section and says what to write in it. All problems are
  reported together, not one per run. HTML comments are ignored, and the example brief
  opens with one that explains every section and what the brief cannot change.
- The development window is not an indicator. The code computes it from the dates of
  each theme and shows it on every card as a label (see 0004). A vote on it left to the
  model could contradict the verdict on the same card, so an indicator named
  `Finestra di sviluppo` is rejected with that explanation.
- `stan.conf` is read with `github.com/BurntSushi/toml`, and any key the decoder did not
  use is rejected. Required keys are checked; `[publish]` is optional.
- `stan check` runs the same checks on configuration and brief without calling the API.

## Consequences

- A typo costs a failed run with a message, not a wrong report. Under a weekly timer
  the failure shows as exit code 1 (see 0010), and `stan check` catches it before the
  timer does.
- Adding, renaming or removing a section is a code change. A brief written for an
  older version with a section since removed is rejected, not partly read.
- Whoever writes the brief cannot add their own section for "other notes": text that
  matters goes into one of the prose sections.
