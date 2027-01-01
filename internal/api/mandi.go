package api

// Mandi prices beyond the plain list (govdata.go): the commodities and markets the copy in
// use holds, the daily history, and the markets near a place.

import (
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dharunashokkumar/api.dharun.dev/internal/dataset"
	"github.com/dharunashokkumar/api.dharun.dev/internal/india"
)

const (
	mandiMaxNames    = 50 // commodities in one request
	mandiNearDays    = 7  // how old the last report of a nearby market may be
	mandiHistoryDays = 1095
	mandiCache       = "public, max-age=1800"
)

// mandiIndex is what is worked out once from a copy of the mandi prices, the pincode
// directory and the constituency maps:
// the names in it, and where its markets are.
type mandiIndex struct {
	set, pin, seats *handle

	nameMu sync.Mutex
	book   *mandiNameBook
	states []string

	// Placing takes a second or so; a request that only needs names does not wait for it.
	placeMu sync.Mutex
	placed  bool
	places  []mandiPlace
	lost    int // markets that could not be placed
}

// mandiPlaceKey names a market: two districts may each have a market of one name.
type mandiPlaceKey struct{ state, district, market string }

type mandiPlace struct {
	mandiPlaceKey
	last      string // its latest day in the data
	lat, lng  float64
	precision string // town or district
}

// mandiIndexOf returns the index for the copy in use. The first request after a new copy
// pays for it, unless warmMandi got there first.
func (s *Server) mandiIndexOf(set *handle) *mandiIndex {
	pin, seats := s.data("pincode"), s.data("constituencies")
	for {
		old := s.mandi.Load()
		if old != nil && old.set == set && old.pin == pin && old.seats == seats {
			return old
		}
		fresh := &mandiIndex{set: set, pin: pin, seats: seats}
		if s.mandi.CompareAndSwap(old, fresh) {
			return fresh
		}
	}
}

// warmMandi builds the index for a copy that was just swapped in, off the request path.
func (s *Server) warmMandi() {
	set := s.data("mandi")
	if set == nil {
		return
	}
	go func() {
		index := s.mandiIndexOf(set)
		if _, _, err := index.names(); err == nil && index.pin != nil {
			index.markets()
		}
	}()
}

// names returns the commodities and states in the data.
func (x *mandiIndex) names() (*mandiNameBook, []string, error) {
	x.nameMu.Lock()
	defer x.nameMu.Unlock()
	if x.book != nil {
		return x.book, x.states, nil
	}
	lists := map[string][]string{}
	for kind, query := range map[string]string{
		"commodity": `SELECT commodity FROM prices GROUP BY commodity COLLATE NOCASE`,
		"state":     `SELECT state FROM prices GROUP BY state COLLATE NOCASE`,
	} {
		if x.set.hasMandiDaily() {
			query = `SELECT name FROM daily_names WHERE kind = '` + kind + `'`
		}
		rows, err := x.set.rows(query)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return nil, nil, err
			}
			lists[kind] = append(lists[kind], name)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
	}
	x.book, x.states = newMandiNameBook(lists["commodity"]), lists["state"]
	return x.book, x.states, nil
}

// hasMandiDaily reports whether the copy holds the daily summary. One built before the
// summary was added does not, and its 30 days of prices answer instead.
func (h *handle) hasMandiDaily() bool { return h.count("daily") > 0 }

// stateName is the data's spelling of a state given by any name or code (TN, Delhi for
// "NCT of Delhi"), or the text as given when it is none of them.
func (x *mandiIndex) stateName(asked string) string {
	_, states, err := x.names()
	if err != nil {
		return asked
	}
	for _, name := range states {
		if strings.EqualFold(name, asked) {
			return name
		}
	}
	if want, ok := india.Lookup(asked); ok {
		for _, name := range states {
			if have, ok := india.Lookup(name); ok && have.Code == want.Code {
				return name
			}
		}
	}
	return asked
}

// mandiCommodities reads the commodities a request asks for. It writes the error response
// itself and returns false when there are too many.
func (s *Server) mandiCommodities(w http.ResponseWriter, r *http.Request, index *mandiIndex) ([]mandiMatch, *mandiNameBook, bool) {
	book, _, err := index.names()
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return nil, nil, false
	}
	asked := book.split(r.URL.Query()["commodity"])
	if len(asked) > mandiMaxNames {
		s.badRequest(w, r, "Ask for up to "+strconv.Itoa(mandiMaxNames)+" commodities at a time. Without commodity, format=csv gives a whole day.")
		return nil, nil, false
	}
	info(r).subject = strings.Join(asked, ",")
	matches := make([]mandiMatch, len(asked))
	for i, name := range asked {
		matches[i].Asked = name
		if found, ok := book.find(name); ok {
			matches[i].Commodity = found
		} else {
			matches[i].Suggestions = book.suggest(name)
		}
	}
	return matches, book, true
}

// mandiFilter is the condition for the matched commodities. A name that matched nothing
// stays in it as it was given.
func mandiFilter(matches []mandiMatch) (string, []any) {
	args := make([]any, len(matches))
	for i, m := range matches {
		if args[i] = m.Commodity; m.Commodity == "" {
			args[i] = m.Asked
		}
	}
	return "commodity COLLATE NOCASE IN (?" + strings.Repeat(",?", len(matches)-1) + ")", args
}

// mandiUnknown explains the names that matched nothing, for the note of an answer.
func mandiUnknown(matches []mandiMatch) string {
	var out strings.Builder
	for _, m := range matches {
		if m.Commodity != "" {
			continue
		}
		fmt.Fprintf(&out, "No commodity is called %s here. ", strconv.Quote(clip(m.Asked, 60)))
		if len(m.Suggestions) > 0 {
			out.WriteString("Close names: " + strings.Join(m.Suggestions, "; ") + ". ")
		}
	}
	return out.String()
}

// ---- history ----

type mandiDay struct {
	Date    string   `json:"date"`
	Markets int      `json:"markets"`
	Min     *float64 `json:"min_price"`
	Max     *float64 `json:"max_price"`
	Modal   *float64 `json:"modal_price"`
}

func (s *Server) handleMandiHistory(w http.ResponseWriter, r *http.Request) {
	set := s.need(w, r, "mandi")
	if set == nil {
		return
	}
	days, err := intParam(r, "days", 30, 1, mandiHistoryDays)
	if err != nil {
		s.badRequest(w, r, err.Error())
		return
	}
	index := s.mandiIndexOf(set)
	matches, _, ok := s.mandiCommodities(w, r, index)
	if !ok {
		return
	}
	if len(matches) != 1 {
		s.badRequest(w, r, "Give one commodity, such as commodity=Tomato. /v1/mandi/commodities lists them.")
		return
	}
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if state != "" {
		state = index.stateName(state)
	}
	out, first, err := mandiHistory(set, matches[0].Commodity, state, days)
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	note := "One row a day, in rupees a quintal (100 kg): the lowest and highest price of any market, and the average of the markets' modal prices, each market counting once. Kept for three years; a day no market reported is left out."
	if first != "" {
		note += " The record here starts on " + first + "."
	}
	if len(out) == 0 {
		if matches[0].Commodity != "" {
			note = "No market reported it in that time. " + note
		}
		note = mandiUnknown(matches) + note
	}
	total := len(out)
	scope := state
	if scope == "" {
		scope = "All India"
	}
	s.ok(w, r, map[string]any{"commodity": matches[0].Commodity, "state": scope, "days": out},
		meta{Total: &total, Matched: matches, Source: s.source("mandi"), Note: note}, mandiCache)
}

// mandiHistory reads the daily summary, and the first day on record. From a copy built
// before the summary was added it is worked out from the prices.
func mandiHistory(set *handle, commodity, state string, days int) ([]mandiDay, string, error) {
	out := []mandiDay{}
	var newest, oldest sql.NullString
	if err := set.row(`SELECT max(date) FROM prices`).Scan(&newest); err != nil {
		return nil, "", err
	}
	end, err := time.Parse(time.DateOnly, newest.String)
	if err != nil {
		return out, "", nil // no prices at all
	}
	start := end.AddDate(0, 0, 1-days).Format(time.DateOnly)
	if set.hasMandiDaily() {
		var firstDay, newestDay int
		if err := set.row(`SELECT min(day), max(day) FROM daily WHERE state = 0`).Scan(&firstDay, &newestDay); err != nil {
			return nil, "", err
		}
		from, _ := dataset.MandiDay(start)
		rows, err := set.rows(`SELECT day, markets, min_price, max_price, modal_price FROM daily
WHERE commodity = (SELECT id FROM daily_names WHERE kind = 'commodity' AND name = ?)
  AND state = CASE WHEN ? = '' THEN 0 ELSE (SELECT id FROM daily_names WHERE kind = 'state' AND name = ?) END AND day >= ? ORDER BY day`, commodity, state, state, from)
		if err != nil {
			return nil, "", err
		}
		defer rows.Close()
		for rows.Next() {
			var d mandiDay
			var day int
			if err := rows.Scan(&day, &d.Markets, &d.Min, &d.Max, &d.Modal); err != nil {
				return nil, "", err
			}
			d.Date = dataset.MandiDate(day)
			out = append(out, d)
		}
		return out, dataset.MandiDate(firstDay), rows.Err()
	}
	if err := set.row(`SELECT min(date) FROM prices`).Scan(&oldest); err != nil {
		return nil, "", err
	}
	where, args := "commodity = ? COLLATE NOCASE AND date >= ?", []any{commodity, start}
	if state != "" {
		where, args = where+" AND state = ? COLLATE NOCASE", append(args, state)
	}
	rows, err := set.rows(dataset.MandiDailyQuery(where), append(append([]any{}, args...), args...)...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	for rows.Next() {
		d, err := dataset.ScanMandiDaily(rows)
		if err != nil {
			return nil, "", err
		}
		// The query gives each state and all of India: with a state both are the same rows.
		if d.State == "" {
			out = append(out, mandiDay{d.Date, d.Markets, d.Min, d.Max, d.Modal})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, oldest.String, rows.Err()
}

// ---- markets near a place ----

type mandiNearPrice struct {
	Commodity string   `json:"commodity"`
	Variety   string   `json:"variety"`
	Grade     string   `json:"grade"`
	Min       *float64 `json:"min_price"`
	Max       *float64 `json:"max_price"`
	Modal     *float64 `json:"modal_price"`
}

type mandiNear struct {
	Market     string  `json:"market"`
	District   string  `json:"district"`
	State      string  `json:"state"`
	DistanceKM float64 `json:"distance_km"`
	// Place says what the distance is measured to: the market's town, or only the middle
	// of its district.
	Place     string           `json:"place"`
	Latitude  float64          `json:"latitude"`
	Longitude float64          `json:"longitude"`
	Date      string           `json:"date"`
	Prices    []mandiNearPrice `json:"prices"`
}

func (s *Server) handleMandiNear(w http.ResponseWriter, r *http.Request) {
	set := s.need(w, r, "mandi")
	if set == nil {
		return
	}
	limit, err := intParam(r, "limit", 10, 1, 50)
	if err != nil {
		s.badRequest(w, r, err.Error())
		return
	}
	query := r.URL.Query()
	if s.need(w, r, "pincode") == nil {
		return
	}
	var lat, lng float64
	var ok bool
	if pincode := strings.TrimSpace(query.Get("pincode")); pincode != "" {
		lat, lng, _, ok = s.pincodePosition(w, r, pincode)
	} else if query.Get("lat") != "" || query.Get("lng") != "" {
		lat, lng, ok = s.coordinateParams(w, r)
	} else {
		s.badRequest(w, r, "Give pincode, or lat and lng.")
		return
	}
	if !ok {
		return
	}
	index := s.mandiIndexOf(set)
	matches, _, ok := s.mandiCommodities(w, r, index)
	if !ok {
		return
	}
	places, lost, err := index.markets()
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	out, err := nearMandis(set, places, matches, lat, lng, limit)
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	note := "Each market's latest report within the last " + strconv.Itoa(mandiNearDays) + " days. Agmarknet gives no positions: place \"town\" means the distance is to the post office of the market's town, \"district\" that only the middle of its district is known, so the distance is rough. Straight-line distances. "
	if lost > 0 {
		note += strconv.Itoa(lost) + " markets in districts that could not be placed are left out. "
	}
	if len(out) == 0 {
		note = "No market near there reported it in that time. " + note
	}
	total := len(out)
	s.ok(w, r, out, meta{Total: &total, Matched: matches, Source: s.source("mandi"), Note: mandiUnknown(matches) + note + mandiNote}, mandiCache)
}

// nearMandis lists the markets nearest a point that reported lately (one of the
// commodities, when any is given), with what they reported on their last day.
func nearMandis(set *handle, places []mandiPlace, matches []mandiMatch, lat, lng float64, limit int) ([]mandiNear, error) {
	var newest sql.NullString
	if err := set.row(`SELECT max(date) FROM prices`).Scan(&newest); err != nil {
		return nil, err
	}
	since := ""
	if t, err := time.Parse(time.DateOnly, newest.String); err == nil {
		since = t.AddDate(0, 0, 1-mandiNearDays).Format(time.DateOnly)
	}
	// The last day each market reported: on its own, or for these commodities.
	last := map[mandiPlaceKey]string{}
	commodity, args := "1 = 1", []any{}
	if len(matches) > 0 {
		commodity, args = mandiFilter(matches)
		rows, err := set.rows(`SELECT state, district, market, max(date) FROM prices WHERE `+commodity+` AND date >= ? GROUP BY state, district, market`, append(args[:len(args):len(args)], since)...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var key mandiPlaceKey
			var date string
			if err := rows.Scan(&key.state, &key.district, &key.market, &date); err != nil {
				return nil, err
			}
			last[key] = date
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	out := []mandiNear{}
	for _, p := range places {
		date := p.last
		if len(matches) > 0 {
			date = last[p.mandiPlaceKey]
		}
		if date == "" || date < since {
			continue
		}
		out = append(out, mandiNear{Market: p.market, District: p.district, State: p.state, Place: p.precision, Date: date, Prices: []mandiNearPrice{},
			DistanceKM: math.Round(distanceKm(lat, lng, p.lat, p.lng)*10) / 10, Latitude: round(p.lat, 4), Longitude: round(p.lng, 4)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DistanceKM < out[j].DistanceKM })
	out = out[:min(len(out), limit)]
	for i := range out {
		m := &out[i]
		rows, err := set.rows(`SELECT commodity, variety, grade, min_price, max_price, modal_price FROM prices WHERE `+commodity+` AND date = ? AND state = ? AND district = ? AND market = ? ORDER BY commodity, variety, grade`,
			append(args[:len(args):len(args)], m.Date, m.State, m.District, m.Market)...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var p mandiNearPrice
			if err := rows.Scan(&p.Commodity, &p.Variety, &p.Grade, &p.Min, &p.Max, &p.Modal); err != nil {
				rows.Close()
				return nil, err
			}
			m.Prices = append(m.Prices, p)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
