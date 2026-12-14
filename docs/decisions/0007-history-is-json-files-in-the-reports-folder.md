# 0007. History is JSON files in the reports folder

Status: accepted

## Context

The report tells how themes change from one week to the next: an "evoluzione" entry for
each theme and the number of themes new this week. That needs the data of earlier
weeks. stan is a command that runs once a week and exits, so nothing it keeps in memory
survives the run.

## Decision

- Each run writes `reports/YYYY-MM-DD/report.json` and `report.html`, named after the
  report date (see 0006), in the `reports` folder of the configuration. `report.json` holds
  the structured report with the dates, verdicts, scores and the usage of the run.
- The previous report is the `report.json` in the most recent folder of `reports` whose
  name, the date, is before the report date. The code passes the synthesis a compact extract of it: theme ids and
  titles, scores, dates, verdicts and status. Without one, the synthesis writes "primo report".
- Every theme has a stable id, a slug stored in `report.json`. An "evoluzione" entry
  stands only if it gives the id of a theme in the extract; otherwise the code marks
  the theme as new ("nuovo"). The model reuses the previous id when a theme goes on.
  Matching on the exact title was rejected: a reworded title would silently turn a
  continuing theme into a new one.

## Consequences

- There is no database to run, back up or migrate. The archive is plain files that can be
  read, copied and backed up; backing it up is the deployment's job.
- The folder must be writable by the user that runs stan (see the README).
- A run repeated in the same week writes the same folder and never takes its own earlier
  output as the previous report, since that has the same date, not an earlier one.
- The comparison goes back one report only. After a missed week it is made with the
  last report there is. A theme shows as new when the model gives it a new id instead of reusing the old one.
- The structure of `report.json` is read back by later runs: a change to it must still
  read the files written before it.
- Nothing deletes old reports.
- Whoever can write into `reports` decides what the next synthesis is told about the
  previous week (see SECURITY.md).
