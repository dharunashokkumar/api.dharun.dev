package api

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dharunashokkumar/api.dharun.dev/internal/dataset"
)

// logoID asks for a name as /v1/logos does and says which entry answered: its id, or ""
// for a miss.
func logoID(t *testing.T, name string) string {
	t.Helper()
	got := get(t, "/v1/logos/"+url.PathEscape(name)+"?fallback=none")
	if got.status == http.StatusNotFound {
		return ""
	}
	if got.status != http.StatusOK {
		t.Fatalf("%s: status %d", name, got.status)
	}
	for _, c := range testServer.companies.Load().all {
		var svg []byte
		if c.HasLogo && testServer.data("logos").row(`SELECT svg FROM logos WHERE id = ?`, c.ID).Scan(&svg) == nil &&
			string(svg) == string(got.body) && got.header.Get("X-Logo-Set") == "india" {
			return c.ID
		}
	}
	for _, set := range worldLogoSets {
		if set.name != got.header.Get("X-Logo-Set") {
			continue
		}
		var id string
		if testServer.data(set.dataset).row(`SELECT id FROM entries WHERE svg = ?`, got.body).Scan(&id) == nil {
			return id
		}
	}
	return "unknown"
}

func TestLogoSymbolForms(t *testing.T) {
	for name, want := range map[string]string{
		// A country after the ticker.
		"AAPL.US": "NASDAQ:AAPL", "aapl.us": "NASDAQ:AAPL", "AAPL.US-24": "NASDAQ:AAPL", "ABF.GB": "LSE:ABF", "ABF.UK": "LSE:ABF",
		"BT.A.GB": "LSE:BT.A", "BP.GB": "LSE:BP.", "ACA.FR": "EURONEXT:ACA", "ABBN.CH": "SIX:ABBN", "7203.JP": "TSE:7203",
		"700.HK": "HKEX:700", "0700.HK": "HKEX:700", "VOD.L": "LSE:VOD", "ACA.PA": "EURONEXT:ACA", "RELIANCE.IN": "NSE:RELIANCE",
		"PLUS.GB": "LSE:PLUS", "PLUS.US": "NASDAQ:PLUS", "C.US": "NYSE:C", "SPY.US": "AMEX:SPY", "BRK.B.US": "NYSE:BRK.A",
		// An exchange before it.
		"NYSE:WMT": "NASDAQ:WMT", "NASDAQ:WMT": "NASDAQ:WMT", "NYSEARCA:SPY": "AMEX:SPY", "XNAS:AAPL": "NASDAQ:AAPL",
		"LON:VOD": "LSE:VOD", "EPA:ACA": "EURONEXT:ACA", "TYO:7203": "TSE:7203", "HKG:0700": "HKEX:700", "SWX:ABBN": "SIX:ABBN",
		"BOM:RELIANCE": "NSE:RELIANCE", "NSE:NIFTY": "INDEX:NIFTY50", "MCX:GOLD1!": "COMMODITY:GOLD", "OANDA:XAUUSD": "COMMODITY:GOLD",
		// Other classes of a share the set holds once.
		"BRK.B": "NYSE:BRK.A", "BRK-B": "NYSE:BRK.A", "GOOG": "NASDAQ:GOOGL",
		// Crypto pairs.
		"BTCUSDT": "CRYPTO:BTC", "BTCFDUSD": "CRYPTO:BTC", "BTCUSDC": "CRYPTO:BTC", "BTCUSDS": "CRYPTO:BTC", "BTCUSD1": "CRYPTO:BTC",
		"AAVETRY": "CRYPTO:AAVE", "AAVEETH": "CRYPTO:AAVE", "AAVEUSDC": "CRYPTO:AAVE", "BNBBTC": "CRYPTO:BNB", "BTCIDR": "CRYPTO:BTC",
		"BTCARS": "CRYPTO:BTC", "BNBTHB": "CRYPTO:BNB", "ETHBTC": "CRYPTO:ETH", "BTC-USDC": "CRYPTO:BTC", "BTC/EUR": "CRYPTO:BTC",
		"BINANCE:BTCUSDC": "CRYPTO:BTC", "POE-TRY": "CRYPTO:POE",
		// NSE series, NAV feeds and index feeds.
		"NSE:RELIANCE-W1": "NSE:RELIANCE", "RELIANCE-RE": "NSE:RELIANCE", "NSE:RELIANCE-SM": "NSE:RELIANCE", "NIFTYBEES-EQ": "NSE:NIFTYBEES",
		"NSE:NIFTYBEESINAV": "NSE:NIFTYBEES", "NSE:NIFTY50-INDEX": "INDEX:NIFTY50",
		// A mutual fund unit, also of a scheme the list does not have, and a company's name.
		"INF179KA1RZ8": "NSE:HDFCAMC", "INF179KC1HS2": "NSE:HDFCAMC", "Infosys": "NSE:INFY", "HDFC Mutual Fund": "NSE:HDFCAMC", "Reliance Industries": "NSE:RELIANCE",
		// What already worked.
		"RELIANCE": "NSE:RELIANCE", "RELIANCE.NS": "NSE:RELIANCE", "NSE:RELIANCE-EQ": "NSE:RELIANCE", "phonepe": "BRAND:phonepe", "phonepe.com": "BRAND:phonepe",
	} {
		if got := logoID(t, name); got != want {
			t.Errorf("%s answered %q, want %q", name, got, want)
		}
	}
}

func TestLogoSymbolMisses(t *testing.T) {
	for _, name := range []string{
		// The country or exchange says which company is meant; a namesake elsewhere is wrong.
		"AAPL.GB", "ABF.US", "TCS.US", "TCS.GB", "ACA.US", "LSE:AAPL", "NYSE:ABF", "NYSE:TCS", "NSE:AAPL", "BSE:WMT", "AAPL.IN",
		// Without the country these letters are CDE, AUS and PLUS, other companies.
		"C.DE", "PL.US", "CD.CH",
		// Countries whose exchange is not in the set.
		"ABI.BE", "ACA.NL", "AAPL.ES", "VOD.IT",
		// Never a coin behind a stock exchange or a country, nor an unknown coin.
		"NYSE:BTC", "NSE:BTCUSDC", "BTC.US", "AIXBTUSDT", "ZZZUSDC", "CRYPTO:BTCXYZ", "BTCXYZ", "USDC", "FDUSD",
		// Words that end in a currency.
		"POETRY", "RENAUD", "BANDAI", "SETH", "STARS",
		// A commodity's name behind a stock exchange is a share there.
		"NSE:GOLD", "NASDAQ:GOLD", "TVC:AAPL",
		// A series or fund feed of nothing, and ISINs of no known fund house.
		"ZZNONE-W1", "NSE:ZZNONE-SM", "ZZNONEINAV", "INF999Z01017", "INF179", "IN0020200153",
	} {
		if got := logoID(t, name); got != "" {
			t.Errorf("%s answered %q, want a miss", name, got)
		}
	}
}

func TestLogoSymbolFormsElsewhere(t *testing.T) {
	for path, status := range map[string]int{
		"/v1/logos/WMT?exchange=nyse":         http.StatusOK,
		"/v1/logos/AAPL.US?exchange=nasdaq":   http.StatusOK,
		"/v1/logos/AAPL.GB?exchange=nasdaq":   http.StatusNotFound,
		"/v1/logos/AAPL.US?exchange=lse":      http.StatusNotFound,
		"/v1/logos/BTCUSDC?exchange=nse":      http.StatusNotFound,
		"/v1/stock-logos/NYSE:WMT":            http.StatusOK,
		"/v1/stock-logos/ABF.GB":              http.StatusOK,
		"/v1/stock-logos/BRK.B":               http.StatusOK,
		"/v1/stock-logos/AAPL.GB":             http.StatusNotFound,
		"/v1/stock-logos/PL.US":               http.StatusNotFound,
		"/v1/stock-logos/SPY.US":              http.StatusNotFound, // an ETF is an asset
		"/v1/stock-logos/BTCUSDC":             http.StatusNotFound,
		"/v1/asset-logos/BTCFDUSD":            http.StatusOK,
		"/v1/asset-logos/BTCFDUSD?kind=index": http.StatusNotFound,
		"/v1/asset-logos/AAPL.US":             http.StatusNotFound,
		"/v1/brand-logos/BTCUSDC":             http.StatusNotFound,
		"/v1/companies/AAPL.US":               http.StatusNotFound, // company details are of Indian listings, by symbol
		"/v1/companies/NSE:RELIANCE-W1":       http.StatusNotFound,
		"/v1/companies/INF179KC1HS2":          http.StatusNotFound,
		"/v1/companies/Infosys":               http.StatusNotFound,
		"/v1/companies/RELIANCE.IN":           http.StatusNotFound,
		"/v1/companies/NSE:RELIANCE-EQ":       http.StatusOK,
	} {
		if !strings.HasPrefix(path, "/v1/companies") {
			path += map[bool]string{true: "&", false: "?"}[strings.Contains(path, "?")] + "fallback=none"
		}
		expectStatus(t, path, status)
	}
}

// Every fund house in the repository's own scheme list has a logo, from the brand set or
// from the listed company named for it, except the few whose artwork nobody could find.
func TestFundHousesHaveLogos(t *testing.T) {
	none := map[string]bool{"IL&FS Mutual Fund (IDF)": true, "Lakshya Mutual Fund": true}
	brands, tickers := map[string]bool{}, map[string]bool{}
	for name, take := range map[string]func(map[string]any){
		"brand-logos": func(row map[string]any) {
			if row["file"] == nil {
				return
			}
			brands[dataset.LooseLogoKey(row["name"].(string))] = true
			for _, alias := range row["aliases"].([]any) {
				brands[dataset.LooseLogoKey(alias.(string))] = true
			}
		},
		"logos": func(row map[string]any) {
			if row["file"] != nil && row["exchange"] == "NSE" {
				tickers[row["ticker"].(string)] = true
			}
		},
	} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "data", name, "metadata.json"))
		if err != nil {
			t.Fatal(err)
		}
		var metadata struct{ Logos []map[string]any }
		if err := json.Unmarshal(raw, &metadata); err != nil {
			t.Fatal(err)
		}
		for _, row := range metadata.Logos {
			take(row)
		}
	}
	for name, ticker := range commonNames { // the fund houses among them
		if !tickers[ticker] {
			t.Errorf("%s: no NSE logo %s", name, ticker)
		}
	}

	file, err := os.Open(filepath.Join("..", "..", "data", "mutual-funds", "NAVAll.txt.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	house, issuers := "", map[string]string{}
	for lines := bufio.NewScanner(unzipped); lines.Scan(); {
		line := strings.TrimSpace(lines.Text())
		fields := strings.Split(line, ";")
		if len(fields) < 6 {
			if line != "" && !strings.Contains(line, "Schemes") && !strings.HasPrefix(line, "Interval Fund") {
				house = line
			}
			continue
		}
		for _, isin := range fields[1:3] {
			if !strings.HasPrefix(isin, "INF") || !isinPattern.MatchString(isin) {
				continue
			}
			if other := issuers[isin[:7]]; other != "" && other != house {
				t.Fatalf("%s is both %s and %s", isin[:7], other, house)
			}
			issuers[isin[:7]] = house
		}
	}
	if len(issuers) < 60 {
		t.Fatalf("only %d issuers", len(issuers))
	}
	missing := map[string]bool{}
	for _, house := range issuers {
		if !brands[dataset.LooseLogoKey(house)] && fundHouseCompanies[house] == "" {
			missing[house] = true
		}
	}
	for house := range missing {
		if !none[house] {
			t.Errorf("%s has no logo", house)
		}
	}
	for house := range none {
		if !missing[house] {
			t.Errorf("%s has a logo now: take it off the list", house)
		}
	}
}
