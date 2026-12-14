# 0010. Exit codes tell a partial report and an unpublished site apart from a failure

Status: accepted

## Context

stan runs unattended under a timer, and a run can end in different ways that need
different responses. Nothing was produced: someone must fix the configuration, the
brief or wait for the API. A report was produced without some of its research: the
readers have a report, with a note saying what is missing. The same holds for a report
with fewer themes than usual, because the synthesis gave some that the checks discarded. A report was written to the
archive but the site was not published (see 0014): the readers miss it, though the
report exists.

With a single non-zero code for all of these, whoever watches the timer cannot tell
whether the readers got a report. With zero for a partial report, missing research
would go unnoticed week after week.

## Decision

- `0`: everything went well.
- `1`: a blocking error, with no report: configuration, brief, an archive that cannot be
  read, every research call failed, or a synthesis that failed, did not parse or gave no
  valid theme. `stan check` also ends with 1 when the
  configuration or the brief is not valid.
- `2`: a partial report: it was produced without some research calls, or with fewer than
  6 valid themes after the discards of 0004. The note at its end lists the failed calls
  and the discarded themes.
- `3`: the report was written to the archive but the site was not published; the log and
  the standard error say why. When the report is also partial, the code is still 3: the
  site is what the readers miss.

## Consequences

- A timer or a monitoring setup can alert on 1 at once, report 2 for a look, and on 3
  run `stan publish`, or wait for the next week's run, which publishes the whole archive.
- Under systemd every code but 0 marks the unit as failed, unless the unit lists the
  codes it accepts in `SuccessExitStatus=`.
- Without a `[publish]` section the run publishes nothing, so it never ends with 3.
- `stan publish` ends with 0 or 1: it has no report to keep.
