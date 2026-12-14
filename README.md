# stan

stan writes a weekly report on the market opportunities of a company described in a brief, archives it, and publishes
every report as a static site behind a login, on [walt](https://github.com/optionfactory/walt), when one is configured.

It does not look for imminent deadlines, for which it is too late, but for the regulations and changes on which the
company **can still build a product in time** to sell it when its customers start buying. For every theme the report
measures that window and orders the opportunities by it.

What stan holds, who can do what with it and the known limits: [SECURITY.md](SECURITY.md). The choices specific to
this codebase, with their reasons: [docs/decisions](docs/decisions).

The report, its labels and the site are only in Italian, and so are the titles of the brief.

## What it does

Every week, in one run:

1. **News**: for each sector listed in the brief, Claude searches the web and reads the articles of the week before
   the report date, Monday to Sunday.
2. **Regulatory radar**: for each regulation listed in the brief, and for each discovery search, Claude looks for
   deadlines, status, who is obliged, the primary source, and signs of when the market starts buying. Discovery
   searches look mostly two to five years ahead.
3. **History**: stan reads the previous report in the archive, to say how each theme changed since last week.
4. **Synthesis**: one call turns everything into a structured report of 6 to 10 themes.
5. **Checks**: the code computes each theme's verdict and score, and removes every source whose URL the search and fetch
   tools did not return during the run. A theme whose regulation is still in proposal, with faulty indicator values or
   with incoherent dates, and an item left without sources, is dropped; past 10 themes the last ones in card order are
   left out. Each drop gets a line in the closing note.
6. **Report**: a single self-contained HTML file, archived in `reports/YYYY-MM-DD/` with its data in `report.json`.
7. **Site**: with a `[publish]` section, the whole archive as a static site, sent to walt. The site is the only channel
   and nothing notifies the readers of a new week: they open the site.

Searching and reading run on Anthropic's servers (the `web_search` and `web_fetch` server-side tools): the host running
stan connects only to the Anthropic API and, when configured, walt.

The report holds, in this order: a header with the summary of the week and three numbers about the cards (how many
are "in tempo", how many are new this week, how many have their last useful start within six months); what changed
since the previous report; a dashboard of cards, one per theme the company is in time for; a timeline of the
development windows; a summary table, late themes included; a sheet per theme, with its development window and two or
three product ideas; the themes to monitor ("da monitorare"); the sources; and a closing note listing what was dropped
and why, with the usage of the run. The structure is fixed: the brief cannot change it, because the code draws the
cards and the timeline.

There is no PDF. To get one, print the report from a browser: its print stylesheet lays it out on A4.

The page loads nothing from outside: its stylesheet, its charts and its fonts are all inside it. The fonts are Space
Grotesk, Inter and JetBrains Mono (latin subsets), embedded under the SIL Open Font License 1.1, whose text is in
[`report/templates/fonts/OFL.txt`](report/templates/fonts/OFL.txt).

### The development window

For every theme the model estimates, with reasons:

- the **deadline**: for a regulation its date, from the primary source; for a theme without one (a call for tenders, the
  replacement of a system) the date the opportunity closes;
- when customers **start buying**, usually before the deadline (from the `Tempi` section of the brief and what the
  sources say);
- the **development time** of the product proposed, in months.

From these the code, not the model, computes the **last useful start** (buying start minus development time) and the
verdict against the report date:

| Verdict | When |
| --- | --- |
| `in tempo` | the last useful start is more than 3 months after the report date |
| `stretto` | the last useful start is within 3 months of the report date |
| `tardi` | the last useful start is before the report date |

Only "in tempo" and "stretto" themes get a card, ordered by verdict and then by score, the sum of the indicator values
from 1 to 5. A "tardi" theme stays in the table, the timeline and the sheets, and its sheet proposes product ideas only
when there is demand from latecomers. A regulation still in proposal has no verdict: it goes in "da monitorare" with its
estimated date and the condition that would make it certain.

### The report date

The report date is the Monday of the Monday-to-Sunday week of the run: the day itself on a Monday, the Monday before
from Tuesday to Sunday. It names the archive folder, verdicts are computed against it, and the news is taken from the
week before it, Monday to Sunday: from the report date minus 7 days to the report date minus 1 day. A run repeated in
the same week writes the same folder.

## Prerequisites

- An Anthropic API key with access to the model (by default `claude-opus-5-5`) and to the server-side web search and
  fetch tools.
- Linux on amd64, with systemd to run it every week.
- A [walt](https://github.com/optionfactory/walt) server and its publish token, to publish the reports as a site.
  Without one, the reports are only archived.

## Installation

From the optionfactory package repositories, whose setup and signing key are in the README of
[linux-packages](https://github.com/optionfactory/linux-packages):

```bash
sudo apt install stan
stan --version
```

The package holds only `/usr/bin/stan`: the user, the folders, the configuration and the timer are up to the host
(below). Without the repository, take `stan-linux-amd64-musl` and `SHA256SUMS` from a
[release](https://github.com/optionfactory/stan/releases) and check the binary with
`sha256sum --check --ignore-missing SHA256SUMS`. The binary is static and needs no library; it uses the CA certificates
of the host and carries its own time zone database.

## The brief

The brief is a markdown file that describes the company and says what to look for. It is written in Italian, by
whoever knows the company, not by a developer. Start from [`brief.example.md`](brief.example.md), which describes an
invented software house and opens with a comment that explains every section.

It has eight sections, all required, each with a fixed title written as `# Titolo`:

| Section | What goes in it |
| --- | --- |
| `# Chi siamo` | who the company is, what it does and for which customers |
| `# Punti di forza` | what it does best: skills, certifications, integrations already running |
| `# Cosa ci interessa` | which kind of opportunity to look for and which to leave out |
| `# Tempi` | how long it takes to bring a product to market, and how long before a deadline customers start buying |
| `# Notizie da cercare` | a list: the sectors or topics whose news of the week to look for |
| `# Normative da seguire` | a list: the regulations to follow |
| `# Ricerche per scoprire temi nuovi` | a list: searches that find deadlines and obligations not listed yet |
| `# Indicatori delle card` | a list: the indicators on every card, as `Nome: favorevole se ...` |

The first four are free text, passed to the model as written. In the lists every point starts with `- `, and an
indented line continues the point above it. Every point of the first three lists becomes a separate search, so its
length drives the usage. Every indicator becomes a row with a value from 1 to 5 on every card.

An excerpt of the example:

```markdown
# Tempi
Per portare un prodotto sul mercato ci servono di solito tra 6 e 12 mesi, un servizio su misura tra 2 e 4.
I clienti di solito iniziano a comprare 12-18 mesi prima di una scadenza normativa;
le strutture pubbliche anche prima, perché devono passare da una gara.

# Normative da seguire
- Accessibilità: European Accessibility Act (Direttiva UE 2019/882)
- Sicurezza dei prodotti software: Cyber Resilience Act (Regolamento UE 2024/2847)

# Indicatori delle card
- Rischio: favorevole se basso
- Scalabilità dei profitti: favorevole se è un prodotto replicabile, non lavoro a giornata
- Ampiezza del mercato: favorevole se europeo o mondiale
```

Titles are matched ignoring case and repeated spaces. A missing, empty, unknown or repeated section, text before the
first title, or a line in a list that is not a point stops the program with a message that names the section and says
what to write in it: a typo in the brief must not produce a wrong report in silence. Comments (`<!-- ... -->`) are
ignored.

Do not list the development window among the indicators: the program computes it and shows it on every card, and
rejects an indicator with that name.

Check a brief, and the configuration, without calling the API:

```bash
stan check --config /opt/stan/stan.conf
```

## Configuration

`stan.conf` is a TOML file, [`stan.example.conf`](stan.example.conf) its example. Unknown keys are rejected.

```toml
brief = "/opt/stan/brief.md"
reports = "/opt/stan/reports"
model = "claude-opus-5-5"
anthropic_api_key = "sk-ant-..."

[publish]
url = "https://report.example.com"
token = "..."
```

- `brief`, `reports`: the brief and the archive folder, which must exist. Relative paths are resolved against the folder
  of `stan.conf`, not the working directory.
- `model`: optional, `claude-opus-5-5` by default.
- `anthropic_api_key`: required.
- `[publish]`: optional; with it, `stan report` publishes the site after writing the report, and `stan publish` works.
  `url` is the base address of walt, https unless the host is the machine itself (`localhost`, `127.0.0.1`, `::1`);
  `token` is walt's `publish_token`, required. Without the section, `stan report` writes and archives the report and the
  log says the site was not published.

The file holds the API key and the publish token: make it readable only by the user that runs stan.

## Running it

stan is meant to run once a week, from a systemd timer, as a user of its own:

```bash
sudo -u stan stan report --config /opt/stan/stan.conf
```

The commands:

```bash
stan report --config FILE [--week YYYY-MM-DD]   # write the report, archive it and publish the site
stan publish --config FILE                      # publish the site of the whole archive
stan check --config FILE                        # check configuration and brief only
```

- `--week` takes any day of the week to report on; without it, the week of today.
- `stan check` also prints how many searches the brief makes and whether publication is configured.

### The user and the permissions

stan runs as a system user of its own, `stan`, which owns the archive and only reads the configuration and the brief.
stan refuses a `stan.conf` that every user of the machine can read, since it holds the API key and the publish token:

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin stan
sudo install -d -o root -g root -m 0755 /opt/stan
sudo install -d -o stan -g stan -m 0700 /opt/stan/reports
sudo chown root:stan /opt/stan/stan.conf /opt/stan/brief.md
sudo chmod 640 /opt/stan/stan.conf /opt/stan/brief.md
sudo -u stan stan check --config /opt/stan/stan.conf
```

"Today" is the day in the time zone of the process: the system's, unless `TZ` is set (the unit below sets
`Europe/Rome`). A run at 06:00 in Italy falls on the same day either way.

### With a systemd timer

`/etc/systemd/system/stan.service`:

```ini
[Unit]
Description=stan weekly market opportunities report
Wants=network-online.target
After=network-online.target

[Service]
Type=oneshot
User=stan
Group=stan
Environment=TZ=Europe/Rome
ExecStart=/usr/bin/stan report --config /opt/stan/stan.conf
ProtectSystem=strict
ReadWritePaths=/opt/stan/reports
ProtectHome=yes
PrivateTmp=yes
NoNewPrivileges=yes
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
```

The hardening leaves stan what it needs: it writes only into `reports`, and it reaches only the network, for the
Anthropic API and walt.

`/etc/systemd/system/stan.timer`:

```ini
[Unit]
Description=Run stan every Monday morning

[Timer]
OnCalendar=Mon *-*-* 06:00:00 Europe/Rome
Persistent=true

[Install]
WantedBy=timers.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now stan.timer
```

A run caught up later in the week, after the machine was off on Monday, is still dated that Monday and covers the same
news, so the timer is persistent. To make up for a week missed entirely, pass `--week` with a day of that week.

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | everything went well |
| `1` | blocking error, no report: configuration, brief, an archive that cannot be read, every search failed, or a synthesis that failed or gave no valid theme |
| `2` | the report went out without some searches, or with fewer than 6 valid themes; the note at its end lists the failed searches and the discarded themes |
| `3` | the report was written to the archive, but the site was not published, whether or not the report is partial too; the log and the standard error say why |

Under systemd any code but 0 marks the unit as failed. To treat a partial report as a success, add
`SuccessExitStatus=2` to the service; `systemctl show stan.service -p ExecMainStatus` gives the code of the last run.
After a 3 the report is in `reports/YYYY-MM-DD/report.html`, and the site is published again by `stan publish`, or by
the next week's run. Without `[publish]` a run never ends with 3. `stan publish` ends with 0 or 1.

## The site

With a `[publish]` section, every run of `stan report` builds a static site from the whole `reports` folder and sends
it to walt, which serves it behind its OIDC login
([0014](docs/decisions/0014-the-reports-are-published-to-walt-as-a-whole-static-site.md)):

- `/`: the list of the reports, the most recent on top; each week with its date, its three numbers and its first three
  cards;
- `/YYYY-MM-DD/`: the report of that week, rendered again from its `report.json`;
- `/fonts/`: the three fonts of the pages and their licence;
- `/favicon.svg`: the `{}` mark of the pages, in pink;
- any other path: a "page not found" page, linking to the list.
- `/favicon.svg`: the `{}` mark of the pages, in pink;

walt keeps only the last site it received, so every publication carries every week. The pages are in the style of the
report, with a top bar that links to the list ("Tutti i report") and to walt's logout ("Esci"), and load the fonts from
`/fonts/` instead of embedding them: walt's Content-Security-Policy allows fonts from the site itself only. The archived
`report.html` keeps its embedded fonts and favicon, has no top bar, since opened on its own its links would lead
nowhere, and is not sent. Since every week is rendered at
each publication, a new version of stan that changes the pages changes the old weeks on the site too; a `report.json`
it cannot read stops the publication with an error that names it. The site is sent as one gzipped tar in a `PUT <url>/api/site` with the token, with a timeout
of 60 seconds.

For the first publication, or after a new version of stan changes the pages, publish the archive without a report:

```bash
sudo -u stan stan publish --config /opt/stan/stan.conf
```

`stan.conf` still names the brief, but `stan publish` does not read it.

## The archive

```
reports/
  2026-12-11/
    report.json
    report.html
  2026-12-18/
    ...
```

`report.json` holds the structured report: the themes, each with a stable id, its dates, verdict and score; the items to
monitor; the closing note; and the usage of the run. Its `format` field is the version of its layout
([0013](docs/decisions/0013-report-json-keeps-what-the-model-wrote-apart-from-what-the-code-computed.md)). The previous
report is the one in the most recent folder dated before the report date; without one, the report says "primo report". stan never
deletes a report: back the folder up, and treat it as confidential as the brief.

## Usage

The code sums the usage of every call of the run: input tokens, cache reads and writes, output tokens, web searches and
web fetches. The total goes into `report.json`, the closing note of the report and the log, which also records the usage
of each call. stan does not estimate a cost or an environmental footprint: Anthropic publishes no energy figure per
token, and a price table in the code would go stale.

A brief of 8 news topics and 9 regulations makes about 20 research calls and one long synthesis. A research call makes
at most 15 web searches and 15 web fetches (each page read up to 8,000 tokens) and goes over about 250,000 tokens of
context, almost all of it read back from the prompt cache
([0012](docs/decisions/0012-research-calls-read-their-growing-context-from-the-prompt-cache.md)). At pay-as-you-go
prices for Claude Opus 5.5 a research call costs about 0.45 USD, so a week costs about 10 USD with the synthesis. The
usage grows with the number of points in the three search lists of the brief. What it costs depends on the plan the API
key belongs to.

## Development

```bash
make build   # static binary bin/stan-linux-amd64-musl, with the VERSION of the Makefile
make test    # go test ./...
make check-updates   # newer Go than go.mod, govulncheck and direct modules; then govulncheck, failing on reachable vulnerabilities
make publish-github   # the GitHub release v<VERSION>, with the binary and SHA256SUMS
```

A release: `VERSION` raised in the Makefile and committed, master pushed, then `make publish-github`, which refuses to
run otherwise. The `stan` package of [linux-packages](https://github.com/optionfactory/linux-packages) is built from
the latest release, so linux-packages is built and published again after it. The asset ends in `-musl` because
linux-packages packages only assets named that way; the binary is static and uses no C library at all.

Running against the example brief needs a configuration of your own; keep it, any real brief and the `reports` folder
outside the repository. No company data goes into the repository or the release: everything about the company is in
the brief, and the repository holds only an invented example.
