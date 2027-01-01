package panchang

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

var (
	delhi  = Place{Latitude: 28.6358, Longitude: 77.2245, Zone: ist}
	mumbai = Place{Latitude: 19.0728, Longitude: 72.8826, Zone: ist}
)

// The times Drik Panchang publishes, read on 2027-01-02 from
// https://www.drikpanchang.com/panchang/day-panchang.html?geoname-id=<place>&date=DD/MM/YYYY
// (Chennai 1264527, Delhi 1261481, Mumbai 1275339). A + marks the next date. The nine
// pages cover every weekday, the three ways a godhuli begins and both varjyams of Mula.
// On that day the code was compared with 47 such pages, among them 1 to 29 November 2026
// in Chennai, which holds every nakshatra: the same windows each time, the widest
// difference 71 seconds.
var published = []struct {
	place   Place
	date    string
	windows map[string]string
}{
	{chennai, "2026-01-11", map[string]string{
		"brahma":     "04:54-05:44",
		"pratah":     "05:19-06:34",
		"abhijit":    "11:54-12:40",
		"vijaya":     "14:11-14:57",
		"godhuli":    "17:57-18:22",
		"sayahna":    "17:59-19:15",
		"nishita":    "23:52-00:42+",
		"amrit":      "11:07-12:53",
		"rahu":       "16:34-17:59",
		"yamagandam": "12:17-13:42",
		"gulika":     "15:08-16:34",
		"dur":        "16:28-17:14",
		"varjyam":    "00:28+-02:16+",
	}},
	{chennai, "2026-01-14", map[string]string{
		"brahma":     "04:54-05:45",
		"pratah":     "05:20-06:35",
		"abhijit":    "",
		"vijaya":     "14:12-14:58",
		"godhuli":    "17:59-18:24",
		"sayahna":    "18:01-19:16",
		"nishita":    "23:53-00:43+",
		"amrit":      "15:23-17:10",
		"rahu":       "12:18-13:44",
		"yamagandam": "08:01-09:26",
		"gulika":     "10:52-12:18",
		"dur":        "11:55-12:41",
		"varjyam":    "",
	}},
	{chennai, "2026-01-15", map[string]string{
		"brahma":     "04:55-05:45",
		"pratah":     "05:20-06:35",
		"abhijit":    "11:55-12:41",
		"vijaya":     "14:13-14:58",
		"godhuli":    "17:59-18:24",
		"sayahna":    "18:02-19:17",
		"nishita":    "23:53-00:44+",
		"amrit":      "19:59-21:46",
		"rahu":       "13:44-15:10",
		"yamagandam": "06:35-08:01",
		"gulika":     "09:27-10:53",
		"dur":        "10:24-11:10, 14:58-15:44",
		"varjyam":    "09:18-11:05",
	}},
	{chennai, "2026-01-16", map[string]string{
		"brahma":     "04:55-05:45",
		"pratah":     "05:20-06:35",
		"abhijit":    "11:56-12:42",
		"vijaya":     "14:13-14:59",
		"godhuli":    "18:00-18:25",
		"sayahna":    "18:02-19:17",
		"nishita":    "23:54-00:44+",
		"amrit":      "01:09+-02:55+",
		"rahu":       "10:53-12:19",
		"yamagandam": "15:10-16:36",
		"gulika":     "08:01-09:27",
		"dur":        "08:53-09:38, 12:42-13:27",
		"varjyam":    "14:36-16:21, 06:26+-08:12+",
	}},
	{chennai, "2026-01-19", map[string]string{
		"brahma":     "04:55-05:46",
		"pratah":     "05:20-06:36",
		"abhijit":    "11:57-12:43",
		"vijaya":     "14:14-15:00",
		"godhuli":    "18:01-18:27",
		"sayahna":    "18:04-19:19",
		"nishita":    "23:55-00:45+",
		"amrit":      "02:10+-03:51+",
		"rahu":       "08:02-09:28",
		"yamagandam": "10:54-12:20",
		"gulika":     "13:46-15:12",
		"dur":        "12:43-13:28, 15:00-15:46",
		"varjyam":    "16:04-17:45",
	}},
	{chennai, "2026-10-13", map[string]string{
		"brahma":     "04:22-05:10",
		"pratah":     "04:46-05:59",
		"abhijit":    "11:31-12:19",
		"vijaya":     "13:54-14:41",
		"godhuli":    "17:51-18:15",
		"sayahna":    "17:51-19:04",
		"nishita":    "23:31-00:19+",
		"amrit":      "16:14-17:57",
		"rahu":       "14:53-16:22",
		"yamagandam": "08:57-10:26",
		"gulika":     "11:55-13:24",
		"dur":        "08:21-09:09, 22:42-23:31",
		"varjyam":    "",
	}},
	{delhi, "2026-01-14", map[string]string{
		"brahma":     "05:27-06:21",
		"pratah":     "05:54-07:15",
		"abhijit":    "",
		"vijaya":     "14:15-14:57",
		"godhuli":    "17:43-18:10",
		"sayahna":    "17:45-19:06",
		"nishita":    "00:03+-00:57+",
		"amrit":      "15:23-17:10",
		"rahu":       "12:30-13:49",
		"yamagandam": "08:34-09:53",
		"gulika":     "11:11-12:30",
		"dur":        "12:09-12:51",
		"varjyam":    "",
	}},
	{delhi, "2026-06-20", map[string]string{
		"brahma":     "04:03-04:43",
		"pratah":     "04:23-05:24",
		"abhijit":    "11:55-12:51",
		"vijaya":     "14:42-15:38",
		"godhuli":    "19:20-19:41",
		"sayahna":    "19:22-20:22",
		"nishita":    "00:03+-00:43+",
		"amrit":      "07:06-08:39, 03:06+-04:42+",
		"rahu":       "08:53-10:38",
		"yamagandam": "14:07-15:52",
		"gulika":     "05:24-07:08",
		"dur":        "05:24-06:20, 06:20-07:15",
		"varjyam":    "17:27-19:04",
	}},
	{mumbai, "2026-10-23", map[string]string{
		"brahma":     "04:56-05:45",
		"pratah":     "05:21-06:35",
		"abhijit":    "11:59-12:46",
		"vijaya":     "14:18-15:05",
		"godhuli":    "18:10-18:35",
		"sayahna":    "18:10-19:25",
		"nishita":    "23:58-00:48+",
		"amrit":      "12:58-14:35",
		"rahu":       "10:56-12:23",
		"yamagandam": "15:16-16:43",
		"gulika":     "08:02-09:29",
		"dur":        "08:54-09:40, 12:46-13:32",
		"varjyam":    "06:26+-08:00+",
	}},
}

func TestMuhuratAgainstPublishedAlmanac(t *testing.T) {
	for _, c := range published {
		m := muhurat(t, c.date, c.place)
		good, bad := m.Auspicious, m.Inauspicious
		got := map[string][]Period{
			"brahma": {good.BrahmaMuhurta}, "pratah": {good.PratahSandhya}, "abhijit": nil, "vijaya": {good.Vijaya},
			"godhuli": {good.Godhuli}, "sayahna": {good.SayahnaSandhya}, "nishita": {good.NishitaMuhurta}, "amrit": good.AmritKalam,
			"rahu": {bad.RahuKalam}, "yamagandam": {bad.Yamagandam}, "gulika": {bad.Gulika}, "dur": bad.DurMuhurtam, "varjyam": bad.Varjyam,
		}
		if good.Abhijit != nil {
			got["abhijit"] = []Period{*good.Abhijit}
		}
		if len(got) != len(c.windows) {
			t.Fatalf("%s: %d windows compared with %d", c.date, len(got), len(c.windows))
		}
		for name, line := range c.windows {
			var want []string
			if line != "" {
				want = strings.Split(line, ", ")
			}
			if len(got[name]) != len(want) {
				t.Errorf("%s %s: %v, want %q", c.date, name, got[name], line)
				continue
			}
			for i, pair := range want {
				start, end, _ := strings.Cut(pair, "-")
				near(t, c.date+" "+name+" start", got[name][i].Start, clock(t, c.date, start), 75*time.Second)
				near(t, c.date+" "+name+" end", got[name][i].End, clock(t, c.date, end), 75*time.Second)
			}
		}
	}
}

func muhurat(t *testing.T, date string, place Place) Muhurat {
	t.Helper()
	parsed, _ := time.ParseInLocation("2006-01-02", date, ist)
	m, err := ComputeMuhurat(parsed, place)
	if err != nil {
		t.Fatalf("%s: %v", date, err)
	}
	return m
}

// clock turns 01:36+ on a date into a stamp of the date after it.
func clock(t *testing.T, date, value string) string {
	t.Helper()
	value, next := strings.CutSuffix(value, "+")
	at, err := time.ParseInLocation("2006-01-02 15:04", date+" "+value, ist)
	if err != nil {
		t.Fatal(err)
	}
	if next {
		at = at.AddDate(0, 0, 1)
	}
	return at.Format(time.RFC3339)
}

// The order of the choghadiya on each weekday, as published for 11 to 17 January 2026 at
// https://www.drikpanchang.com/muhurat/choghadiya.html (Delhi; the 14th for Chennai).
func TestChoghadiya(t *testing.T) {
	cases := []struct{ date, day, night string }{
		{"2026-01-11", "Udveg Char Labh Amrit Kaal Shubh Rog Udveg", "Shubh Amrit Char Rog Kaal Labh Udveg Shubh"},
		{"2026-01-12", "Amrit Kaal Shubh Rog Udveg Char Labh Amrit", "Char Rog Kaal Labh Udveg Shubh Amrit Char"},
		{"2026-01-13", "Rog Udveg Char Labh Amrit Kaal Shubh Rog", "Kaal Labh Udveg Shubh Amrit Char Rog Kaal"},
		{"2026-01-14", "Labh Amrit Kaal Shubh Rog Udveg Char Labh", "Udveg Shubh Amrit Char Rog Kaal Labh Udveg"},
		{"2026-01-15", "Shubh Rog Udveg Char Labh Amrit Kaal Shubh", "Amrit Char Rog Kaal Labh Udveg Shubh Amrit"},
		{"2026-01-16", "Char Labh Amrit Kaal Shubh Rog Udveg Char", "Rog Kaal Labh Udveg Shubh Amrit Char Rog"},
		{"2026-01-17", "Kaal Shubh Rog Udveg Char Labh Amrit Kaal", "Labh Udveg Shubh Amrit Char Rog Kaal Labh"},
	}
	quality := map[string]string{"Amrit": "good", "Shubh": "good", "Labh": "good", "Char": "neutral", "Udveg": "bad", "Kaal": "bad", "Rog": "bad"}
	for _, c := range cases {
		m := muhurat(t, c.date, delhi)
		for _, half := range []struct {
			parts            []Choghadiya
			want, start, end string
		}{{m.Choghadiya.Day, c.day, m.Sunrise, m.Sunset}, {m.Choghadiya.Night, c.night, m.Sunset, m.NextSunrise}} {
			var names []string
			at := half.start
			for _, part := range half.parts {
				names = append(names, part.Name)
				if part.Quality != quality[part.Name] || part.Start != at {
					t.Errorf("%s: %+v, should be %s and start at %s", c.date, part, quality[part.Name], at)
				}
				at = part.End
			}
			if got := strings.Join(names, " "); got != half.want || at != half.end {
				t.Errorf("%s: %s until %s, want %s until %s", c.date, got, at, half.want, half.end)
			}
		}
	}
	// Two of the published times: Labh of the night of the 14th in Chennai, and its first Amrit.
	m := muhurat(t, "2026-01-14", chennai)
	near(t, "Amrit", m.Choghadiya.Day[1].Start, "2026-01-14T08:01:00+05:30", time.Minute)
	near(t, "Labh at night", m.Choghadiya.Night[6].Start, "2026-01-15T03:27:00+05:30", time.Minute)
}

// Published at https://www.drikpanchang.com/muhurat/hora.html for 20 June 2026 in Delhi, a
// Saturday, and 14 January 2026 in Chennai, a Wednesday.
func TestHora(t *testing.T) {
	m := muhurat(t, "2026-06-20", delhi)
	want := strings.Fields("Saturn Jupiter Mars Sun Venus Mercury Moon Saturn Jupiter Mars Sun Venus Mercury Moon Saturn Jupiter Mars Sun Venus Mercury Moon Saturn Jupiter Mars")
	at := m.Sunrise
	for i, hora := range m.Hora {
		if hora.Lord != want[i] || hora.Start != at || (hora.Period == "day") != (i < 12) {
			t.Errorf("hora %d: %+v, want %s from %s", i+1, hora, want[i], at)
		}
		at = hora.End
	}
	if len(m.Hora) != 24 || at != m.NextSunrise || m.Hora[11].End != m.Sunset {
		t.Errorf("%d horas until %s", len(m.Hora), at)
	}
	near(t, "the third hora", m.Hora[2].Start, "2026-06-20T07:43:00+05:30", time.Minute)
	near(t, "the last hora", m.Hora[23].Start, "2026-06-21T04:34:00+05:30", time.Minute)
	if m = muhurat(t, "2026-01-14", chennai); m.Hora[0].Lord != "Mercury" || m.Hora[12].Lord != "Sun" {
		t.Errorf("a Wednesday begins with %s and its night with %s", m.Hora[0].Lord, m.Hora[12].Lord)
	}
}

// Windows the panchang also gives are the same there.
func TestMuhuratMatchesPanchang(t *testing.T) {
	for _, date := range []string{"2026-10-11", "2026-10-12", "2026-10-13", "2026-10-15", "2026-10-16", "2026-10-17"} {
		m, d := muhurat(t, date, chennai), day(t, date)
		if m.Sunrise != d.Sunrise || m.Sunset != d.Sunset || m.Inauspicious.RahuKalam != d.RahuKalam ||
			m.Inauspicious.Yamagandam != d.Yamagandam || m.Inauspicious.Gulika != d.Gulika || *m.Auspicious.Abhijit != d.Abhijit {
			t.Errorf("%s: the muhurat and the panchang differ", date)
		}
	}
}

func TestMuhuratWithoutSunrise(t *testing.T) {
	svalbard := Place{Latitude: 78.2, Longitude: 15.6, Zone: time.UTC}
	if _, err := ComputeMuhurat(time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC), svalbard); !errors.Is(err, ErrNoSunrise) {
		t.Errorf("Svalbard in June: %v", err)
	}
	// Up to 66 degrees a day either has all its windows or ErrNoSunrise.
	north := Place{Latitude: 66, Longitude: 25, Zone: time.UTC}
	for d := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == 2026; d = d.AddDate(0, 0, 1) {
		m, err := ComputeMuhurat(d, north)
		if errors.Is(err, ErrNoSunrise) {
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", d.Format("2006-01-02"), err)
		}
		if g := m.Auspicious.Godhuli; at(t, g.Start).After(at(t, m.Sunset)) || at(t, m.Sunset).Sub(at(t, g.Start)) > time.Hour {
			t.Errorf("%s: godhuli from %s, sunset %s", m.Date, g.Start, m.Sunset)
		}
	}
}

// Every day of a month is what Compute gives for that day, whatever the workers.
func TestMonthMatchesDays(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		year    int
		month   time.Month
		place   Place
		workers int
		days    int
	}{
		{2046, time.November, chennai, 4, 30},
		{2026, time.May, delhi, 1, 31}, // an extra lunar month begins
		{2028, time.February, delhi, 3, 29},
		{2026, time.March, Place{Latitude: 51.5074, Longitude: -0.1278, Zone: london}, 2, 31}, // the clocks change
		{1900, time.January, chennai, 4, 31},
		{2100, time.December, chennai, 50, 31},
	} {
		days, err := ComputeMonth(c.year, c.month, c.place, c.workers)
		if err != nil || len(days) != c.days {
			t.Errorf("%d-%d: %d days, %v", c.year, c.month, len(days), err)
			continue
		}
		for i, got := range days {
			want, err := Compute(time.Date(c.year, c.month, i+1, 12, 0, 0, 0, c.place.Zone), c.place)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("%s in a month is\n%+v\nbut alone (%v)\n%+v", got.Date, got, err, want)
			}
		}
	}
	// The first day without a sunrise is named.
	_, err = ComputeMonth(2026, time.April, Place{Latitude: 78.2, Longitude: 15.6, Zone: time.UTC}, 4)
	var failed *DateError
	if !errors.Is(err, ErrNoSunrise) || !errors.As(err, &failed) || failed.Date < "2026-04-15" || failed.Date > "2026-04-20" {
		t.Errorf("Svalbard in April: %v", err)
	}
}

func BenchmarkDay(b *testing.B) {
	for i := range b.N {
		if _, err := Compute(time.Date(2026, 11, 1+i%30, 0, 0, 0, 0, ist), chennai); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMonth(b *testing.B) {
	for range b.N {
		if _, err := ComputeMonth(2026, time.November, chennai, 1); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMuhurat(b *testing.B) {
	for i := range b.N {
		if _, err := ComputeMuhurat(time.Date(2026, 11, 1+i%30, 0, 0, 0, 0, ist), chennai); err != nil {
			b.Fatal(err)
		}
	}
}
