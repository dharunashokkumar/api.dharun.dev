package api

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dharunashokkumar/api.dharun.dev/internal/dataset"
)

// oldMandiCopy writes a copy of the mandi dataset as servers hold it from before the daily
// summary was added: 30 days up to 2026-12-31, the same Schema number, no daily tables.
func oldMandiCopy(t *testing.T, live string) {
	t.Helper()
	spec := &dataset.Spec{Name: "mandi", Schema: 1, DDL: `
CREATE TABLE prices (date TEXT NOT NULL, state TEXT NOT NULL, district TEXT NOT NULL, market TEXT NOT NULL, commodity TEXT NOT NULL,
  variety TEXT NOT NULL, grade TEXT NOT NULL, min_price REAL, max_price REAL, modal_price REAL,
  PRIMARY KEY (date, state, district, market, commodity, variety, grade)) WITHOUT ROWID;
CREATE INDEX prices_commodity ON prices(commodity COLLATE NOCASE, date);`,
		Build: func(b *dataset.Builder) error {
			for n := 0; n < 30; n++ {
				for _, p := range mandiTestDay(time.Date(2026, 12, 2+n, 0, 0, 0, 0, time.UTC), 1000+float64(n)*10) {
					if _, err := b.Tx.Exec(`INSERT INTO prices VALUES (?,?,?,?,?,?,?,?,?,?)`, p.Date, p.State, p.District, p.Market, p.Commodity, p.Variety, p.Grade, p.Min, p.Max, p.Modal); err != nil {
						return err
					}
					b.Add("prices", 1)
				}
			}
			return nil
		}}
	at := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	if _, _, err := dataset.Build(spec, dataset.BuildOptions{Dir: t.TempDir(), Out: filepath.Join(live, dataset.LiveName("mandi", at)),
		Source: dataset.Source{Name: "old copy", Licence: "test", Version: "old", Retrieved: at.Format(time.RFC3339)}}); err != nil {
		t.Fatal(err)
	}
}

// mandiTestDay is a day's prices: a market whose town has a post office in the fixtures
// (Namakkal), one that only its district places (Chennai), one in no known district, and
// 40 more markets of Delhi to make a feed of a believable size.
func mandiTestDay(day time.Time, base float64) []dataset.MandiPrice {
	var out []dataset.MandiPrice
	add := func(state, district, market, commodity string, price float64) {
		lo, hi := price-100, price+100
		out = append(out, dataset.MandiPrice{Date: day.Format(time.DateOnly), State: state, District: district, Market: market, Commodity: commodity,
			Variety: "Other", Grade: "FAQ", Min: &lo, Max: &hi, Modal: &price})
	}
	for _, commodity := range []string{"Tomato", "Onion", "Bhindi(Ladies Finger)", "Sesamum(Sesame,Gingelly,Til)", "Paddy(Common)", "Paddy(Basmati)", "buttery", "Butter"} {
		add("Tamil Nadu", "Namakkal", "Namakkal(Uzhavar Sandhai )", commodity, base)
		add("Tamil Nadu", "Chennai", "Koyambedu(F&V) APMC", commodity, base+200)
		add("Keralam", "Nowhere", "=cmd Market", commodity, base+400)
	}
	for i := 0; i < 40; i++ {
		for _, commodity := range []string{"Potato", "Tomato", "Onion"} {
			add("NCT of Delhi", "New Delhi", "Stall "+strconv.Itoa(10+i), commodity, base+600)
		}
	}
	return out
}

func mandiFeed(t *testing.T, prices []dataset.MandiPrice) http.RoundTripper {
	return roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.data.gov.in" {
			return nil, errors.New("unexpected request to " + r.URL.Host)
		}
		records := []map[string]any{}
		for _, p := range prices {
			d, _ := time.Parse(time.DateOnly, p.Date)
			records = append(records, map[string]any{"arrival_date": d.Format("02/01/2006"), "state": p.State, "district": p.District, "market": p.Market,
				"commodity": p.Commodity, "variety": p.Variety, "grade": p.Grade, "min_price": *p.Min, "max_price": *p.Max, "modal_price": *p.Modal})
		}
		raw, _ := json.Marshal(map[string]any{"status": "ok", "total": len(records), "records": records})
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(raw)), Request: r}, nil
	})
}

type roundTrip func(r *http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// mandiAnswer is the parts of an answer these tests read.
type mandiAnswer struct {
	Data json.RawMessage `json:"data"`
	Meta struct {
		Total   int          `json:"total"`
		Note    string       `json:"note"`
		Matched []mandiMatch `json:"matched"`
	} `json:"meta"`
}

func askServer(t *testing.T, server *Server, path string, want int, data any) mandiAnswer {
	t.Helper()
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != want {
		t.Fatalf("GET %s = %d, want %d: %s", path, recorder.Code, want, clip(recorder.Body.String(), 300))
	}
	var answer mandiAnswer
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	if data != nil && want == http.StatusOK {
		if err := json.Unmarshal(answer.Data, data); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}
	return answer
}

// A server whose own copy was built before the daily summary answers everything from it,
// goes on answering after the first refresh, and has lost no day.
func TestMandiBeforeAndAfterTheFirstRefresh(t *testing.T) {
	live := t.TempDir()
	oldMandiCopy(t, live)
	server := newTestServer(Config{DataDir: live, RateLimitPerMinute: 10000})
	t.Cleanup(server.Close)

	type history struct {
		Commodity string     `json:"commodity"`
		State     string     `json:"state"`
		Days      []mandiDay `json:"days"`
	}
	read := func(path string) history {
		t.Helper()
		var h history
		askServer(t, server, path, http.StatusOK, &h)
		return h
	}
	var rows []mandiView
	var near []mandiNear
	check := func(when string, newest string, days int) {
		t.Helper()
		askServer(t, server, "/v1/mandi?commodity=tamatar&state=TN", http.StatusOK, &rows)
		if len(rows) != 2 || rows[0].Date != newest || rows[0].Commodity != "Tomato" {
			t.Errorf("%s: prices %+v", when, rows)
		}
		h := read("/v1/mandi/history?commodity=Tomato&days=1095")
		if len(h.Days) != days || h.State != "All India" || h.Days[0].Date != "2026-12-02" || h.Days[len(h.Days)-1].Date != newest {
			t.Fatalf("%s: %d days of history, want %d", when, len(h.Days), days)
		}
		// 43 markets on the first day: 40 at 1600, and 1000, 1200 and 1400.
		if d := h.Days[0]; d.Markets != 43 || *d.Min != 900 || *d.Max != 1700 || *d.Modal != 1572.09 {
			t.Errorf("%s: the first day %d %v %v %v", when, d.Markets, *d.Min, *d.Max, *d.Modal)
		}
		if h := read("/v1/mandi/history?commodity=vengayam&state=tamil%20nadu&days=7"); len(h.Days) != 7 || h.Commodity != "Onion" || h.State != "Tamil Nadu" || h.Days[0].Markets != 2 {
			t.Errorf("%s: onion in Tamil Nadu %+v", when, h)
		}
		askServer(t, server, "/v1/mandi/near?pincode=637001&commodity=Tomato", http.StatusOK, &near)
		if len(near) != 10 || near[0].District != "Namakkal" {
			t.Errorf("%s: near %+v", when, near)
		}
	}
	check("before", "2026-12-31", 30)

	t.Setenv("DATA_GOV_IN_KEY", "test")
	original := http.DefaultTransport
	http.DefaultTransport = mandiFeed(t, mandiTestDay(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), 3000))
	results, err := dataset.Refresh(dataset.RefreshOptions{LiveDir: live, Only: []string{"mandi"}, Now: time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)})
	http.DefaultTransport = original
	if err != nil || results[0].Outcome != "updated" {
		t.Fatalf("refresh: %v %+v", err, results)
	}
	for _, name := range server.store.reload() {
		server.store.notify(name)
	}
	if !server.data("mandi").hasMandiDaily() {
		t.Fatal("the refreshed copy is not in use")
	}
	check("after", "2027-01-01", 31)
	askServer(t, server, "/v1/mandi?commodity=Tomato&date=2026-12-02", http.StatusOK, &rows)
	if len(rows) != 0 {
		t.Errorf("full prices of a day beyond 30 are still there: %d", len(rows))
	}
}

func mandiServer(t *testing.T) *Server {
	t.Helper()
	live := t.TempDir()
	oldMandiCopy(t, live)
	server := newTestServer(Config{DataDir: live, RateLimitPerMinute: 10000})
	t.Cleanup(server.Close)
	return server
}

func TestMandiSeveralCommodities(t *testing.T) {
	server := mandiServer(t)
	names := func(query string) []string {
		t.Helper()
		var rows []mandiView
		askServer(t, server, "/v1/mandi?state=Tamil%20Nadu&"+query, http.StatusOK, &rows)
		var out []string
		for _, row := range rows {
			if !slices.Contains(out, row.Commodity) {
				out = append(out, row.Commodity)
			}
		}
		slices.Sort(out)
		return out
	}
	for query, want := range map[string]string{
		"commodity=Tomato":                                     "Tomato",
		"commodity=Tomato&commodity=onion":                     "Onion|Tomato",
		"commodity=Tomato,Onion":                               "Onion|Tomato",
		"commodity=Sesamum(Sesame,Gingelly,Til)":               "Sesamum(Sesame,Gingelly,Til)",
		"commodity=Tomato,sesamum(sesame, gingelly, til),okra": "Bhindi(Ladies Finger)|Sesamum(Sesame,Gingelly,Til)|Tomato",
		"commodity=paddy(dhan)(common)":                        "Paddy(Common)",
		"commodity=buttery":                                    "buttery",
		"commodity=Tomato,nonsuchthing":                        "Tomato",
		"commodity=":                                           "Bhindi(Ladies Finger)|Butter|Onion|Paddy(Basmati)|Paddy(Common)|Sesamum(Sesame,Gingelly,Til)|Tomato|buttery",
	} {
		if got := strings.Join(names(strings.ReplaceAll(query, " ", "%20")), "|"); got != want {
			t.Errorf("%s gave %s, want %s", query, got, want)
		}
	}
	// Two commodities are not cut at the 100 rows one of them has as its default.
	var rows []mandiView
	if got := askServer(t, server, "/v1/mandi?commodity=Tomato,Onion,Potato", http.StatusOK, &rows); len(rows) != 126 || got.Meta.Total != 126 {
		t.Errorf("%d rows of %d", len(rows), got.Meta.Total)
	}
	askServer(t, server, "/v1/mandi?commodity="+manyNames(51), http.StatusBadRequest, nil)
}

func manyNames(n int) string {
	var out strings.Builder
	for i := 0; i < n; i++ {
		out.WriteString("zz" + strconv.Itoa(i) + ",")
	}
	return out.String()
}

func TestMandiNames(t *testing.T) {
	server := mandiServer(t)
	for asked, want := range map[string]string{
		"bhindi": "Bhindi(Ladies Finger)", "OKRA": "Bhindi(Ladies Finger)", "भिंडी": "Bhindi(Ladies Finger)", "வெண்டைக்காய்": "Bhindi(Ladies Finger)",
		"pyaz": "Onion", "प्याज": "Onion", "प्याज़": "Onion", "வெங்காயம்": "Onion", "onions": "Onion", "Vengayam": "Onion",
		"thakkali": "Tomato", "தக்காளி": "Tomato", "टमाटर": "Tomato", "tomatoes": "Tomato",
		"aloo": "Potato", "आलू": "Potato", "உருளைக்கிழங்கு": "Potato", "paddy": "Paddy(Common)", "நெல்": "Paddy(Common)", "basmati paddy": "Paddy(Basmati)",
		"Paddy (Common)": "Paddy(Common)",
	} {
		got := askServer(t, server, "/v1/mandi?commodity="+url.QueryEscape(asked), http.StatusOK, nil)
		if len(got.Meta.Matched) != 1 || got.Meta.Matched[0].Commodity != want || got.Meta.Matched[0].Asked != asked || got.Meta.Total == 0 {
			t.Errorf("%s: %+v, want %s", asked, got.Meta.Matched, want)
		}
	}
	// A name that is not known answers as before, with help.
	got := askServer(t, server, "/v1/mandi?commodity=Tomatto", http.StatusOK, nil)
	if got.Meta.Total != 0 || !slices.Contains(got.Meta.Matched[0].Suggestions, "Tomato") || got.Meta.Matched[0].Commodity != "" || !strings.Contains(got.Meta.Note, "Tomato") {
		t.Errorf("tomatto: %+v", got.Meta)
	}
	// One that is known, on a day nobody sold it, says when it last was.
	got = askServer(t, server, "/v1/mandi?commodity=buttery&date=2026-11-01", http.StatusOK, nil)
	if got.Meta.Total != 0 || got.Meta.Matched[0].LastReported != "2026-12-31" {
		t.Errorf("buttery: %+v", got.Meta)
	}
}

// Every everyday word belongs to one commodity, and none of them hides another
// commodity's own name.
func TestMandiAliasesAreUnambiguous(t *testing.T) {
	owner := map[string]string{}
	for _, entry := range mandiAliases {
		for _, word := range strings.Split(entry.words, ";") {
			key := foldCommodity(word)
			if key == "" {
				t.Errorf("an empty word for %s", entry.names[0])
			}
			if other, taken := owner[key]; taken && other != entry.names[0] {
				t.Errorf("%q is both %s and %s", word, other, entry.names[0])
			}
			owner[key] = entry.names[0]
		}
	}
	for _, entry := range mandiAliases {
		for _, name := range entry.names {
			if other, taken := owner[foldCommodity(name)]; taken && other != entry.names[0] {
				t.Errorf("the name %s is also a word for %s", name, other)
			}
		}
	}
}

func TestMandiCSV(t *testing.T) {
	server := mandiServer(t)
	ask := func(path, encoding string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Accept-Encoding", encoding)
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, r)
		return recorder
	}
	got := ask("/v1/mandi?format=csv", "")
	if got.Code != http.StatusOK || got.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		got.Header().Get("Content-Disposition") != `attachment; filename="mandi-2026-12-31.csv"` {
		t.Fatalf("csv: %d %v", got.Code, got.Header())
	}
	records, err := csv.NewReader(got.Body).ReadAll()
	if err != nil || len(records) != 1+24+120 { // a header, and every row of the day: more than the 100 of JSON
		t.Fatalf("%d records (%v)", len(records), err)
	}
	if strings.Join(records[0], ",") != "date,state,district,market,commodity,variety,grade,min_price,max_price,modal_price" {
		t.Errorf("header %v", records[0])
	}
	formula := false
	for _, record := range records[1:] {
		if strings.HasPrefix(record[3], "=") {
			t.Errorf("a cell a spreadsheet would run: %v", record)
		}
		formula = formula || record[3] == "'=cmd Market"
	}
	if !formula {
		t.Error("the market that starts like a formula is missing")
	}
	if zipped := ask("/v1/mandi?format=csv", "gzip"); zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("not gzipped: %v", zipped.Header())
	}
	if filtered, _ := csv.NewReader(ask("/v1/mandi?format=csv&commodity=Tomato&state=Tamil%20Nadu&date=2026-12-30", "").Body).ReadAll(); len(filtered) != 3 {
		t.Errorf("filtered: %v", filtered)
	}
	if limited, _ := csv.NewReader(ask("/v1/mandi?format=csv&limit=5", "").Body).ReadAll(); len(limited) != 6 {
		t.Errorf("limited: %d", len(limited))
	}
	if got := ask("/v1/mandi?format=xml", ""); got.Code != http.StatusBadRequest {
		t.Errorf("format=xml: %d", got.Code)
	}
}

func TestMandiNear(t *testing.T) {
	server := mandiServer(t)
	var near []mandiNear
	got := askServer(t, server, "/v1/mandi/near?pincode=637001&commodity=bhindi", http.StatusOK, &near)
	if len(near) != 2 {
		t.Fatalf("near %+v", near)
	}
	home, chennai := near[0], near[1]
	if home.Market != "Namakkal(Uzhavar Sandhai )" || home.Place != "town" || home.DistanceKM > 3 || home.Date != "2026-12-31" ||
		len(home.Prices) != 1 || home.Prices[0].Commodity != "Bhindi(Ladies Finger)" || *home.Prices[0].Modal != 1290 {
		t.Errorf("the market in town: %+v", home)
	}
	if chennai.District != "Chennai" || chennai.Place != "district" || chennai.DistanceKM < 250 || chennai.DistanceKM > 400 {
		t.Errorf("the market placed by its district: %+v", chennai)
	}
	if !strings.Contains(got.Meta.Note, "1 markets") {
		t.Errorf("the market that could not be placed is not mentioned: %s", got.Meta.Note)
	}
	// Without a commodity: everything the nearest markets sold.
	askServer(t, server, "/v1/mandi/near?pincode=637001&limit=1", http.StatusOK, &near)
	if len(near) != 1 || len(near[0].Prices) != 8 {
		t.Errorf("everything in the nearest market: %+v", near)
	}
	askServer(t, server, "/v1/mandi/near?lat=28.63&lng=77.21&commodity=Potato&limit=3", http.StatusOK, &near)
	if len(near) != 3 || near[0].District != "New Delhi" {
		t.Errorf("near a point: %+v", near)
	}
	askServer(t, server, "/v1/mandi/near", http.StatusBadRequest, nil)
	askServer(t, server, "/v1/mandi/near?pincode=12", http.StatusBadRequest, nil)
	askServer(t, server, "/v1/mandi/near?pincode=999998", http.StatusNotFound, nil)
	askServer(t, server, "/v1/mandi/history", http.StatusBadRequest, nil)
	askServer(t, server, "/v1/mandi/history?commodity=Tomato,Onion", http.StatusBadRequest, nil)
	askServer(t, server, "/v1/mandi/history?commodity=Tomato&days=2000", http.StatusBadRequest, nil)
}

func TestMarketTown(t *testing.T) {
	for market, want := range map[string]string{
		"Namakkal(Uzhavar Sandhai )": "namakkal", "APMC Pathardi": "pathardi", "Belgaum APMC": "belgaum", "A.Jattihalli(Uzhavar Sandhai )": "ajattihalli",
	} {
		if got := foldCommodity(marketWords.ReplaceAllString(market, " ")); got != want {
			t.Errorf("%s is %s, want %s", market, got, want)
		}
	}
	// Two villages of one name, far apart: no telling which, so neither.
	here := district{offices: []districtPost{{"rampur", "", 2, 25, 80}, {"rampur", "", 2, 25.5, 80}, {"sitapur", "", 2, 25, 80}, {"sitapur", "", 0, 25.2, 80}}}
	if _, _, ok := here.town("Rampur APMC"); ok {
		t.Error("an ambiguous town was placed")
	}
	if lat, _, ok := here.town("Sitapur APMC"); !ok || lat != 25.2 {
		t.Error("the head office does not count before the branch office")
	}
}

func TestPlacingDistricts(t *testing.T) {
	posts := []string{"Ahmednagar", "Aurangabad", "Kozhikode", "Shahdol", "Adilabad", "Kumuram Bheem Asifabad", "Kurnool"}
	for _, c := range []struct {
		state, district, want string
		whole                 bool
	}{
		{"MH", "Ahilyanagar", "Ahmednagar", true},          // renamed
		{"KL", "Kozhikode(Calicut)", "Kozhikode", true},    // brackets
		{"MP", "Shehdol", "Shahdol", true},                 // spelling
		{"TS", "Asifabad", "Kumuram Bheem Asifabad", true}, // not Adilabad, two letters away
		{"AP", "Nandyal", "Kurnool", false},                // cut out of another
		{"MH", "Nowhere", "", false},
	} {
		names, whole := matchDistrict(posts, c.state, c.district)
		if strings.Join(names, "|") != c.want || whole != c.whole {
			t.Errorf("%s %s: %v %v", c.state, c.district, names, whole)
		}
	}

	// Most of the directory's positions for a district may be one filler: they do not count.
	var offices []districtPost
	for i := 0; i < 60; i++ {
		offices = append(offices, districtPost{lat: 15.5934, lng: 73.26 + float64(i)/1000})
	}
	for i := 0; i < 20; i++ {
		offices = append(offices, districtPost{lat: 22.3 + float64(i)/100, lng: 73.2 + float64(i)/100})
	}
	if centre, ok := crowd(offices); !ok || distanceKm(centre[0], centre[1], 22.395, 73.295) > 2 {
		t.Errorf("the middle is %v %v", centre, ok)
	}
	if _, ok := crowd([]districtPost{{lat: 10, lng: 70}, {lat: 20, lng: 80}, {lat: 30, lng: 75}, {lat: 25, lng: 90}}); ok {
		t.Error("a scattered district has a middle")
	}
}

// One tool covers several addresses: the arguments decide which.
func TestPriceToolAddresses(t *testing.T) {
	for _, c := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"get_mandi_prices", map[string]any{"commodity": "okra,pyaz", "state": "TN", "date": "2026-12-31"}, "/v1/mandi?commodity=okra%2Cpyaz&date=2026-12-31&state=TN"},
		{"get_mandi_prices", map[string]any{"commodity": "okra", "state": "TN", "days": 90.0}, "/v1/mandi/history?commodity=okra&days=90&state=TN"},
		{"get_mandi_prices", map[string]any{"commodity": "okra", "pincode": "637001"}, "/v1/mandi/near?commodity=okra&pincode=637001"},
		{"get_gold_silver_rates", map[string]any{}, "/v1/bullion"},
		{"get_gold_silver_rates", map[string]any{"from": "2026-11-10", "to": "2026-11-11"}, "/v1/bullion/history?from=2026-11-10&to=2026-11-11"},
	} {
		i := slices.IndexFunc(mcpTools, func(tool mcpTool) bool { return tool.Name == c.tool })
		if i < 0 {
			t.Fatalf("no tool %s", c.tool)
		}
		tool, got := mcpTools[i], ""
		var err error
		if tool.send != nil {
			var request toolRequest
			request, err = tool.send(c.args)
			got = request.path
		} else {
			got, err = tool.path(c.args)
		}
		if err != nil || got != c.want {
			t.Errorf("%s %v: %s, %v; want %s", c.tool, c.args, got, err, c.want)
		}
	}
}
