# 0004. The code computes the last useful start, the verdict and the score

Status: accepted

## Context

stan looks for themes on which the company can still build a product in time to sell
it when customers start buying. For every theme the report needs the deadline, when
customers start buying, how long the product takes to build, the last date on which
work can start, a verdict on that date, and an overall score that orders the cards.

If the model returned all of them, the arithmetic on dates and the sums would be done in
text and could be wrong; the model would judge "late" against whatever date it assumes
is today rather than the report date; and two values on the same card could contradict
each other, such as a last useful start in the past next to "in tempo", or a score that
does not match the dots of the indicators. None of it could be tested.

## Decision

- The model estimates, with reasons, three things per theme: the deadline (for a
  regulation its date from the primary source; for a theme without one, such as a call
  for tenders, the date the opportunity closes), when customers start buying (from the
  `Tempi` section of the brief and what the sources say), and the development time in
  months. It also gives each indicator of the brief a value from 1 to 5 with a short
  label, and the status of the theme's regulation.
- The code computes:
  - the last useful start: buying start minus development time, clamped to the last day
    of the month (`AddMonths` in `calendar/date.go`);
  - the verdict against the report date (see 0006): `tardi` if the last useful start is
    before it, `stretto` from the report date up to and including the same day three
    months later, `in tempo` after that;
  - the score: the sum of the indicator values. The model does not return one.
- Before that, the code checks each theme of the synthesis output, in this order: its
  regulation is not still in proposal; one value for every indicator, none repeated or
  unknown; values between 1 and 5; a complete window, with the buying start not after the
  deadline. A theme that fails is discarded, with one line
  in the note at the end of the report and one in the log, and the run goes on. A single
  wrong theme does not cost the readers the other nine.
- The themes that pass, then those left with verified sources (see 0005), are the valid
  ones; "tardi" themes count, "da monitorare" items do not. Past 10 the code keeps the
  first 10 in card order (verdict, then score) and notes the others as left out. Under 6
  the report still comes out, with a note line giving the count, and the run ends with
  exit code 2 (see 0010), so that a thin week does not go unnoticed. Only an output with
  no valid theme, or one that does not parse, is rejected.
- Only "in tempo" and "stretto" themes get a card, ordered by verdict and then by
  score. A "tardi" theme stays in the table and the timeline, and its sheet
  proposes product ideas only if there is demand from latecomers, with that as its only reason.
- A regulation still in proposal has no certain deadline and so no verdict: it goes in
  "da monitorare" with its estimated date and the condition that would make it certain.
  A theme whose regulation is still in proposal is discarded like an item without
  sources and listed in the note at the end of the report.

## Consequences

- The verdict, the last useful start and the score always agree with the dates and the
  dots on the same card, and the rules have tests.
- A faulty theme costs that theme, not the week's report; whoever watches the timer sees
  an exit code 2 only when the faults leave fewer than 6 themes.
- The model still decides the inputs: a wrong estimate of a date moves the verdict. The
  estimates carry reasons so that a reader can check them.
- The three-month threshold and the scoring rule are code, not settings of the brief.
- The prompt asks the model to give priority to themes the company is in time for, but
  the order of the cards does not depend on the model following it.
