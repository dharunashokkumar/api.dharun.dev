# Company logos API

> Logos and details for companies listed on NSE and BSE.

Put a ticker in the URL and get the logo back as SVG or PNG. Every company listed on NSE, those listed only on BSE, and REITs and InvITs; a symbol that is not an Indian listing falls through to the brand, global stock and asset logo sets. A symbol can be a ticker (TCS), an exchange-qualified ticker (NSE:TCS, NSE_TCS), a Yahoo Finance symbol (TCS.NS, AAIL.BO), an ISIN (any security of the company, such as a bond or a share issued after a split, finds its logo), or the old ticker of a renamed company. Forms that brokers and charting tools write work too: an NSE series after the ticker (ELECTCAST-W1, NIFTYBEES-EQ), a country (AAPL.US, ABF.GB), an exchange (NYSE:WMT), a crypto pair (BTCUSDC), a mutual fund ISIN, or the company's name. A bare ticker prefers NSE; a company listed on both exchanges is kept once, so BSE:TCS and TCS.BO find it too. Delisted companies are kept and marked.

Base URL `https://api.dharun.dev`. No API key needed for most endpoints; a free key (https://api.dharun.dev/keys) raises the limits, and the endpoints marked below need one. Answers are JSON, `{ "data": ..., "meta": { ... } }`, and errors are `{ "error": { "code", "message" } }` with a matching HTTP status. Rate limit: 600 units a minute per address without a key, 3000 per key; the `RateLimit-*` headers say what is left.

## Logo image for a listed company

`GET /v1/logos/{symbol}`

Returns the image itself, ready for an <img> tag. A listed company without a published logo gets an initials tile, marked with the X-Logo-Fallback: monogram header. An unknown symbol also gets the tile, with status 200, the headers X-Logo-Fallback: monogram and X-Logo-Known: false, and a one-day cache lifetime, so a logo added later shows up soon; fallback=none answers 404 instead. A symbol that is not an Indian listing is looked up in the brand, global stock and asset logo sets, in that order, and X-Logo-Set says which answered (india, brand, stock or asset). A country after the ticker (US, GB or UK, JP, HK, DE, FR, CA, AU, CH, IN) or an exchange before it limits the answer to that market: ABF.GB is the London company or an unknown symbol, never a namesake elsewhere. Any US exchange finds any US listing, so NYSE:WMT works although Walmart moved to NASDAQ. A mutual fund unit's ISIN (INF...) answers with the fund house's logo. A crypto pair answers with its first coin, in USD, INR, USDT, USDC, FDUSD, EUR, TRY, BTC, ETH and other quote currencies. Unknown names are counted (the name only) so that their logos can be added. A 304 answer, or a PNG this server has already drawn, does not count against the rate limit.

Parameters:

- `symbol` (path, required): Ticker, exchange-qualified ticker, Yahoo symbol, ticker with a country (AAPL.US) or an NSE series (SBIN-EQ), ISIN of a share, bond or mutual fund unit, earlier ticker, company or brand name, or crypto pair. A .svg or .png suffix selects the format.
- `format` (query): Image format. Default svg. One of: svg, png.
- `size` (query): PNG width and height in pixels, 16 to 512. Default 128.
- `fallback` (query): What an unknown symbol gets: monogram (the default, an initials tile) or none (404). One of: monogram, none.
- `exchange` (query): Force an exchange: nse or bse for the Indian listing (a company on both is found under either), or a global exchange for the global stocks (any US exchange finds any US listing). One of: nse, bse, nasdaq, nyse, amex, lse, tse, hkex, xetr, fwb, euronext, tsx, asx, six.

Example: https://api.dharun.dev/v1/logos/TCS?utm_medium=skill (returns the image itself)

## Details of a listed company

`GET /v1/companies/{symbol}`

Name, sector, industry, ISIN, market capitalisation, index memberships and logo URLs. listed is false for a delisted company (with delistedOn, the date it was first missed); aliases holds earlier tickers; hasLogo is false when the logo URL serves an initials tile. listing holds what NSE publishes about the share: the date it was listed there, its board (main or sme), series, face value, paid-up value a share and market lot, with the date of our copy; null for a company NSE does not list, and a figure NSE leaves out is null. registration is the company's entry in the company register of the Ministry of Corporate Affairs, found by its name: cin, status, incorporatedOn, authorizedCapital and paidUpCapital in rupees, the registered office with city, state and pincode, and its registrar; null when the register has no single company of that name, as for banks set up by an Act and for REITs. Each part names its source and the date of our copy. Nothing is estimated.

Parameters:

- `symbol` (path, required): Ticker, exchange-qualified ticker, Yahoo symbol, ISIN or earlier ticker.
- `exchange` (query): Force an exchange. A company listed on both is kept under NSE and found under either. One of: nse, bse.

Example: https://api.dharun.dev/v1/companies/RELIANCE?utm_medium=skill

## Search listed companies

`GET /v1/companies`

Searches ticker, earlier tickers, company name, sector, industry, ISIN and index names. Best match first. Delisted companies are left out unless delisted=true.

Parameters:

- `q` (query): Search text.
- `exchange` (query): Limit to one exchange. One of: nse, bse.
- `sector` (query): Exact sector name.
- `index` (query): Index name, for example Nifty 50.
- `delisted` (query): Include delisted companies. Default false. One of: true, false.
- `limit` (query): Results per page, 1 to 100.
- `offset` (query): Results to skip.

Example: https://api.dharun.dev/v1/companies?q=tata&limit=5&utm_medium=skill

## Sectors and industries of listed companies

`GET /v1/sectors`

Every sector and industry of the NSE and BSE listed companies with how many companies each has; give sector to list its industries and largest companies.

Parameters:

- `sector` (query): One sector, as listed.

Example: https://api.dharun.dev/v1/sectors?utm_medium=skill

## Guides

- [Pincode autofill and IFSC lookup in a Flutter app](https://api.dharun.dev/guides/flutter-pincode-ifsc.md): Fill in district and state from a pincode, check an IFSC code and show a company logo in Flutter, with the http package and no API key.
- [Show NSE and BSE company logos in your app](https://api.dharun.dev/guides/company-logos.md): Put a listed company's logo in an img tag by ticker or ISIN, as SVG or sized PNG, with an initials tile when no logo exists.
