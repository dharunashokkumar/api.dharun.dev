{{define "changelog"}}# Changelog

What changed for the people and programs calling India API, newest first. The code's full history is in the [repository]({{.Repo}}/commits/main).

## January 2027

- **2 January 2027: company answers carry official details.** [/v1/companies]({{.Origin}}/docs/logos) has two new parts. `listing` is what NSE publishes: the listing date, board, series, face value and paid-up value. `registration` is the company's entry in the Ministry of Corporate Affairs' register: CIN, status, incorporation date, authorised and paid-up capital and registered office. What a source does not have is null. The earlier fields are unchanged.
- **2 January 2027: logos understand more symbols.** AAPL.US, ABF.GB, NYSE:WMT, BTCUSDC, mutual fund ISINs, NSE series such as ELECTCAST-W1 and company names now find their [logo]({{.Origin}}/docs/logos), and 196 brands were added.
- **2 January 2027: mandi prices by everyday names, near a pincode, and over time.** [/v1/mandi]({{.Origin}}/docs/mandi) takes several commodities at once and names such as okra, pyaz or thakkali, and gives a whole day as CSV. `/v1/mandi/near` finds the markets around a pincode, and `/v1/mandi/history` the daily price in a state.
- **2 January 2027: gold and silver rates by weight and with GST.** [/v1/bullion]({{.Origin}}/docs/bullion) adds the price of 8 and 10 grams (a kilogram for silver), each with the 3% GST too, and an estimate of when the next rate is due. The history takes `from` and `to`, and comes as CSV.
- **2 January 2027: a whole month of panchang in one request,** and the day's muhurat windows. [/v1/panchang/2026-11]({{.Origin}}/docs/panchang) answers every day of the month. [/v1/muhurat]({{.Origin}}/docs/muhurat) gives choghadiya, hora, Brahma muhurta, Abhijit, Rahu kalam, Varjyam and the other named windows.
- **2 January 2027: some general tools are being retired on 4 March 2027.** JWT decoding, hashes, Markdown conversion, colours, placeholder images, avatars, charts, request bins, agent notes, link previews, the web page reader, the audio and video tools, text moderation and reranking work as before until that day, and then stop. Their answers carry `Deprecation` and `Sunset` headers. See [what is going and what to use instead]({{.Origin}}/retiring).
- **1 January 2027: request log lines are kept for up to 10 years,** to see how use of the API changes over time. What a line holds is the same as before: never an IP address, and never the values sent to the private endpoints. See [privacy]({{.Origin}}/privacy).

## December 2026

- **24 December 2026: a new design for this site.** Every page has a new layout and new type. The addresses, the API and its answers stay as they were.
- **15 December 2026: the model endpoints need a key,** as announced in November. OCR, speech, translation, embeddings and the others listed on [API keys]({{.Origin}}/keys) answer `401 key_required` without a [free key]({{.Origin}}/signup).
- **More company logos found.** A BSE symbol of a company listed on both exchanges (`BSE:TCS`, `TCS.BO`), an ISIN of any of the company's securities (a bond, or a share issued after a split) and an NSE series suffix (`TCS-EQ`, `-BE`, `-SM`) now find the company. Crypto pairs with an exchange (`CRYPTO:BTCUSD`, `BINANCE:BTCUSDT`) find the coin.
- **Satellite passes** take the AMSAT names AO-91 and PO-101.
- **Holidays:** asking for a year whose list is not published yet says so plainly. The bank and market lists are checked weekly, so next year's list arrives within a week of its publication.
- **Rate limits:** a 429 answer now says how many seconds to wait (also in `Retry-After`) and, without a key, where to get a free one. The API and its keys are free; there are no paid plans.
- **Usage badge:** `/v1/badge/requests` shows how many requests this API has served.
- **Discovery:** the MCP server card is also at `/.well-known/mcp.json`. A path without its `/v1` (such as `/ocr`) answers 404 with the right address.

## November 2026

- **Keys required for the model endpoints from 15 December 2026.** From that day, OCR, speech, translation, embeddings, reranking, moderation, Roman typing, background removal, denoise, name detection and the document readers answer 401 without a [free key]({{.Origin}}/signup). Everything else stays keyless.
- **A small LLM, English only** (Qwen 2.5 1.5B on this server, key needed): `/v1/llm/summarise`, `/v1/llm/classify`, `/v1/llm/extract` (JSON that matches your schema), `/v1/llm/rewrite`, and an OpenAI-compatible `/v1/chat/completions` with streaming. 100,000 tokens a day per key.
- **New data:** Census 2011 figures for India, states, districts, sub-districts and towns (`/v1/census`), landline STD codes (`/v1/std-codes`), card BIN lookup (`/v1/bin/{prefix}`), and the Bhagavad Gita, Aathichoodi and Kabir with transliteration (`/v1/classics`).
- **Free API keys.** [Sign up]({{.Origin}}/signup) with just your email address (we mail you a code; no passwords) for a key: {{.KeyLimit}} units a minute per key instead of {{.Limit}} per address, on every endpoint. The model endpoints (OCR, speech to text, text to speech, translation, embeddings, reranking, moderation, Roman typing, background removal, denoise, and name detection in redaction) will need a key after a notice period; until then they answer with an `X-Key-Notice` header. See [API keys]({{.Origin}}/keys).
- **Rate-limit headers** on every charged answer: `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset`.
- **Try it on every API page**, a [playground]({{.Origin}}/play), [free tools]({{.Origin}}/tools), [demos]({{.Origin}}/demos) and [company logo pages]({{.Origin}}/logos).
- **New endpoints:** batch lookups (`POST /v1/batch`), calendar feeds (`/v1/holidays/{year}.ics`), today in India (`/v1/today`), money calculators (`/v1/calc/...`: SIP, lump sum, EMI, GST, income tax, HRA, gratuity, PPF, capital gains, trade charges), avatars (`/v1/avatar/{name}`), placeholder images (`/v1/placeholder/{size}`) and chart images (`/v1/chart`).
- **Logos never fail.** An unknown name answers with an initials tile (status 200, `X-Logo-Known: false`) instead of 404; `fallback=none` keeps the 404. New logo sets for brands, global stocks and crypto, indices, ETFs and commodities; `/v1/logos` falls through to them. Cached logo answers no longer count against the rate limit.

## October 2026

- Labels for attacks and errors in the log and metrics; the panchang's search for the next phase fixed.
- AI models on the server: embeddings, reranking, moderation, name detection, translation between English and 22 Indian languages, Roman typing, speech to text.
- File tools: OCR, image conversion and background removal, PDF tools, text to speech, audio denoise, GST invoices as PDF.
{{end}}
