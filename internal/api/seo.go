package api

// Search titles and descriptions written for the task people search for (growth plan
// Part 3 section 5), for the API pages most searched; the rest keep the title made from
// the catalog.

type seoText struct{ Title, Description string }

var seoTexts = map[string]seoText{
	"pincode":       {"Pincode API: post offices, district and state for any PIN code", "Free pincode API for India: post offices, district, state and coordinates for every PIN code, search by name, nearest pincode. JSON, no key."},
	"ifsc":          {"IFSC code API: bank branch, MICR and NEFT/RTGS/UPI support", "Free IFSC API: look up any Indian bank branch by IFSC code, with address, MICR, SWIFT and whether it takes NEFT, RTGS, IMPS and UPI. JSON, no key."},
	"holidays":      {"Bank holidays API: RBI, NSE and central holidays by state", "Free Indian holidays API: bank holidays per state from RBI, NSE and BSE market holidays and central government holidays, as JSON or a calendar feed."},
	"invoice":       {"GST invoice API: make a tax invoice PDF from JSON", "Free GST invoice API: send items and GSTINs as JSON, get a tax invoice PDF with CGST, SGST or IGST worked out, HSN summary, amount in words and UPI QR."},
	"logos":         {"Indian company logo API: NSE and BSE logos as SVG and PNG", "Free logo API for every NSE and BSE company, by ticker, ISIN or name, as SVG or PNG, with CIN, listing date, face value, sector and registered office."},
	"rto":           {"RTO code API: vehicle registration office for TN-28, MH-12", "Free RTO code API: the regional transport office, district and state for any Indian vehicle registration code such as TN-28 or KA-01."},
	"hsn":           {"HSN and SAC code API with descriptions for GST", "Free HSN and SAC code API: search GST classification codes for goods and services by name or number, with descriptions. JSON, no key."},
	"mutual-funds":  {"Mutual fund NAV API: latest NAV, history and returns", "Free mutual fund API for India: the latest NAV of every scheme from AMFI, NAV history, point-to-point returns, CAGR and SIP returns as XIRR."},
	"words":         {"Number to words API: rupees in lakh and crore", "Free amount in words API: spell numbers and rupee amounts the Indian way, with lakh and crore, in English, Hindi and Tamil, for invoices and cheques."},
	"calculators":   {"Indian finance calculator API: EMI, SIP, GST, income tax", "Free calculator API: EMI, SIP, lumpsum, GST, income tax in both regimes, HRA, gratuity, PPF, capital gains and trade charges, as JSON."},
	"panchang":      {"Panchang API: tithi, nakshatra, rahu kalam, day or month", "Free panchang API: tithi, nakshatra, yoga, karana, rahu kalam, sunrise and moonrise for a day or a whole month, any Indian place, in English and Tamil."},
	"muhurat":       {"Choghadiya and muhurat API: hora, rahu kalam, abhijit", "Free muhurat API: choghadiya and hora for day and night, Brahma muhurta, Abhijit, Rahu kalam, Dur muhurtam and Varjyam for any date and pincode."},
	"ocr":           {"OCR API for Indian languages: Hindi, Tamil and 9 more", "Free OCR API: text from photos, scans and PDFs in English and ten Indian languages including Hindi, Tamil, Telugu and Bengali, with word boxes."},
	"translate":     {"Translation API for 22 Indian languages", "Free translation API between English and 22 Indian languages, running IndicTrans2 on the server. Hindi, Tamil, Telugu, Bengali and more, as JSON."},
	"law":           {"IPC to BNS API: section converter for the new criminal laws", "Free IPC to BNS converter API: the Bharatiya Nyaya Sanhita section for any IPC section, CrPC to BNSS and Evidence Act to BSA, both ways."},
	"mandi":         {"Mandi price API: today's rates by crop, market and pincode", "Free mandi bhav API: today's Agmarknet prices of vegetables, fruit, grains and pulses by crop, state or pincode, with price history and CSV."},
	"air-quality":   {"AQI API: air quality index for Indian cities, hourly", "Free air quality API for India: AQI, category and PM2.5, PM10, NO2 and ozone at CPCB monitoring stations, by city or nearest to a point, hourly."},
	"lgd":           {"Village and LGD code API: every village in India", "Free LGD API: every state, district, sub-district and village in India with LGD and Census 2011 codes, and the villages under a PIN code."},
	"hospitals":     {"Hospital directory API: hospitals near a place in India", "Free hospital API: about 30,000 Indian hospitals with phone, specialties and position, by PIN code, district, name or nearest to a point."},
	"festivals":     {"Indian festival dates API: Diwali, Pongal, Eid and more", "Free festival calendar API: dates of Hindu, Tamil, Sikh, Jain, Buddhist, Islamic and Christian festivals in India for any year, as JSON or iCal."},
	"documents":     {"Document AI API: PDF to Markdown, tables and GST invoices", "Free document reading API: PDFs and scans to Markdown and tables, GST invoices, receipts, cheques and bank statements read and checked."},
	"world-logos":   {"Logo API: crypto, stock, ETF and brand logos as SVG and PNG", "Free logo API: crypto coins, global stocks, ETFs, indices and 489 brands from PhonePe to Toyota, as SVG or PNG by name or ticker. Never a broken image."},
	"working-days":  {"Working days API for India: bank, market and T+1 dates", "Free working day API: is a date a bank or market working day, the next one, and the date N working days away, by state, from RBI and NSE holiday lists."},
	"codes":         {"QR code and barcode API: UPI QR, EAN, Code 128", "Free QR code and barcode API: make UPI payment QR codes, plain QR codes and barcodes as SVG or PNG, and read them back from a photo. No key."},
	"ip":            {"IP location API: country, Indian state, city and network", "Free IP geolocation API: country, state, city and network operator of any IPv4 or IPv6 address, refreshed monthly. Addresses are never logged. No key."},
	"email":         {"Email checker API: disposable address and MX check", "Free email validation API: is an address well formed, throwaway, a free provider or a role account, and does its domain take mail. Nothing is logged."},
	"dns":           {"DNS lookup API: compare four public resolvers", "Free DNS propagation API: ask Cloudflare, Google, Quad9 and OpenDNS for the same record at once and see whether they agree. JSON, no key."},
	"stations":      {"Indian railway station code API: code to name and back", "Free railway station API: about 4,000 Indian Railways stations by code or name, with state, zone and elevation. NDLS, MAS, CSMT and more. No key."},
	"phone":         {"Indian phone number API: validate, operator and circle", "Free Indian mobile number API: check and format a number, tell mobile from landline and toll-free, and see the series' first operator and circle."},
	"constituency":  {"Constituency API: find MLA and MP seat by pincode", "Free constituency API for India: the assembly and Lok Sabha constituency of any pincode or point, with number, district, state and reserved category."},
	"airports":      {"Airport code API: IATA codes, cities and Indian airfields", "Free airport API: every airport with an IATA code in the world and every Indian airfield and heliport, by code or city, with position. JSON, no key."},
	"thirukkural":   {"Thirukkural API: all 1,330 kurals with English meaning", "Free Thirukkural API: every kural in Tamil with transliteration and two English translations, by number, chapter or search, or a kural of the day."},
	"text":          {"Text API: PII redaction, chunking and token counts", "Free text API: remove Aadhaar, PAN, phone numbers and names from text, split documents for RAG, count tokens and detect the language. Nothing is logged."},
	"regex":         {"Regex tester API: JavaScript and RE2, explained", "Free regex API: run a JavaScript or Go (RE2) pattern on a text, get every match with groups and offsets, a replacement, and the pattern in plain words."},
	"transliterate": {"Transliteration API: Hindi, Tamil and 7 more scripts", "Free transliteration API: convert between nine Indian scripts and Roman letters (ISO 15919, IAST), or turn typing such as vanakkam into Tamil script."},
	"tamil-font":    {"TSCII to Unicode API: convert old Tamil font text", "Free Tamil font converter API: turn TSCII text that shows as accented Latin letters into Unicode Tamil, and back. JSON, no key."},
	"sun-moon":      {"Sunrise and sunset API for India, with moon phases", "Free sunrise API: sunrise, sunset, twilight, moonrise, moonset and moon phase for any date, pincode or coordinates, checked against NASA's JPL ephemeris."},
	"mtr":           {"Traceroute from India API: MTR with loss and latency", "Free MTR and traceroute API from a server in India: every hop with its network, country, packet loss and round-trip time. See how ISPs reach your site."},
	"whois":         {"Whois API: .in, .com domains, IP and ASN lookup by RDAP", "Free whois API over RDAP: registrar, registration and expiry dates, nameservers and DNSSEC of a domain, or who holds an IP network or AS number."},
	"tls":           {"SSL certificate checker API: expiry, chain and TLS version", "Free SSL check API: days until a certificate expires, its chain and issuer, TLS versions and ciphers accepted, and problems in plain words. No key."},
	"ipv6":          {"IPv6 test API: is a domain ready for IPv6", "Free IPv6 readiness API: AAAA records of a domain, its www, nameservers and mail servers, with what is missing in plain words. JSON, no key."},
	"probe":         {"Website speed test from India API: TTFB and CDN edge", "Free website timing API from India: DNS, connect, TLS, first byte and download time of a URL, its redirects, and which CDN city answered."},
	"icon":          {"Favicon API: any website's icon as a square PNG", "Free favicon API: the best icon of any website as a square PNG in the size you ask, with an initials tile when there is none. Works in an img tag."},
	"satellites":    {"ISS pass API: when satellites fly over any Indian pincode", "Free satellite pass API: when the ISS, Tiangong and about 90 amateur radio satellites pass over a pincode or point, how high, and if you can see them."},
	"propagation":   {"HF propagation API: solar flux, K index, band conditions", "Free HF propagation API for ham radio: solar flux, sunspots, K and A index, X-ray flares and storm scales from NOAA, with day and night band ratings."},
	"fake":          {"Fake Indian data API: names, addresses, PAN and GSTIN", "Free test data API: made-up Indian people and companies with real pincodes, phone numbers, and PAN and GSTIN that pass format checks. Same seed, same data."},
	"images":        {"OG image API: social cards and code screenshots", "Free Open Graph image API: link preview cards and syntax-coloured code images from a URL, as PNG or SVG, with Indian scripts shaped properly. No key."},
	"validate":      {"GSTIN and PAN validation API: format and checksum", "Free GSTIN, PAN and IFSC format check API: pattern, state code and the GSTIN check character, with the reason when it fails. Values are never logged."},
	"states":        {"Indian states API: GST state codes and vehicle codes", "Free list of Indian states and union territories as JSON: all 28 states and 8 UTs with two-letter code, GST state code and vehicle prefixes. No key."},
	"image-tools":   {"Image converter API: HEIC, WebP, AVIF, resize, remove bg", "Free image API: resize and convert HEIC, WebP, AVIF, JPEG and PNG, remove the background, drop GPS metadata and find duplicates. Nothing is kept."},
	"pdf":           {"PDF API: merge, split, rotate, compress and read text", "Free PDF API: merge files, take or remove pages, rotate, compress, extract text and turn pages into pictures. Files are deleted after the answer."},
	"typst":         {"Typst to PDF API, with Hindi, Tamil and other scripts", "Free Typst API: send a Typst document and get a PDF, PNG or SVG back, with fonts for nine Indian scripts set correctly. An easier way than LaTeX."},
	"speech":        {"Speech to text and text to speech API: Hindi, Telugu", "Free speech API: recordings to text and subtitles with Whisper, text to speech in Hindi, Telugu, Malayalam and English, and noise removal. Free key."},
	"embeddings":    {"Embeddings API for Hindi, Tamil and Indian languages", "Free multilingual embeddings API for semantic search and RAG: text to 384-number vectors in Hindi, Tamil, English and about a hundred languages."},
	"batch":         {"Bulk lookup API: 1,000 pincodes, IFSC or GSTINs at once", "Free bulk API: up to 1,000 pincode, IFSC, GSTIN, PAN, phone, HSN and RTO lookups in one request, from JSON or a CSV file. No key."},
	"today":         {"Today in India API: date, holidays and market status", "Free API for today in India: IST date and time, financial year and quarter, bank and market working day, holidays by state, market open or closed."},
	"format":        {"Indian number format API: lakh, crore and rupees", "Free number formatting API: 12,34,567 grouping, rupees with paise, short forms such as 1.25 Cr, words, and the digits of nine Indian scripts."},
	"dates":         {"Financial year API: FY, assessment year, Saka and Tamil date", "Free Indian date API: financial year, quarter and assessment year of any date, its Saka, Tamil, Vikram and Hijri dates, and the age between two dates."},
	"upi":           {"UPI handle API: which bank and app is behind @okaxis", "Free UPI API: the app and partner bank behind a UPI ID's handle, and what a UPI or Bharat QR code says: payee, amount, merchant and checksum."},
	"badges":        {"README badge API: market status, next holiday, your own", "Free SVG badge API for GitHub READMEs: NSE market open or closed, the next Indian holiday, data freshness, or your own text in any Indian script."},
	"address":       {"Indian address parser API: split and check an address", "Free Indian address API: split free text into house, street, locality, city, state and pincode, and check the pincode against the post office list."},
	"data-tools":    {"JSON, YAML, CSV, XML and Excel converter API", "Free data conversion API: JSON, YAML, TOML, CSV and XML to each other, spreadsheets to JSON and back, and the difference between two texts or JSON files."},
	"dev-utils":     {"Cron, UUID, user agent and time zone API", "Free developer API: cron expressions in words with the next runs, UUIDs and ULIDs, user agent parsing and time zone conversion. JSON, no key."},
	"db":            {"Temporary SQLite database API: SQL over HTTP", "Free throwaway SQLite database over HTTP: make one, run SQL, and it is gone in a day. For tests, demos, teaching SQL and AI agents."},
	"indic":         {"Indic text API: aksharas, sorting, braille, InScript", "Free Indian script text API: count aksharas, sort in dictionary order, fix look-alike letters, write Bharati braille and convert keyboard layouts."},
	"helplines":     {"Indian helpline numbers API: 112, 1930, 1098 and more", "Free list of India's national helplines as JSON: emergency 112, women, children, senior citizens, cyber fraud, mental health, railways and highways."},
	"mcp-tools":     {"MCP tools for India: find and choose tool sets", "Find the right tool on the free India API MCP server, or connect to only the sets you need, such as money, dates or files, to save context."},
	"rates":         {"RBI repo rate and exchange rate API: USD to INR, MCLR", "Free RBI rates API: repo rate, CRR, SLR, FBIL reference rates for the dollar, euro, pound and yen, MCLR, deposit rates and bond yields. JSON, no key."},
	"expiries":      {"NSE and BSE expiry dates API: Nifty and Sensex F&O", "Free F&O expiry calendar API: every weekly and monthly expiry of Nifty, Bank Nifty, Sensex and stock options in a year, moved for market holidays."},
	"bullion":       {"Gold rate API for India: 24K, 22K, silver, with GST", "Free gold and silver rate API: IBJA's 24K, 22K and 18K rates per gram, 8 g and 10 g, with and without GST, silver per kg, and history as JSON or CSV."},
	"indices":       {"Nifty 50 stocks list API: 31 NSE index constituents", "Free index constituents API: the companies in Nifty 50, Bank Nifty, Nifty Next 50, Nifty 500 and 27 more, and which indices a stock is in. Weekly."},
	"rag":           {"RAG API: search your own documents in Indian languages", "Free retrieval API: add documents, ask a question, and get the best passages back, with multilingual embeddings and reranking. Kept for a day."},
	"census":        {"Census 2011 API: population by state, district and town", "Free Census of India API: population, literacy, sex ratio, households and workers for every state, district, sub-district and town, rural and urban."},
	"std-codes":     {"STD code API: landline area codes for Indian towns", "Free STD code API: find the landline code of any Indian town, or the area and telecom circle of a code or landline number. All 2,645 areas, no key."},
	"bin":           {"BIN lookup API: card network, type and bank, with RuPay", "Free BIN and IIN lookup API: the network, type, product and bank of a card from its first six digits. Visa, Mastercard, RuPay, debit or credit."},
	"classics":      {"Bhagavad Gita API in Sanskrit, with Aathichoodi and Kabir", "Free API for public domain Indian classics: 700 verses of the Bhagavad Gita, Avvaiyar's Aathichoodi and Kabir's couplets, with transliteration."},
	"llm":           {"Free LLM API: OpenAI-compatible chat and JSON extraction", "Free small language model API in OpenAI's format: summarise, classify, extract JSON and rewrite English text. 100,000 tokens a day with a free key."},
}

func seoTitle(group apiGroup) string {
	if group.Retiring() != nil {
		return group.Title + " API, being retired | " + productName
	}
	if t, ok := seoTexts[group.ID]; ok {
		return t.Title + " | " + productName
	}
	return group.Title + " API for India, free and open | " + productName
}

func seoDescription(group apiGroup) string {
	if t, ok := seoTexts[group.ID]; ok {
		return t.Description
	}
	return shorten(group.Tagline+" "+group.Intro, 158)
}
