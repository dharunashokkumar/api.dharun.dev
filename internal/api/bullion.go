package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/api.dharun.dev/internal/dataset"
)

// Gold, silver and platinum rates from IBJA (the server-only bullion dataset).

func (s *Server) registerBullion() {
	s.handle("bullion", costLight, "GET /v1/bullion", s.handleBullion)
	s.handle("bullion", costLight, "GET /v1/bullion/history", s.handleBullionHistory)
}

var karats = map[string]string{"999": "24K", "995": "23.9K", "916": "22K", "750": "18K", "585": "14K"}

type bullionView struct {
	Metal    string   `json:"metal"`
	Purity   string   `json:"purity"`
	Karat    string   `json:"karat,omitempty"`
	Session  string   `json:"session"`
	Rupees   float64  `json:"rupees"`
	Unit     string   `json:"unit"`
	PerGram  float64  `json:"perGram"`
	Change   *float64 `json:"change,omitempty"` // from the session before
	Previous string   `json:"previousDate,omitempty"`
	// Gold and platinum have a price for 8 and 10 grams (8 is a sovereign);
	// silver for a kilogram.
	Per8Grams  float64    `json:"per8Grams,omitempty"`
	Per10Grams float64    `json:"per10Grams,omitempty"`
	PerKg      float64    `json:"perKg,omitempty"`
	WithGST    bullionGST `json:"withGst"`
}

// bullionGST is the same rate with GST added, before making charges.
type bullionGST struct {
	GST        int     `json:"gst"` // percent
	PerGram    float64 `json:"perGram"`
	Per8Grams  float64 `json:"per8Grams,omitempty"`
	Per10Grams float64 `json:"per10Grams,omitempty"`
	PerKg      float64 `json:"perKg,omitempty"`
}

const bullionGSTPercent = 3

// weigh fills the prices by weight. Each comes from the published rate, not from a
// price already rounded.
func (v *bullionView) weigh() {
	gram := v.Rupees / gramsIn(v.Unit)
	taxed := gram * (100 + bullionGSTPercent) / 100
	v.PerGram = roundCents(gram)
	v.WithGST = bullionGST{GST: bullionGSTPercent, PerGram: roundCents(taxed)}
	if v.Metal == "silver" {
		v.PerKg, v.WithGST.PerKg = roundCents(gram*1000), roundCents(taxed*1000)
		return
	}
	v.Per8Grams, v.WithGST.Per8Grams = roundCents(gram*8), roundCents(taxed*8)
	v.Per10Grams, v.WithGST.Per10Grams = roundCents(gram*10), roundCents(taxed*10)
}

// bullionNext is when the next rate should come, so a program knows when to ask again.
type bullionNext struct {
	Date    string `json:"date"`
	Session string `json:"session"`
	// PublishedAbout is IBJA's usual time for the session; ExpectedAt is this server's
	// first look at its page after that, when the rate should be in this API.
	PublishedAbout string `json:"publishedAbout"`
	ExpectedAt     string `json:"expectedAt"`
	Estimate       bool   `json:"estimate"`
}

// bullionSessions are IBJA's two sessions of a working day, India time.
var bullionSessions = []struct {
	name         string
	hour, minute int
}{{"AM", 12, 5}, {"PM", 17, 5}}

// nextBullionRate works out the session after the last one held. IBJA publishes on
// weekdays that are not central government holidays. A session some hours overdue was
// not held after all, and the one after it is expected instead.
func nextBullionRate(date, session string, checked, now time.Time, every time.Duration, closed func(day time.Time) bool) (bullionNext, time.Time, bool) {
	first, err := time.ParseInLocation(time.DateOnly, date, indiaTime)
	if err != nil {
		return bullionNext{}, time.Time{}, false
	}
	// From yesterday on when the last rate is older.
	if yesterday := now.In(indiaTime).AddDate(0, 0, -1); first.Before(yesterday) {
		first = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, indiaTime)
	}
	for i := 0; i < 30; i++ {
		day := first.AddDate(0, 0, i)
		name := day.Format(time.DateOnly)
		if weekend(day) != "" || closed(day) {
			continue
		}
		for _, slot := range bullionSessions {
			if name < date || name == date && slot.name <= session {
				continue
			}
			about := time.Date(day.Year(), day.Month(), day.Day(), slot.hour, slot.minute, 0, 0, indiaTime)
			if now.After(about.Add(2 * every)) {
				continue
			}
			expected := about
			if !checked.IsZero() {
				expected = checked.Add(max(1, (about.Sub(checked)+every-1)/every) * every)
			}
			for !expected.After(now) { // our own look is late; the job runs hourly
				expected = expected.Add(time.Hour)
			}
			return bullionNext{Date: name, Session: slot.name, PublishedAbout: about.Format(time.RFC3339),
				ExpectedAt: expected.In(indiaTime).Format(time.RFC3339), Estimate: true}, expected, true
		}
	}
	return bullionNext{}, time.Time{}, false
}

// centralHoliday reports whether a day is a central government holiday. A year without a
// list has none, as far as an estimate goes.
func (s *Server) centralHoliday(day time.Time) bool {
	set := s.data("holidays-central")
	if set == nil {
		return false
	}
	var n int
	err := set.row(`SELECT count(*) FROM holidays WHERE type = 'central_gazetted' AND date = ?`, day.Format(time.DateOnly)).Scan(&n)
	return err == nil && n > 0
}

const bullionNote = "IBJA's benchmark rates, before GST (3%) and making charges; jewellers' prices differ. AM and PM are the day's two sessions."

func gramsIn(unit string) float64 {
	if unit == "1 kg" {
		return 1000
	}
	return 10
}

func (s *Server) handleBullion(w http.ResponseWriter, r *http.Request) {
	set := s.need(w, r, "bullion")
	if set == nil {
		return
	}
	var latest string
	if err := set.row(`SELECT max(date) FROM rates`).Scan(&latest); err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	rows, err := set.rows(`SELECT r.metal, r.purity, r.session, r.rupees, r.unit,
  (SELECT p.rupees FROM rates p WHERE p.metal = r.metal AND p.purity = r.purity AND (p.date < r.date OR (p.date = r.date AND p.session < r.session)) ORDER BY p.date DESC, p.session DESC LIMIT 1),
  (SELECT p.date FROM rates p WHERE p.metal = r.metal AND p.purity = r.purity AND (p.date < r.date OR (p.date = r.date AND p.session < r.session)) ORDER BY p.date DESC, p.session DESC LIMIT 1)
FROM rates r WHERE r.date = ? AND r.session = (SELECT max(session) FROM rates WHERE date = r.date AND metal = r.metal AND purity = r.purity)
ORDER BY CASE r.metal WHEN 'gold' THEN 0 WHEN 'silver' THEN 1 ELSE 2 END, r.purity DESC`, latest)
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	defer rows.Close()
	out := []bullionView{}
	session := ""
	for rows.Next() {
		var v bullionView
		var previous *float64
		var previousDate *string
		if rows.Scan(&v.Metal, &v.Purity, &v.Session, &v.Rupees, &v.Unit, &previous, &previousDate) != nil {
			continue
		}
		if v.Metal == "gold" {
			v.Karat = karats[v.Purity]
		}
		v.weigh()
		session = max(session, v.Session)
		if previous != nil {
			change := roundCents(v.Rupees - *previous)
			v.Change = &change
			v.Previous = *previousDate
		}
		out = append(out, v)
	}
	data := map[string]any{"date": latest, "rates": out}
	checked, now, age := s.store.checked("bullion"), datesClock(), 600
	if !checked.IsZero() {
		data["lastChecked"] = checked.In(indiaTime).Format(time.RFC3339)
	}
	spec, _ := dataset.Lookup("bullion")
	if next, at, ok := nextBullionRate(latest, session, checked, now, spec.Every, s.centralHoliday); ok {
		data["next"] = next
		age = min(age, max(60, int(at.Sub(now).Seconds()))) // no cached answer outlives the rate by much
	}
	s.ok(w, r, data, meta{Source: s.source("bullion"), Note: bullionNote + " withGst adds the 3% GST. next is an estimate from IBJA's usual times (about 12:05 and 17:05 India time on working days) and this server's checks, every two hours: nothing new is likely before expectedAt."}, "public, max-age="+strconv.Itoa(age))
}

func (s *Server) handleBullionHistory(w http.ResponseWriter, r *http.Request) {
	set := s.need(w, r, "bullion")
	if set == nil {
		return
	}
	csvWanted, ok := s.wantsCSV(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	metal := strings.ToLower(query.Get("metal"))
	if metal == "" {
		metal = "gold"
	}
	purity := query.Get("purity")
	if purity == "" {
		purity = "999"
	}
	days := 30
	if raw := query.Get("days"); raw != "" {
		var err error
		if days, err = strconv.Atoi(raw); err != nil || days < 1 || days > 3650 {
			s.badRequest(w, r, "days is 1 to 3650.")
			return
		}
	}
	var first, last *string
	if err := set.row(`SELECT min(date), max(date) FROM rates WHERE metal = ? AND purity = ?`, metal, purity).Scan(&first, &last); err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	if first == nil {
		s.notFound(w, r, "No rates for "+metal+" "+purity+". Metals: gold (999, 995, 916, 750, 585), silver 999, platinum 999.")
		return
	}
	// A range of dates, or the last days.
	from, to := strings.TrimSpace(query.Get("from")), strings.TrimSpace(query.Get("to"))
	for _, day := range []string{from, to} {
		if _, err := time.Parse(time.DateOnly, day); day != "" && err != nil {
			s.badRequest(w, r, "from and to are dates, YYYY-MM-DD.")
			return
		}
	}
	if from != "" && to != "" && from > to {
		s.badRequest(w, r, "from is after to.")
		return
	}
	until := to
	if until == "" {
		until = "9999-12-31"
	}
	if from == "" {
		end := to
		if end == "" || end > *last {
			if err := set.row(`SELECT max(date) FROM rates`).Scan(&end); err != nil {
				s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
				return
			}
		}
		t, _ := time.Parse(time.DateOnly, end)
		from = t.AddDate(0, 0, -days).Format(time.DateOnly)
	}
	rows, err := set.rows(`SELECT date, session, rupees, unit FROM rates WHERE metal = ? AND purity = ? AND date BETWEEN ? AND ? ORDER BY date, session`, metal, purity, from, until)
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	defer rows.Close()
	type point struct {
		Date    string  `json:"date"`
		Session string  `json:"session"`
		Rupees  float64 `json:"rupees"`
		PerGram float64 `json:"perGram"`
	}
	out := []point{}
	unit := ""
	for rows.Next() {
		var p point
		if rows.Scan(&p.Date, &p.Session, &p.Rupees, &unit) == nil {
			p.PerGram = roundCents(p.Rupees / gramsIn(unit))
			out = append(out, p)
		}
	}
	if csvWanted {
		records := [][]string{{"date", "session", "metal", "purity", "rupees", "unit", "perGram"}}
		for _, p := range out {
			records = append(records, []string{p.Date, p.Session, metal, purity, csvNumber(&p.Rupees), unit, csvNumber(&p.PerGram)})
		}
		sendCSV(w, r, "bullion-"+metal+"-"+purity+".csv", records, "public, max-age=600")
		return
	}
	total := len(out)
	note := bullionNote + " History starts on the day this server began recording, " + *first + ", and every rate since is kept."
	if total == 0 {
		note = "No rates between those dates. " + note
		if unit = "10 grams"; metal == "silver" {
			unit = "1 kg"
		}
	}
	s.ok(w, r, map[string]any{"metal": metal, "purity": purity, "unit": unit, "rates": out}, meta{Total: &total, Source: s.source("bullion"), Note: note}, "public, max-age=600")
}
