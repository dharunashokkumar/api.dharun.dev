package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func init() {
	mcpTestCalls["list_index_constituents"] = `{"index":"nifty-bank"}`
	mcpTestCalls["get_rbi_rates"] = `{"currency":"USD"}`
	mcpTestCalls["get_gold_silver_rates"] = `{}`
	mcpTestCalls["get_mutual_fund_returns"] = `{"code":"122639"}`
	mcpTestCalls["list_derivative_expiries"] = `{"year":2026,"month":3}`
	mcpTestCalls["find_tool"] = `{"task":"merge pdf"}`
}

func TestIndices(t *testing.T) {
	bank := expectStatus(t, "/v1/indices/nifty-bank", http.StatusOK).data(t)
	if bank["name"] != "Nifty Bank" || len(bank["members"].([]any)) < 10 {
		t.Errorf("bank %v", bank)
	}
	expectStatus(t, "/v1/indices/niftybank", http.StatusOK)
	of := expectStatus(t, "/v1/indices?symbol=AXISBANK", http.StatusOK).json(t)["data"].([]any)
	if len(of) != 2 {
		t.Errorf("AXISBANK is in %v", of)
	}
	expectStatus(t, "/v1/indices/nifty-moon", http.StatusNotFound)
	expectStatus(t, "/v1/indices?symbol=NOSUCH", http.StatusNotFound)
}

func TestNAVReturns(t *testing.T) {
	got := expectStatus(t, "/v1/mutual-funds/INF879O01027/returns", http.StatusOK).data(t)
	byPeriod := map[string]map[string]any{}
	for _, r := range got["returns"].([]any) {
		byPeriod[r.(map[string]any)["period"].(string)] = r.(map[string]any)
	}
	// The fixture grows 15% a year.
	for _, period := range []string{"1y", "3y", "5y"} {
		if cagr := byPeriod[period]["cagrPercent"].(float64); cagr < 14.5 || cagr > 15.5 {
			t.Errorf("%s CAGR %v", period, cagr)
		}
	}
	sips := got["sip"].([]any)
	if len(sips) < 3 {
		t.Fatalf("sip %v", sips)
	}
	if x := sips[0].(map[string]any)["xirrPercent"].(float64); x < 13 || x > 17 {
		t.Errorf("SIP XIRR %v", x)
	}
	history := expectStatus(t, "/v1/mutual-funds/122639/history?from=2026-10-01", http.StatusOK).json(t)
	if n := history["meta"].(map[string]any)["total"].(float64); n < 8 {
		t.Errorf("history %v", n)
	}
	expectStatus(t, "/v1/mutual-funds/130503/returns", http.StatusNotFound)
}

func TestBullion(t *testing.T) {
	got := expectStatus(t, "/v1/bullion", http.StatusOK).data(t)
	if got["date"] != "2026-11-11" {
		t.Fatalf("bullion %v", got)
	}
	first := got["rates"].([]any)[0].(map[string]any)
	if first["metal"] != "gold" || first["purity"] != "999" || first["karat"] != "24K" || first["perGram"].(float64) != 14080.5 || first["change"].(float64) != 685 {
		t.Errorf("gold %v", first)
	}
	history := expectStatus(t, "/v1/bullion/history?metal=gold&purity=999", http.StatusOK).json(t)
	if history["meta"].(map[string]any)["total"].(float64) != 3 {
		t.Errorf("history %v", history)
	}
	expectStatus(t, "/v1/bullion/history?metal=copper", http.StatusNotFound)
}

func TestBullionWeightsAndGST(t *testing.T) {
	rates := expectStatus(t, "/v1/bullion", http.StatusOK).data(t)["rates"].([]any)
	byMetal := map[string]map[string]any{}
	for _, r := range rates {
		rate := r.(map[string]any)
		byMetal[rate["metal"].(string)+rate["purity"].(string)] = rate
	}
	gold := byMetal["gold999"] // 140,805 for 10 grams
	taxed := gold["withGst"].(map[string]any)
	if gold["per8Grams"] != 112644.0 || gold["per10Grams"] != 140805.0 || taxed["gst"] != 3.0 || taxed["perGram"] != 14502.92 || taxed["per8Grams"] != 116023.32 || taxed["per10Grams"] != 145029.15 {
		t.Errorf("gold %v", gold)
	}
	silver := byMetal["silver999"]
	if silver == nil {
		t.Fatalf("no silver in %v", byMetal)
	}
	kilo := silver["rupees"].(float64)
	if silver["perKg"] != kilo || silver["per10Grams"] != nil || silver["withGst"].(map[string]any)["perKg"] != roundCents(kilo*1.03) || silver["withGst"].(map[string]any)["per8Grams"] != nil {
		t.Errorf("silver %v", silver)
	}
}

func TestNextBullionRate(t *testing.T) {
	at := func(s string) time.Time {
		t.Helper()
		when, err := time.ParseInLocation("2006-01-02 15:04", s, indiaTime)
		if err != nil {
			t.Fatal(err)
		}
		return when
	}
	for _, c := range []struct{ date, session, checked, now, want, expected string }{
		// A Friday after the PM rate: Monday's AM rate, at the first check after 12:05.
		{"2027-01-01", "PM", "2027-01-01 18:10", "2027-01-01 18:20", "2027-01-04 AM", "2027-01-04 12:10"},
		// The AM rate is in: the PM rate the same day.
		{"2027-01-04", "AM", "2027-01-04 12:30", "2027-01-04 12:40", "2027-01-04 PM", "2027-01-04 18:30"},
		// The check after noon found nothing yet: the next check.
		{"2027-01-01", "PM", "2027-01-04 12:10", "2027-01-04 12:20", "2027-01-04 AM", "2027-01-04 14:10"},
		// Hours late: that session was not held.
		{"2027-01-01", "PM", "2027-01-04 16:00", "2027-01-04 16:30", "2027-01-04 PM", "2027-01-04 18:00"},
		// 26 January is a central government holiday, a Tuesday in 2027.
		{"2027-01-25", "PM", "2027-01-25 18:00", "2027-01-25 18:30", "2027-01-27 AM", "2027-01-27 14:00"},
		// The server's own checks stopped: some time soon.
		{"2027-01-04", "AM", "2027-01-04 12:30", "2027-01-04 20:10", "2027-01-04 PM", "2027-01-04 20:30"},
	} {
		next, when, ok := nextBullionRate(c.date, c.session, at(c.checked), at(c.now), 2*time.Hour, testServer.centralHoliday)
		if !ok || next.Date+" "+next.Session != c.want || !next.Estimate || !when.Equal(at(c.expected)) {
			t.Errorf("after %s %s, at %s: %s %s at %s, want %s at %s", c.date, c.session, c.now, next.Date, next.Session, when.In(indiaTime).Format("2006-01-02 15:04"), c.want, c.expected)
		}
	}
	got := expectStatus(t, "/v1/bullion", http.StatusOK)
	data := got.data(t)
	if data["next"] == nil || data["lastChecked"] == nil {
		t.Errorf("no next or lastChecked: %v", data)
	}
	var age int
	if _, err := fmt.Sscanf(got.header.Get("Cache-Control"), "public, max-age=%d", &age); err != nil || age < 60 || age > 600 {
		t.Errorf("Cache-Control %q", got.header.Get("Cache-Control"))
	}
}

func TestBullionHistoryRange(t *testing.T) {
	dates := func(query string) []string {
		t.Helper()
		var out []string
		for _, r := range expectStatus(t, "/v1/bullion/history?"+query, http.StatusOK).data(t)["rates"].([]any) {
			rate := r.(map[string]any)
			out = append(out, rate["date"].(string)+rate["session"].(string))
		}
		return out
	}
	for query, want := range map[string]string{
		"from=2026-11-11":               "2026-11-11AM",
		"to=2026-11-10":                 "2026-11-10AM 2026-11-10PM",
		"from=2026-11-10&to=2026-11-11": "2026-11-10AM 2026-11-10PM 2026-11-11AM",
		"from=2020-01-01&to=2020-12-31": "",
		"days=1":                        "2026-11-10AM 2026-11-10PM 2026-11-11AM",
	} {
		if got := strings.Join(dates(query), " "); got != want {
			t.Errorf("%s: %s, want %s", query, got, want)
		}
	}
	expectStatus(t, "/v1/bullion/history?from=yesterday", http.StatusBadRequest)
	expectStatus(t, "/v1/bullion/history?from=2026-11-11&to=2026-11-10", http.StatusBadRequest)
	file := expectStatus(t, "/v1/bullion/history?metal=gold&purity=999&format=csv", http.StatusOK)
	if !strings.HasPrefix(string(file.body), "date,session,metal,purity,rupees,unit,perGram\n2026-11-10,AM,gold,999,139950,10 grams,13995\n") ||
		file.header.Get("Content-Disposition") != `attachment; filename="bullion-gold-999.csv"` {
		t.Errorf("csv %s %v", file.body, file.header)
	}
}

func TestRatesAndExpiries(t *testing.T) {
	rates := expectStatus(t, "/v1/rates", http.StatusOK).data(t)
	policy := rates["policy"].([]any)
	if len(policy) < 4 || len(rates["governmentBonds"].([]any)) < 3 {
		t.Errorf("rates %v", rates)
	}
	usd := expectStatus(t, "/v1/fx?currency=USD", http.StatusOK).json(t)["data"].([]any)
	if len(usd) != 1 || usd[0].(map[string]any)["rupees"].(float64) != 93.8075 {
		t.Errorf("usd %v", usd)
	}
	if history := expectStatus(t, "/v1/fx?currency=USD&days=7", http.StatusOK).json(t)["data"].([]any); len(history) != 2 {
		t.Errorf("history %v", history)
	}
	expectStatus(t, "/v1/fx?currency=XYZ", http.StatusBadRequest)
	march := expectStatus(t, "/v1/expiries?exchange=nse&year=2026&month=3", http.StatusOK).json(t)["data"].([]any)
	last := march[len(march)-1].(map[string]any)
	if len(march) != 5 || last["kind"] != "monthly" || last["date"] != "2026-03-31" && last["moved"] == nil {
		t.Errorf("march %v", march)
	}
	for _, e := range march {
		if e.(map[string]any)["moved"] != nil {
			t.Logf("moved: %v", e)
		}
	}
	expectStatus(t, "/v1/expiries?year=2024", http.StatusBadRequest)
	// A year without a list of holidays: the message names the exchange asked for.
	missing := string(expectStatus(t, "/v1/expiries?exchange=bse&year=2028", http.StatusNotFound).body)
	if !strings.Contains(missing, "BSE trading in 2028") || strings.Contains(missing, "NSE") || !strings.Contains(missing, "Years available: 2026.") {
		t.Errorf("BSE in 2028: %s", missing)
	}
}

func TestBankCodesAndSectors(t *testing.T) {
	micr := expectStatus(t, "/v1/micr/400240003", http.StatusOK).json(t)["data"].([]any)
	if len(micr) != 1 || micr[0].(map[string]any)["ifsc"] != "HDFC0000001" {
		t.Errorf("micr %v", micr)
	}
	if swift := expectStatus(t, "/v1/swift/HDFCINBB", http.StatusOK).json(t)["data"].([]any); len(swift) < 2 {
		t.Errorf("swift %v", swift)
	}
	expectStatus(t, "/v1/micr/12345", http.StatusBadRequest)
	sectors := expectStatus(t, "/v1/sectors", http.StatusOK).json(t)["data"].([]any)
	if len(sectors) == 0 {
		t.Fatal("no sectors")
	}
	name := sectors[0].(map[string]any)["sector"].(string)
	one := expectStatus(t, "/v1/sectors?sector="+url.QueryEscape(name), http.StatusOK).json(t)["data"].([]any)[0].(map[string]any)
	if len(one["largest"].([]any)) == 0 {
		t.Errorf("sector %v", one)
	}
}

func TestToolSets(t *testing.T) {
	found := expectStatus(t, "/v1/mcp-tools?q=gold%20rate", http.StatusOK).json(t)["data"].([]any)
	if len(found) == 0 || found[0].(map[string]any)["name"] != "get_gold_silver_rates" {
		t.Errorf("find %v", found)
	}
	list := request(t, http.MethodPost, "/mcp?tools=money", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, "Content-Type", "application/json")
	body := string(list.body)
	if !strings.Contains(body, "calculate_indian_money") || strings.Contains(body, "merge_pdfs") || !strings.Contains(body, "find_tool") {
		t.Errorf("money set: %s", clip(body, 300))
	}
	for _, tool := range mcpTools {
		if set := toolSet(tool.Name); set == "" {
			t.Errorf("%s has no set", tool.Name)
		}
	}
}
