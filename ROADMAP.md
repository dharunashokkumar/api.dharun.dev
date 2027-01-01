# Roadmap and status

The one place that tracks what `api.dharun.dev` serves, what is being built, what comes
later and what was turned down. Every API lists where its data comes from and how that
data is refreshed. Update this file in the same change that adds or alters an API.

Last updated: 2027-01-02

**Status words:** `Live` released · `Building` in the current round · `Planned` agreed,
later round · `Open` waiting for a decision · `Not building` turned down, with the reason.

## 1. Where things stand

| | |
|---|---|
| Released version | Every push to `main` that passes CI is released as `v1.1.<run>` and installed by the server within two minutes; `/healthz` shows the one running |
| Production | **Live since 2026-10-14** on the homelab (section 11): `v1.1.8` installed by hand, `v1.1.9` the first deploy from a push. the `Production` workflow checks every release on the live site |
| Search and AI round | Live in `v1.1.14` (section 7.1). Its launch (7.2) is on hold until the next rounds are done |
| Round 1 | Built: the platform changes (section 2) and group A (section 4). Left open: three Tamil encodings (4.3) and INR reference rates (section 5) |
| Released 2026-10-14 | Satellite passes, HF propagation, sun and moon, regex tester, traceroute, Cloudflare cache purge after a deploy (section 6), licence notices in the bundle. Tested on Linux, install test included; in `v1.1.6`, with CI's race detector and vulnerability check passing |
| Waiting for Dharun | The code sandbox design (`docs/sandbox-design.md`) and the questions in section 6 |
| Round 2 | Uploads (section 6): **live 2026-10-15 in `v1.1.18`**, after the server got 10 CPUs, 5 GB, 16 GB disk and the packages. Every tool checked on the live site; speech and background removal answer 503 until the first refresh fetches the voices and the model |
| Round 3 | AI models (section 6): **live 2026-10-15**, models published in the `models-2026-10` release; every endpoint checked on the live site |
| Round 4 | Network tools: **live 2026-10-16 in `v1.1.30`** (section 6): whois, TLS check, IPv6 check, HTTP probe, website icons; with the search audit fixes |
| Open, not scheduled | Disposable services and sandboxes (design only so far), the rest of the Cloudflare automation, TLS fingerprint (section 6) |
| Growth plan Parts 2 to 4 | **Built 2026-11-11, committed, not pushed** (Dharun: commit only). Keys and accounts, the interactive site, the Part 4 endpoints (section 6, "Accounts and keys", "Interactive site", "Cheap endpoints"). Accounts need the infrastructure request in `docs/plan/03-accounts-and-keys.md` before they work on the server; until then the account addresses answer 503 and keys are refused as unknown |

## 2. Platform work in round 1

These change how the service is built and deployed. They come before the new APIs because
the new APIs depend on them.

- [x] **Split data from the server.** A release carries the program and a *seed* copy of
      each dataset. On the server, datasets live in their own directory that a deploy
      never overwrites. See section 9.
- [x] **The server refreshes its own data.** `dharun-api-refresh.timer` runs
      `apidata refresh` hourly; each dataset decides whether it is due, is fetched,
      checked and built into a new file. The API picks it up without a restart. No GitHub
      job fetches data. Tried against the real IFSC, NSE and Wikipedia sources.
- [x] **One database file per dataset** instead of one `api.db`.
- [x] **Refresh metrics**: per dataset, which copy is in use, when its source was fetched,
      whether the last refresh worked, when it last worked, record counts.
- [x] **Grafana panels and alerts for those metrics.** The dashboard has a Data row
      (failing refreshes, missing datasets, time since each refresh against its interval,
      age of the data, copy in use); `deploy/monitoring/prometheus-alerts.yml` alerts when
      the API is down, a refresh keeps failing, or a dataset misses three intervals.
- [x] **Deploy on every push to `main`.** CI passes, a release `v1.1.<run>` is published,
      the server installs it within 2 minutes and rolls back if the health check fails.
      Automatic releases beyond the newest 15 are deleted.
- [x] **Text input by POST**, with a size limit (`MAX_BODY_KB`, default 256).
- [x] **Per-route cost and a queue for CPU-heavy routes**, so a burst waits instead of
      using more memory.
- [x] **Install test in CI.** `tools/install-test.sh` runs `deploy/install.sh` inside a
      Debian 13 container with systemd on every push: installer, updater, sandboxed
      service, PNG rendering, the refresh job and the API picking up the new copy.
- [x] Memory measured after the split: API 22 MB idle, 40 MB peak under a burst; refresh
      job 200 MB peak during the IFSC refresh.
- [x] Memory measured again after group A (Linux, release bundle, all datasets): the API
      idles at 34 MB and peaked at 144 MB under a mixed burst over every kind of endpoint,
      24 requests at a time. On top of that, `resvg` uses 11 MB for a preview image and up
      to 75 MB for the largest code image, while it runs.
- [x] Dharun, 2026-10-14: memory up to 512 MB or 1 GB is fine; do not give up speed to
      save it. So parsed fonts are kept (a preview card is shaped in 1 ms, not 13), a
      tokenizer vocabulary stays for half a day after its last use, each database
      connection has a 4 MB cache, and four images render at once. The service limit is
      `MemoryMax=768M` with `GOMEMLIMIT=384MiB`.
- [x] Memory measured after the 2026-10-14 round (Linux, release bundle plus fetched
      satellite and space weather copies): 37 MB idle, 140 MB after the same burst with
      the new endpoints added, 140 MB after a traceroute. A ten-day ISS prediction takes
      66 ms of CPU, a three-round traceroute 4 s of waiting.
- [x] **Licence notices in the release bundle.** Found missing 2026-10-14. The bundle now
      carries `NOTICES`, written at build time by `tools/notices.sh`: the Go standard
      library, every module linked into `api` and `apidata` (the build stops if one has
      no licence file), go-satellite's SGP4 and the Noto fonts (OFL). resvg is shipped
      unchanged as its own program; `NOTICES` names its licence (Apache-2.0 or MIT) and
      points to its releases for the Rust crates inside it. The smoke test checks the file

Already live: single Go binary, read-only SQLite, `{ data, meta }` envelope, per-IP rate
limit, docs site, OpenAPI, `llms.txt`, MCP server, Prometheus metrics, lifetime request
totals, pull-based updater with rollback.

## 3. Live APIs

| API | Endpoint | Data from | Refresh |
|---|---|---|---|
| Company logos | `/v1/logos/{symbol}` | Collected from TradingView; logos are company trademarks | Manual: `tools/scrape_logos.py` |
| Companies | `/v1/companies/{symbol}` | Same collection | Manual: `tools/scrape_logos.py` |
| Company listing facts | `listing` in `/v1/companies` | NSE's lists of securities, main board and Emerge (dataset `listings`, agreed 2027-01-02, issue 6): listing date, board, series, face and paid-up value, market lot. BSE refuses programs, so a company only there has none | Weekly |
| Company register facts | `registration` in `/v1/companies` | Ministry of Corporate Affairs company master data via data.gov.in, GODL (server-only dataset `company-register`, needs `DATA_GOV_IN_KEY`): CIN, status, incorporation date, capital, registered office. Public companies only, matched by name; 5,424 of 5,575 listed companies matched on 2027-01-02. Website, business description and products asked for in issue 6 have no open source and are not added | Monthly |
| Pincodes | `/v1/pincode/{pincode}` | All India Pincode Directory, Department of Posts (data.gov.in), GODL-India | Manual: the portal refuses scripted downloads |
| IFSC and banks | `/v1/ifsc/{code}`, `/v1/banks` | `razorpay/ifsc` releases, compiled from RBI and NPCI lists | Moves to automatic, weekly |
| RTO codes | `/v1/rto/{code}` | Wikipedia, CC BY-SA 4.0 | Moves to automatic, monthly, held back if many rows change at once |
| Holidays | `/v1/holidays/{year}` | RBI holiday matrix; NSE trading holidays; DoPT memoranda | Bank and market move to automatic, weekly (so next year's list arrives within a week of publication). Central government stays typed by hand |
| Number to words | `/v1/words/{number}` | Computed | None |
| Format checks | `/v1/validate/{kind}/{value}` | Computed (GSTIN, PAN, IFSC) | None |
| States | `/v1/states` | Fixed list in the code | With code changes |

Known gaps in live data: state government holidays; Andaman and Nicobar RTO codes; 2027
has only central government holidays so far; Hindi and Tamil number words need a native
review.

### Being retired

Hidden on 2027-01-02, working unchanged until the date, then removed by hand (how: CLAUDE.md,
"Retiring an endpoint"). The traffic is the upper bound over the 28 days before the
decision; the exact last use of each was not recorded here. Public page: `/retiring`.

| API | Endpoints | Useful traffic | Stops | Reason |
|---|---|---|---|---|
| JWT decode | `/v1/jwt/decode` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Hash | `/v1/hash` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Link preview, web page reader and Markdown conversion | `/v1/unfurl`, `/v1/read`, `/v1/markdown` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Colours | `/v1/color/{color}`, `/v1/color/contrast`, `/v1/color/palette` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Avatars, placeholder images and charts | `/v1/avatar/{name}`, `/v1/placeholder/{size}`, `/v1/chart` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Request bins | `/v1/hooks`, `/v1/hook/{id}`, `/v1/hooks/{id}`, `/v1/hooks/{id}/delete` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Agent notes | `/v1/kv`, `/v1/kv/{id}`, `/v1/kv/{id}/{key}`, `/v1/kv/{id}/{key}/delete` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Audio and video tools | `/v1/media/convert`, `/trim`, `/waveform`, `/thumbnail` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Text moderation | `/v1/text/moderate` | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |
| Reranking | `/v1/rerank` (`/v1/rag` keeps using the model) | 12 or fewer successful uses in 28 days | 2027-03-04 | Generic tool, not about India |

## 4. Round 1: group A (lookup and compute)

All of these run inside the existing server. "Memory" is what the API adds while idle.

### 4.1 Built on data already held

| API | Endpoint | How | Status |
|---|---|---|---|
| Working days | `/v1/working-days/...` | Holidays already held, plus Sundays and second/fourth Saturdays for banks. "Is this a working day", "next working day", "add N working days", settlement date T+1. Needs NSE *clearing* holidays too (same NSE source, different list). Only answers for years with holiday data. Maharashtra, Uttar Pradesh, Jammu and Kashmir and Kerala have several RBI offices with their own lists: by default a day off at any of them counts and names those offices; `office=` gives one office's list | Live |
| Market status | `/v1/market/status` | Trading holidays plus exchange hours. Special sessions (Muhurat, budget-day Saturdays) come from the notes in the NSE list | Live |
| Pincodes nearby | `/v1/pincode/near?lat=&lng=` | Coordinates in the pincode file, spatial index in SQLite | Live |

### 4.2 New datasets

| API | Endpoint | Data from, licence | Refresh | Memory | Status |
|---|---|---|---|---|---|
| HSN and SAC codes | `/v1/hsn/{code}`, `/v1/hsn?q=` | `HSN_SAC.xlsx` from the GST portal, about 22,000 codes with descriptions. The nomenclature is statute (Customs Tariff Act, 1975 and GST notification 11/2017), and that is what is credited; the GST Council site asks for permission to reuse its own material, so nothing else is taken from it | Automatic, monthly | Disk only | Live. Codes and descriptions only, no rates |
| Thirukkural | `/v1/thirukkural/{number}`, search, random | 1,330 couplets, public domain, from `tk120404/thirukkural` (Apache-2.0): text, transliteration, and the translations of G.U. Pope (1886) and Drew and Lazarus. Eight couplets with broken characters in that compilation are repaired on import | None; the text does not change | Disk only | Live. The modern commentaries (Mu. Varadarajan, Kalaignar, Solomon Pappaiah) and the Shuddhananda Bharati translation are left out until a release into the public domain is confirmed; Parimelazhagar needs another source |
| Phone numbers | `/v1/phone/{number}` | Format rules from the national numbering plan; mobile series to operator and circle from Wikipedia "Mobile telephone numbering in India" (CC BY-SA) | Manual, yearly | Disk only | Live. Circle and operator are the *original* allocation; number portability means the current operator can differ, and the response says so |
| Constituency | `/v1/constituency?lat=&lng=`, `?pincode=` | DataMeet community maps (CC BY 4.0): assembly constituencies and 2019 parliamentary constituencies | Manual; changes only on delimitation | Disk only | Live. Assembly boundaries pre-date the redrawing in six states, and the response says so. No member names |
| Boundaries | `/v1/geojson/states`, `/districts` | DataMeet (CC BY 4.0) | Manual | Disk only | Not building (section 8) |
| IP lookup | `/v1/ip/{address}`, `/v1/ip` | DB-IP Lite (CC BY 4.0, requires a credit link): country, city and network | Automatic, weekly check; a new file each month. Never in a release: only ever a server's own copy | Files are memory-mapped; about 140 MB on disk | Live |
| Email check | `/v1/email/{address}` | Syntax rules; disposable-domain list from `disposable-email-domains` (CC0); mail-server lookup through public DNS. No mailbox probing | List: automatic, weekly | Small | Live. Treated as private: not logged, not cached |
| DNS check | `/v1/dns/{name}` | Live queries to a fixed set of public resolvers; compares their answers | None | None | Live |
| Airports | `/v1/airports/{code}` | OurAirports (public domain) | Automatic, monthly | Disk only | Live |
| Railway stations | `/v1/stations/{code}`, `/v1/stations?q=` | Wikipedia "List of railway stations in India" (CC BY-SA 4.0), credited. No official list with a clear licence exists | Automatic, monthly, held back if many rows change at once | Disk only | Live. 3,975 stations; the list has gaps and some retired codes, and the documentation says so |

### 4.3 Pure logic, no data source

| API | Endpoint | How | Status |
|---|---|---|---|
| QR and UPI QR | `/v1/qr`, `/v1/upi-qr` | QR encoder in Go; `upi://pay` link built to the NPCI linking format. Generate only, SVG or PNG. UPI IDs are treated as private | Live |
| Barcodes | `/v1/barcode` | `boombuler/barcode` (MIT): Code 128, EAN, Code 39, ITF, Data Matrix, PDF417. Generate only; reading is round 2 because it needs uploads | Live |
| Tamil legacy encodings | `/v1/tamil-font/convert`, `/v1/tamil-font/encodings` | Tables written here from the published standards, not taken from `open-tamil` (its tables are GPL-3.0). TSCII 1.7 follows the IANA-registered chart and Unicode Technical Note 15, and was checked byte for byte against the GNU C library's table | Live for TSCII, both directions. **Open**: TAB, TAM and Bamini. The TamilNet 99 standard pages for TAB and TAM survive in the Wayback Machine, but they show each code only in the TAB-Anna font, and Bamini is defined only by its font; building those tables means reading the glyphs out of the fonts and checking them against a second source. Not shipped until that is done |
| Panchang | `/v1/panchang/{date}?lat=&lng=`, `?pincode=` | Computed from Sun and Moon positions (`go-sampa`, MIT: NREL SPA and Meeus) with true Lahiri ayanamsa as the Swiss Ephemeris defines it: tithi, nakshatra, yoga, karana, weekday, sunrise, sunset, moonrise, Rahu kalam, Tamil and lunar month. Positions agree with NASA JPL Horizons to 2 arc seconds A whole month in one request (`/v1/panchang/YYYY-MM`) counts as 100 units. | Live. Element end times differ from some printed almanacs by a minute or so (and by about seven minutes at a sankranti, where almanacs use a slightly different ayanamsa). Festival dates in a later round |
| Transliteration | `/v1/transliterate` | Rule-based: between nine Indian scripts, to ISO 15919, IAST and plain ASCII, and from ISO 15919 and IAST back to a script. This is not "type English, get Tamil" guessing; that needs a model and is round 3 | Live |
| Fake Indian data | `/v1/fake/{kind}` | Generated: names, addresses with real pincode and city pairs, phone-shaped numbers, PAN and GSTIN that pass format checks. Seeded so results repeat. Every response marked as fake | Live |
| Text chunking | `/v1/text/chunk` | Splits text or Markdown into overlap-aware chunks for retrieval | Live |
| PII redaction | `/v1/text/redact` | Patterns with checksums: Aadhaar (Verhoeff), PAN, GSTIN, cards (Luhn), phone, email, UPI ID, vehicle number, passport, voter ID, IP address. IFSC is not redacted: it names a bank branch, not a person. No name detection; that needs a model and is round 3. Private | Live |
| Token count | `/v1/text/tokens` | OpenAI encodings (`o200k_base`, `cl100k_base`, `p50k_base`), counted by our own byte-pair merger over the published vocabularies (MIT), which holds 8 MB while in use against 22 MB for `tiktoken-go`; tests check it gives the same counts. Loaded on first use, dropped after half a day unused | Live. Claude and Llama tokenizers are not openly licensed for this, so not offered |
| Language detection | `/v1/text/language` | Script detection plus `whatlanggo` (MIT) trigram model; about 80 languages, 12 Indian. Weak on short or Romanised text, and the response carries a confidence value | Live |
| Social preview image | `/v1/og-image` | A 1200x630 card. Text is shaped here with `go-text/typesetting` (BSD) and Noto fonts (OFL 1.1, compiled into the server) for Latin and nine Indian scripts, and drawn as glyph outlines; `resvg` then only fills paths. Text and colours only, no remote images | Live. PNG needs `resvg` (in every release); SVG works anywhere |
| Code image | `/v1/code-image` | `chroma` (MIT) highlighting, drawn the same way. Up to 150 lines of 140 characters | Live. PNGs are drawn at twice the size; only the very largest at single size |

## 5. Data that changes daily

Decided 2026-10-13: the server fetches this itself (section 9).

| API | Data from | Refresh | Status |
|---|---|---|---|
| Mutual fund NAV | `NAVAll.txt` published by AMFI, about 1.5 MB. AMFI's site terms do not allow republishing; built anyway by decision (section 12), credited to AMFI | Automatic, every four hours | Live |
| INR reference rates | FBIL publishes the official rates; RBI republishes them | Automatic, daily on Mumbai working days | **Open**: FBIL's reuse terms are not confirmed. Not built until they are read |

## 6. Later rounds

### Round 2: uploads (group B), live 2026-10-15 in `v1.1.18`

Started 2026-10-14. Dharun's decisions, 2026-10-14:

- **Scope: everything in the group**, the model-based tools (speech, denoise, background
  removal) included rather than moved to round 3.
- **Uploads:** up to 10 MB per file (a PDF merge up to 25 MB in all), sent as the raw
  body or as `multipart/form-data`. No `?url=` fetching: the server does not download
  files strangers name. Files are processed in a temporary directory and deleted when
  the request ends; never stored, never logged (every upload endpoint is Private).
- **Images through libvips** (JPEG, PNG, WebP, AVIF, HEIC, TIFF, GIF), installed with apt.
- **Packaging, mixed:** apt on the server for Tesseract with the Indian language packs,
  libvips, ffmpeg and poppler; the release carries typst, piper, deep-filter and a small
  ONNX helper; model and voice files are fetched by the server once, pinned by checksum,
  like the IP database, and never ship in a release. Their endpoints answer 503 until then.
- **Memory and CPU:** first `MemoryMax=1.5G` and a 3 GB container; then, once speech
  proved too slow on two CPUs (1,000 characters of Hindi took 33 s), Dharun chose
  (2026-10-15) **10 CPUs and 5 GB for the container** and a 3,000-character speech limit.
  The service gets `MemoryMax=3G`: one model job at a time (background removal peaks at
  1 GB) beside one CPU job per CPU (each under 320 MB). Infra request.
- **Voices: all Piper voices for Indian languages**, each with its licence in the response.
  Clear: English LJSpeech and Cori (public domain), Telugu Padmavathi and Venkatesh
  (CC BY 4.0). IIT Madras IndicTTS: Hindi Rohan, Telugu Maya, Malayalam Arjun and Meera;
  the licence was read in full (2026-10-15, archived copy): royalty-free, sub-licensable,
  derived works freely distributable, its copyright notice kept, which each of these
  voices carries in its attribution. Non-commercial (CC BY-NC-SA 4.0), marked as such:
  Hindi Pratham and Priyamvada. Piper has no Tamil, Kannada, Bengali or Gujarati voice.
  **The Marathi voice was dropped**: it was trained with a newer phoneme set than the 2023
  Piper release reads, and Piper stops on it. The newer Piper is Python only (GPL-3.0);
  revisit with round 3's model process.
- **Background removal: IS-Net general use** (Apache-2.0, from `xuebinqin/DIS`).

| API | Endpoint | How | Status |
|---|---|---|---|
| OCR | `POST /v1/ocr` | Tesseract 5.5 (Apache-2.0), English and ten Indian languages; images, and PDFs up to 10 pages a request through poppler at 300 dpi | Live |
| Image info and convert | `POST /v1/image/info`, `/v1/image/convert` | libvips 8.16 (`vips`, LGPL, its own process): resize, fit inside, cover or fill, JPEG, PNG, WebP, AVIF, GIF, TIFF out, HEIC and AVIF in, metadata always stripped; info warns of a GPS position | Live |
| Background removal | `POST /v1/image/remove-background` | IS-Net at 1024 px through ONNX Runtime 1.29 (MIT) in `onnx-run`, a small cgo helper started per job; PNG, WebP or the mask | Live |
| Perceptual hash | `POST /v1/image/hash`, `/v1/image/compare` | Computed here: average, difference and DCT hashes; similar at 10 bits or fewer of 64 | Live |
| Barcode reading | `POST /v1/barcode/read` | `gozxing` (Apache-2.0): every QR code, and Data Matrix, Aztec, EAN, UPC, Code 128/39/93, ITF, Codabar. Not PDF417: gozxing has no reader for it | Live |
| PDF tools | `POST /v1/pdf/info`, `merge`, `pages`, `rotate`, `compress`, `text`, `render` | `pdfcpu` (Apache-2.0) in the server; text and page images by poppler (`pdftotext`, `pdftoppm`). Password-protected PDFs are refused | Live |
| Typst to PDF | `/v1/typst` | Typst 0.15.1 (Apache-2.0), shipped in the release; empty project folder, no packages (a proxy to nowhere), no system fonts, one thread, 20 s, 2 GB address space; the server's Noto fonts | Live |
| GST invoice | `POST /v1/invoice` | JSON in, PDF (or PNG, or the worked-out JSON) out: a Typst template here; CGST and SGST, UTGST in union territories without a legislature, or IGST from the GSTINs or place of supply; HSN summary, round-off, amount in words, UPI QR for the total | Live |
| Text to speech | `/v1/tts`, `/v1/tts/voices` | Piper (MIT, the 2023 release with espeak-ng, GPL-3.0, as its own program); 10 voices; MP3, Ogg Opus or WAV through ffmpeg | Live |
| Audio denoise | `POST /v1/audio/denoise` | DeepFilterNet 0.5.6 (MIT or Apache-2.0, one static program); ffmpeg reads any audio or video in and writes the result; first five minutes | Live |

Also in this round: sample files for every upload endpoint (`/samples/`, made by
`tools/samples/make-samples.sh`), MCP tools for invoices, Typst, speech, OCR and barcode
reading (files as base64), a downloader that gives up on a stalled transfer instead of
after ten minutes (a 179 MB model on a slow line took longer), and the docs, OpenAPI,
skill and plugin describing uploads.

### Round 3: AI models (group C), live 2026-10-15

Dharun's decisions, 2026-10-15:

- **Scope: all four parts**: embeddings and reranking, speech to text, names and
  moderation, translation and IndicXlit. The small general model (0.5B, 4-bit) stays Open:
  no model or licence chosen.
- **Runtime: Go and ONNX, no Python on the server.** `onnx-run serve` keeps a kind's
  models loaded while they are used and is stopped after `TEXT_MODEL_IDLE_MINUTES` (10);
  all such helpers together stay under `TEXT_MODEL_MEMORY_MB` (2048), stopping the idle one
  used longest ago to make room. Tokenizers (SentencePiece Unigram, BPE, WordPiece) are
  written in Go (`internal/subword`) and match the Hugging Face library token for token on
  the test texts. Speech to text is whisper.cpp, built in the release like deep-filter.
- **Models: multilingual.** multilingual-e5-small and bge-reranker-v2-m3; Whisper small,
  5-bit, answering in the request, the first five minutes heard.
- **Moderation: the Apache and MIT trio**: Detoxify multilingual (Unitary), the Hinglish
  classifier of Darel Philip (MIT, built on L3Cube HingRoBERTa, CC BY 4.0, credited) and
  Sean Benhur's Tanglish model. The Tanglish ONNX file on Hugging Face lacks its
  classification layer, so it is exported from the PyTorch weights.
- **Names:** IndicNER for Indian scripts. Dharun chose the XLM-R WikiANN model for English;
  its repository states no licence, so it was dropped and `dslim/bert-base-NER` (MIT) used
  for English instead. Name detection is opt-in (`names=true` on `/v1/text/redact`).
- **Converted files are attached to the GitHub release `models-2026-10`** of this
  repository: IndicXlit (fairseq weights loaded into a PyTorch copy of the network and
  exported), the classifiers quantised to int8, IndicTrans2's int8 ONNX files with their
  weights merged in. `tools/models/convert.py` repeats it from the original weights.
- Hosting the IndicTrans2 and IndicNER weights: the AI4Bharat repositories are gated on
  Hugging Face, so the files come from ungated copies of the same MIT weights
  (hari31416's ONNX export, abbasrazalaghari's IndicNER export), pinned by checksum.

| API | Endpoint | How | Status |
|---|---|---|---|
| Embeddings | `/v1/embed` | multilingual-e5-small, int8 (MIT): 384 numbers per text, query and passage prefixes, mean pooling, unit length; up to 64 texts | Live |
| Reranking | `/v1/rerank` | bge-reranker-v2-m3, uint8 (Apache-2.0), up to 100 documents. The int8 file gave wrong scores on the server's processor (no VNNI: int8 weights with uint8 activations overflow in ONNX Runtime); the uint8 file matches the reference. Embeddings and moderation were checked against the reference on the server and match | Live |
| Speech to text | `POST /v1/stt` | Whisper small q5_1 through whisper.cpp 1.9.4 (MIT), every CPU variant of ggml; JSON with segments, SRT, WebVTT or text; `task=translate` for English | Live |
| Moderation | `/v1/text/moderate` | Three classifiers, scores 0 to 1, `flagged` at a threshold (0.5) | Live |
| Names in redaction | `/v1/text/redact?names=true` | IndicNER (MIT) for Indian scripts, bert-base-NER (MIT) for the rest; people only | Live |
| Translation | `/v1/translate`, `/v1/translate/languages` | IndicTrans2 distilled 200M, int8 (MIT), English to and from 22 languages; Indian to Indian through English; IndicProcessor's steps rewritten in Go (`internal/indictrans`); greedy decoding | Live |
| Roman typing to a script | `/v1/transliterate/suggest` | IndicXlit en-indic v1.0 (MIT), beam search, up to eight guesses a word, 21 languages | Live |

Left for later: beam search for translation (greedy now), the indic-indic IndicTrans2 model
instead of going through English, IndicXlit's word-frequency rescoring, a Tamil Whisper
fine-tune if a licensed one appears.

### Round 4: network tools (group D), live 2026-10-16 in `v1.1.30`

Probe from India, TLS check, IPv6 test, logo for any domain, RDAP. Decided 2026-10-13:
build with guards (no private addresses, fixed ports, strict limits) and accept that
outgoing requests leave from the server's own connection.

Dharun's decisions, 2026-10-16:

- **Scope: all five** (whois through RDAP, TLS check, IPv6 check, HTTP probe, logo for
  any domain). The probe and the domain logo fetch addresses callers name, which round 2
  ruled out for uploads; here they go through one guarded client (`internal/netguard`):
  public resolvers, public addresses only, the checked address dialled (no second lookup),
  every redirect checked again, fixed ports, IPv4 only, short timeouts, byte caps, a user
  agent naming the API, and a limit per target domain across all callers.
- **Domain logo: a re-encoded image**, at most 256 px, drawn again through vips, never an
  SVG passed through, the monogram when a site has no icon.
- **TLS check: port 443 only.**
- **Probe: never returns a body**, so it cannot be used as a proxy; the response says
  "from India" and names no provider.
- **IPv6 check: DNS only.** The server's line has no IPv6, so no IPv6 connection is tried,
  and the response says so. A "does my own connection have IPv6" test is not possible
  behind Cloudflare and is not built.
- **The defects found in the search audit of 2026-10-15 are fixed in the same round**:
  `Vary: Accept` lost on pages, `/docs` showing GET for POST-only routes, `Accept` quality
  values ignored.

| API | Endpoint | How | Status |
|---|---|---|---|
| Whois | `/v1/whois/{query}` | RDAP: IANA's bootstrap registries (dataset `rdap`, CC0, weekly; 1,201 TLDs, 255 networks, 159 AS ranges) name the registry; the registration is fetched from it live, a registry's redirect to another registry followed. Registrar referrals are not followed: the registry's answer has everything kept, and the registrar's adds only contacts that are dropped. Domain, IP network or AS number. Registrant, admin and tech contacts dropped; registrar and abuse contacts kept; an IP network's or AS number's holder named only when the registry marks it an organisation. IP queries are Private. `.in` and `.co.in` work (NIXI); the Indian-script TLDs (`.भारत`) are not in the bootstrap and answer 404. 60 lookups a minute per registry | Built 2026-10-16 |
| TLS check | `/v1/tls/{host}` | `crypto/tls` on port 443: one ordinary handshake, one per version 1.0 to 1.3 (every cipher Go has, weak ones included) and one offering only weak ciphers; the chain as sent, SANs, verification against the system roots, days left, OCSP staple, SCTs; problems as errors and warnings, no grade | Built 2026-10-16 |
| IPv6 check | `/v1/ipv6/{domain}` | AAAA for the name and `www`, for each nameserver and mail server; 6to4, Teredo, NAT64 and private addresses pointed out; `ready` and a list of what is missing | Built 2026-10-16 |
| HTTP probe | `/v1/probe?url=` | GET from India on ports 80 and 443, up to five redirects, 1 to 5 rounds: DNS, connect, TLS, first byte, download and total, status, HTTP version, headers (cookie values hidden, 16 KB), body size and SHA-256 (body read up to 1 MB, never returned), CDN and edge city (Cloudflare, CloudFront, Fastly, Vercel, Netlify, Akamai, Bunny, Azure, Google; city from the airports dataset). Private: the URL may carry a token | Built 2026-10-16 |
| Logo for a domain | `/v1/icon/{domain}` | The site's own icon (link tags, web manifest, `/favicon.ico`), PNG, JPEG, GIF, WebP, BMP or ICO, decoded and drawn again as a square PNG in the server (as the company logos are), 16 to 256 px; SVG icons skipped; the monogram otherwise. Kept in the PNG cache, so a repeat costs 1 request and only a fetch costs 20 | Built 2026-10-16 |

Shared guards (`internal/netguard`, `network.go`): every address public and the checked one dialled (and checked again as the socket connects), the server's own public address refused too (learned from `whoami.cloudflare` every five minutes, so a probe cannot come back in through the home router; checks answer 503 while it is unknown), IPv4 only, a user agent naming the API, 10 checks a minute per target domain across all callers, four checks at once. Tests reach only local test servers with certificates from a test authority. Fuzz tests for the URL reader, the icon decoder and the link reader.

Memory, measured 2026-10-16 in WSL against real sites (API built from this change, seed datasets): 49 MB idle, 64 MB after one of each check (whois for google.in, an IP and an AS number; TLS checks of five hosts including badssl.com's broken ones; IPv6; probes; three icons), 68 MB peak under a burst of 30 TLS checks, probes and icon fetches at once (the rate limit refused the rest, as intended). A whois lookup takes 0.3 to 0.7 s, a TLS check 1 to 3.5 s (six handshakes), a probe of dharun.dev 0.25 s. CI's race detector found the probe's HTTP/2 timing
callbacks writing from two goroutines; fixed with a lock before the first release.

Checked on the live site (`v1.1.30`): whois for google.in, a Jio address and AS55836
(1.5 to 2 s from outside), TLS for dharun.dev and expired.badssl.com, IPv6 for dharun.dev
and irctc.co.in, a probe, icons for wikipedia.org, onlinesbi.sbi, zoho.com and dharun.dev,
the docs pages and the guide. github.com's icon fell back to the tile: its home page is
570 KB and the page limit refused it. Fixed in the next release: the page is read up to
512 KB (icons are in the head), and a home page that cannot be read still leaves
`/favicon.ico` to try.

Screenshot and HTML to PDF were built and then dropped (Dharun, 2026-11-11): they need
Chromium on the server, which is not wanted; Typst covers the PDF need.

Added 2026-10-14. Traceroute was built ahead of the rest of round 4 (Dharun,
2026-10-14); the TLS fingerprint stays Open:

| API | Endpoint | How | Open points |
|---|---|---|---|
| Traceroute from India | `/v1/mtr/{host}` | MTR-style path from the server, showing how Jio, Airtel and others peer: per hop the address, PTR name, network (DB-IP), loss and best, average, worst and spread of round-trip times | **Live in `v1.1.6`.** No raw socket and no `CAP_NET_RAW`: ICMP datagram ("ping") sockets, which systemd and Docker allow every group, with routers' answers read from the error queue (`IP_RECVERR`, as `tracepath` does); Linux only, other systems answer 501. Tried in WSL against 1.1.1.1. Guards: public targets only (a name is resolved through 1.1.1.1, then the address checked), 1 to 10 rounds, 30 hops, two traces at once, 20 against the rate limit, no CPU slot taken. Hops in private or shared space (the homelab's LAN, the ISP's carrier-grade NAT) are returned without their address, so the network the server sits in is not published. The install test checks that the sandboxed service can trace |
| TLS fingerprint | `/v1/tls-fp` | The caller's JA4 TLS fingerprint and HTTP/2 settings, for scraper and bot-detection developers | **Blocked as things stand**: Cloudflare ends the TLS connection at its edge, so the server never sees the caller's handshake. Would need a hostname that bypasses Cloudflare, which exposes the home address |

### More lookup and compute (built 2026-10-14, not released)

From the brainstorm of 2026-10-14. These run inside the existing server like group A.
Dharun, 2026-10-14: build all four. Satellite passes return computed passes only, never
the orbit elements themselves; the regex tester offers RE2 and JavaScript; HF propagation
returns the indices plus a per-band estimate labelled as a rule of thumb.

| API | Endpoint | Data from, licence | Refresh | Notes | Status |
|---|---|---|---|---|---|
| Satellite passes | `/v1/sat-pass?sat=&pincode=` or `?lat=&lng=`, `/v1/satellites`, `/v1/satellites/{id}` (where it is now) | Orbit elements (TLE / GP data) from CelesTrak's `stations` and `amateur` groups, 111 satellites; dataset `satellites`, never in a release | Automatic, every four hours (CelesTrak updates every two and asks for no more than that) | CelesTrak has no redistribution clause; its usage policy only limits how often it is asked (once per two-hour update, stop on any error). The elements come from Space-Track, whose documentation allows redistribution with credit while its user agreement forbids passing on data or analysis; hence passes and positions only, never the elements (a test checks), credited to CelesTrak and USSPACECOM. SGP4 is `joshuaferrara/go-satellite` (BSD-2), copied into `internal/orbit` with its licence, because the original calls `log.Fatal` on a bad element set and truncates the epoch to whole seconds. Checked: positions match Vallado's sgp4 library to under 0.1 m (near-earth, deep space, geostationary); rise, peak and set times match Skyfield within 2 s and peak elevations within 0.05°. 5 ms per day searched; predictions refused when a satellite's elements are over 30 days old | Live in `v1.1.6` |
| HF propagation | `/v1/propagation` | NOAA Space Weather Prediction Center, US government work, public domain: 10.7 cm flux, planetary K-index (A is the mean of a day's eight a values), daily sunspot number, GOES X-ray class and latest flare, NOAA R/S/G scales, solar wind speed. Dataset `space-weather`, never in a release | Automatic, every 50 minutes so the hourly timer never skips it. A failed fetch is retried after one interval, not six hours (applies to any dataset refreshed more often than six-hourly) | Band ratings (80m-40m, 30m-20m, 17m-15m, 12m-10m, day and night) follow written rules from flux, K and X-ray, returned with the answer as `rules` and labelled a rule of thumb (`internal/spaceweather`) | Live in `v1.1.6` |
| Sun and moon | `/v1/sun-moon/{date}?pincode=` or `?lat=&lng=` | Computed with the panchang's code (`go-sampa`) | None | Sunrise, sunset, solar noon, day length, three twilights, moonrise and moonset, phase, illumination, age, the next four principal phases. The date is in the path, as for the panchang. Checked against Skyfield with JPL DE421 for Chennai: sun and twilight within 1 s, phases within 8 s, moonrise and moonset within 70 s | Live in `v1.1.6` |
| Muhurat | `/v1/muhurat/{date}?pincode=` or `?lat=&lng=` | Computed (`internal/panchang`) from sunrise, sunset and the nakshatra | None | Choghadiya, hora and the named windows; conventions in the docs. Checked against 47 Drik Panchang pages of 2026 (Chennai, Delhi, Mumbai): within 71 s. Godhuli's seasonal start is inferred from those times. No marriage dates or horoscopes | Built |
| Regex tester | `/v1/regex` | Computed: `regexp` (RE2) and `regexp2` (MIT, already a dependency) in ECMAScript mode for JavaScript, with a one-second limit | None | Matches with groups and character offsets, replacement, a token by token explanation. Private. regexp2 numbers groups the .NET way and ignores the `s` flag in ECMAScript mode; both are corrected here, and a test checks it. Left: a backreference like `\1` in a pattern mixing named and unnamed groups counts the .NET way, and the response says so | Live in `v1.1.6` |

### Disposable services and sandboxes (Open)

From the brainstorm of 2026-10-14. Disposable code sandboxes are the most asked-for thing
here (AI agent developers need a safe place to run code; E2B, built on Firecracker, is
paid) and also the riskiest thing to give away. **Every one of these is Open**: they would
reopen settled decisions, listed after the table, and need a decision before any work.

| Service | Endpoint | How | Memory | Risk |
|---|---|---|---|---|
| Code sandbox, phase 1 | `/v1/sandbox/run` | Code in, output out. A Firecracker microVM restored from a snapshot (already booted with Python and Node) for each request, then destroyed. Hard limits: 30 s, 1 vCPU, 256 MB, no network | 256 MB per running sandbox, less with shared snapshot pages | High |
| Code sandbox, phase 2 | `/v1/sandbox` | Kept alive up to 5 minutes, file upload, `pip` and `npm` only through a proxy we control | Same | High |
| Code sandbox, phase 3 | | Disposable shell over SSH for learners, only with login and strict quotas | Same | High. SSH cannot pass through the Cloudflare tunnel without `cloudflared` on the user's side or Cloudflare's browser-based SSH |
| Throwaway database | `/v1/db` | One shared Postgres (later Redis); each request gets a new database and user, dropped after an hour. For CI and tests | Almost none per database | Low. Postgres has no per-database size limit, so a watcher must enforce one. **Open**: Postgres is not HTTP, so the tunnel cannot carry it to the public without `cloudflared` on the client; opening a port exposes the home address |
| Request bin | `/v1/hook` | A URL that records every request sent to it, read back through the API (webhook.site charges for API access) | Tiny | Low. What it records is strangers' data: private, short-lived, returned only as JSON, never shown as a page under the domain |
| Throwaway Kubernetes | `/v1/k8s` | A k3s cluster in a microVM for 30 minutes | 512 MB or more each | Medium |
| Try a distribution | `/v1/distro` | Arch, Alpine, Debian or Fedora for 10 minutes, in the browser or over SSH; reuses the sandbox machinery | About 128 MB each | Medium |

**How a sandbox would be hosted.** Firecracker needs KVM. Running it on the Proxmox host
is ruled out (an escape reaches the whole homelab), and inside an LXC the isolation is
weak because the host kernel is shared. The safe layout is a dedicated VM with nested
virtualization on its own isolated network with no access to the LAN or the Proxmox
interface; microVMs run inside it, so an escape from a microVM still lands in a throwaway
VM. Each microVM runs under Firecracker's jailer with cgroup limits. With a 3 GB VM that
is about 8 to 10 sandboxes at once; more requests wait in a queue, as the heavy routes do
now. Network and VM details belong in the homelab repository, not here.

**Rules a sandbox cannot run without** (free public compute is found by miners and
spammers within days):

- No internet by default; at most `pip` and `npm` through an allowlisting proxy we run
- Short lifetime (30 seconds to 5 minutes) and per-VM CPU and memory caps
- Login and a daily quota per user, plus Turnstile (see Cloudflare automation below)
- A log of which user ran which sandbox, for abuse reports
- A kill switch: one command stops every sandbox

**Settled decisions this would reopen:**

| Decision | Why the sandbox conflicts |
|---|---|
| Everything runs in one container | Needs a separate VM with nested virtualization |
| No API keys, rate limit per IP | Needs a login (GitHub) and a quota per user |
| Go | The notes suggested a FastAPI controller; a Go controller (`firecracker-go-sdk`, Apache-2.0) would keep one language |
| Memory up to 512 MB or 1 GB | Needs about 3 GB for the sandbox VM |

E2B's own infrastructure is open source and worth reading before designing this.

**Design written 2026-10-14:** `docs/sandbox-design.md` lays out phase 1 (layout, one run
step by step, limits, login and quota, monitoring, alternatives such as gVisor) and ends
with the seven decisions it needs. Nothing is built until those are made.

### Monitoring for these services (Open)

Dharun, 2026-10-14: services like these need more advanced monitoring, to watch them and
to analyse their use. On top of what the API already reports:

- **Per-sandbox resources**: CPU, memory, run time and exit reason of every microVM; pool
  size, queue length and wait time
- **Abuse signals with alerts**: CPU pinned at the cap for a whole run (mining), blocked
  outbound attempts, the same user or address hitting limits again and again
- **Audit log**: user to sandbox, a hash of the code, limits hit; kept in Loki, never
  public. Retention period to be decided
- **Kill switch and its status**: the dashboard shows whether the service is paused and why

### Cloudflare automation (Open)

Applies to the existing API as well as the services above. Dharun's choice, 2026-10-14:
extend the existing analytics token (section 11) with write permissions rather than
create a second one, knowing it sits in the API's environment file on the server.

- **Turnstile** before a sandbox starts. A Turnstile check needs a browser, so callers
  without one (agents, CLI tools) need another path, such as a GitHub login token.
  Verifying a Turnstile answer uses the widget's own secret, not the API token
- **Cache purge after a deploy**, once the new release passes its health check.
  **Built 2026-10-14:** `dharun-api-update.sh` purges by hostname (PUBLIC_ORIGIN's host
  only, never the whole zone; available on every plan since April 2025) when
  `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ZONE_ID` are in `/etc/dharun-api/env`. The token
  is passed to curl on stdin, not on the command line. A failed purge is logged and
  does not undo the deploy; a failed deploy purges nothing. Tested in
  `internal/deploytest` against a fake Cloudflare. To do on the server: add the
  Zone > Cache Purge permission to the token and put both values in the env file
- **Edge rate limits** for the heavy routes, so bursts stop at Cloudflare
- **Blocking abusers at the edge**, without over-blocking:
  - never block hosting and cloud platforms (Vercel, Netlify, Cloudflare Workers, AWS,
    Google Cloud, Azure, Render, Railway, Fly.io and the like): many apps call the API
    from them and share their outgoing addresses
  - block only after repeated, clear abuse, and let every block expire
  - for sandbox-type services, limit the user and their quota, not the address
- To check first: how many rate-limiting rules and IP lists the zone's plan allows

Related open point: the API's own per-IP allowance has the same problem. Apps on a
hosting platform that share an outgoing address share one allowance.

### Logo and company update (built 2026-10-15)

The set was last collected on 2026-04-29 (3,156 logos, by hand from the browser) and had
missed half a year of IPOs. Dharun, 2026-10-15: add every company listed on NSE, those
listed only on BSE, and REITs and InvITs; keep old tickers working; keep delisted
companies and mark them; give listed companies without a logo the initials tile; keep
the update a script run by hand (the server never fetches from TradingView).

| Part | What | Status |
|---|---|---|
| `tools/scrape_logos.py` | Replaces the browser console script and `scrape_logo_metadata.py`. Reads every NSE and BSE listing from the TradingView scanner (shares, plus closed-end funds named as REITs or InvITs, never ETFs or fixed-maturity plans), skips BSE rows whose ISIN is on NSE unless that BSE row was already held, downloads `s3-symbol-logo.tradingview.com/<logoid>.svg` for new or changed logos (`--recheck` for all), strips TradingView's comment and applies the build's SVG checks. Companies are followed by ISIN, or by issuer code (the first seven characters) when a split or bonus gave the share a new ISIN: a new ticker for a known company is a rename and the old ticker becomes an alias; a company whose ISIN is gone is kept with `listed: false` and the date it was first missed. `--dry-run` reports added, renamed, relisted, delisted and dropped before anything is written | Done |
| Run of 2026-10-15 | 5,599 companies (NSE 3,207, BSE 2,392), 5,575 listed, 5,354 with a logo. 2,443 added, 16 renamed (for example `GUJGASLTD` to `GUJENERGY`, `HEG` to `HEGAM`), 24 delisted (for example `GSPL`, `CIGNITITEC`, `JBCHEPHARM`), 245 listed without a logo on TradingView (often recent IPOs such as `SBIFUNDS`). Every existing company's details refreshed and every logo checked again: about 380 logos had new artwork | Done |
| Dataset `logos`, schema 2 | `svg` and `png` may be empty; `listed`, `delisted_on`; table `logo_aliases` | Done |
| API | Old tickers resolve (after the tickers in use today). A company without a logo gets the monogram without `fallback`, with `X-Logo-Fallback: monogram`. `/v1/companies` adds `listed`, `delistedOn`, `aliases`, `hasLogo`; search leaves delisted companies out unless `delisted=true`; a lookup by ticker, old ticker or ISIN always finds them | Done |

### Logos never fail, three new sets (plan Part 1, `docs/plan/02-logos.md`)

| Part | What | Status |
|---|---|---|
| Never fail | Unknown symbol: monogram, 200, `X-Logo-Fallback: monogram`, `X-Logo-Known: false`, `Cache-Control: public, max-age=86400`. `fallback=none` answers 404; a symbol over 64 characters or with control characters answers 400 `bad_symbol`. Metric result `unknown` | Done (2026-11-11) |
| Missed names | Counted in memory (normalised, at most 24 characters, at most 5,000 names, least-seen dropped first), saved with the totals to `STATE_DIR/missed-logos.json` (mode 600), read with `apidata missed-logos` | Done (2026-11-11) |
| Global stocks `/v1/stock-logos/{symbol}`, search `/v1/stock-logos` | TradingView scanner and logo files (`tools/scrape_world_logos.py`, by hand): every primary share and ADR on NASDAQ, NYSE and NYSE American, the 500 largest on LSE, TSE, HKEX, Xetra and Frankfurt, Euronext, TSX, ASX and SIX. 8,799 stocks, 8,630 with a logo; one file per TradingView logo. Ticker, `EXCHANGE:TICKER`, Yahoo symbol, ISIN or company name | Done (2026-11-11) |
| Crypto, indices, ETFs, commodities `/v1/asset-logos/{symbol}`, search `/v1/asset-logos` | The 500 largest coins (spothq/cryptocurrency-icons, CC0 1.0, licence file checked 2026-11-11, where it has the coin; TradingView otherwise), 26 indices from a fixed list (16 more have no TradingView logo), every NSE ETF and the 300 largest US ETFs, 18 commodity icons drawn here (`data/asset-logos/drawn/`). 1,586 entries, 1,548 with a logo | Done (2026-11-11) |
| Brands Indian apps show `/v1/brand-logos/{name}`, search `/v1/brand-logos` | `data/brand-logos/brands.json` kept by hand (489 brands in 15 categories: payments, fintech, insurers, the mutual fund houses, commerce, travel, food, media, government services and more). Artwork by `tools/fetch_brand_logos.py`: a Wikimedia Commons SVG under a free licence whose title is the brand's name plus "logo" (53), else the site's icon drawn by `/v1/icon` (181), else the monogram (60). Every pick was checked by eye; wrong ones are marked `"commons": false` or `"site_icon": false` | Done (2026-11-11) |
| Fall-through from `/v1/logos` | After the Indian listing: brands, global stocks, assets; every set's exact names before any loose match. `X-Logo-Set` names the set. `exchange=` takes the global exchanges too | Done (2026-11-11) |
| Symbol forms apps send | Country (AAPL.US, ABF.GB), any US exchange for any US listing (NYSE:WMT), other exchange prefixes, NSE series and INAV, crypto pairs in 29 quote currencies, mutual fund ISINs (issuer prefix to fund house from the AMFI list), share classes, company names. A stated market is the only one searched | Done (2027-01-02) |
| Cached answers free | A 304 or a PNG already in the server's cache gives its rate-limit unit back on the logo routes (Dharun, 2026-11-11) | Done (2026-11-11) |
| Cloudflare cache rule for the logo addresses | Infrastructure request, with "count what Cloudflare serves from its cache" | Not now (Dharun, 2026-11-11) |
| Logo pages on the website (`/logos/{SYMBOL}`) | Moved to plan Part 3 (website), after the try-it panel and once Search Console shows the site is indexed | Moved (2026-11-11) |

### Accounts and keys (plan Part 2, `docs/plan/03-accounts-and-keys.md`, built 2026-11-11)

| Part | What | Status |
|---|---|---|
| Account system | `cmd/accounts`: PocketBase v0.39.11 as a Go library (v0.40 needs Go 1.27), localhost only; collections and settings in `internal/accounts` (users with `disabled` and `tier`, `api_keys` with the SHA-256 hash, the hint, revoked; cascade delete). PocketBase's own request log and rate limiter are off | Built |
| Logins | **One-time codes by mail only** (Dharun, 2026-11-11): `/signup` and `/login` are one form; `POST /account/api/code` (browser check, disposable domains, 10 codes per address and 5 new accounts per caller a day) makes the account if needed and has PocketBase mail a 6-digit code, valid once for 10 minutes; `auth-with-otp` logs in and marks the address verified. No passwords anywhere | Built |
| Mail | Amazon SES, ap-south-1 (production access already granted on the account): identity `api.dharun.dev` with Easy DKIM, MAIL FROM `mail.api.dharun.dev`, DMARC `p=quarantine`, sender `no-reply@api.dharun.dev`, IAM user `pve-api-ses` that may only send from `*@api.dharun.dev`, SMTP credentials in the homelab secret store. Set up by a script in the homelab repository (records in Cloudflare) | Done 2026-11-11: DKIM and MAIL FROM verified |
| Google and GitHub login | Moved to a later part (Dharun, 2026-11-11) | Planned |
| Bot check on signup | Self-hosted proof of work in the ALTCHA scheme (`/account/api/challenge`, `assets/pow.js`), nothing from another host (Dharun, 2026-11-11). Also: disposable domains refused, 5 signups per address a day, 3 keys per account, a verified email before a key | Built |
| Keys | `india_live_` + 32 base62 + a 6-character checksum (`internal/apikey`). Sent as `Authorization: Bearer` or `X-API-Key`, never in the query. Other bearer tokens are ignored. The API reads the key table from the accounts database every 15 s, read-only, with one direct lookup for a new key | Built |
| Limits (Dharun, 2026-11-11) | Keyless 600 units a minute per address, as before; 3,000 per key; model routes 500 requests a day per key, one at a time per key; `RateLimit-Limit/Remaining/Reset` on every charged answer, `X-Quota-*` on model routes | Built |
| Key routes | Every model route (Dharun, 2026-11-11): OCR, speech to text, text to speech, translation, embeddings, reranking, background removal, denoise, moderation, Roman typing suggestions, and `names=true` in redaction. Marked `Key` in the catalog: docs, OpenAPI (`security`, `x-key-required`), `/v1`, skill and MCP generated from it | Built |
| Notice period | `KEY_REQUIRED_FROM` (a date). Before it: answered as before with `X-Key-Notice`; from it: 401 `key_required`. **Date set: 15 December 2026** (Dharun, 2026-11-12), the default in `cmd/api`; `none` turns it off. The production check sends `CHECK_API_KEY` (a repository secret Dharun adds) on every route | Built; date 2026-12-15 |
| Site tokens | The tool pages get a signed one-hour token tied to the address (after the same proof of work), allowing 10 model requests a day per address once keys are required (Dharun, 2026-11-11) | Built |
| Log | The key's id on key routes only (Dharun, 2026-11-11); usage per key, day and group in `STATE_DIR/key-usage.json` | Built |
| Pages | `/signup`, `/login`, `/account` (make, rotate, revoke, use, password, log out everywhere, delete), `/keys`, privacy and security pages updated | Built |
| Server side | Second unit, env file, backup of `STATE_DIR/accounts/`, mail service, OAuth apps | Infrastructure request (written in `docs/plan/03-accounts-and-keys.md` section 12) |
| Publishable browser keys | Not now (Dharun, 2026-11-11: start without) | Not now |

### Interactive site (plan Part 3, `docs/plan/04-website.md`, built 2026-11-11)

| Part | What | Status |
|---|---|---|
| Try-it panel | Under every endpoint on every API page, generated from the catalog (`tryit.go`, `assets/try.js`): fields filled from the example, live curl/JavaScript/Python, status, time, limit headers, JSON, images, PDF, audio; buttons that make a 404 or 400 on purpose | Built |
| Playground `/play` | Search, build, extra headers, share through `#`, history in the browser (never private endpoints), five chains, simulate from the documented samples (`/play/samples.json`) with the allowance shown, a sentence for an assistant | Built |
| Tool pages `/tools` | The first ten: GST invoice, UPI QR, IFSC finder, pincode finder, amount in words, bank holidays (with the calendar feed), panchang, image to text, Indian language typing, PDF tools. Each with questions, JSON-LD, and the API it runs on | Built |
| Logo pages `/logos`, `/logos/{SYMBOL}` | One per listed company (Dharun, 2026-11-11), in the sitemap; other spellings redirect to the ticker | Built |
| Demos `/demos` | Market clock, script switcher, logo wall, under the hood | Built (4 of 10) |
| Changelog `/changelog` | By hand in `templates/changelog.md` | Built |
| Search items | SEO titles per page, typed schemas, sitemap dates from documentation edits, Search Console check, more guides, client packages | Open |

### Cheap endpoints (plan Part 4, `docs/plan/05-new-endpoints.md` set A, built 2026-11-11)

| API | Address | Data | Status |
|---|---|---|---|
| Batch lookups | `POST /v1/batch` | Runs the single lookups in memory; up to 1,000, ten cost one unit; Private | Built |
| Calendar feeds | `/v1/holidays/{year}.ics` | The holiday lists | Built |
| Today in India | `/v1/today` | Holidays, working days, market status, sun and panchang | Built |
| Money calculators | `/v1/calc/{sip,lumpsum,emi,gst,income-tax,hra,gratuity,ppf,capital-gains,trade}` | Rules typed from the Finance Acts and circulars (`internal/calc`): income tax for 2025-26 and 2026-27 (the Finance Act 2026 kept the 2025-26 slabs), GST rates from 22 September 2025, capital gains from 23 July 2024, cost inflation index to 2025-26, NSE charges from 1 October 2024, PPF 7.1%. **Yearly review** after each budget, and when the CII for 2026-27 is notified | Built |
| Avatars | `/v1/avatar/{name}` | Pure logic, typeset in ten scripts | Built |
| Placeholders | `/v1/placeholder/{size}` | Pure logic | Built |
| Chart images | `/v1/chart` (GET or JSON POST) | Pure logic | Built |

### The whole idea catalogue (plan Parts 4 to 9, `docs/plan/05` and `06`, branch `growth-catalogue`)

Dharun, 2026-11-11: build everything in the catalogue. Built in batches; each row says its
data and status.

| API | Address | Data | Status |
|---|---|---|---|
| Number formatting | `/v1/format/number/{n}` | Pure logic (`internal/indiafmt`): lakh and crore, short forms, rupees, words, nine scripts' digits | Built |
| Indian date tools | `/v1/dates/{date}`, `/v1/dates/diff` | Pure logic: financial and assessment year, Saka, tabular Hijri, Tamil solar date and Vikram year from the panchang, ages | Built |
| UPI handles | `/v1/upi-handles`, `/v1/upi-handles/{handle}` | Typed from NPCI's list of UPI apps and their partner banks (its page refuses scripts, so by hand; review twice a year) | Built |
| Payment QR text | `/v1/qr/parse` | Pure logic (`internal/payqr`): UPI links and EMVCo strings with the CRC check; Private | Built |
| README badges | `/v1/badge`, `/v1/badge/{market,holiday,requests}`, `/v1/badge/dataset/{name}` | Market status, holidays, requests served (the lifetime counter, rounded down), dataset sources | Built |
| Address reader | `/v1/address/parse` | Rules, checked against the pincode data; Private | Built |
| Company cross-search | `/v1/companies?q=` | Already searched ticker, earlier tickers, ISIN and name | Was built |
| Data format tools | `/v1/convert`, `/v1/diff`, `/v1/sheet/to-json`, `/v1/sheet/from-json` | Pure logic (`internal/devtools`); go-toml (MIT), excelize (BSD-3); Private | Built |
| Developer utilities | `/v1/cron`, `/v1/uuid`, `/v1/uuid/{id}`, `/v1/hash`, `/v1/jwt/decode`, `/v1/user-agent`, `/v1/time` | Pure logic; zone data compiled in (`time/tzdata`) | Built |
| HTML and Markdown | `/v1/markdown` | goldmark one way, our own converter the other | Built |
| Colours | `/v1/color/{color}`, `/v1/color/contrast`, `/v1/color/palette` | Pure logic | Built |
| Image extras | `/v1/image/thumbhash`, `/icons`, `/svg-to-png`, `/watermark` | ThumbHash ported from Evan Wallace's encoder (MIT); resvg | Built |
| PDF extras | `/v1/pdf/watermark`, `/page-numbers`, `/from-images`, `/unlock` | pdfcpu | Built |
| Audio and video | `/v1/media/{convert,trim,waveform,thumbnail}` | ffmpeg; Key | Built |
| Link previews | `/v1/unfurl` | The guarded client, as the probe; Private | Built |
| Web page to Markdown | `/v1/read` | Guarded client, robots.txt (RFC 9309), 10 a minute per site; Key | Built |
| Request bins | `/v1/hooks`, `/v1/hook/{id}` | In memory, a day, last 100 requests; making one is a key route; a public `demo` bin | Built |
| Throwaway databases | `/v1/db`, `/v1/db/{id}/query` | SQLite in a temporary file, 10 MB, a day, ATTACH/VACUUM/PRAGMA refused; a read-only public `demo` | Built |
| Festivals | `/v1/festivals/{year}`, `.ics`; in `/v1/today` | Computed (`internal/festivals`) from the panchang's new moons, sankrantis and tithis at the moment each custom names (sunrise; sunset for Diwali; midday for Ganesh Chaturthi; afternoon for Dussehra; Bhadra for Holika Dahan; the evening nakshatra for Karthigai Deepam); checked against 31 published dates of 2025 and 2026; Islamic dates tabular, marked expected | Built |
| Indic text tools | `/v1/indic/{aksharas,sort,normalise}` | Pure logic; sort by CLDR collation (`x/text/collate`) | Built |
| Braille | `/v1/braille` | Bharati braille cells typed from the standard, other scripts through Devanagari; Grade 1 only; to be checked by a braille reader | Built |
| Keyboard layouts | `/v1/keyboard/convert` | InScript (Hindi) and Tamil99 typed from the standards | Built |
| Helplines | `/v1/helplines` | 24 national numbers typed from the ministries' pages; yearly review | Built |
| Index constituents | `/v1/indices`, `/v1/indices/{id}` | NSE Indices Ltd's constituent CSVs for 31 indices (niftyindices.com), weekly server refresh; no weights; BSE indices not yet (its site needs a session) | Built |
| Mutual fund history and returns | `/v1/mutual-funds/{code}/history`, `/returns` | Server-only dataset `nav-history` from AMFI's NAV history download: ten years of month-end NAVs (filled 6 months per refresh, every 12 hours, so about ten days to fill; AMFI answers slowly) and the last 45 days daily; returns point to point and CAGR, SIP as XIRR | Built |
| Gold, silver and platinum | `/v1/bullion`, `/v1/bullion/history` | Server-only dataset `bullion` from ibjarates.com every 2 hours, every session kept since 2026-11-11; per 8 and 10 grams, with GST, the next expected rate (an estimate), from/to and CSV added 2027-01-02; no city retail rates; high risk (private association), agreed 2026-11-11 | Built |
| RBI rates, INR reference rates | `/v1/rates`, `/v1/fx` | Server-only dataset `rbi-rates`: the "Current Rates" box of rbi.org.in every 3 hours (policy rates, CRR, SLR, FBIL rates, base rate and MCLR ranges, deposit rates, T-bill cut-offs, G-sec yields), history kept; the Sensex figure there is left out (no live share prices) | Built |
| Derivative expiries | `/v1/expiries` | Computed from the exchange rules in force from 1 September 2025 and the market holiday list | Built |
| MICR and SWIFT | `/v1/micr/{code}`, `/v1/swift/{code}` | The IFSC dataset's own columns | Built |
| Sectors and industries | `/v1/sectors` | The company list (logos dataset) | Built |
| Search over your own documents | `/v1/rag`, `/v1/rag/{id}/{documents,query,delete}` | Chunking, embeddings and the reranker run in memory as the caller (their key and quota); collections in memory for a day, 1,000 passages, 100 on the server; a read-only `demo`. **Tested without the models only**: run the suite with MODELS_DIR on Linux | Built |
| Agent notes | `/v1/kv`, `/v1/kv/{id}/{key}` | Saved in `STATE_DIR/agent-notes.json`, 1 MB a store, 30 days after the last write | Built |
| MCP tool sets | `/mcp?tools=`, `find_tool`, `/v1/mcp-tools` | Sets from the tool names: files, money, network, text, dates, places | Built |
| IPC to BNS, CrPC to BNSS, IEA to BSA | `/v1/law/{law}/{section}`, `/v1/law/{law}?q=` | Fixed dataset `law` from BPR&D's correspondence tables (`tools/law/correspondence.py`): only the section correspondence and the Acts' titles, not the tables' copyrighted summaries; 1,284 rows, every section of the three new laws | Built |
| Running code (Part 9) | `/v1/run` | **Later, much later** (Dharun, 2026-11-11): dropped from `main` with its controller and VM scripts. The work stays on branch `round-5` and in commit `749047ef` (the version on API keys, without the browser); the homelab VM requests are marked dropped | Later |
| Hospitals | `/v1/hospitals` | Server-only dataset `hospitals`: the National Hospital Directory of May 2016 from data.gov.in (30,273 rows, a third with a position), monthly check; nodal person's name, phone and email left out; marked old on every answer | Built |
| Villages and LGD codes | `/v1/lgd/{states,districts,subdistricts,villages}`, `/v1/lgd/villages/{code}` | Server-only dataset `lgd`: the Local Government Directory's districts, sub-districts, 720,000 villages and village PIN codes from data.gov.in (same licence and key as mandi), monthly; pages of 10,000 streamed to compressed files so the refresh job stays small | Built |
| Mandi prices | `/v1/mandi`, `/v1/mandi/commodities`, `/v1/mandi/history`, `/v1/mandi/near` | Server-only dataset `mandi`: Agmarknet's daily prices from data.gov.in (Government Open Data License - India), every 3 hours; every price for 30 days and a daily summary by commodity and state for 3 years (2027-01-02); everyday names, several commodities, CSV; markets placed by the pincode directory, checked against the constituency maps; needs `DATA_GOV_IN_KEY` on the server (skipped quietly without it) | Built |
| Air quality | `/v1/air-quality` | Server-only dataset `air-quality`: CPCB's station readings from data.gov.in (same licence), hourly; AQI by CPCB's rule (highest sub-index, three pollutants with PM2.5 or PM10); same key | Built |
| Document reading | `/v1/doc/markdown`, `/doc/tables`, `/doc/invoice`, `/doc/einvoice-qr`, `/doc/receipt`, `/doc/cheque`, `/doc/statement`, `/doc/redact`, `/doc/mask-aadhaar` | No language model (`internal/docai`): pdftotext word positions or Tesseract words; headings from text size, tables from aligned columns, invoice fields by label with GST checks; e-invoice QR decoded only (signature checking dropped, Dharun 2026-11-11: NIC publishes no public key that could be found; the portal's own checker is named instead); Aadhaar masking by Verhoeff-checked digit groups plus the QR code; receipts, cheques (IFSC and MICR looked up in the IFSC data), statements by their header row with every balance checked; redaction with the `/v1/text/redact` rules, a PDF returned as pictures of its pages; Key, Private | Built |
| Census 2011 | `/v1/census/{level}/{code}`, `/v1/census?q=` | Fixed dataset `census`: the Primary Census Abstract of 2011 for India, 35 states, 640 districts, 5,923 sub-districts and 7,933 towns (total, rural, urban; 22 figures; rates worked out), from the Registrar General's Census Digital Library (`apidata import census`, 16 MB workbook kept as a 1.4 MB CSV); villages left out (LGD names them). Agreed 2026-11-12 | Built |
| STD codes | `/v1/std-codes/{code or number}`, `/v1/std-codes?q=` | Fixed dataset `std-codes`: 2,645 SDCAs from DoT's National Numbering Plan 2003, Annex II (`tools/std/parse_nnp.py`; dot.gov.in refuses programs, so the Internet Archive's copy, pinned by checksum). Circles are the 2003 service areas. Agreed 2026-11-12 | Built |
| Card BIN lookup | `/v1/bin/{prefix}` | Server-only dataset `bins`: github.com/venelinkochev/bin-list-data (CC BY 4.0), 374,000 prefixes, pinned to one commit and its checksum, monthly check; more than 8 digits refused; Private. Agreed 2026-11-12 | Built |
| Indian classics | `/v1/classics`, `/v1/classics/{text}/{ref}` | Fixed dataset `classics` from Wikisource (`tools/classics/fetch_classics.py`): Aathichoodi (109 lines), the Bhagavad Gita in Sanskrit (700 verses; speakers left out, the transcription marks them only in places), 284 of Kabir's sakhis (Kabir Granthavali, ed. Shyamsundar Das; only what Wikisource has transcribed); only original lines, no modern glosses; transliteration by `internal/translit`. Bharathiyar not yet (his works on Wikisource are scanned pages). Agreed 2026-11-12 | Built |
| Small LLM (Part 8) | `/v1/llm/{summarise,classify,extract,rewrite}`, `/v1/chat/completions`, `/v1/models` | Qwen2.5-1.5B-Instruct Q4_K_M (Apache-2.0) as server-only model dataset `llm` (Hugging Face, pinned revision and SHA-256), run by llama.cpp's llama-server 0.9.0 (MIT, built in the release, `llama/`) as a model helper on a Unix socket, started on first use, stopped when idle, 2 GB of the text model budget; English only (Dharun, 2026-11-11, after measuring four models); classify and extract forced by JSON schema; chat in OpenAI's own shape with streaming; a key always (`KeyOnly`), 100,000 tokens a day per key (`LLM_TOKENS_PER_DAY`); prompts never logged. Measured 2026-11-12 on the laptop: 1.9 GB, about 30 tokens a second, answers in 0.5 to 2 s | Built |
| IPO calendar, corporate actions, results calendar, FII/DII flows, fuel prices, CPI | | Dropped (Dharun, 2026-11-11): NSE answers programs only through a browser session (not imitated), the oil companies' page is behind a bot check, MOSPI's API does not answer | Dropped |

### Ideas not scheduled yet

From the first brainstorm, kept so they are not lost. None has a source or a decision yet.

| Idea | What it would need |
|---|---|
| Corporate actions (splits, bonus issues, dividends, record dates) | Same: exchange filings are public, redistribution terms are not clear |
| State government holidays | Each state's own notification, typed in by hand like the central list |
| Colleges and universities (AISHE), school boards | Check the AISHE portal's reuse terms |

## 7. Getting it used

Building it is half the work.

### 7.1 Search and AI discoverability (live 2026-10-14 in `v1.1.14`)

Goal: builders and AI assistants find the API, understand it, and can show it is safe to
use. Decisions are in section 12 (2026-10-14). Built in this repository:

| Item | Status |
|---|---|
| Licence: code AGPL-3.0; examples, guides' code, skill and plugin MIT-0; data keeps its sources' licences | Live |
| SECURITY.md, `/.well-known/security.txt` (GitHub private reporting, me@dharun.dev, dharun.dak@gmail.com), CONTRIBUTING.md (issues only, no pull requests), issue forms | Live |
| Site split into pages (redesigned 2026-10-25 and 2026-12-24, see decisions): short landing page, `/docs` directory, one page per API with real sample responses and curl / JavaScript / Python, `/ai`, `/guides`, `/privacy`, `/security`, `/about` | Live |
| Name "India API by dharun.dev" in titles, OpenAPI, MCP (`india-api`, was `india-data`) | Live |
| JSON-LD, share images from our own `/v1/og-image`, sitemap with dates, a Markdown copy of every page, short `llms.txt` plus `llms-full.txt`, robots.txt content signals | Live |
| Guides, first set of eight (pincode autofill, IFSC, GSTIN and PAN, working days, logos, amount in words, UPI QR, redaction before an LLM); every request in them tested | Live |
| Agent Skill `skills/india-api` and Claude Code plugin `plugins/india-api` (marketplace in this repo), generated from the catalog and checked by a test | Live |
| MCP Registry `server.json` (`io.github.dharunashokkumar/india-api`), published from CI; MCP server card at `/mcp/server-card`; `/.well-known/ai-catalog.json` | Live |
| CI: build provenance attestation on each release, OpenSSF Scorecard, Dependabot (monthly, grouped), IndexNow ping when pages change | Live |
| Scorecard round: actions pinned to commits, CodeQL (Go, workflows, Python), Go fuzz tests for the parsers that take caller text, the provenance attached to each release as `.intoto.jsonl`, no checkout of a `workflow_run` commit, `osv-scanner.toml` for an advisory on a package not used; OpenSSF Best Practices passing badge (project 15520) | Live |
| README rework; GitHub description, website link and topics | Live |
| Thirty-second film on the home page (`/film/india-api-3.mp4`) with a moving preview in the README, 2027-01-02: the second film, made from the site in the "Scripts" design (the first, 2026-12-23, showed the old one and its address redirects), rendered again the same day for the 77 APIs left after the retirements. It shows the page text of that day (77 APIs): render it again when that is far off or the design changes, under a new file name, because caches keep a film for days | Built |
| Docs check, 2026-10-15: MCP tools for every API group (QR codes, barcodes, link preview and code images, chunking, embeddings, Tamil encodings, states, image tools, PDF tools, noise removal: 75 tools in all), `/docs.md` and `/guides.md`, sitemap dates for the index pages, smoke checks for chunking, language, banks, zones, OCR, image info and convert, PDF text and the invoice | Live |

Done by Dharun, outside the repository:

- [x] Google Search Console property for `api.dharun.dev` (verified through dharun.dev);
      Bing Webmaster Tools imported from Google. Submit `/sitemap.xml` in both once the
      new site is live
- [x] Turn on GitHub private vulnerability reporting and Dependabot security updates
      (repository settings, Security), 2026-10-14
- [x] Submit `/sitemap.xml` in Search Console and Bing, 2026-10-14

### 7.1a Where requests come from: people, AI assistants, crawlers (live 2026-10-16 in `v1.1.32`)

Dharun, 2026-10-16: see whether requests come from Claude, ChatGPT and other assistants,
from someone who copied an address from the docs or the home page, or from crawlers. Decided:

- Two optional query parameters, the standard ones: `utm_source` says **who** (an agent's
  own name, or `chatgpt.com`, which ChatGPT already adds to links it shows), `utm_medium`
  says **which of our links** (`docs`, `docs-preview`, `docs-md`, `home`, `guide`, `llms`,
  `skill`, `index`; `mcp` is set by the server). No endpoint reads them.
- Our links carry `utm_medium`: the code samples on API pages and the home page (copied
  code keeps it; accepted), the picture an API page shows (`docs-preview`, so page views
  are not counted as use), the Markdown pages, `llms.txt`, `llms-full.txt`, guides, the
  skill and the `/v1` index. `llms.txt`, the skill and the OpenAPI description ask agents
  to add `utm_source=<their name>`.
- Each request gets a **kind** (person, ai-assistant, program, ai-crawler,
  search-crawler, bot, own, unknown) and a **source**: the explicit `utm_source`, else
  the MCP client's `clientInfo.name` (only on `initialize`: the server is stateless),
  else the referring site (chatgpt.com, claude.ai, google, github, ...), else the user
  agent. Rules and tests are in `internal/traffic`. A browser that arrives from an
  assistant's link is a person with that source; an agent that names itself is an
  ai-assistant.
- Crawlers are classified and counted only; what they are served does not change.
- Where: the log line (`kind`, `src`, `medium`; on private routes and unmatched paths
  only names from the fixed list), the metric `api_requests_by_origin_total{kind,source,medium}`
  (fixed lists only, the rest `other`), and `go run ./cmd/traffic` (Cloudflare analytics
  by user agent, 30 days; or `-logs <file>` over the server's own log lines for the full
  breakdown). Cloudflare's analytics on this plan have no query string and no referer.
- Our own checks send the user agent `india-api-check/1`; Uptime Kuma and beacon are known
  by theirs. All count as `own`.
- First numbers (Cloudflare, 30 days to 2026-10-16, 8,406 requests outside `/healthz`):
  browsers 30%, curl 28% (mostly the production checks), MCP and agent directory probes
  14%, node 10%, other bots 9%, ClaudeBot 2%.
- [x] Grafana row "Who sends requests" in `deploy/monitoring/grafana-dashboard.json`: kinds,
      kinds over time, top sources, links followed, and a table of sources from the logs.
- [x] Dashboard copied to Grafana from the homelab, 2026-10-16 (live in `v1.1.32`).

### 7.1b Attacks and errors in Grafana (Building 2026-11-04)

Dharun, 2026-10-16 and 2026-11-04: see in Grafana what attackers try, and every error
the API answers, so faults are found early. **No honeypot and no fake answers**: the
homelab honeynet (2026-10-16 to 10-25) was retired because it caught only bots and
nobody watched it. Attackers keep getting the normal answer (a plain 404 for a probe).
Decided:

- **What reaches the API** (`internal/attack`): each request is labelled with one
  attack type from a fixed list: probes for files and pages the API does not have
  (secrets files, source control, backups, WordPress, admin panels, known exploit
  paths, PHP and other script pages, web shells), injections (path traversal, SQL,
  command, template, script, Log4Shell) and attack tools that name themselves (sqlmap,
  nuclei, ...). Probes are looked for only on paths no route took; injections only on
  requests that failed or reached no route, so a code image of a script or a regex with
  SQL in it is not an attack; Log4Shell and attack tools everywhere.
- **What is stored**: country and network as for every request, never the address
  (Dharun: country + network only). The log line gets `attack`, `attack_in` (path, query,
  header, body, user-agent) and `attack_snippet` (up to 200 characters around the match).
  Bodies are read only for paths no route took (Dharun: unmatched paths only), at most
  4 KB. Private routes log the type only. Credential and address headers are never read.
- **Errors**: `s.fail` records its code; the log line gets `error` and the metric
  `api_errors_total{route,status,code}` counts every error answer.
- **Metric** `api_attack_requests_total{type,in}`.
- **Privacy page** updated in the same change.
- [ ] Homelab (private, requested in `pve/api/requests.md`): a timer on the logs guest
      reads Cloudflare's security events for the whole dharun.dev zone every 5 minutes
      into Loki, with its own read-only token; a Grafana dashboard "Security & errors"
      (attacks reaching the API, blocked at Cloudflare on every site, API abuse, errors
      by route and code); a weekly ntfy digest on Mondays (Dharun: no alerts, one quiet
      summary). The dashboard lives in the homelab because it names the other sites.

### 7.2 Launch: listings and posts (On hold)

**On hold by Dharun's decision, 2026-10-14:** the launch waits until the remaining
roadmap rounds are built, so people arrive at the finished set of APIs. Everything is
written and ready; nothing has been posted. When the rounds are done, refresh the counts
in the texts (APIs, endpoints, tools) and go in this order, one community a day:

- [ ] Day 1, MCP directories: PulseMCP and Glama (both copy the official registry: search
      first, claim the listing), Smithery (publish by URL), mcp.so. A Postman public
      workspace from `/openapi.json` (public-apis needs its Run in Postman link). APIs.guru
- [ ] Day 2, pull requests: `punkpeye/awesome-remote-mcp-servers` (remote servers go there,
      not in awesome-mcp-servers), `public-apis/public-apis` twice (the REST API as
      "India Data" in Open Data, since names may not end in "API"; then the MCP server once
      Glama or Anthropic lists it), `ripienaar/free-for-dev`
- [ ] Day 3, r/developersIndia (check the sidebar for the showcase flair and days)
- [ ] Day 4, Show HN, Tuesday to Thursday evening IST, with the prepared first comment
- [ ] Day 5, LinkedIn, an X thread, the dev.to article
- [ ] Week 2, Anthropic's directory: plugin bundle from `plugins/india-api`, and the MCP
      server as a connector (developer portal, needs a paid claude.ai plan); r/golang (the
      technical post), r/mcp, r/ClaudeAI, a day apart
- [ ] Later, Product Hunt; then answer real questions on Stack Overflow and Reddit, saying
      that you built it

The texts, steps and checklist are in the "India API Launch Kit" page in Dharun's claude.ai
artifacts (private), with a copy at `.cache/launch-kit.html` on his machine (git-ignored).
Prepared for the directories already: the plugin README and content version, read-only
annotations on every MCP tool, `claude plugin validate --strict` passing.

From the first brainstorm, not done yet:

- [ ] List it: `public-apis/public-apis`, free-for.dev, the MCP registries, RapidAPI's free tier
- [ ] Thin client packages on PyPI and npm, which also show up in code search
- [ ] A public status page (Uptime Kuma in its own container)
- [ ] Launch posts with a three-line example: r/developersIndia, r/TamilnaduFoss, Show HN, LinkedIn
- [ ] Answer real questions (Reddit, Stack Overflow) with a working `curl` line
- [ ] Put the tunnel's cache in front: almost every answer carries a long `Cache-Control`,
      so cached answers keep working through a short outage

Already in place for AI tools: `/openapi.json`, `/llms.txt`, the MCP server at `/mcp`.
Never break `/v1`.

## 8. Not building

| Idea | Reason |
|---|---|
| PAN, Aadhaar or vehicle owner lookup | Personal data |
| IRCTC PNR status | The source prohibits scraping |
| GSTIN verification against the GST portal | Captcha-protected government site |
| Live or delayed share prices | Licensed by the exchanges |
| Open web search or scraping | Uses the server's connection to scrape third parties; search engines block it |
| State and district boundary files | Publishing a map of India whose boundary differs from the Survey of India's is an offence; DataMeet already offers the files free |

Turned down on 2026-10-14. The rule behind them: nothing that lets strangers publish
content under `dharun.dev`, or use the server's address as their own, is built. Anything
that only returns data to the caller can be.

| Idea | Reason |
|---|---|
| Temporary email inbox | Throwaway signups under the domain get it blocklisted |
| Dynamic DNS subdomains (`*.dyn.dharun.dev`) | Strangers' pages under the domain; phishing |
| Scheduled URL calls and uptime pings for others | Sends strangers' traffic from the server's address on a timer |
| Hosted mock APIs from uploaded specs | Strangers' content served at a live URL under the domain |
| Tunnels (ngrok-style) | Phishing; the domain gets flagged by Google Safe Browsing and Cloudflare |
| Temporary file sharing | Malware hosting |
| Free VPN or proxy | Abuse traffic from the server's address |
| Public speed test server | Uses up the home connection |

## 9. How data reaches the server

Decided 2026-10-13: GitHub carries the program, the server keeps its own data fresh.

```text
repository data/            seed copies, as fresh as the last manual import
        |  built into every release
        v
server:  release/seed/<dataset>.db      replaced on every deploy
         data/<dataset>.db              written only by the refresh job, never by a deploy
```

- The API checks both directories every 15 seconds and serves, per dataset, the copy
  whose source was fetched more recently. A file built for different tables is ignored.
- The refresh job is a separate short-lived process, so the memory it needs to parse and
  build is released when it exits. It never touches the copy in use: it builds a new file,
  checks it, then renames it into place.
- A refresh is rejected, and the previous copy kept, when the source is unreachable, the
  format changed, or the record count moved more than the dataset's allowed margin.
- When a deploy changes a dataset's table layout, the server's copy no longer matches. The
  API serves the seed, and the next refresh run (within the hour) rebuilds the server's
  copy whether or not it is due.

| Dataset | Fetched from | How often | Fetched by |
|---|---|---|---|
| IFSC | GitHub release of `razorpay/ifsc` | Weekly | Server |
| RTO codes | Wikipedia API | Monthly | Server |
| Bank holidays | rbi.org.in holiday matrix | Weekly, and next year's list from December | Server |
| Market and clearing holidays | nseindia.com | Weekly | Server |
| HSN and SAC | GST portal file | Monthly | Server |
| IP database | download.db-ip.com | Checked weekly, new each month | Server (never in a release) |
| Mutual fund NAV | AMFI `NAVAll.txt` | Every four hours | Server |
| Airports | OurAirports | Monthly | Server |
| Railway stations | Wikipedia API | Monthly | Server |
| Disposable email domains | GitHub | Weekly | Server |
| Satellite orbit elements | celestrak.org GP data, `stations` and `amateur` groups | Every four hours | Server (never in a release) |
| Space weather | services.swpc.noaa.gov | Every 50 minutes; a failure is retried after one interval | Server (never in a release) |
| Pincodes | data.gov.in file saved by hand | When Dharun runs it | Repository seed |
| Central government holidays | DoPT memorandum, typed in | Yearly, around July | Repository seed |
| Logos and company details | TradingView scanner and logo files, `tools/scrape_logos.py` | When Dharun runs it (last 2026-10-15) | Repository seed |
| Thirukkural, phone series, constituencies | See section 4 | Rarely | Repository seed |

## 10. Questions settled on 2026-10-13

1. Seed against server copy: **the newer one wins**, compared by when its source was fetched.
2. Thirukkural: **public domain plus confirmed releases.** Couplets, transliteration and
   the 19th-century English translations now. The Mu. Varadarajan and Kalaignar
   commentaries only once a Tamil Nadu government order releasing them is found;
   Parimelazhagar once a clean source is found. Solomon Pappaiah's commentary and the
   Shuddhananda Bharati translation are not served.
3. HSN: **codes and descriptions only**, no GST rates.
4. Constituency: **constituency only** (name, number, state, reserved category), no
   member names.
5. Boundaries (GeoJSON): **not built.** The constituency lookup uses boundaries
   internally without publishing a map.
6. Panchang: **elements and timings first**; festival dates in a later round.
7. Extras in round 1: **mutual fund NAV, airport codes, railway station codes.**
8. Memory cap: **measured per round and reported**; Dharun sets the limit.

## 11. First production deploy

Live since 2026-10-14 (set up from the private homelab repository). Steps:

- [x] Create the container: Debian 13, unprivileged, with `nesting=1` (the service's
      systemd sandboxing needs its own mount namespaces), 2 GB of memory (the API's
      `MemoryMax` is 768 MB, the refresh job's 512 MB), a few GB of disk for the datasets
- [x] Run `deploy/install.sh`. In an unprivileged container it opens ICMP sockets to the
      service's group (`/etc/sysctl.d/60-dharun-api.conf`), which the traceroute needs;
      the install test runs it that way
- [x] Put in `/etc/dharun-api/env`: `CLOUDFLARE_API_TOKEN` (with Zone > Cache Purge
      added to it) and `CLOUDFLARE_ZONE_ID`, for the purge after each deploy
- [x] Wait for the first refresh run (the timer starts it within minutes of install):
      the IP database, satellites and space weather have no seed, and their endpoints
      answer 503 until then. `apidata status` shows each copy
- [x] Try `/v1/mtr/1.1.1.1` from outside: hops on the LAN and the ISP's shared address
      range come back without their address
- [x] Tunnel route for `api.dharun.dev` to the service port
- [x] Prometheus scrape job, alert rules and Grafana dashboard from `deploy/monitoring/`
- [x] **Where requests come from, and unique visitors** (2026-10-15). Each request's
      address is looked up in the IP database (Cloudflare's country header when it has no
      answer) and then dropped. Metrics: requests by country and, for India, by state;
      unique visitors per day, per month and per country and day (India time), counted
      with HyperLogLog sketches over addresses hashed with a key replaced each period.
      The sketches and current keys are kept in `STATE_DIR/visitors.json` (mode 600) so a
      deploy does not reset the count. The request log gains country, region, city with
      its coordinates, AS number and network; Grafana reads cities and networks from Loki.
      New "Visitors and where they come from" row on the dashboard; `/privacy` and the FAQ
      say what is logged and counted. Dashboard install: request in the homelab.
- [ ] **Count what Cloudflare serves from its cache.** The server only sees requests that
      reach it, so once a Cache Rule is added the dashboard undercounts. Asked for on
      2026-10-14: show the full picture in Grafana. Plan: the API asks Cloudflare's
      analytics API once a minute for requests to `api.dharun.dev` by cache status and
      publishes them on its own metrics port, then the dashboard gets panels for requests
      at the edge, cached against passed to the server, and the hit ratio. No extra
      container. Dharun made a separate read-only token for this (Zone, Analytics, Read)
      and put it with the zone ID in `.cache/cloudflare.env`, which git ignores; on the
      server both go in `/etc/dharun-api/env`. To check first: whether the plan allows
      statistics per hostname and cache status. Not started. Without a Cache Rule
      nothing is cached and the numbers already match.
- [x] Ship logs; add an uptime monitor on `/healthz`
- [x] Firewall: service port from the tunnel only, metrics port from Prometheus only
- [x] Check the first automatic refresh run and the first push-triggered deploy (first
      refresh run 2026-10-14: IP database, NAV, satellites and space weather fetched;
      first push deploy 1.1.8 to 1.1.9 the same day, checked live by CI)
- [x] CI waits for each release to be live on the public site and checks it there
      (`Production` workflow, added 2026-10-14)

## 12. Decisions

| Date | Decision |
|---|---|
| 2026-10-13 | Name `api.dharun.dev`; flat `/v1/<resource>` URLs; Go; `{ data, meta }` envelope |
| 2026-10-13 | No API keys, rate limit per IP; documentation-only website; private monitoring |
| 2026-10-13 | RTO codes from Wikipedia, attributed, shared under CC BY-SA |
| 2026-10-13 | Everything runs in one container |
| 2026-10-13 | Memory is kept low; CPU may be used freely; features are not dropped to save memory |
| 2026-10-14 | Memory up to 512 MB or 1 GB is acceptable; speed is not given up to save memory. Replaces "memory is kept low" where the two conflict |
| 2026-10-13 | The server fetches and refreshes its own data. Replaces the earlier "manual updates only" |
| 2026-10-13 | A push deploys the program; it does not overwrite data the server has refreshed |
| 2026-10-13 | Group A is built first, in one round; later groups each get their own session |
| 2026-10-13 | Network tools (group D) will be built with guards; outgoing-address exposure accepted |
| 2026-10-13 | Seed against server copy: the newer one wins |
| 2026-10-13 | Every push to `main` that passes CI is released and deployed |
| 2026-10-13 | Thirukkural public-domain plus confirmed; HSN without rates; constituency without members; no boundary files; panchang elements first |
| 2026-10-13 | Round 1 extras: mutual fund NAV, airports, railway stations (once a source is found) |
| 2026-10-13 | Tamil legacy encodings: tables are written here from the published standards; `open-tamil`'s GPL-3.0 tables are not used |
| 2026-10-13 | Mutual fund NAV is built although AMFI's site terms do not allow republishing |
| 2026-10-13 | HSN is credited to the statute (Customs Tariff Act, GST notification 11/2017), codes and descriptions only |
| 2026-10-13 | Railway stations come from Wikipedia, attributed, since no official list has a clear licence |
| 2026-10-13 | No Aadhaar format check endpoint (redaction still recognises Aadhaar numbers) |
| 2026-10-14 | Fonts for generated images (Noto, OFL 1.1) are committed and compiled into the server |
| 2026-10-14 | Brainstorm of new ideas recorded: lookup and compute ideas Open; traceroute and TLS fingerprint join round 4, a small LLM joins round 3; sandboxes and disposable services Open, with the decisions they would reopen listed |
| 2026-10-14 | Security first. Temporary inbox, dynamic DNS, URL pinger, hosted mocks, tunnels, file sharing, VPN and speed test are not built |
| 2026-10-14 | Sandbox-type services get their own monitoring: resources, abuse alerts, audit log, kill switch |
| 2026-10-14 | The Cloudflare analytics token is extended with write permissions (Turnstile, cache purge, edge rate limits, edge blocking). Blocking must not over-block and never targets hosting platforms such as Vercel |
| 2026-10-14 | Built now: satellite passes, HF propagation, sun and moon, regex tester, traceroute (ahead of round 4), cache purge after a deploy; a design write-up for the sandbox |
| 2026-10-14 | Satellite passes publish computed results only, never the orbit elements, credited to CelesTrak and USSPACECOM |
| 2026-10-14 | Regex tester: RE2 and JavaScript. HF propagation: NOAA's indices plus a per-band rule of thumb, labelled as one |
| 2026-10-14 | Licence: code AGPL-3.0; code examples, guides' code, the skill and the plugin MIT-0. Contributions by issue only, no outside pull requests |
| 2026-10-14 | Name "India API by dharun.dev"; MCP server and skill `india-api` |
| 2026-10-14 | Website stays on api.dharun.dev, split into pages; plain white minimal design; guides live under `/guides`. The trust pages say nothing about hosting |
| 2026-10-14 | AI packaging: Agent Skill, Claude Code plugin (both in this repository), MCP Registry entry, install links. Every API change updates them in the same change |
| 2026-10-14 | Trust signals: security policy and security.txt, privacy page, release provenance, OpenSSF Scorecard, Dependabot monthly |
| 2026-10-14 | The launch (listings, pull requests, posts) waits until the remaining roadmap rounds are built |
| 2026-10-14 | Every API change updates every description of it in the same change: checklist in CLAUDE.md, "Keeping every description in step" |
| 2026-10-14 | Round 2 (uploads) builds every tool, model-based ones included: 10 MB uploads, body or multipart, no URL fetching, nothing stored or logged; libvips for images; apt packages plus programs in the release plus server-fetched models; all Piper voices for Indian languages, licence named per voice; IS-Net for background removal |
| 2026-10-15 | Logos: every NSE company plus BSE-only companies, REITs and InvITs; old tickers stay as aliases; delisted companies kept and marked, hidden from search unless asked; companies without a logo get the monogram; updates stay a script run by hand |
| 2026-10-15 | The API container gets 10 CPUs and 5 GB (the host has cores to spare), the service `MemoryMax=3G`; speech keeps a 3,000-character limit. Give more hardware before cutting a feature |
| 2026-10-15 | The GPL source of the espeak-ng inside Piper is attached to every release (`espeak-ng-source.tar.gz`) rather than offered on request |
| 2026-10-15 | Raise the OpenSSF Scorecard with the fixes that keep push-to-main deploys: no pull request reviews or branch rules that require them |
| 2026-10-15 | Infrastructure first, then the round 2 push: the release waits until the server has the packages, memory and disk |
| 2026-10-15 | Monitoring shows where requests come from (country, Indian state, city, network) and unique visitors per day, month and country per day. Addresses are still never written; the visitor sketches and their period keys are saved so deploys do not reset the counts |
| 2026-10-16 | Round 4 builds all five network tools through one guarded client; the domain logo is a re-drawn PNG, never the site's file, never SVG; the TLS check uses port 443 only; the probe returns no body and names no provider; the IPv6 check is DNS only. The search audit's defects are fixed in the same round |
| 2026-10-25 | Full redesign of every page (Hallmark, Cobalt theme): cool near-white paper, hairlines, code and real answers on graphite, one cobalt accent; Familjen Grotesk, IBM Plex Sans and JetBrains Mono served from the binary (`internal/api/webfonts`, OFL), so still nothing loaded from other hosts. Replaces the plain white, system-font design |
| 2026-11-10 | Growth plan in `docs/plan/` (12 decisions, listed in its README). The audience stays wide; the site gets try-it panels, a playground and free tool pages (replaces "documentation-only website" once Part 3 is built); free accounts and keys on PocketBase (replaces "no API keys" once Part 2 is built; light endpoints stay keyless); openly published data may be used case by case, credited, each source still agreed first |
| 2026-11-10 | Logos never fail: an unknown symbol answers the monogram with status 200, `X-Logo-Known: false` and a one-day cache; `fallback=none` keeps the 404. Unknown names are counted (normalised name only) in `STATE_DIR/missed-logos.json`, read with `apidata missed-logos` |
| 2026-11-11 | Logos grow in three sets at `/v1/brand-logos`, `/v1/stock-logos`, `/v1/asset-logos`; `/v1/logos` falls through to them in a fixed order (NSE and BSE, old tickers, brands, global stocks, assets) with `X-Logo-Set`. Brand artwork from press kits, Wikimedia Commons where the licence allows, else the site's own icon; each file's origin recorded. Global stocks start with the US and the major markets (LSE, Tokyo, Hong Kong, Frankfurt and similar) |
| 2026-11-11 | Cached logo answers (304, PNG cache hit) do not count against the rate limit. No Cloudflare cache rule for now. Logo pages move to Part 3 |
| 2026-11-11 | Part 2: any SMTP service, set in the environment; the self-hosted ALTCHA-style proof of work, not Turnstile; keyless 600 units a minute per address, 3,000 per key, 500 model requests a day per key, 30 days' notice; no publishable browser keys yet; the key's id in the log on key routes only; every model route moves behind the key. Replaces "No API keys" (2026-10-13): light endpoints stay keyless |
| 2026-11-11 | Accounts log in and sign up only with a code mailed by Amazon SES from `no-reply@api.dharun.dev`; no passwords; Google and GitHub logins move to a later part. Replaces "any SMTP service" and the password and OAuth logins of the same day |
| 2026-11-11 | Part 3: the site gives tool page visitors a short-lived token with a small daily allowance for model tools; company logo pages are built now. Replaces "documentation-only website" (2026-10-13) |
| 2026-11-11 | Part 4: all the money calculators, income tax included, with a yearly review of the rules |
| 2026-12-24 | Full redesign of every page, "Scripts", picked by Dharun from six working demos: a home page that sets a rupee amount in huge Tamil, Hindi and English type, one flat colour field per page (pink, citron, ink) and ink on white below it; Anek and Red Hat Mono from the binary (OFL). Replaces the cobalt design of 2026-10-25 |
| 2027-01-01 | The API's own request log lines and metrics are kept for 10 years (were 30 and 90 days), to see how use changes over time. What a line holds is unchanged; `/privacy`, `/keys` and the changelog say so |
| 2027-01-02 | Little-used generic endpoints are retired (section 3, "Being retired"): hidden from every list, page and tool list at once, 60 days' notice with `Deprecation` and `Sunset` headers, removed after 2027-03-04. An endpoint always gets that notice: `/v1` never breaks without it |
| 2027-01-02 | No copies of answers at Cloudflare, not even for outages: Dharun wants every request to reach the server while it is up, and a test showed Cloudflare merges simultaneous requests for one address into one check (2 to 5 of 50 got through). Copies did work as a fallback with the server stopped |
| 2027-01-02 | A country or exchange in a logo symbol limits the answer to that market; a market we do not hold is a miss, never a namesake. Brands include global names Indian apps show |
