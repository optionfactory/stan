# 0013. report.json keeps what the model wrote apart from what the code computed

Status: accepted

## Context

The synthesis returns a structured report through `output_config.format` (see 0011), with
a JSON schema derived from Go types. The code then adds what the model must not decide:
the last useful start, the verdict and the score (see 0004), the theme of the previous
report each theme continues (see 0007), the closing note and the usage of the run. The result is written to `report.json`, which the next runs read back as history.

If one Go type served both, the schema sent to the model would carry the computed fields
too, and the model would fill in a verdict or a score that the code then overwrites. If
the archive stored only the model's output, the next run would have to recompute verdicts
against a report date and scores against indicators that may have changed since.

## Decision

- The model's output has its own types (`report.Draft`, `report.ThemeDraft`), and only
  those give the schema. The archived `report.Theme` embeds `ThemeDraft` and adds the
  computed fields, so in `report.json` a theme is one flat object with both.
- `report.json` stores the computed values as they were on the report date, and the
  brief's indicators of that week, so reading an old report needs neither its brief nor
  any arithmetic.
- What follows from the themes is not stored: the cards, the table, the timeline and the
  list of all sources are computed again when rendering.
- `report.json` has a `format` field, now 1. A reader refuses a format higher than its
  own. A change that files written before it cannot be read with raises the number, and
  the reader handles each older number it still supports.
- The indicator values are a list of `{name, value, label}` in the order of the brief,
  not an object keyed by name: structured output needs every object to list its
  properties in advance, and the names come from the brief. The schema restricts `name`
  to the brief's indicators.

## Consequences

- The model cannot write a verdict, a score or the link to the previous theme: those
  fields are not in its schema.
- Adding a field is not a format change: older files read with the field empty.
- The history extract (see 0007) reads only ids, titles, status, scores, dates and
  verdicts, so most changes to the rest of the file do not touch it.
- An older stan run on an archive written by a newer one stops with an error instead of
  misreading it.
