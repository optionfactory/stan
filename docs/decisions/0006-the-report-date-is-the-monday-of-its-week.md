# 0006. The report date is the Monday of its week

Status: accepted

## Context

A report needs one date. It names the folder the report is archived in, it is the date
verdicts are computed against (see 0004), it bounds the interval of the news, it picks the
previous report (see 0007), and it names the week on the site (see 0014).

The day of execution is a poor choice for all of these. A run that fails and is run again
the next day would be filed in another folder, its verdicts computed against another day,
and its news taken from a shifted interval. Two reports of the same week would then sit
side by side, and the next week would compare with whichever came last.

The report is read at the start of the working week, and it tells what happened in the
week before. A week that is over is also a fixed interval: a run on any day after it ends
sees the same seven days.

## Decision

- The report date is the Monday of the Monday-to-Sunday week of the day given with
  `--week`, or of today: that day itself on a Monday, the Monday before from Tuesday to
  Sunday (`MondayOfWeek` in `calendar/date.go`).
- "Today" is the calendar day in the time zone the program runs in: the system's, unless
  `TZ` is set.
- The report date is:
  - the archive key: `reports/YYYY-MM-DD/`;
  - the reference for verdicts, not the day of execution;
  - the bound of the news interval: the news calls look only at the week before the
    report date, Monday to Sunday, from the report date minus 7 days to the report date
    minus 1 day, both included. The prompt states both dates in full, not "the last 7
    days", and the code drops a news item published outside that interval;
  - the date the previous report must be older than;
  - the date of the week on the site.

## Consequences

- A run repeated in the same week, on any day, writes the same folder, computes the same
  verdicts and searches the same news interval. The timer in the README starts the run
  on Monday morning, so normally the report date is the day of the run.
- A run caught up later in the same week, after the machine was off on Monday, keeps
  the Monday date and the full previous week: the systemd timer can be persistent, and
  a missed Monday needs no manual run.
- A week missed entirely is recovered with `--week` and a day of that week.
- `--week` with a day of a past week sets every date of that week, but the searches still
  run on the web of today: the status of a regulation is today's, not that week's.
