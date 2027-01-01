# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`api.dharun.dev`, named **India API**: free, open source APIs for Indian developers (company
logos, pincodes, IFSC, RTO codes, holidays, number to words, format checks, GST invoices,
OCR, PDF, image and speech tools, money calculators, Census 2011, STD codes, a small English LLM with an OpenAI-compatible chat, and more being added). One Go service owns the whole hostname; every API is a path under `/v1`, and the
same service serves the website (with try-it panels, a playground, tool pages and demos),
the guides and the files for AI agents. Light endpoints need no key and are limited per IP;
a free API key (accounts on PocketBase, `cmd/accounts`) raises the limits, and the model
endpoints have needed one since 2026-12-15. Code AGPL-3.0-only; examples, guides' code,
skill and plugin MIT-0.

`ROADMAP.md` tracks what is implemented, what is planned and what was rejected, with the
data source and refresh method for each API. Read it before adding an API, and update it
in the same change.

`docs/plan/` holds the growth plan of 2026-11-10 (Parts 0 to 9). Its `README.md` has a
**Progress** table: read it to see what is built and what is next, and add a line (and
tick the boxes in the part file) in the same change as the work.

Production (where it runs, how deploys reach it, how to ask for infrastructure changes):
read the git-ignored `INFRA.local.md` first. See "Deploy" below.

## Commands

Go 1.26 or newer. The repo is developed on Windows and built and deployed on Linux.

```bash
go run ./cmd/apidata build -resvg none     # build every dataset from data/ into seed/
go run ./cmd/apidata build rto             # or just one
go run ./cmd/api                           # http://127.0.0.1:8080/ (metrics on :9464)
go test ./...                              # everything
go test ./internal/api -run TestPincode    # one test
gofmt -l cmd internal                      # CI fails if this prints anything
go vet ./...
```

Trying the server-side refresh locally (fetches from the real sources):

```bash
go run ./cmd/apidata refresh -live live ifsc   # -force to ignore "not due" and the sanity checks
go run ./cmd/apidata status -live live         # which copy of each dataset is in use
DATA_DIR=live go run ./cmd/api                 # serves the newer of seed/ and live/
```

`seed/` and `live/` are local build output and ignored by git.

CI (`.github/workflows/ci.yml`) also runs `shellcheck deploy/*.sh tools/*.sh`, then
builds the real release bundle and smoke-tests it:

```bash
bash tools/fetch-resvg.sh ~/.cache/tools   # Linux only: the pinned SVG renderer
RESVG=~/.cache/tools/resvg go test ./...   # with RESVG set, PNG output is tested too
bash tools/build-release.sh 0.0.0-ci       # Linux only: renders PNG logos with resvg
bash tools/smoke-test.sh dist/dharun-api-linux-amd64.tar.gz   # route checks: tools/smoke-checks.sh
bash tools/install-test.sh dist            # needs Docker: installs on a fresh Debian 13 with systemd
```

The `release` job builds on `ubuntu-24.04`, not `ubuntu-latest`: what it compiles (whisper,
llama.cpp, onnx-run) must start with the server's C library (Debian 13), and a build on a
newer Ubuntu does not. `install-test.sh` checks this.

Workflow actions are pinned to a commit SHA with the version in a comment (Dependabot
updates both); pin any new one the same way. `codeql.yml` scans Go, the workflows and the
Python tools. Code that parses caller text has a Go fuzz test (`fuzz_test.go`); `go test`
runs its seeds, and `go test ./internal/textkit -run '^$' -fuzz FuzzRedact -fuzztime 1m`
fuzzes one. Keep failing inputs the fuzzer writes under `testdata/fuzz/`. An advisory for
a part of a module the code never calls goes in `osv-scanner.toml` with the reason.

resvg has no Windows build. Without `RESVG` the PNG tests skip themselves and the image
endpoints are tested as SVG only, so run the suite on Linux before trusting a change to
rendering.

The file tools run outside programs. On Windows most are missing and their tests skip;
on Linux install them as CI does (apt: tesseract and its language packs, libvips-tools,
libheif-plugin-aomenc, ffmpeg, poppler-utils; then `bash tools/fetch-tools.sh <dir>` for
typst, piper, whisper.cpp (needs cmake and g++), deep-filter and onnx-run, and put `<dir>`,
`<dir>/piper` and `<dir>/whisper` on `PATH`).
`REQUIRE_TOOLS=1` turns a missing program into a failure. The speech, background
removal and AI model tests also need the server-only model datasets: fetch them once
with `go run ./cmd/apidata refresh -live <dir> voices matting embeddings reranker whisper
names moderation translation xlit` (about 3.7 GB) and set `MODELS_DIR=<dir>`;
`REQUIRE_MODELS=1` makes their absence a failure. The sample files the
docs and tests post are made by `tools/samples/make-samples.sh`.

Linux-only steps (release build, shellcheck, `internal/deploytest`, which has a
`//go:build linux` tag) are run locally through WSL:
`MSYS_NO_PATHCONV=1 wsl.exe -d Ubuntu -- bash <script file>`. WSL has Go and shellcheck
in `~/.cache/tools` (put it on `PATH` in the script). WSL's `/tmp` is wiped between
calls; work under `~/.cache`. Write script files with the Write tool: heredocs containing
apostrophes break in the Bash tool.

## Architecture

### Datasets: seed copies and server copies

Each dataset is its own read-only SQLite file, described by a `Spec` registered in
`internal/dataset` (one file per dataset: `ifsc.go`, `rto.go`, `holidays.go`, ...). A
spec says how to `Build` the tables from source files, how to `Import` those files from
the source, how often a server refreshes it (`Every`, zero means only by hand), and the
sanity limits a refresh must pass (`Main`/`MaxShrink`, optional `Check`).

There are two copies of a dataset, built by the same code:

- **Seed**: built from the repository's `data/` (one folder per dataset, logos included)
  by `apidata build` and shipped inside
  every release under `seed/`. A deploy replaces it.
- **Server copy**: fetched and built on the server by `apidata refresh` into `DATA_DIR`
  (`/var/lib/dharun-api/data`), named `<dataset>.<UTC stamp>.db`. A deploy never touches
  it.

`dataset.Current` decides which one is served: the newer one by `Source.Retrieved`
(a UTC timestamp; older `sources.json` entries are plain dates), ignoring any file built for a
different `Schema` number. So a correction committed to `data/` reaches the server, and
an old seed never replaces fresher server data. **Bump a spec's `Schema` whenever its
tables or their meaning change**; the server then serves the seed and rebuilds its own
copy on the next refresh run.

A refresh writes into a temporary directory, builds a new file, checks it against the
copy in use (record count may not fall more than `MaxShrink`; `Check` may compare
contents), and only then leaves it in `DATA_DIR`. A failed source is retried after six
hours. Outcomes go to `DATA_DIR/refresh.json`, which the API turns into metrics. Holiday
sources only publish the current year, so their importers carry earlier years forward
from the copy in use (`carryForward`).

Some datasets cannot be fetched by a program and stay seed-only: pincodes (the portal
refuses scripted downloads), central government holidays (typed in by hand), logos.
For those, `apidata import <dataset>` updates `data/` and the change ships with a push.

Two spec flags mark the odd ones. `Fixed` (Thirukkural, constituencies) is a small text
or map that never refreshes; tests build it from the real `data/` rather than a fixture.
`NoSeed` (the IP database) is too large and too short-lived for the repository: it only
ever exists as a server's own copy, and its endpoints answer 503 until the first refresh.

`mandi` keeps every price for 30 days and a daily summary by commodity and state for three
years (`mandidaily.go`). The summary exists nowhere else: each refresh carries it forward
from the copy in use, so never bump this spec's `Schema` without an importer that reads the
old file. Handlers work without the summary tables (`hasMandiDaily`). Everyday commodity
names are in `internal/api/mandi_names.go`; markets are placed in `mandi_places.go`.

Company answers join three datasets: `logos` (ours), `listings` (NSE's lists, seed and
weekly) and `company-register` (`NoSeed`, the public companies of the MCA register, monthly,
needs `DATA_GOV_IN_KEY`). The register has no ticker or ISIN, so a company is found in it by
name (`dataset.CompanyKey`); a name that fits more than one is answered as null, never guessed.

### The server (`cmd/api`, `internal/api`)

`store.go` holds the copy in use of every dataset behind an atomic pointer and checks
both directories every `RELOAD_SECONDS`; a new file is opened and swapped in without a
restart, and the old one is closed a minute later. Handlers get a dataset per request
with `s.need(w, r, "name")` (answers 503 when the server has no copy) or `s.data(name)`,
and query it through `handle.row` / `handle.rows`, which prepare statements per file.
Never keep a `*sql.DB` or derived data across requests without hooking
`Server.datasetChanged`, which is how the company index is rebuilt when logos change.

`Server.ServeHTTP` in `server.go` wraps every request: common headers, CORS, method
check (GET, HEAD, POST), panic recovery, metrics, one JSON log line. Routes are
registered in `registerRoutes` (`docs.go`) and `registerMore` (`extras.go`) through
`s.handle(route, cost, pattern, handler)`: `route` is the metric label, `cost` is what a
request charges against the per-IP allowance (`costFree`, `costLight`, `costHeavy`,
`costProbe`). A `costHeavy` route also takes one of `HEAVY_CONCURRENCY` slots, so bursts
queue instead of using more memory. `costProbe` (the traceroute) waits on the network for
seconds, so it takes no CPU slot and has its own limit of two at a time. Probes from the
server never target private or reserved addresses (`reserved()` in `ip.go`), and never
publish the private addresses of the network the server sits in.

Handlers answer through `s.ok` / `s.fail` (`respond.go`), which produce the
`{ data, meta }` envelope, ETag, 304 and gzip. Do not write JSON to the response
directly. Text endpoints read input with `s.readText` (`input.go`): `?text=` on GET, or a
POST body as text/plain or JSON, capped at `MAX_BODY_KB`.

Each handler fills `info(r)` (a `requestInfo`): `subject` is what gets logged as the
thing looked up, and `private = true` keeps the value out of logs and caches. Use
`private` for anything that could be personal (validators, email checks, redaction),
and mark the endpoint `Private` in the catalog: `handle` reads that mark, so a request
refused before the handler runs (rate limit, busy, wrong method, preflight) stays out of
the log too. A test fails when a handler marks itself private and the catalog does not.
Client IP addresses are never logged.

Every request is also labelled by `internal/traffic`: a `kind` (person, ai-assistant,
program, ai-crawler, search-crawler, bot, own, unknown), a `src` (from `utm_source`, the
MCP client's `clientInfo.name`, the referring site, or the user agent) and a `medium`
(`utm_medium`, which our own links carry: `docs`, `docs-preview`, `docs-md`, `home`,
`guide`, `llms`, `skill`, `index`; `mcp` for `/mcp`). No endpoint reads the `utm_`
parameters. Our example addresses get their medium from `traffic.Tag` where a page is
rendered (`staticDocGroup`, the home page, `llms.txt`, the `/v1` index, guides at load,
the skill template's `tag`), never in the catalog. On private routes and unmatched paths
only names from the fixed lists are logged; the metric `api_requests_by_origin_total`
only ever carries those. A new user agent pattern goes in `agentRules` with a test case.
`go run ./cmd/traffic` reports the same labels from Cloudflare analytics (user agent only)
or from a file of the server's log lines (`-logs`); `-agents` lists the user agents behind
each label. The check scripts send `india-api-check/1` so they count as `own`.

`internal/attack` labels requests that look like attacks (a fixed list of types: probes,
injections, Log4Shell, attack tools); `checkAttack` in `server.go` decides what it may
look at: probes only on paths no route took, injections only on failed or unmatched
requests, a body (first 4 KB) only for an unmatched POST. The log line gets `attack`,
`attack_in` and, off private routes, `attack_snippet`; every `s.fail` puts its code in
the line's `error`. Metrics: `api_attack_requests_total{type,in}`,
`api_errors_total{route,status,code}`. Answers never change for an attack. A new rule
needs a test case in both directions (caught, and a real request it must not catch).

`/healthz` starts with `{"status":"ok","version":"X",`; the updater greps for that, so
keep the version first. It also lists every dataset with the copy in use.

### The catalog is the single source for documentation

`catalog.go` describes every endpoint once, and each group names its `Category` (one of
`siteCategories` in `site.go`). Everything people and agents read is generated from it:

- The website (`site.go`, `site_layout.go`, `site_home.go`, `site_docs.go`, `site_text.go`): the home page, `/docs`,
  one page per group with a real sample response (`samples.go` runs the `Example` through
  the router in memory; endpoints marked `Live` are never run), `/ai`, `/guides`, and
  `/privacy`, `/security`, `/about`, which are written once as Markdown in `templates/`
  and rendered. The design is "Scripts" (Dharun, 2026-12-24): one dark ink on white, each
  page opening on one flat field with a very large title (`page.Field`: pink for the home
  page and things to try, citron for reading, ink for AI), square corners and 2 px frames,
  no shadows or cards. The type is Anek (Ek Type), one family across the Indian scripts,
  with Red Hat Mono for code, served from the binary (`webfonts.go`, `internal/api/webfonts/`
  with `SHA256SUMS`). `site_layout.go` holds the tokens and shared parts; the styles for one
  kind of page sit beside its template. The names on the API pages are fitted on the server
  from a table of letter widths (`docs_title.go`; measure again if the Anek font changes). The home page sets a rupee amount in Tamil, Hindi
  and English (`assets/home.js`); its two poster fonts are cut to the glyphs of the number
  words, so a new word in `internal/words` means cutting them again (a test says so).
  The home page's film (`film.go`, `internal/api/film/`) is served from the binary too, in
  byte ranges; its source is a separate project on Dharun's machine (`Desktop\india-api-film-2`).
  A new film gets a new file name: caches may serve the old one for a week.
  The one thing loaded from another host is the self-hosted Umami page counter
  (`analyticsTag` in `site_layout.go`, HTML pages only; Dharun, 2026-11-17).
- A Markdown form of every page (`.md` address or `Accept: text/markdown`), `/llms.txt`,
  `/llms-full.txt`, `/openapi.json`, `/sitemap.xml`, `/robots.txt` (content signals) and
  the discovery files: `/.well-known/security.txt`, `api-catalog`, `ai-catalog.json`,
  the MCP server card (`/mcp/server-card`) and the Agent Skills index (`site_meta.go`).
- **One** Agent Skill, **one** Claude Code plugin and **one** MCP Registry entry for the
  whole API, never one per API (`skill.go`, `templates/skill.md`). They are committed as
  `skills/india-api/`, `plugins/india-api/`, `.claude-plugin/marketplace.json` and
  `server.json`; `TestGeneratedFilesAreCurrent` fails when they differ from the catalog.
  Regenerate with `go test ./internal/api -run TestGeneratedFilesAreCurrent -update`, which also
  refreshes `internal/api/pagedates.json` (each docs, tool and demo page's last-changed date, for the sitemap).
- Guides are Markdown files in `internal/api/guides/` with a small header; every API
  address in them is requested by `TestGuides`. Their code is MIT-0.

`TestEveryDocumentedExampleWorks` requests every `Example` in the catalog, and every
`GET /v1/...` route must be in the catalog. CI publishes `server.json` to the MCP Registry
and pings IndexNow from `production.yml` after a release is live.

### Generated images (`render.go`, `ogimage.go`, `codeimage.go`, `internal/typeset`)

Text is never handed to the renderer. `internal/typeset` cuts a text into runs by script,
shapes each run with `go-text/typesetting` using Noto fonts compiled into the binary
(Latin, nine Indian scripts, and a monospaced face), and returns glyph outlines with exact
positions. A `canvas` (`render.go`) draws those as `<use>` references to outlines defined
once, so the SVG needs no fonts wherever it is shown and line breaking uses real widths.
resvg's own text layout was tried first and drops conjuncts when scripts are mixed; do not
go back to `<text>` elements.

PNG is that SVG piped through the `resvg` program, one short-lived process per image
(`RENDER_CONCURRENCY`, default 4). A large picture (resvg needs 40 to 75 MB for one)
counts as half the slots. Parsed fonts are kept once used (16 MB for all twenty-two);
drawing and bitmap resizing go through `renderer.work`, one per CPU.
The fonts are committed in `internal/typeset/fonts` with their licence; a test checks
each file against `SHA256SUMS` there, which also records where they came from.

### Logo sets

`/v1/logos` serves the NSE and BSE listing (dataset `logos`, `tools/scrape_logos.py`).
Three more seed datasets share one build (`internal/dataset/worldlogos.go`, tables
`entries` and `entry_keys`): `brand-logos` (a hand-kept `data/brand-logos/brands.json`,
artwork by `tools/fetch_brand_logos.py`), `stock-logos` and `asset-logos`
(`tools/scrape_world_logos.py`). All four are updated by hand and ship with a push. A
name that is not an Indian listing falls through to brands, stocks, then assets
(`worldlogos.go` in `internal/api`); an unknown name gets the monogram (200,
`X-Logo-Known: false`) and is counted in `STATE_DIR/missed-logos.json`
(`apidata missed-logos`). `logosymbols.go` reads the other ways apps
write a symbol (AAPL.US, NYSE:WMT, BTCUSDC, fund ISINs). A stated market goes first; everything
else runs only after the plain lookups miss. A new AMFI fund house needs a brand (or an alias
with AMFI's exact name) or a line in `fundHouseCompanies`; `TestFundHousesHaveLogos` says so. Check new brand artwork by eye: Commons has many things with
the same name as an Indian brand.

### Logic packages

Endpoints that compute rather than look up keep their logic out of `internal/api`:
`internal/panchang` (almanac, a month of it, the muhurat windows, and the plain sun and moon day, on
`go-sampa`),
`internal/translit` (scripts and Roman schemes), `internal/tamilfont` (8-bit Tamil
encodings; tables are written from the published standards, never copied from GPL
converters), `internal/textkit` (chunking, redaction, token counts with a vocabulary that
is loaded on first use and kept while it is in use, language detection), `internal/fake`,
`internal/words`, `internal/validate`, `internal/regextest` (RE2 and JavaScript via
regexp2, with fixes for regexp2's group numbering and `s` flag), `internal/spaceweather`
(the HF band rule of thumb), `internal/orbit` (SGP4 copied from go-satellite with its
licence and fixed, pass search; checked against Vallado's sgp4 and Skyfield) and
`internal/trace` (traceroute over unprivileged ICMP sockets and the error queue, Linux
only).

Two datasets exist only as server copies besides the IP database: `satellites`
(CelesTrak, four-hourly) and `space-weather` (NOAA, every 50 minutes). Tests build them
from `internal/api/testdata/data/` into the live directory in `TestMain`; the satellite
fixture's epochs are moved to the time of the test run. Never return a satellite's orbit
elements, only what is computed from them.

### Files in, files out (`upload.go` and the round 2 files)

Endpoints that take files register through `s.handleUpload` with an `uploadRoute`: the
whole upload (raw body or multipart, 10 MB, 25 MB for a merge) is read before the request
takes a slot, so a slow upload holds none, and the connection deadlines are moved out
for it. CPU work waits for `s.heavy`; anything that runs a neural network (speech,
denoise, background removal) waits for `s.models` (`MODEL_CONCURRENCY`, default one).
Costs: `costUpload` 15, `costModel` 30. Every upload endpoint is `Private`. Files live in
memory or a per-request `workspace()` deleted when the answer is sent, and answers are
`private, no-store` (`sendFile`).

Outside programs run through `s.run(ctx, job{...})`: found once by `programs` (an env
override such as `TYPST=`, next to the binary, then `PATH`), started with a minimal
environment (never the server's own, which holds the Cloudflare token), a timeout, and
stderr kept to 8 KB. On failure only the program and exit status are logged, never what
it printed, which can quote the upload. A missing program answers 503 `not_available`.
From the release: typst (run with an empty root, no packages, a proxy to nowhere, one
thread, `prlimit` on memory), piper (in `piper/`, with espeak-ng), deep-filter, and
`onnx-run` (`cmd/onnx-run`, cgo, loads `libonnxruntime.so` beside it; one model, one
float32 tensor in, the first output out). From Debian: tesseract, vips, vipsheader,
ffmpeg, pdftotext, pdftoppm. pdfcpu (PDF info, merge, pages, rotate, compress), gozxing
(barcode reading) and the perceptual hashes run in the server itself.

The model files are server-only datasets like the IP database: `voices` (10 Piper voices,
each with its own licence in `dataset.Voices`) and `matting` (IS-Net), pinned by revision
and SHA-256, checked monthly and downloaded only when the pinned set changes.

In the catalog an endpoint that takes files has `Upload` (what it accepts, a sample file
under `internal/api/samples/` that the docs and `TestEveryDocumentedExampleWorks` post)
and is POST only; `Output` marks one that returns a PDF or audio.

### AI models (round 3: `textmodels.go`, `onnx-run serve`, `internal/subword`)

Embeddings, reranking, moderation, name detection (`/v1/text/redact?names=true`),
translation and Roman-typing transliteration run in `onnx-run serve` helpers, one per
kind (dataset), started on first use and stopped after `TEXT_MODEL_IDLE_MINUTES` (10).
Together they stay under `TEXT_MODEL_MEMORY_MB` (2048): starting one that does not fit
stops the idle one used longest ago. They speak `internal/onnxwire` over stdin and stdout;
a generation (IndicTrans2 greedy with its cache, IndicXlit beam search) runs inside the
helper. Tokenizers are Go (`internal/subword`, read from tokenizer.json, held once per
file content); `TOKENIZER_REFERENCE` runs its comparison with the Hugging Face library.
IndicTrans2's pre- and post-processing is `internal/indictrans`. Speech to text is
whisper.cpp (`whisper/` in the release) as a model job.

The model datasets (`internal/dataset/aimodels.go`) are server-only like the voices.
Files that needed converting were made by `tools/models/convert.py` and attached to the
GitHub release `models-2026-10` (never pruned: only `v1.1.N` tags are). Changing a model
means a new release name and new checksums. `DOWNLOAD_MIRROR=<dir>` (host/path layout)
makes `apidata refresh` copy files instead of downloading them, for tests on a slow line.

### Keys, accounts and the interactive site (growth plan Parts 2 and 3)

`cmd/accounts` is PocketBase v0.39.11 used as a library (v0.40 needs Go 1.27; read the
changelog before raising it), with our parts in `internal/accounts`. It listens on
localhost only; the API passes through the allow-listed addresses in `account.go`
(`accountPassThrough`, never the admin screen or the record API). Login and signup are
one step, by a 6-digit code mailed through Amazon SES from `no-reply@api.dharun.dev`
(no passwords, no OAuth yet): `POST /account/api/code` runs the proof of work, the
disposable-domain check and the daily caps, makes the account if needed and asks
PocketBase to mail the code; `auth-with-otp` is passed through. The key format is
`internal/apikey`; the API reads key hashes from the accounts database (`ACCOUNTS_DB`,
read-only) every 15 seconds in `keys.go`. `handle` identifies a key or site token,
charges the key's own allowance (`KEY_RATE_LIMIT_PER_MIN`), sets the `RateLimit-*`
headers, and for routes whose catalog entry has `Key` runs `keyGate`: the daily quota
(`MODEL_QUOTA_PER_DAY`), one request at a time per key, the site token's allowance, and
after `KEY_REQUIRED_FROM` (default 2026-12-15, Dharun 2026-11-12; `none` turns it off)
the 401. A handler that runs a model only for some inputs calls
`keyGate` itself (`names=true` in redaction). Usage per key goes to
`STATE_DIR/key-usage.json`; the key's id is logged on key routes only. Mark a new model
endpoint `Key: true`; one that needs a key from the start (the LLM) also `KeyOnly: true`
and refuses keyless calls in its handler. The production check sends `CHECK_API_KEY` (a
repository secret) so it keeps passing after the date.

The interactive pages (`site_app.go`, `site_play.go`, `site_tools.go`, `site_more.go`)
use the `app` template and plain scripts in `internal/api/assets/` served at `/assets/`
from the binary: no framework, nothing from other hosts. The try-it panel and the
playground are generated from the catalog (`tryit.go`); a test checks every endpoint has
a spec with example values. Check a script with `node --check` when you change it.

### The small LLM (Part 8: `llm.go`)

Qwen 2.5 1.5B Instruct (model dataset `llm`, pinned like the others) run by llama.cpp's
`llama-server` (built by `tools/fetch-tools.sh` into `llama/` in the release) as a model
helper in `textmodels.go`: one process, on a Unix socket in its own temporary directory
(the name must end in `.sock`), started on first use, stopped when idle, 2 GB of
`TEXT_MODEL_MEMORY_MB`, so it pushes idle ONNX helpers out. English only. Task endpoints
force their output with a JSON schema; the text is wrapped in `<text>` as data. Tokens
per key and day are counted (`LLM_TOKENS_PER_DAY`, default 100,000). `/v1/chat/completions`
and `/v1/models` answer in OpenAI's own shape (catalog `Output: "openai"`), the one
settled exception to the `{ data, meta }` envelope; errors keep ours. Tests use a fake
llama-server (`llm_test.go`).

### MCP

`mcp.go` is a stateless MCP server (Streamable HTTP) at `POST /mcp`. A tool does not
have its own logic: `callTool` builds a REST path and runs it through the same mux in
memory, so a tool returns exactly what the REST endpoint returns. A tool with `send`
POSTs a body instead (a document, or a file passed as base64, up to 5 MB), and a file
that comes back is returned as an image, audio or embedded resource block
(`mcp_files.go`).

### Adding an API

1. Agree the data source, licence and refresh method first (see the rules below), and
   record them in `ROADMAP.md`.
2. Data, if any: a `Spec` in its own file in `internal/dataset` with `Build`, and
   `Import` if a program can fetch it; seed files under `data/`; a record in
   `data/sources.json`.
3. A handler in `internal/api` in its own file, registered in `registerMore`.
4. A catalog entry with a real `Example` and a `Category`; mark it `Live` if its answer
   depends on the network or the caller, `Private` if its input may be personal. An MCP
   tool if an agent would call it; update the MCP `instructions` in `mcp.go` if the API
   is a new kind of data.
5. Fixture rows in `internal/api/testdata/` (real rows cut from the full data) and tests.
   A test file adds its MCP tool's arguments to `mcpTestCalls` in `init`. Tests never
   touch the network: DNS goes through `fakeDNS`, and the IP database is a fixture built
   in `TestMain`.
6. A line in `tools/smoke-checks.sh` and the README table (with its docs link).
7. Regenerate the skill, plugin and registry entry (`-update`, above) and commit them.
   Mention the API in the skill's `description` (`skill.go`) and the home page if it is a
   headline API. A guide for a common task helps both search and AI answers.
8. Go through the checklist below.

### Retiring an endpoint

`/v1` never breaks without notice, so an endpoint is hidden first and removed at least 60
days later. Ask Dharun which ones and when. To retire one, set `Retired` on its catalog
entry (`retired.go`: notice date, sunset date, what to use instead); everything follows
from that field. The endpoint answers as before with `Deprecation`, `Sunset` and
`Link: rel="sunset"` headers, and leaves the home page, `/docs`, sitemap, `llms.txt`, `/v1`
index, playground, skill, plugin and the MCP tool list (`offeredTools`; the tool still
answers a call, and a tool hides through its `route`). The docs page of an API that goes as
a whole stays, noindex, with a notice; a mixed page lists it at the end. OpenAPI marks it
`deprecated`, and `/retiring` explains. Code that lists APIs for readers uses `listed`; code
that must know every route (privacy, keys, OpenAPI) uses `catalog`. By hand: the group's
title and tagline, README, the texts in the table below, ROADMAP "Being retired", the
changelog. Tools, demos and guides must not use a retired endpoint (a test checks).

Nothing stops by itself on the sunset date. To remove it for good after that: delete the
catalog entry, the route and handler with their tests, the MCP tool and its `mcpTestCalls`
entry, its line in `tools/smoke-checks.sh`, what `templates/privacy.md` says about it, and any
dataset, model or program only it used (the reranker model stays: `/v1/rag` uses it). Move
the ROADMAP row, add a changelog line, and regenerate.

### Keeping every description in step (always, in the same change)

Dharun's rule (2026-10-14): **every time an API is added, removed, renamed or changed**
(new parameter, new field, different data source or limit), everything that describes it
is updated in the same change, never "later". Most of it is generated from the catalog,
but not all. Check each line:

| What | Where | How |
|---|---|---|
| API pages, `/docs`, sitemap, `llms.txt`, `llms-full.txt`, OpenAPI, `/v1` index, Markdown pages | `catalog.go` | Generated; just keep the catalog right |
| Search title and description of the API's page | `seo.go` | By hand, for every API: what people search for, only claims that are true; `TestSEOTexts` checks that it exists and its length |
| Agent Skill, Claude Code plugin (README, version), MCP Registry `server.json` | `skill.go`, `templates/` | `go test ./internal/api -run TestGeneratedFilesAreCurrent -update`, commit the files |
| MCP tool, its test arguments, the server `instructions`, open-world or changing hints | `mcp.go`, the API's file | By hand. Removing an API removes its tool and `mcpTestCalls` entry |
| Skill `description` and `skillDescription`, MCP `registryDescription` | `skill.go`, `site_meta.go` | By hand when a headline API comes or goes (limits: 1024 and 100 characters) |
| Home page lead, FAQ, `siteSummary`, `llms` intro, AI page "Try asking" | `site.go`, `site_pages.go` | By hand when a headline API comes or goes, or a fact in them changes (rate limit, counts) |
| Guides that call the API | `internal/api/guides/` | `TestGuides` fails on a removed or broken address; rewrite or delete the guide |
| Privacy page | `templates/privacy.md` | The `Private` list is generated; by hand if the API sends input to a third party or logs something new |
| About page and README data sources | `data/sources.json`, `README.md` | The about table is generated; the README table and data list by hand |
| README API table and the counts in it | `README.md` | By hand, with the docs link |
| Smoke checks | `tools/smoke-checks.sh` | Add a line for a new API; remove the line for a removed one |
| Roadmap | `ROADMAP.md` | Status, source, refresh, decisions |
| GitHub description and topics | `gh repo edit` | Only when a headline API comes or goes; ask Dharun first, it is public text |

Before committing: `go test ./...` passes (it covers the generated files, the guides, every
documented example and every page), and `claude plugin validate ./plugins/india-api --strict`
passes.

### Deploy

Pull-based: nothing connects in to the server, and GitHub never fetches data.

**Read `INFRA.local.md` before any deploy, server or infrastructure question.** It is
git-ignored and exists only on Dharun's machine: where production runs, what it depends on
from this repo, how to check it, and how to ask for an infrastructure change (ask Dharun,
then write the request in the private homelab repo; infrastructure is never changed from
here). Releases replace only the bundle, so a change under `deploy/` needs the server-side
install to be re-run: that is an infrastructure request too.

1. Every push to `main` runs CI. When it passes, the `publish` job releases it as
   `v1.1.<run number>` with `dharun-api-linux-amd64.tar.gz` (api, apidata, resvg, seed/,
   NOTICES, VERSION), its `.sha256` and `VERSION`, and prunes automatic releases beyond
   15. `NOTICES` is written by `tools/notices.sh`, which stops the build when a linked
   module has no licence file.
2. On the server, `dharun-api-update.timer` (every 2 min) runs
   `deploy/dharun-api-update.sh`: download, verify checksum, switch the
   `/opt/dharun-api/current` symlink, restart, check `/healthz` reports the new version,
   roll back and mark the release failed if not. `internal/deploytest` tests it end to
   end against a fake release server.
3. `dharun-api-refresh.timer` (hourly) runs `apidata refresh` as the service user; each
   dataset decides whether it is due.
4. The workflow `production.yml` (`tools/prod-check.sh`) starts when CI on main has
   finished, so it never holds CI's queue. It waits for the public `/healthz`
   to report the release, then runs `tools/smoke-checks.sh` (the route list shared with
   the smoke test) against the live site. A rollback shows as a failed run. Add a route to
   `smoke-checks.sh` only when the live server answers it the same way as a fresh bundle.

Measured on Linux: the API idles at 34 MB and peaked at 144 MB under a mixed burst over
every kind of endpoint; resvg adds 11 to 75 MB per image while it runs. The file tools
(2026-10-15, API plus the program, pinned to 10 CPUs as on the server): OCR 80 to 170 MB,
image conversion of a 12 MP photo 150 to 210 MB, PDF tools 50 to 100 MB, speech up to
320 MB (3,000 characters of Hindi in 14 s), denoise 145 MB, background removal 1 GB
(5 s). After a large picture the API hands memory back (`debug.FreeOSMemory`) and idles
at about 40 MB again. Limits: `MemoryMax=3G`, `GOMEMLIMIT=384MiB`, container 10 CPUs
and 5 GB (Dharun, 2026-10-15). The refresh job peaks at 200 MB during the weekly IFSC
refresh (`MemoryMax=512M`, separate unit).

## Rules that the code does not show

- **Settled product decisions** (do not reverse as "improvements"): flat `/v1/<resource>`
  URLs, Go, the `{ data, meta }` envelope with `meta.source` on every response, light
  endpoints keyless (free keys raise limits; model endpoints need a key after the notice
  date; 2026-11-11), an interactive site with nothing loaded from other hosts except the
  Umami page counter (2026-11-17), private monitoring, one container (the accounts program runs beside the API in it), servers refresh
  their own data, every push to `main` deploys. Ask before changing any of them.
- **Ask Dharun before deciding product questions.** He wants clarifying questions and to
  make the calls himself.
- **Say where data comes from before building.** For a new dataset, state the source,
  its licence and how it will be refreshed, and get agreement first. Only use data that
  is legal to redistribute.
- **This repository is public; the server is a private homelab.** Container IDs, LAN IP
  addresses, tunnel names and scrape targets belong in the separate private homelab
  repository, never here.
- **Be sensible with memory, but never give up speed for it.** Dharun, 2026-10-14: up to
  512 MB or 1 GB is fine. Keep things that are costly to rebuild (parsed fonts, tokenizer
  vocabularies, database caches); still do bulk work at build time or in the short-lived
  refresh job rather than holding whole datasets in the API's memory. Measure after a
  round and report the numbers.
- **Commits carry no AI attribution trailer.**
- **Licence and contributions** (2026-10-14): code AGPL-3.0-only; code examples, guides,
  skill and plugin MIT-0; data keeps its source's licence. Issues only: outside pull
  requests are not accepted (keeps relicensing possible).
- **The trust pages say nothing about hosting** (no server, home or uptime statements).
  Facts in `/privacy` must stay true: check `logRequest` before changing it.
- **Line endings are LF everywhere** (`.gitattributes`); CRLF breaks the deploy scripts.
