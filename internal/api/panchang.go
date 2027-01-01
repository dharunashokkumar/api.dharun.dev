package api

import (
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/api.dharun.dev/internal/panchang"
)

type panchangPlace struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	TimeZone  string  `json:"timeZone"`
	Pincode   string  `json:"pincode,omitempty"`
	Name      string  `json:"name,omitempty"`
}

type panchangView struct {
	Place panchangPlace `json:"place"`
	panchang.Day
}

// New Delhi, when a request names no place.
const defaultLatitude, defaultLongitude = 28.6139, 77.2090

// panchangPlace reads where the almanac is for: a pincode, or lat and lng, or New Delhi.
// Latitudes are limited to where the sun rises and sets every day, unless anyLatitude.
func (s *Server) panchangPlace(w http.ResponseWriter, r *http.Request, anyLatitude ...bool) (panchang.Place, panchangPlace, bool) {
	query := r.URL.Query()
	zoneName := strings.TrimSpace(query.Get("tz"))
	if zoneName == "" {
		zoneName = "Asia/Kolkata"
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		s.badRequest(w, r, "tz is an IANA time zone name, such as Asia/Kolkata or Europe/London.")
		return panchang.Place{}, panchangPlace{}, false
	}
	view := panchangPlace{Latitude: defaultLatitude, Longitude: defaultLongitude, TimeZone: zoneName, Name: "New Delhi"}
	switch pincode := strings.TrimSpace(query.Get("pincode")); {
	case pincode != "":
		lat, lng, district, ok := s.pincodePosition(w, r, pincode)
		if !ok {
			return panchang.Place{}, panchangPlace{}, false
		}
		view = panchangPlace{Latitude: round(lat, 4), Longitude: round(lng, 4), TimeZone: zoneName, Pincode: pincode, Name: district}
	case query.Get("lat") != "" || query.Get("lng") != "":
		lat, errLat := strconv.ParseFloat(strings.TrimSpace(query.Get("lat")), 64)
		lng, errLng := strconv.ParseFloat(strings.TrimSpace(query.Get("lng")), 64)
		limit, message := 66.0, "Give lat (between -66 and 66, where the sun rises and sets every day) and lng in decimal degrees."
		if len(anyLatitude) > 0 && anyLatitude[0] {
			limit, message = 90, "Give lat (-90 to 90) and lng (-180 to 180) in decimal degrees."
		}
		// Written as "inside" rather than "outside" so that NaN, which compares false, fails.
		if errLat != nil || errLng != nil || !(lat >= -limit && lat <= limit && lng >= -180 && lng <= 180) {
			s.badRequest(w, r, message)
			return panchang.Place{}, panchangPlace{}, false
		}
		view = panchangPlace{Latitude: lat, Longitude: lng, TimeZone: zoneName}
	}
	return panchang.Place{Latitude: view.Latitude, Longitude: view.Longitude, Zone: zone}, view, true
}

func round(value float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(value*scale) / scale
}

// almanacDate reads the {date} of the path: a day from 1900 to 2100, or today. It also
// returns how long the answer may be cached. written ends the message for anything else.
func (s *Server) almanacDate(w http.ResponseWriter, r *http.Request, zone *time.Location, written string) (time.Time, string, bool) {
	raw := strings.ToLower(strings.TrimSpace(r.PathValue("date")))
	info(r).subject = raw
	if raw == "today" {
		return time.Now().In(zone), "public, max-age=600", true
	}
	date, err := parseDay(raw)
	if err != nil {
		s.badRequest(w, r, err.Error()+written)
		return date, "", false
	}
	return date, cacheLong, s.almanacYear(w, r, date)
}

func (s *Server) almanacYear(w http.ResponseWriter, r *http.Request, date time.Time) bool {
	if date.Year() < 1900 || date.Year() > 2100 {
		s.badRequest(w, r, "Dates from 1900 to 2100 are supported.")
		return false
	}
	return true
}

func (s *Server) handlePanchang(w http.ResponseWriter, r *http.Request) {
	place, view, ok := s.panchangPlace(w, r)
	if !ok {
		return
	}
	if month, err := time.Parse("2006-01", strings.TrimSpace(r.PathValue("date"))); err == nil {
		s.panchangMonth(w, r, month, place, view)
		return
	}
	date, cache, ok := s.almanacDate(w, r, place.Zone, ", today, or YYYY-MM for a whole month.")
	if !ok {
		return
	}
	day, err := panchang.Compute(time.Date(date.Year(), date.Month(), date.Day(), 12, 0, 0, 0, place.Zone), place)
	if errors.Is(err, panchang.ErrNoSunrise) {
		s.fail(w, r, http.StatusUnprocessableEntity, "no_sunrise", "The sun does not rise and set there on that date, so there is no panchang day.")
		return
	}
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	s.ok(w, r, panchangView{Place: view, Day: day}, meta{Note: panchangNote}, cache)
}

const (
	// costPanchangMonth is what a month counts as: a third of its days asked for singly.
	// It is about 200 ms of one processor, against 10 ms for a day.
	costPanchangMonth = 100
	// panchangWorkers is how many processors a month may use, when that many are idle.
	panchangWorkers = 4
)

type panchangMonthView struct {
	Place panchangPlace  `json:"place"`
	Month string         `json:"month"`
	Days  []panchang.Day `json:"days"`
}

// panchangMonth answers every day of a month, each exactly as a request for that day.
func (s *Server) panchangMonth(w http.ResponseWriter, r *http.Request, month time.Time, place panchang.Place, view panchangPlace) {
	name := month.Format("2006-01")
	info(r).subject = name
	if !s.almanacYear(w, r, month) ||
		!s.chargeMoreFor(w, r, costPanchangMonth-costHeavy, "a month of panchang counts as "+itoa(costPanchangMonth)) {
		return
	}
	// The request holds one processor slot already. It takes more only if they are free,
	// so months never make other requests wait.
	workers := 1
	for idle := true; idle && workers < panchangWorkers; {
		select {
		case s.heavy <- struct{}{}:
			defer func() { <-s.heavy }()
			workers++
		default:
			idle = false
		}
	}
	days, err := panchang.ComputeMonth(month.Year(), month.Month(), place, workers)
	var failed *panchang.DateError
	if errors.Is(err, panchang.ErrNoSunrise) && errors.As(err, &failed) {
		s.fail(w, r, http.StatusUnprocessableEntity, "no_sunrise", "The sun does not rise and set there on "+failed.Date+", so that month has days without a panchang. Ask for its other days one by one.")
		return
	}
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	s.ok(w, r, panchangMonthView{Place: view, Month: name, Days: days}, meta{Note: panchangNote}, cacheLong)
}

const panchangNote = "Computed from the positions of the Sun and the Moon (NREL SPA and Meeus, within seconds of NASA JPL Horizons), " +
	"sidereal with the Lahiri ayanamsa as defined by the Swiss Ephemeris. Elements are given from sunrise to the next sunrise. " +
	"Published almanacs can differ by a minute or two, by up to about seven minutes at a sankranti, and traditional vakya " +
	"almanacs by hours. Festival dates are not given."

func init() {
	mcpTools = append(mcpTools, mcpTool{
		Name:        "get_panchang",
		Description: "Hindu almanac (panchang) for a date, or every day of a month, at a place: tithi, nakshatra, yoga, karana with their end times, sunrise, sunset, moonrise, moonset, Rahu kalam, Yamagandam, Gulika kalam, Abhijit muhurta, Tamil month and day, lunar month, Shaka and Vikram years. Ask for a month only when many days are needed: the answer is long.",
		InputSchema: schema([]string{"date"}, map[string]any{
			"date":    text("YYYY-MM-DD, today, or YYYY-MM for a whole month."),
			"pincode": text("Indian pincode of the place."),
			"lat":     map[string]any{"type": "number"},
			"lng":     map[string]any{"type": "number"},
			"tz":      text("IANA time zone. Default Asia/Kolkata."),
		}),
		path: func(args map[string]any) (string, error) {
			date, err := required(args, "date")
			return "/v1/panchang/" + url.PathEscape(date) + query(args, map[string]string{"pincode": "pincode", "lat": "lat", "lng": "lng", "tz": "tz"}), err
		},
	})
}
