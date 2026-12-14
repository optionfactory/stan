# Security

## Reporting a vulnerability

Report it privately through GitHub: **Security → Report a vulnerability** on this repository. Do not open a public
issue. Only the latest release is supported; fixes go into a new version.

## What stan is, and what it trusts

stan writes a weekly report on the market opportunities of a company described in a brief. It runs as a batch command,
started by a systemd timer as a user of its own: it reads its configuration and the brief, asks Claude to search the web
and read pages through Anthropic's server-side `web_search` and `web_fetch` tools, writes the report into the `reports`
folder and, when configured, publishes the whole archive as a static site to
[walt](https://github.com/optionfactory/walt). It opens no port and accepts no input from the network. At run time it
connects only to the Anthropic API and to walt: the pages it cites are fetched by Anthropic, never by the host running
stan.

**The configuration and the brief are trusted.** The operator writes both. The prose sections of the brief go into the
prompts as they are written, and each point of its lists becomes a search: whoever writes the brief decides what stan
looks for and what the model is told about the company.

**The web is not trusted.** The pages that searches return and that the model reads are written by anyone, and a page can
carry instructions aimed at the model (prompt injection). Such a page can steer what the model writes: titles,
summaries, the dates it estimates, the values it gives the indicators, which themes it picks. What it cannot do:

- **add a source**: every URL in the report must be one that the search and fetch tools returned during the run; the code
  takes that list from the tool result blocks of the responses, not from what the model writes, and removes any other
  URL. An item left without sources is dropped ([0005](docs/decisions/0005-every-url-comes-from-the-tool-results.md));
- **change how verdicts and scores are computed**: the code computes the last useful start, the verdict against the
  report date and the score from the dates and values the model returns, and rejects values out of range and a buying
  start after the deadline ([0004](docs/decisions/0004-the-code-computes-the-last-useful-start-the-verdict-and-the-score.md)).
  A page can still move a verdict by moving an estimated date;
- **inject markup in the report or the site**: both are rendered with `html/template`, which escapes every value the
  model wrote and neutralises `javascript:` URLs in links; cards and timeline are SVG drawn by the code from the data;
- **make the report load anything**: the report holds no external resources, fonts included, so opening it tells nobody
  else. The pages of the site load only the fonts, from the site itself.

## What stan holds

- **In `stan.conf`**, which stan only reads: the Anthropic API key and walt's publish token when `[publish]` is set. Whoever
  holds that token can replace the whole site that walt serves.
- **The brief**, which stan only reads: who the company is, its strengths, what it is interested in, which regulations it
  follows and how it judges an opportunity. This is the company's strategy and it is confidential.
- **The archive in `reports`**: for each week `report.json` and `report.html`, the themes the company is looking at,
  with dates, verdicts, scores and the usage of the run. It says as much about the company as the brief does. stan
  never deletes a report.
- **The log**, on the standard error, kept by the journal under systemd: the usage of every call,
  removed sources, dropped items and failed searches.
- **Sent to Anthropic**: the sections of the brief in the prompts, the extract of the previous report, and the items the
  research calls returned, for the synthesis. Everything in the report except what the code computes is the model's
  output, so Anthropic has seen it. How long Anthropic keeps requests is set by the organisation's agreement with
  Anthropic, not by stan.
- **Sent to walt**, with `[publish]`: at every publication the whole archive as a site: every week's page, rendered from
  its `report.json`, the fonts, and a list with the date, the three numbers and the first three card titles of each week.
  `report.json` is not sent. walt is the access control: whoever passes its login reads every report, the older ones
  included, and there is no finer rule per report or per reader. A walt without a login serves the site to anyone who reaches it.
- **Not held**: no database, no list of users, no listening service. The publish token and the archive never go to
  Anthropic. The token is not written to the log.

## Who can do what

| Who | Can | Cannot, or only within these bounds |
| --- | --- | --- |
| The operator, who writes `stan.conf` and runs stan | choose the API key, the model and the walt server; read everything stan holds | (trusted) |
| Whoever can write the brief | decide what is searched and what the model is told about the company; steer every part of the report the model writes | change the structure of the report, the rules of verdict and score, or add a source the tools did not return. A brief with an unknown, missing or repeated section is refused, not partly read |
| Whoever can write into `reports` | replace or plant the previous `report.json`, and so decide what the next synthesis is told about last week, including text that reaches the prompt | add a source to the next report, or change how its verdicts and scores are computed |
| The author of a web page, or whoever can get one into the search results | influence what the model writes about the themes, the dates it estimates and the values it gives; be cited as a source | add a URL the tools did not return; inject markup into the report or the site; make the host running stan connect to their site |
| Anthropic | read everything sent in the prompts, the brief included; decide the model's output; with the server-side fallback, have a request served by another model than the one configured | read the archive or the publish token, which are never sent |
| Whoever passes walt's login | read every published report, the older ones included | change the site; read `report.json`, the brief or `stan.conf` |
| Whoever holds the publish token | replace the site with any content, which then runs in the browser of every reader | read the published reports with the token: walt gives nothing back for it. stan sends the token only over https, or plain http towards the machine itself, and follows no redirect |
| walt's operator, and its reverse proxy | read every published report; the proxy also sees the publish token in clear, since it ends TLS | read the brief, `report.json` or `stan.conf` |
| Other users of the host | read `stan.conf`, the brief and the archive when the file permissions allow it; root, and anyone as good as root (the `docker` group, for one), reads them all | read a `stan.conf` that every user can read: stan refuses to run with one. The other permissions, of the brief and the archive included, are set by the deployment |

## Known limits

- **The source check proves that a page was seen, not that it says what the report claims.** A URL that appeared only in a
  list of search results counts as much as one read in full, and a page written to mislead can be cited as the source of
  what it says.
- **The dates and values come from the model.** The code checks their range and order, not their truth: a wrong estimate
  moves a verdict, and a page can push for one.
- **The previous report reaches the next prompt.** Theme titles in the extract were written by the model a week earlier,
  possibly under the influence of a page, and whoever can write into `reports` can put any text there.
- **No usage cap in stan.** The number of calls follows the number of points in the brief; each call is bounded (at
  most 5 resumptions of `pause_turn`, 5 attempts on 429 and 529, one retry of the synthesis), and any limit on the whole
  is the one of the plan the API key belongs to.
- **The model is not always the configured one**: a request refused by a classifier is served by another model in the
  same call.
- **No encryption at rest and no retention**: the archive grows without end, in clear, and with `[publish]` a copy of
  every report stays on walt. Every publication carries every week, so a report removed from the folder disappears from
  the site only at the next publication.
- **File permissions are mostly the deployment's job**: stan only refuses a `stan.conf` that every user can read. It
  reads the brief whatever its mode, and the `reports` folder is as private as the deployment makes it.

## Build and supply chain

A single static Go binary (`CGO_ENABLED=0`, no C library), with the time zone database built in; it uses the CA
certificates of the host. Each version is a public GitHub release, `v<version>`, holding the binary and its
`SHA256SUMS`, made by `make publish-github` from a clean tree with master pushed. The `stan` package of the optionfactory
repositories ([linux-packages](https://github.com/optionfactory/linux-packages)) is built from the latest release,
checked against its `SHA256SUMS`, and the repositories are signed: installing with apt checks that signature. The
package installs only `/usr/bin/stan`; the user, the folders and the unit are the host's.

Isolation comes from the systemd unit, not from a container: the example in the README runs stan as its own user, with
the system read-only except `reports`, no access to the homes, a private `/tmp`, no privilege escalation, and only IP and
local sockets. The direct dependencies are the
official Anthropic SDK (`github.com/anthropics/anthropic-sdk-go/v2`), `github.com/invopop/jsonschema` to derive the JSON schema of the
research output from the Go types, and `github.com/BurntSushi/toml` for the configuration.
