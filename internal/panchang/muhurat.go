package panchang

import (
	"time"

	sampa "github.com/hablullah/go-sampa"
)

// Choghadiya is one of the eight parts of the day or of the night.
type Choghadiya struct {
	Name    string `json:"name"`
	Lord    string `json:"lord"`
	Quality string `json:"quality"` // good, neutral or bad
	Start   string `json:"start"`
	End     string `json:"end"`
}

// Choghadiyas are the parts of the day, sunrise to sunset, and of the night, sunset to
// the next sunrise.
type Choghadiyas struct {
	Day   []Choghadiya `json:"day"`
	Night []Choghadiya `json:"night"`
}

// Hora is a planetary hour.
type Hora struct {
	Lord   string `json:"lord"`
	Period string `json:"period"` // day or night
	Start  string `json:"start"`
	End    string `json:"end"`
}

// Auspicious are the windows kept for beginning things.
type Auspicious struct {
	BrahmaMuhurta  Period   `json:"brahmaMuhurta"`
	PratahSandhya  Period   `json:"pratahSandhya"`
	Abhijit        *Period  `json:"abhijitMuhurta"` // null on Wednesdays
	Vijaya         Period   `json:"vijayaMuhurta"`
	Godhuli        Period   `json:"godhuliMuhurta"`
	SayahnaSandhya Period   `json:"sayahnaSandhya"`
	NishitaMuhurta Period   `json:"nishitaMuhurta"`
	AmritKalam     []Period `json:"amritKalam"`
}

// Inauspicious are the windows avoided.
type Inauspicious struct {
	RahuKalam   Period   `json:"rahuKalam"`
	Yamagandam  Period   `json:"yamagandam"`
	Gulika      Period   `json:"gulikaKalam"`
	DurMuhurtam []Period `json:"durMuhurtam"`
	Varjyam     []Period `json:"varjyam"`
}

// Muhurat is the day, from sunrise to the next sunrise, cut into its named windows.
type Muhurat struct {
	Date         string       `json:"date"`
	Weekday      Name         `json:"weekday"`
	Sunrise      string       `json:"sunrise"`
	Sunset       string       `json:"sunset"`
	NextSunrise  string       `json:"nextSunrise"`
	Choghadiya   Choghadiyas  `json:"choghadiya"`
	Hora         []Hora       `json:"hora"`
	Auspicious   Auspicious   `json:"auspicious"`
	Inauspicious Inauspicious `json:"inauspicious"`
}

// The planets in the order of the hours: each rules the hour after the one before it.
// The hour at sunrise belongs to the lord of the weekday, which is three further on each
// day.
var horaLords = [7]string{"Sun", "Venus", "Mercury", "Moon", "Saturn", "Jupiter", "Mars"}

// The choghadiya each planet rules, and how it is counted.
var choghadiyaNames = [7]struct{ name, quality string }{
	{"Udveg", "bad"}, {"Char", "neutral"}, {"Labh", "good"}, {"Amrit", "good"},
	{"Kaal", "bad"}, {"Shubh", "good"}, {"Rog", "bad"},
}

// durMuhurtamParts are the muhurtas to avoid by weekday (Sunday first): fifteenths of the
// day, and after 15 fifteenths of the night.
var durMuhurtamParts = [7][]int{{14}, {9, 12}, {4, 15 + 7}, {8}, {6, 12}, {4, 9}, {1, 2}}

// varjyamGhati and amritGhati say how many sixtieths of a nakshatra pass before its
// varjyam (tyajyam) and its amrit kalam begin; each then lasts four sixtieths.
// Mula has two varjyams.
var (
	varjyamGhati = [27][]int{{50}, {24}, {30}, {40}, {14}, {21}, {30}, {20}, {32}, {30}, {20}, {18}, {21}, {20}, {14}, {14}, {10}, {14},
		{20, 56}, {24}, {20}, {10}, {10}, {18}, {16}, {24}, {30}}
	amritGhati = [27]int{42, 48, 54, 52, 38, 35, 54, 44, 56, 54, 44, 42, 45, 44, 38, 38, 34, 38, 44, 48, 44, 34, 34, 42, 40, 48, 54}
)

// fraction is the piece of a span from one fraction of it to another.
func (s span) fraction(from, until, of int) span {
	length := s.end.Sub(s.start)
	return span{s.start.Add(length * time.Duration(from) / time.Duration(of)), s.start.Add(length * time.Duration(until) / time.Duration(of))}
}

// ComputeMuhurat works out the windows of the given date (read in the place's time zone).
// A muhurta of the day is a fifteenth of the time from sunrise to sunset, and a muhurta
// of the night a fifteenth of the time from sunset to sunrise.
func ComputeMuhurat(date time.Time, place Place) (Muhurat, error) {
	if place.Zone == nil {
		place.Zone = time.UTC
	}
	local := time.Date(date.Year(), date.Month(), date.Day(), 12, 0, 0, 0, place.Zone)
	var suns [3]sunTimes // the day before, the day, the day after
	for i := range suns {
		times, err := sunOn(local.AddDate(0, 0, i-1), place)
		if err != nil {
			return Muhurat{}, err
		}
		suns[i] = times
	}
	before, day, night := span{suns[0].set, suns[1].rise}, span{suns[1].rise, suns[1].set}, span{suns[1].set, suns[2].rise}
	weekday := local.Weekday()
	m := Muhurat{
		Date: local.Format("2006-01-02"), Weekday: weekdayNames[weekday],
		Sunrise: stamp(day.start, place.Zone), Sunset: stamp(day.end, place.Zone), NextSunrise: stamp(night.end, place.Zone),
	}

	lord := int(weekday) * 3
	for i := range 8 {
		// By day the planets follow each other as in the hours; by night each is the fifth
		// on, beginning with the lord of the fifth weekday from today.
		m.Choghadiya.Day = append(m.Choghadiya.Day, choghadiya(lord+i, day.fraction(i, i+1, 8).in(place.Zone)))
		m.Choghadiya.Night = append(m.Choghadiya.Night, choghadiya(lord+5*(i+1), night.fraction(i, i+1, 8).in(place.Zone)))
	}
	for i := range 24 {
		half, name := day, "day"
		if i >= 12 {
			half, name = night, "night"
		}
		at := half.fraction(i%12, i%12+1, 12).in(place.Zone)
		m.Hora = append(m.Hora, Hora{Lord: horaLords[(lord+i)%7], Period: name, Start: at.Start, End: at.End})
	}

	good, bad := &m.Auspicious, &m.Inauspicious
	// The fourteenth muhurta of the night before, and the one and a half before sunrise.
	good.BrahmaMuhurta = before.fraction(13, 14, 15).in(place.Zone)
	good.PratahSandhya = before.fraction(27, 30, 30).in(place.Zone)
	if weekday != time.Wednesday { // on a Wednesday this muhurta is the dur muhurtam
		midday := abhijit(day.start, day.end).in(place.Zone)
		good.Abhijit = &midday
	}
	good.Vijaya = day.fraction(10, 11, 15).in(place.Zone)
	dust, err := godhuli(local, place, day, night)
	if err != nil {
		return Muhurat{}, err
	}
	good.Godhuli = dust.in(place.Zone)
	good.SayahnaSandhya = night.fraction(0, 3, 30).in(place.Zone)
	good.NishitaMuhurta = night.fraction(7, 8, 15).in(place.Zone)

	rahu, yama, gulika := weekdayPeriods(day.start, day.end, weekday)
	bad.RahuKalam, bad.Yamagandam, bad.Gulika = rahu.in(place.Zone), yama.in(place.Zone), gulika.in(place.Zone)
	for _, n := range durMuhurtamParts[weekday] {
		part := day.fraction(n-1, n, 15)
		if n > 15 {
			part = night.fraction(n-16, n-15, 15)
		}
		bad.DurMuhurtam = append(bad.DurMuhurtam, part.in(place.Zone))
	}

	// Amrit kalam and varjyam are parts of a nakshatra. A day has those that begin in it,
	// which may be none, one or two.
	good.AmritKalam, bad.Varjyam = []Period{}, []Period{}
	indexes, spans, err := sequence(nakshatraKind, day.start, night.end)
	if err != nil {
		return Muhurat{}, err
	}
	begun := func(list []Period, nakshatra span, ghati int) []Period {
		at := nakshatra.fraction(ghati, ghati+4, 60)
		if at.start.Before(day.start) || !at.start.Before(night.end) {
			return list
		}
		return append(list, at.in(place.Zone))
	}
	for i, nakshatra := range indexes {
		good.AmritKalam = begun(good.AmritKalam, spans[i], amritGhati[nakshatra])
		for _, ghati := range varjyamGhati[nakshatra] {
			bad.Varjyam = begun(bad.Varjyam, spans[i], ghati)
		}
	}
	return m, nil
}

func choghadiya(lord int, at Period) Choghadiya {
	lord %= 7
	kind := choghadiyaNames[lord]
	return Choghadiya{Name: kind.name, Lord: horaLords[lord], Quality: kind.quality, Start: at.Start, End: at.End}
}

// godhuli, the dust of the cattle coming home, is half a muhurta of the night. Almanacs
// begin it by the season. This rule was read off the times Drik Panchang publishes and
// reproduces them through the year: with the sun's tropical longitude at sunrise from 240
// to 360 degrees (Hemanta and Shishira) it begins when the disc reaches the horizon, from
// 0 to 120 (Vasanta and Grishma) when half of it has set, and from 120 to 240 (Varsha and
// Sharad) at sunset itself.
func godhuli(local time.Time, place Place, day, night span) (span, error) {
	where := sampa.Location{Latitude: place.Latitude, Longitude: place.Longitude}
	sun, err := sampa.GetSunPosition(day.start, where, options(local))
	if err != nil {
		return span{}, err
	}
	// The height of the sun's centre, with 34' of refraction and a half-width of 16'.
	height := -50.0 / 60
	switch season := normalise(sun.ApparentLongitude); {
	case season < 120:
		height = -34.0 / 60
	case season >= 240:
		height = -18.0 / 60
	}
	start := night.start
	if height > -50.0/60 {
		midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, place.Zone)
		events, err := sampa.GetSunEvents(midnight, where, options(midnight), sampa.CustomSunEvent{
			Name: "godhuli", Elevation: func(sampa.SunPosition) float64 { return height }})
		if err != nil {
			return span{}, err
		}
		if at := events.Others["godhuli"]; !at.IsZero() {
			start = at.DateTime
		}
	}
	return span{start, start.Add(night.end.Sub(night.start) / 30)}, nil
}
