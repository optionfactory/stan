# 0014. The reports are published to walt as a whole static site

Status: accepted

## Context

Each report reached its readers as the report of one week. Readers who want an older week,
or who joined later, have to ask whoever keeps the `reports` folder. The archive should be
readable in a browser by the people of the company, and by nobody else.

Serving it from stan itself would turn a weekly batch job into a service: a listening port,
TLS, a login against the company's identity provider, sessions, and a process to keep
running between two Mondays. walt already does that part: it serves a static site behind
an OIDC login, with the access rule in its configuration, and replaces the site with the
one a publication brings, a gzipped tar sent with a token.

walt keeps only the last site it received, and knows nothing of how it is made.

## Decision

- With a `[publish]` section in `stan.conf` (the walt URL and its publish token), stan
  publishes the site after writing the report. `stan publish` publishes it on its own,
  without calling the API: for the first publication and after a change to the pages.
- Every publication carries the whole archive: `index.html`, the list of the reports with
  the most recent on top; `AAAA-MM-GG/index.html`, the page of that week, so a week is at
  `/AAAA-MM-GG/`; `404.html`; `favicon.svg`; and the three fonts with their licence under `fonts/`. The list
  is built from each week's `report.json`; the folders that `LoadHistory` skips are skipped
  here too.
- The page of a week is not the archived `report.html`: it is rendered again from that
  week's `report.json`, with the same template, but its `@font-face` rules point at
  `/fonts/<file>.woff2` instead of embedding the fonts as `data:` addresses, its favicon is
  `/favicon.svg`, and it opens with the top bar of the site: the mark and "Stan" and a link
  "Tutti i report", both to `/`, and "Esci" to walt's `/logout`. walt's
  Content-Security-Policy has `font-src 'self'`, which blocks `data:` fonts, and walt stays
  as it is. The archived `report.html` keeps its embedded fonts and has
  its favicon as a `data:` address: it is the copy that is read offline, and it loads
  nothing. It has no top bar: opened on its own, the links of the bar would lead nowhere.
- The list and the 404 page take the stylesheet, the favicon and the top bar of the report
  from the `report` package, as pages of the site. There is one stylesheet and one top bar:
  the rendering is told the kind of page (`report.StandalonePage` or `report.SitePage`), and
  only the addresses of the fonts and of the favicon, and the presence of the bar, change.
  The pages look the same and cannot drift apart.
- The site behind walt's login is the only channel: stan sends no email and no
  notification, so the readers open the site to see a new week.
- A failed publication leaves the report archived and ends the run with 3 (see 0010).
- The URL must be https, or http towards the machine itself: the token travels in the
  request.

## Consequences

- stan stays a job that runs once a week and exits. Login, sessions and who may read are
  walt's configuration, not stan's.
- Sending the whole archive each time keeps stan stateless about what walt holds: a missed
  or failed publication is made good by the next one, and a change to the pages reaches
  every week at once. The fonts are sent once per publication, not once per week, so a
  week weighs only its own page and walt's limit of 64 MB holds many years of weeks.
- A change to the design of the report, or to how it is rendered, reaches the old weeks
  on the site at the next publication. The archive keeps each week's `report.html` as it
  was written, so the two can differ for an old week.
- The site needs nothing from walt's Content-Security-Policy beyond what it sends today:
  fonts and the favicon from the site itself (`img-src 'self'`), inline styles, inline SVG
  and no scripts.
- An archived week whose `report.json` the current stan cannot read, as one in a newer
  format, stops the publication with an error that names the file. The site does not read
  `report.html`, so a week without it is published all the same.
- Whoever passes walt's login reads every report, the older ones included.
