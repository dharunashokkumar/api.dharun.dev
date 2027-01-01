package dataset

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

// oldMandiSpec is the mandi dataset as it was before the daily summary: the tables of the
// copies that servers hold, with the same Schema number.
var oldMandiSpec = &Spec{
	Name: "mandi", Schema: 1,
	DDL: `
CREATE TABLE prices (date TEXT NOT NULL, state TEXT NOT NULL, district TEXT NOT NULL, market TEXT NOT NULL, commodity TEXT NOT NULL,
  variety TEXT NOT NULL, grade TEXT NOT NULL, min_price REAL, max_price REAL, modal_price REAL,
  PRIMARY KEY (date, state, district, market, commodity, variety, grade)) WITHOUT ROWID;
CREATE INDEX prices_commodity ON prices(commodity COLLATE NOCASE, date);`,
	Main: "prices",
}

// testMandiDay makes a day's prices: 60 markets in two states, two varieties of Tomato
// and one of a commodity whose name has commas.
func testMandiDay(date string, base float64) []MandiPrice {
	var out []MandiPrice
	for i := 0; i < 60; i++ {
		state := "Tamil Nadu"
		if i%2 == 1 {
			state = "Karnataka"
		}
		price := func(add float64) *float64 { v := base + float64(i) + add; return &v }
		market := fmt.Sprintf("Market %02d", i)
		out = append(out,
			MandiPrice{date, state, "District", market, "Tomato", "Local", "FAQ", price(-50), price(50), price(0)},
			MandiPrice{date, state, "District", market, "Tomato", "Hybrid", "FAQ", price(-40), price(150), price(100)},
			MandiPrice{date, state, "District", market, "Sesamum(Sesame,Gingelly,Til)", "Other", "FAQ", price(0), nil, price(5)})
	}
	return out
}

// feed answers data.gov.in's address with a day's prices, as the platform writes them.
type feed struct{ prices []MandiPrice }

func (f *feed) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "api.data.gov.in" {
		return nil, errors.New("unexpected request to " + r.URL.Host)
	}
	records := []map[string]any{}
	if r.URL.Query().Get("offset") == "0" {
		for _, p := range f.prices {
			d, _ := time.Parse(time.DateOnly, p.Date)
			record := map[string]any{"arrival_date": d.Format("02/01/2006"), "state": p.State, "district": p.District, "market": p.Market,
				"commodity": p.Commodity, "variety": p.Variety, "grade": p.Grade, "min_price": p.Min, "modal_price": p.Modal, "max_price": "NA"}
			if p.Max != nil {
				record["max_price"] = *p.Max
			}
			records = append(records, record)
		}
	}
	raw, _ := json.Marshal(map[string]any{"status": "ok", "total": len(records), "records": records})
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(raw)), Request: r}, nil
}

func (f *feed) install(t *testing.T) {
	t.Setenv("DATA_GOV_IN_KEY", "test")
	spec := mustSpec(t, "mandi")
	original := spec.Import
	t.Cleanup(func() { spec.Import = original })
	spec.Import = func(im *Importer) (Source, error) {
		im.client = &http.Client{Transport: f}
		return original(im)
	}
}

func insertMandi(prices []MandiPrice) func(b *Builder) error {
	return func(b *Builder) error {
		for _, p := range prices {
			if _, err := b.Tx.Exec(`INSERT INTO prices VALUES (?,?,?,?,?,?,?,?,?,?)`, p.Date, p.State, p.District, p.Market, p.Commodity, p.Variety, p.Grade, p.Min, p.Max, p.Modal); err != nil {
				return err
			}
			b.Add("prices", 1)
		}
		return nil
	}
}

func scanInt(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

// The source gives one day at a time, so what a server holds exists nowhere else. The
// first refresh after the summary was added starts from a copy without it, and must keep
// every day: in full for 30 days, summed up beyond that.
func TestMandiRefreshFromACopyWithoutTheSummary(t *testing.T) {
	spec := mustSpec(t, "mandi")
	live := t.TempDir()
	day := func(n int) string {
		return time.Date(2026, 12, 2+n, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}
	var held []MandiPrice
	for n := 0; n < 30; n++ {
		held = append(held, testMandiDay(day(n), 1000+float64(n)*10)...)
	}
	at := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	old := *oldMandiSpec
	old.Build = insertMandi(held)
	if _, _, err := Build(&old, BuildOptions{Dir: t.TempDir(), Out: filepath.Join(live, LiveName("mandi", at)),
		Source: Source{Name: "old copy", Version: "old", Retrieved: at.Format(time.RFC3339)}}); err != nil {
		t.Fatal(err)
	}
	// The old copy is in use as it is: no new Schema number puts it aside.
	if _, meta, isLive, ok := Current(spec, "", live); !ok || !isLive || meta.Source.Name != "old copy" {
		t.Fatalf("the copy a server holds is not served: %v %+v", ok, meta)
	}

	source := &feed{}
	source.install(t)
	refresh := func(now time.Time) RefreshResult {
		t.Helper()
		results, err := Refresh(RefreshOptions{LiveDir: live, Only: []string{"mandi"}, Now: now})
		if err != nil || len(results) != 1 {
			t.Fatalf("refresh: %v, %d results", err, len(results))
		}
		return results[0]
	}
	open := func() *sql.DB {
		t.Helper()
		path, _, _, ok := Current(spec, "", live)
		if !ok {
			t.Fatal("no copy in use")
		}
		db, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	tomato := func(db *sql.DB, state, date string) MandiDaily {
		t.Helper()
		n, _ := MandiDay(date)
		var d MandiDaily
		if err := db.QueryRow(`SELECT markets, min_price, max_price, modal_price FROM daily
WHERE commodity = (SELECT id FROM daily_names WHERE kind = 'commodity' AND name = 'tomato')
AND state = coalesce((SELECT id FROM daily_names WHERE kind = 'state' AND name = ?), 0) AND day = ?`, state, n).Scan(&d.Markets, &d.Min, &d.Max, &d.Modal); err != nil {
			t.Fatalf("tomato %q %s: %v", state, date, err)
		}
		return d
	}

	// The same day as before is still on offer: the summary is made all the same.
	source.prices = testMandiDay(day(29), 1290)
	if result := refresh(at.Add(3 * time.Hour)); result.Outcome != "updated" {
		t.Fatalf("first refresh: %s (%v)", result.Outcome, result.Err)
	}
	db := open()
	if got := scanInt(t, db, `SELECT count(DISTINCT date) FROM prices`); got != 30 {
		t.Errorf("%d days of prices, want 30", got)
	}
	if got := scanInt(t, db, `SELECT count(DISTINCT day) FROM daily`); got != 30 {
		t.Errorf("%d days summed up, want 30", got)
	}
	if result := refresh(at.Add(6 * time.Hour)); result.Outcome != "unchanged" {
		t.Errorf("the same feed again: %s (%v)", result.Outcome, result.Err)
	}

	// A new day pushes the oldest out of the prices; its summary stays.
	source.prices = testMandiDay(day(30), 2000)
	source.prices = append(source.prices, MandiPrice{"2062-01-01", "Tamil Nadu", "District", "Market 00", "Tomato", "Local", "FAQ", nil, nil, nil})
	if result := refresh(at.Add(24 * time.Hour)); result.Outcome != "updated" {
		t.Fatalf("second refresh: %s (%v)", result.Outcome, result.Err)
	}
	db = open()
	if first := scanInt(t, db, `SELECT count(*) FROM prices WHERE date = ?`, day(0)); first != 0 {
		t.Errorf("%d prices of the day that fell out", first)
	}
	if got := scanInt(t, db, `SELECT count(DISTINCT date) FROM prices`); got != 30 {
		t.Errorf("%d days of prices, want 30 (a date in the future must not count)", got)
	}
	if got := scanInt(t, db, `SELECT count(DISTINCT day) FROM daily`); got != 31 {
		t.Errorf("%d days summed up, want 31", got)
	}
	// Day 0: markets 0 to 59, prices 1000+i with one variety 100 dearer.
	india := tomato(db, "", day(0))
	if india.Markets != 60 || *india.Min != 950 || *india.Max != 1209 || math.Abs(*india.Modal-1079.5) > 0.001 {
		t.Errorf("all India on the first day: %d %v %v %v", india.Markets, *india.Min, *india.Max, *india.Modal)
	}
	if tn := tomato(db, "Tamil Nadu", day(0)); tn.Markets != 30 || *tn.Max != 1208 || *tn.Modal != 1079 {
		t.Errorf("Tamil Nadu on the first day: %d %v %v", tn.Markets, *tn.Max, *tn.Modal)
	}

	// A first refresh that is itself on a new day works the lost day out from the prices.
	live = t.TempDir()
	if _, _, err := Build(&old, BuildOptions{Dir: t.TempDir(), Out: filepath.Join(live, LiveName("mandi", at)),
		Source: Source{Name: "old copy", Version: "old", Retrieved: at.Format(time.RFC3339)}}); err != nil {
		t.Fatal(err)
	}
	if result := refresh(at.Add(24 * time.Hour)); result.Outcome != "updated" {
		t.Fatalf("first refresh on a new day: %s (%v)", result.Outcome, result.Err)
	}
	direct := open()
	if got := scanInt(t, direct, `SELECT count(DISTINCT day) FROM daily`); got != 31 {
		t.Errorf("%d days summed up from the old copy, want 31", got)
	}
	if again := tomato(direct, "", day(0)); *again.Modal != *india.Modal || again.Markets != india.Markets {
		t.Errorf("the day that fell out: %+v, want %+v", again, india)
	}

	// Check holds back a copy that lost days.
	if err := checkMandi(db, direct); err != nil {
		t.Errorf("two copies with the same days: %v", err)
	}
	live = t.TempDir()
	if result := refresh(at.Add(24 * time.Hour)); result.Outcome != "updated" {
		t.Fatalf("a server with no copy: %s (%v)", result.Outcome, result.Err)
	}
	if err := checkMandi(db, open()); err == nil {
		t.Error("a copy that lost 30 days passed the check")
	}
}

// The summary keeps three years and lets older days go.
func TestMandiSummaryIsKeptThreeYears(t *testing.T) {
	source := &feed{prices: testMandiDay("2026-12-31", 1000)}
	source.install(t)
	live := t.TempDir()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	spec := *mustSpec(t, "mandi")
	held := testMandiDay("2026-12-30", 1000)
	spec.Build = func(b *Builder) error {
		if err := insertMandi(held)(b); err != nil {
			return err
		}
		if err := buildMandiDaily(b); err != nil {
			return err
		}
		for _, date := range []string{"2023-12-30", "2023-12-31", "2025-06-01"} {
			day, _ := MandiDay(date)
			if _, err := b.Tx.Exec(`INSERT INTO daily SELECT commodity, state, ?, markets, 7, 9, 8 FROM daily WHERE day = (SELECT max(day) FROM daily)`, day); err != nil {
				return err
			}
		}
		return nil
	}
	if _, _, err := Build(&spec, BuildOptions{Dir: t.TempDir(), Out: filepath.Join(live, LiveName("mandi", now.Add(-24*time.Hour))),
		Source: Source{Name: "held", Version: "held", Retrieved: now.Add(-24 * time.Hour).Format(time.RFC3339)}}); err != nil {
		t.Fatal(err)
	}
	results, err := Refresh(RefreshOptions{LiveDir: live, Only: []string{"mandi"}, Now: now})
	if err != nil || results[0].Outcome != "updated" {
		t.Fatalf("refresh: %v %+v", err, results)
	}
	path, _, _, _ := Current(&spec, "", live)
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for date, want := range map[string]int{"2023-12-30": 0, "2023-12-31": 6, "2025-06-01": 6, "2026-12-30": 6, "2026-12-31": 6} {
		day, _ := MandiDay(date)
		// Two commodities, each in two states and in all of India.
		if got := scanInt(t, db, `SELECT count(*) FROM daily WHERE day = ?`, day); got != want {
			t.Errorf("%s: %d rows, want %d", date, got, want)
		}
	}
	if n := scanInt(t, db, `SELECT count(*) FROM daily_names`); n != 4 {
		t.Errorf("%d names, want 4: names must not be numbered twice", n)
	}
}

func TestMandiDayRoundTrip(t *testing.T) {
	for _, date := range []string{"1970-01-01", "2024-02-29", "2026-12-31"} {
		day, err := MandiDay(date)
		if err != nil || MandiDate(day) != date {
			t.Errorf("%s -> %d -> %s (%v)", date, day, MandiDate(day), err)
		}
	}
}

// IBJA shows only today's rates. A refresh keeps every earlier one, however old.
func TestBullionKeepsItsWholeHistory(t *testing.T) {
	spec := mustSpec(t, "bullion")
	live := t.TempDir()
	start := time.Date(2014, 1, 1, 0, 0, 0, 0, time.UTC)
	held := *spec
	const days = 13 * 365
	held.Build = func(b *Builder) error {
		for i := 0; i < days; i++ {
			for _, purity := range []string{"999", "916"} {
				if _, err := b.Tx.Exec(`INSERT INTO rates VALUES (?,?,?,?,?,?)`, start.AddDate(0, 0, i).Format(time.DateOnly), "AM", "gold", purity, 50000+i, "10 grams"); err != nil {
					return err
				}
				b.Add("rates", 1)
			}
		}
		return nil
	}
	at := start.AddDate(0, 0, days)
	if _, _, err := Build(&held, BuildOptions{Dir: t.TempDir(), Out: filepath.Join(live, LiveName("bullion", at)), Source: Source{Retrieved: at.Format(time.RFC3339)}}); err != nil {
		t.Fatal(err)
	}
	page := ""
	for i, purity := range []string{"999", "995", "916", "750", "585"} {
		page += fmt.Sprintf(`<span id="lblGold%s_AM">1,2%d,841</span>`, purity, i)
	}
	original := spec.Import
	defer func() { spec.Import = original }()
	spec.Import = func(im *Importer) (Source, error) {
		im.client = &http.Client{Transport: pageTransport(page)}
		return original(im)
	}
	results, err := Refresh(RefreshOptions{LiveDir: live, Only: []string{"bullion"}, Now: at.Add(30 * time.Hour)})
	if err != nil || results[0].Outcome != "updated" {
		t.Fatalf("refresh: %v %+v", err, results)
	}
	if got := results[0].Meta.Counts["rates"]; got != 2*days+5 {
		t.Errorf("%d rates, want %d", got, 2*days+5)
	}
}
