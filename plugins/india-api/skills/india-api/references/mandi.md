# Mandi prices API

> Today's wholesale prices of vegetables, fruit, grain and pulses in India's markets, from Agmarknet.

The prices that agricultural markets (mandis) report to Agmarknet each day: minimum, maximum and modal price in rupees a quintal, by market, commodity, variety and grade. Commodities are found by Agmarknet's names or by everyday words in English, Hindi and Tamil (bhindi, okra, pyaz, vengayam, தக்காளி). From data.gov.in, checked every three hours: every price for the last 30 days, a daily summary by state for three years, a whole day as CSV, and the markets nearest a pincode.

Base URL `https://api.dharun.dev`. No API key needed for most endpoints; a free key (https://api.dharun.dev/keys) raises the limits, and the endpoints marked below need one. Answers are JSON, `{ "data": ..., "meta": { ... } }`, and errors are `{ "error": { "code", "message" } }` with a matching HTTP status. Rate limit: 600 units a minute per address without a key, 3000 per key; the `RateLimit-*` headers say what is left.

## Prices by commodity, state, district or market

`GET /v1/mandi`

The latest day's prices unless date is given, 100 rows unless limit says otherwise. meta.matched says which commodity each name was taken for, with close names for one that is not known. With format=csv the whole day comes as a file, without the limit of 1,000 rows (each thousand rows counts as one request).

Parameters:

- `commodity` (query): As Agmarknet names it (Tomato, Onion, Paddy(Common) ..., see /v1/mandi/commodities) or an everyday word: bhindi, pyaz, aloo, vengayam, टमाटर, தக்காளி. Up to 50, repeated or with commas between them.
- `state` (query): Such as Tamil Nadu, or its code, TN.
- `district` (query): Such as Dharmapuri.
- `market` (query): Part of a market's name.
- `date` (query): YYYY-MM-DD, within the last 30 days. Default the latest.
- `limit` (query): 1 to 1000. Default 100, 1000 for several commodities, every row for CSV.
- `format` (query): csv gives a file of the day, filtered or whole. Default json. One of: json, csv.

Example: https://api.dharun.dev/v1/mandi?commodity=Tomato&state=Tamil%20Nadu&utm_medium=skill

## A commodity's prices day by day

`GET /v1/mandi/history`

One row a day, in a state or in all of India: how many markets reported the commodity, the lowest and highest price, and the average of the markets' modal prices. Kept for three years; the record starts in December 2026.

Parameters:

- `commodity` (query, required): One commodity, by Agmarknet's name or an everyday word.
- `state` (query): Such as Tamil Nadu, or TN. Default all of India.
- `days` (query): 1 to 1095, back from the latest day. Default 30.

Example: https://api.dharun.dev/v1/mandi/history?commodity=Tomato&state=Tamil%20Nadu&days=30&utm_medium=skill

## Markets near a pincode

`GET /v1/mandi/near`

The nearest markets that reported in the last seven days, each with its latest prices: of the commodities asked for, or of everything it sold. Agmarknet gives no positions, so place says how good the distance is: town (the post office of the market's town) or district (only the middle of the district).

Parameters:

- `pincode` (query): Six digits.
- `lat` (query): Latitude, if no pincode.
- `lng` (query): Longitude, if no pincode.
- `commodity` (query): Only markets that sold it. Names as above, one or several.
- `limit` (query): 1 to 50 markets. Default 10.

Example: https://api.dharun.dev/v1/mandi/near?pincode=637001&commodity=Tomato&utm_medium=skill

## What was reported on the latest day

`GET /v1/mandi/commodities`

Each commodity with how many markets reported it and the range of their modal prices.

Parameters:

- `state` (query): Only this state's markets.

Example: https://api.dharun.dev/v1/mandi/commodities?state=Karnataka&utm_medium=skill
