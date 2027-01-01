# Gold and silver rates API

> Today's gold (24K, 22K, 18K...), silver and platinum rates from IBJA, and their history.

The India Bullion and Jewellers Association's benchmark rates, published each working day in two sessions, checked every two hours. Before GST and making charges. Gold and platinum per 10 grams, silver per kilogram, with the price per gram, per 8 and 10 grams or per kilogram, and the same with 3% GST. Every rate since November 2026 is kept.

Base URL `https://api.dharun.dev`. No API key needed for most endpoints; a free key (https://api.dharun.dev/keys) raises the limits, and the endpoints marked below need one. Answers are JSON, `{ "data": ..., "meta": { ... } }`, and errors are `{ "error": { "code", "message" } }` with a matching HTTP status. Rate limit: 600 units a minute per address without a key, 3000 per key; the `RateLimit-*` headers say what is left.

## Today's rates

`GET /v1/bullion`

The last session's rate of every metal and purity, with its change from the session before. lastChecked is when this server last read IBJA's page; next says which session comes next and when to expect it here (an estimate), so a program need not ask before expectedAt.

Example: https://api.dharun.dev/v1/bullion?utm_medium=skill

## Rates over time

`GET /v1/bullion/history`

Both sessions of each day, for the last days or for a range of dates. The record starts on 2026-11-11 and nothing is dropped from it.

Parameters:

- `metal` (query): Default gold. One of: gold, silver, platinum.
- `purity` (query): Default 999. One of: 999, 995, 916, 750, 585.
- `days` (query): 1 to 3650. Default 30. Not used with from.
- `from` (query): YYYY-MM-DD: the first day.
- `to` (query): YYYY-MM-DD: the last day. Default the latest.
- `format` (query): Default json. One of: json, csv.

Example: https://api.dharun.dev/v1/bullion/history?metal=gold&purity=916&days=30&utm_medium=skill
