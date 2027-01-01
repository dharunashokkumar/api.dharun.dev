package api

import (
	"database/sql"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/dharunashokkumar/api.dharun.dev/internal/dataset"
)

// The ways brokers, charting tools and portfolio apps write a symbol that no set holds as
// written. Everything here runs only after a plain lookup has missed, except a country
// after the ticker (AAPL.US), which says which listing is meant and so goes first.
// Every form names a market, and only that market is searched: ABF.GB is London's company
// or nothing.

var (
	usExchanges = []string{"NASDAQ", "NYSE", "AMEX"}

	// The country brokers and CFD platforms write after a ticker, and the exchanges of the
	// set that are its market. An empty list is a country whose exchange the set does not
	// hold: naming it is still a country, so the answer is a miss and not a namesake.
	// Euronext is Paris here: only its French listings are in the set.
	countryExchanges = map[string][]string{
		"US": usExchanges, "GB": {"LSE"}, "UK": {"LSE"}, "JP": {"TSE"}, "HK": {"HKEX"}, "DE": {"XETR", "FWB"},
		"FR": {"EURONEXT"}, "CA": {"TSX"}, "AU": {"ASX"}, "CH": {"SIX"},
		"BE": {}, "NL": {}, "ES": {}, "IT": {}, "PT": {}, "IE": {}, "AT": {}, "SE": {}, "NO": {}, "DK": {}, "FI": {},
		"PL": {}, "SG": {}, "KR": {},
	}

	// Exchange prefixes and the exchanges of the set they stand for, by the names TradingView,
	// Google Finance and the ISO 10383 list use. A US ticker belongs to one company whichever
	// US exchange lists it, and companies move between them (Walmart went from NYSE to NASDAQ).
	prefixExchanges = func() map[string][]string {
		out := map[string][]string{}
		for exchanges, prefixes := range map[string]string{
			"NASDAQ,NYSE,AMEX": "US NASDAQ NYSE AMEX NASDAQGS NASDAQGM NASDAQCM NYSEARCA ARCA NYSEAMERICAN NYSEMKT BATS CBOE XNAS XNYS XASE ARCX",
			"LSE":              "LSE LON XLON",
			"TSE":              "TSE TYO XTKS",
			"HKEX":             "HKEX HKG SEHK XHKG",
			"XETR,FWB":         "XETR FWB ETR FRA XETRA XFRA",
			"EURONEXT":         "EURONEXT EPA XPAR",
			"TSX":              "TSX XTSE",
			"ASX":              "ASX XASX",
			"SIX":              "SIX SWX XSWX",
		} {
			for _, prefix := range strings.Fields(prefixes) {
				out[prefix] = strings.Split(exchanges, ",")
			}
		}
		return out
	}()
	indianPrefixes = map[string]string{"NSE": "NSE", "BSE": "BSE", "XNSE": "NSE", "NSEI": "NSE", "BOM": "BSE", "XBOM": "BSE"}

	// NSE series the company lookup does not already know: warrants (W1), debentures (N1, NA,
	// Y1, Z1), preference and partly paid shares, rights (RE), and the index and NAV feeds
	// terminals list beside a ticker.
	logoSeries = regexp.MustCompile(`^(.+)-(EQ|BE|BZ|BL|SM|ST|SZ|IL|MT|BT|IV|RR|RE\d?|W\d|N[0-9A-Z]|Y[0-9A-Z]|Z[0-9A-Z]|P\d|E\d|X\d|D\d|INDEX)$`)
	logoINAV   = regexp.MustCompile(`^(.+?)[-_.]?INAV$`)
	shareClass = regexp.MustCompile(`^([A-Z]{1,5})[./-]([A-C])$`)

	// Second share classes that are a ticker of their own, and the class the set holds.
	otherClass = map[string]string{"GOOG": "GOOGL", "FOXA": "FOX", "NWSA": "NWS", "UAA": "UA", "LBTYK": "LBTYA", "BATRK": "BATRA"}

	// The venues charting tools put before an index or a commodity (TVC:GOLD, SP:SPX, MCX:GOLD1!).
	// Only those two kinds are looked at.
	indexVenues = func() map[string]bool {
		out := map[string]bool{}
		for _, venue := range strings.Fields("NSE BSE NASDAQ CBOE SP DJ TVC INDEX INDEXNSE INDEXBOM INDEXSP INDEXDJX INDEXNASDAQ INDEXCBOE " +
			"OANDA FOREXCOM FX FX_IDC CAPITALCOM PEPPERSTONE MCX COMEX NYMEX") {
			out[venue] = true
		}
		return out
	}()
	// A continuous futures contract: GOLD1!.
	futuresMonth = regexp.MustCompile(`\d!$`)

	// The currencies coins are priced in, longest first so BTCFDUSD is BTC in FDUSD. In a
	// name without a separator the coin needs minBase characters, and for a currency that
	// words end in (POETRY, DEWARS, FLOWETH) to be a large one.
	cryptoQuotes = []struct {
		code    string
		minBase int
		minCap  float64
	}{
		{"FDUSD", 2, 0}, {"RLUSD", 2, 0}, {"USDT", 1, 0}, {"USDC", 2, 0}, {"USDS", 2, 0}, {"USD1", 2, 0}, {"USDE", 2, 0},
		{"USDP", 2, 0}, {"TUSD", 2, 0}, {"BUSD", 2, 0}, {"USD", 1, 0}, {"INR", 2, 0}, {"BTC", 3, 0}, {"BNB", 3, 0},
		{"EUR", 3, 0}, {"GBP", 3, 0}, {"JPY", 3, 0}, {"BRL", 3, 0}, {"IDR", 3, 0}, {"THB", 3, 0}, {"KRW", 3, 0},
		{"ZAR", 3, 0}, {"UAH", 3, 0}, {"PLN", 3, 0}, {"MXN", 3, 0},
		{"ETH", 3, 1e9}, {"TRY", 3, 1e9}, {"ARS", 3, 1e9}, {"AUD", 3, 1e9},
	}

	// The listed company whose logo stands for a fund house with no logo of its own in the
	// brand set: the asset manager itself, or its sponsor. Keyed by the name AMFI uses.
	fundHouseCompanies = map[string]string{
		"Aditya Birla Sun Life Mutual Fund": "ABSLAMC",
		"Bajaj Finserv Mutual Fund":         "BAJAJFINSV",
		"Choice Mutual Fund":                "CHOICEIN",
		"Edelweiss Mutual Fund":             "EDELWEISS",
		"Groww Mutual Fund":                 "GROWW",
		"HDFC Mutual Fund":                  "HDFCAMC",
		"ICICI Prudential Mutual Fund":      "ICICIAMC",
		"Monarch Mutual Fund":               "MONARCH",
		"Nippon India Mutual Fund":          "NAM_INDIA",
		"Sundaram Mutual Fund":              "SUNDARMFIN",
		"Union Mutual Fund":                 "UNIONBANK",
		"UTI Mutual Fund":                   "UTIAMC",
	}

	// What people call a listed company whose own name is longer, and the fund houses above
	// by name, punctuation dropped.
	commonNames = func() map[string]string {
		out := map[string]string{"MARUTISUZUKI": "MARUTI", "KOTAK": "KOTAKBANK", "OLAELECTRIC": "OLAELEC", "PVR": "PVRINOX"}
		for house, ticker := range fundHouseCompanies {
			out[looseKey(house)] = ticker
		}
		return out
	}()
)

// splitCountry reads AAPL.US, BT.A.GB and AAPL.US-24 (a broker's round-the-clock copy of
// the same share): the ticker, and the country when the name ends in one.
func splitCountry(name string) (ticker, country string) {
	name = strings.TrimSuffix(dataset.LogoKey(name), "-24")
	dot := strings.LastIndexByte(name, '.')
	if dot < 1 || len(name)-dot != 3 || strings.Contains(name, ":") {
		return "", ""
	}
	ticker, country = name[:dot], name[dot+1:]
	if _, known := countryExchanges[country]; !known && country != "IN" {
		return "", ""
	}
	return ticker, country
}

// tickerKeys are the spellings of one ticker the stock set may hold it under: London's
// short ones end in a dot (BP.), share classes and trusts use a dot (BRK.A, REI.UN), and
// Hong Kong's numbers have no leading zeros.
func tickerKeys(ticker string) []string {
	keys := []string{ticker, ticker + ".", strings.NewReplacer("-", ".", "_", ".", "/", ".").Replace(ticker)}
	if short := strings.TrimLeft(ticker, "0"); short != "" && short != ticker {
		keys = append(keys, short)
	}
	return keys
}

// exactEntry finds the entry one of keys names exactly, limited to exchanges and to a kind
// where they are given. Of two, the larger wins.
func (set worldLogoSet) exactEntry(data *handle, keys, exchanges []string, kind string) *worldLogo {
	if data == nil {
		return nil
	}
	wanted, _ := json.Marshal(keys)
	markets, _ := json.Marshal(exchanges)
	entry, err := scanWorldLogo(set, data, data.row(`SELECT `+worldLogoColumns+` FROM entry_keys k JOIN entries e ON e.id = k.id
  WHERE k.key IN (SELECT value FROM json_each(?)) AND k.rank <= 1 AND (? = '' OR e.kind = ?)
    AND (? = 'null' OR e.exchange IN (SELECT value FROM json_each(?)))
  ORDER BY k.rank, coalesce(e.market_cap, -1) DESC, e.id LIMIT 1`,
		string(wanted), kind, kind, string(markets), string(markets)).Scan)
	if err != nil {
		if err != sql.ErrNoRows {
			logError("logo lookup in "+set.dataset, err)
		}
		return nil
	}
	return entry
}

// listing finds a ticker on some exchanges: a share, then another class of the same share
// in the US (BRK.B, where the set holds BRK.A), then an ETF.
func (s *Server) listing(ticker string, exchanges []string) *worldLogo {
	if ticker == "" || len(exchanges) == 0 {
		return nil
	}
	stocks := s.data(stockLogoSet.dataset)
	if entry := stockLogoSet.exactEntry(stocks, tickerKeys(ticker), exchanges, ""); entry != nil {
		return entry
	}
	if exchanges[0] != usExchanges[0] {
		return nil
	}
	if held := otherClass[ticker]; held != "" {
		if entry := stockLogoSet.exactEntry(stocks, []string{held}, exchanges, ""); entry != nil {
			return entry
		}
	}
	if match := shareClass.FindStringSubmatch(ticker); match != nil {
		if entry := stockLogoSet.exactEntry(stocks, []string{match[1] + ".A", match[1] + ".B"}, exchanges, ""); entry != nil {
			return entry
		}
	}
	return assetLogoSet.exactEntry(s.data(assetLogoSet.dataset), []string{ticker}, exchanges, "etf")
}

// statedMarket reads a name that says which market it means, by a prefix (NYSE:WMT) or a
// country (AAPL.US). Indian prefixes and Yahoo suffixes are the company lookup's own.
func statedMarket(name string) (ticker string, exchanges []string, country string) {
	if !strings.ContainsAny(name, ":.") {
		return "", nil, ""
	}
	if prefix, rest, ok := strings.Cut(dataset.LogoKey(name), ":"); ok {
		return rest, prefixExchanges[prefix], ""
	}
	ticker, country = splitCountry(name)
	return ticker, countryExchanges[country], country
}

// marketLogo answers a name that says which market it means, from that market only.
// stated is false for any other name, which goes through the plain lookup. A name some
// set holds as written (NASDAQ:AAPL, a brand's domain, a Yahoo symbol) keeps that meaning.
func (s *Server) marketLogo(name string, sets []worldLogoSet) (c *company, entry *worldLogo, stated bool) {
	ticker, exchanges, country := statedMarket(name)
	if exchanges == nil && country == "" {
		return nil, nil, false
	}
	for _, set := range sets {
		if entry := set.exactEntry(s.data(set.dataset), []string{dataset.LogoKey(name)}, nil, ""); entry != nil {
			return nil, entry, true
		}
	}
	if country != "" {
		// A project whose own name ends like a country: ether.fi.
		for _, set := range sets {
			if data := s.data(set.dataset); data != nil {
				if entry, _ := set.lookup(data, name, "", false); entry != nil && strings.EqualFold(entry.Name, name) {
					return nil, entry, true
				}
			}
		}
	}
	if country == "IN" {
		c, _ := s.companies.Load().resolve(ticker, "")
		return c, nil, true
	}
	if entry := s.listing(ticker, exchanges); entry != nil {
		return nil, entry, true
	}
	prefix, _, _ := strings.Cut(dataset.LogoKey(name), ":")
	return nil, s.indexLogo(prefix, ticker), true
}

// indexLogo finds the index or commodity behind a venue prefix.
func (s *Server) indexLogo(venue, symbol string) *worldLogo {
	if !indexVenues[venue] {
		return nil
	}
	assets, keys := s.data(assetLogoSet.dataset), []string{symbol, futuresMonth.ReplaceAllString(symbol, "")}
	if entry := assetLogoSet.exactEntry(assets, keys, nil, "index"); entry != nil {
		return entry
	}
	if prefixExchanges[venue] != nil || indianPrefixes[venue] != "" {
		return nil // a stock exchange: GOLD there is a share
	}
	return assetLogoSet.exactEntry(assets, keys, nil, "commodity")
}

// otherLogo reads a name every plain lookup missed as one of the forms above.
func (s *Server) otherLogo(name string) (*company, *worldLogo) {
	name = dataset.LogoKey(name)
	index := s.companies.Load()
	ticker, exchange := name, ""
	if prefix, rest, ok := strings.Cut(name, ":"); ok {
		if exchange = indianPrefixes[prefix]; exchange == "" {
			if entry := s.indexLogo(prefix, rest); entry != nil {
				return nil, entry
			}
			return nil, s.cryptoPairLogo(name)
		}
		ticker = rest
		if c, _ := index.resolve(ticker, exchange); c != nil {
			return c, nil
		}
	}
	if c, entry := s.seriesLogo(ticker, exchange); c != nil || entry != nil {
		return c, entry
	}
	if exchange != "" {
		return nil, s.indexLogo(exchange, ticker) // never a coin or a foreign share
	}
	if strings.HasPrefix(name, "INF") && isinPattern.MatchString(name) {
		return s.fundHouseLogo(name)
	}
	if shareClass.MatchString(name) || otherClass[name] != "" {
		if entry := s.listing(name, usExchanges); entry != nil {
			return nil, entry
		}
	}
	loose := looseKey(name)
	if c := index.byName[loose]; c != nil {
		return c, nil
	}
	if c, _ := index.resolve(commonNames[loose], "NSE"); c != nil {
		return c, nil
	}
	return nil, s.cryptoPairLogo(name)
}

// seriesLogo finds the company, ETF or index before an NSE series (ELECTCAST-W1,
// NIFTYBEES-EQ, NIFTY50-INDEX) or the name of an ETF's indicative NAV (NIFTYBEESINAV).
func (s *Server) seriesLogo(ticker, exchange string) (*company, *worldLogo) {
	assets := s.data(assetLogoSet.dataset)
	if match := logoINAV.FindStringSubmatch(ticker); match != nil {
		return nil, assetLogoSet.exactEntry(assets, []string{match[1]}, []string{"NSE"}, "etf")
	}
	match := logoSeries.FindStringSubmatch(ticker)
	if match == nil {
		return nil, nil
	}
	if match[2] == "INDEX" {
		return nil, assetLogoSet.exactEntry(assets, []string{match[1]}, nil, "index")
	}
	if c, _ := s.companies.Load().resolve(match[1], exchange); c != nil {
		return c, nil
	}
	return nil, assetLogoSet.exactEntry(assets, []string{match[1]}, []string{"NSE"}, "etf")
}

// fundHouseLogo answers a mutual fund unit's ISIN with its fund house's logo. The first
// seven characters are the issuer (INF179K is HDFC), which AMFI's scheme list names, so a
// scheme that has closed and left the list is still found.
func (s *Server) fundHouseLogo(isin string) (*company, *worldLogo) {
	funds := s.data("mutual-funds")
	if funds == nil {
		return nil, nil
	}
	var house string
	for _, column := range []string{"isin_growth", "isin_reinvest"} {
		err := funds.row(`SELECT amc FROM schemes WHERE `+column+` >= ? AND `+column+` < ? LIMIT 1`, isin[:7], isin[:7]+"~").Scan(&house)
		if err == nil {
			break
		}
		if err != sql.ErrNoRows {
			logError("fund house of an ISIN", err)
			return nil, nil
		}
	}
	if house == "" {
		return nil, nil
	}
	entry := brandLogoSet.exactEntry(s.data(brandLogoSet.dataset), []string{dataset.LogoKey(house), dataset.LooseLogoKey(house)}, nil, "")
	if entry != nil && entry.HasLogo {
		return nil, entry
	}
	if c, _ := s.companies.Load().resolve(fundHouseCompanies[house], "NSE"); c != nil {
		return c, nil
	}
	return nil, entry
}

// cryptoPairLogo finds the coin of a pair (BTCFDUSD, AAVE-TRY, BINANCE:BNBBTC), if the
// asset set knows the coin by exactly that ticker.
func (s *Server) cryptoPairLogo(name string) *worldLogo {
	name = dataset.LogoKey(name)
	if strings.Contains(name, ":") {
		if name = cryptoPair(name); name == "" {
			return nil
		}
	}
	assets := s.data(assetLogoSet.dataset)
	if assets == nil {
		return nil
	}
	for _, quote := range cryptoQuotes {
		base, ok := strings.CutSuffix(name, quote.code)
		if !ok {
			continue
		}
		coin := strings.TrimRight(base, "-_/")
		if coin == "" || (coin == base && len(base) < quote.minBase) {
			continue
		}
		entry := assetLogoSet.exactEntry(assets, []string{"CRYPTO:" + coin}, nil, "crypto")
		if entry == nil {
			continue
		}
		if coin != base || quote.minCap == 0 || (entry.MarketCap != nil && *entry.MarketCap >= quote.minCap) {
			return entry
		}
	}
	return nil
}

// hintedMarket is marketLogo for a request with ?exchange=, which the market in the name
// has to agree with. A US exchange means any of them, as in a prefix.
func (s *Server) hintedMarket(name, exchange string) (entry *worldLogo, stated bool) {
	ticker, exchanges, country := statedMarket(name)
	if exchanges == nil && country == "" {
		return nil, false
	}
	if len(exchanges) == 0 || exchanges[0] != prefixExchanges[exchange][0] {
		return nil, true
	}
	return s.listing(ticker, exchanges), true
}
