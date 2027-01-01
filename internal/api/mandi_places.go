package api

// Where the mandis are. Agmarknet names a market's state, district and town but gives no
// position, so each is placed at the post office that bears the town's name in that
// district (pincode directory), else in the middle of the district, and the answer says
// which. The directory has wrong positions in it, whole districts of them in places, so
// the constituency maps say where a district is: a post office outside it does not count.

import (
	"database/sql"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/dharunashokkumar/api.dharun.dev/internal/india"
)

// mandiDistricts are the districts that Agmarknet and the post name differently, by
// state code and Agmarknet's name, with the post's names.
var mandiDistricts = districtNames(map[string]string{
	"AP Ananthapuramu": "Anantapur", "AP Vijayanagaram": "Vizianagaram", "AP YSR Kadapa": "Y.S.R.",
	"BR East Champaran/ Motihari": "Purbi Champaran", "BR West Chambaran": "Pashchim Champaran", "BR West Champaran": "Pashchim Champaran",
	"DL Delhi": "Central|East|New Delhi|North|North East|North West|Shahdara|South|South East|South West|West",
	"GJ Dahod": "Dohad", "GJ The Dangs": "Dang",
	"HR Gurgaon": "Gurugram", "HR Mahendragarh-Narnaul": "Mahendragarh",
	"KA Bengaluru": "Bengaluru Urban", "KA Bangalore": "Bengaluru Urban", "KA Bengaluru South": "Ramanagara",
	"MP Khandwa": "East Nimar", "MP Narmadapuram": "Hoshangabad",
	"MH Ahilyanagar": "Ahmednagar", "MH Chattrapati Sambhajinagar": "Aurangabad", "MH Dharashiv": "Osmanabad",
	"OD Angul": "Anugul", "OD Balasore": "Baleshwar", "OD Keonjhar": "Kendujhar",
	"PB Fatehgarh": "Fatehgarh Sahib", "PB Mohali": "S.A.S Nagar", "PB Muktsar": "Sri Muktsar Sahib", "PB Ropar (Rupnagar)": "Rupnagar", "PB Nawanshahr": "Shahid Bhagat Singh Nagar",
	"TN Chengalpet": "Chengalpattu", "TN Thoothukudi": "Tuticorin",
	"TS Hanumakonda": "Warangal Urban", "TS Warangal": "Warangal Rural", "TS Asifabad": "Kumuram Bheem Asifabad",
	"TR West District": "West Tripura",
	"UP Kanpur":        "Kanpur Nagar", "UP Khiri (Lakhimpur)": "Kheri", "UP Lakhimpur": "Kheri",
	"UK Garhwal (Pauri)":  "Pauri Garhwal",
	"WB Dakshin Dinajpur": "Dinajpur Dakshin", "WB Uttar Dinajpur": "Dinajpur Uttar", "WB Medinipur(E)": "Medinipur East", "WB Medinipur(W)": "Medinipur West",
	"WB North 24 Parganas": "24 Paraganas North", "WB Sounth 24 Parganas": "24 Paraganas South", "WB South 24 Parganas": "24 Paraganas South",
})

// mandiNewDistricts were cut out of others after the pincode directory was drawn up. A
// town is looked for in the districts they came from, but the middle of those says
// nothing about them, so a market whose town is not found stays without a place.
var mandiNewDistricts = districtNames(map[string]string{
	"AP Alluri Sitharama Raju": "Visakhapatanam|East Godavari", "AP Anakapally": "Visakhapatanam", "AP Annamayya": "Y.S.R.|Chittoor",
	"AP Bapatla": "Guntur|Prakasam", "AP Dr.B.R.A.Konaseema": "East Godavari", "AP Eluru": "West Godavari|Krishna", "AP Kakinada": "East Godavari",
	"AP Markapuram": "Prakasam", "AP NTR": "Krishna", "AP Nandyal": "Kurnool", "AP Palnadu": "Guntur", "AP Parvathipuram Manyam": "Vizianagaram|Srikakulam",
	"AP Polavaram": "East Godavari|West Godavari", "AP Sri Sathya Sai": "Anantapur", "AP Tirupathi": "Chittoor|Spsr Nellore",
	"KA Vijayanagara": "Ballari", "MP Maihar": "Satna", "MP Mauganj": "Rewa", "RJ Beawar": "Ajmer|Pali|Rajsamand|Bhilwara",
})

func districtNames(names map[string]string) map[string][]string {
	out := map[string][]string{}
	for key, value := range names {
		state, district, _ := strings.Cut(key, " ")
		out[state+" "+foldCommodity(district)] = strings.Split(value, "|")
	}
	return out
}

// districtPost is one post office, for placing.
type districtPost struct {
	name     string
	part     string // the town, when the name is of a part of it: Boudh for Boudh Court
	rank     int    // head office 0, sub office 1, branch office 2
	lat, lng float64
}

// markets returns every market of the last 30 days that could be placed.
func (x *mandiIndex) markets() ([]mandiPlace, int, error) {
	x.placeMu.Lock()
	defer x.placeMu.Unlock()
	if x.placed {
		return x.places, x.lost, nil
	}
	posts, err := postDistricts(x.pin)
	if err != nil {
		return nil, 0, err
	}
	extents, err := districtMaps(x.seats)
	if err != nil {
		return nil, 0, err
	}
	rows, err := x.set.rows(`SELECT state, district, market, max(date) FROM prices GROUP BY state, district, market ORDER BY state, district, market`)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var places []mandiPlace
	lost, at := 0, ""
	var here district
	for rows.Next() {
		var p mandiPlace
		if err := rows.Scan(&p.state, &p.district, &p.market, &p.last); err != nil {
			return nil, 0, err
		}
		if key := p.state + "|" + p.district; key != at {
			at = key
			if here, err = openDistrict(x.pin, posts, extents, p.state, p.district); err != nil {
				return nil, 0, err
			}
		}
		if lat, lng, ok := here.town(p.market); ok {
			p.lat, p.lng, p.precision = lat, lng, "town"
		} else if here.centred {
			p.lat, p.lng, p.precision = here.centre[0], here.centre[1], "district"
		} else {
			lost++
			continue
		}
		places = append(places, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	x.places, x.lost, x.placed = places, lost, true
	return places, lost, nil
}

// district is what places the markets of one district: its post offices and its middle.
type district struct {
	offices []districtPost
	centre  [2]float64
	centred bool // whether the middle is known
}

func openDistrict(pin *handle, posts map[string][]string, extents map[string]map[string][]box, state, name string) (district, error) {
	var d district
	where, ok := india.Lookup(state)
	if !ok {
		return d, nil
	}
	names, whole := matchDistrict(posts[where.Code], where.Code, name)
	if len(names) == 0 {
		return d, nil
	}
	offices, err := districtOffices(pin, where.Code, names)
	if err != nil {
		return d, err
	}
	// The map may know the district by the post's name or by Agmarknet's.
	known := mapNames(extents[where.Code])
	var boxes []box
	for _, name := range append(slices.Clone(names), name) {
		if found := closeName(known, name); found != "" {
			boxes = append(boxes, extents[where.Code][found]...)
		}
	}
	if len(boxes) > 0 {
		for _, b := range boxes {
			d.centre[0] += (b.minLat + b.maxLat) / 2 / float64(len(boxes))
			d.centre[1] += (b.minLng + b.maxLng) / 2 / float64(len(boxes))
		}
		for _, o := range offices {
			if slices.ContainsFunc(boxes, func(b box) bool { return b.holds(o.lat, o.lng) }) {
				d.offices = append(d.offices, o)
			}
		}
		d.centred = whole
		return d, nil
	}
	// Without a map: where most of its post offices are.
	centre, ok := crowd(offices)
	if !ok {
		return d, nil
	}
	d.centre, d.centred = centre, whole
	for _, o := range offices {
		if distanceKm(centre[0], centre[1], o.lat, o.lng) <= 80 {
			d.offices = append(d.offices, o)
		}
	}
	return d, nil
}

// box is the extent of a constituency.
type box struct{ minLat, maxLat, minLng, maxLng float64 }

func (b box) holds(lat, lng float64) bool {
	const margin = 0.1 // about ten kilometres
	return lat >= b.minLat-margin && lat <= b.maxLat+margin && lng >= b.minLng-margin && lng <= b.maxLng+margin
}

// districtMaps gives the extents of the assembly constituencies of every district on the
// constituency maps, by state code and district. Without the maps it is empty.
func districtMaps(seats *handle) (map[string]map[string][]box, error) {
	out := map[string]map[string][]box{}
	if seats == nil {
		return out, nil
	}
	rows, err := seats.rows(`SELECT c.state_code, c.district, b.min_lat, b.max_lat, b.min_lng, b.max_lng FROM constituencies c JOIN constituency_boxes b ON b.id = c.id
WHERE c.kind = 'assembly' AND c.state_code IS NOT NULL AND c.district IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var state, name string
		var b box
		if err := rows.Scan(&state, &name, &b.minLat, &b.maxLat, &b.minLng, &b.maxLng); err != nil {
			return nil, err
		}
		if out[state] == nil {
			out[state] = map[string][]box{}
		}
		out[state][name] = append(out[state][name], b)
	}
	return out, rows.Err()
}

func mapNames(districts map[string][]box) []string {
	return slices.Sorted(maps.Keys(districts))
}

// postDistricts lists the post's districts by state code.
func postDistricts(pin *handle) (map[string][]string, error) {
	rows, err := pin.rows(`SELECT DISTINCT state_code, district FROM pincodes WHERE state_code IS NOT NULL AND district IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var state, district string
		if err := rows.Scan(&state, &district); err != nil {
			return nil, err
		}
		out[state] = append(out[state], district)
	}
	return out, rows.Err()
}

// matchDistrict finds the post's name or names for a district. whole is false when they
// are only the districts a new one was cut from.
func matchDistrict(names []string, state, district string) (found []string, whole bool) {
	key := state + " " + foldCommodity(district)
	if other, ok := mandiDistricts[key]; ok {
		return other, true
	}
	if other, ok := mandiNewDistricts[key]; ok {
		return other, false
	}
	if name := closeName(names, district); name != "" {
		return []string{name}, true
	}
	return nil, false
}

// closeName finds a district's name in a list: the same letters, without what is in
// brackets if need be, or the one name that starts with the same letter and is a letter
// or two away.
func closeName(names []string, district string) string {
	head, _, _ := strings.Cut(district, "(")
	for _, want := range []string{foldCommodity(district), foldCommodity(head)} {
		best, found := 3, ""
		for _, name := range names {
			have := foldCommodity(name)
			head, _, _ := strings.Cut(name, "(")
			if have == want || foldCommodity(head) == want {
				return name
			}
			if len(want) < 6 || have == "" || have[0] != want[0] {
				continue
			}
			if d := editDistance([]rune(have), []rune(want)); d < best {
				best, found = d, name
			} else if d == best {
				found = "" // two as close: no telling
			}
		}
		if found != "" {
			return found
		}
	}
	return ""
}

func districtOffices(pin *handle, state string, districts []string) ([]districtPost, error) {
	var out []districtPost
	for _, district := range districts {
		rows, err := pin.rows(`SELECT office, office_type, lat, lng FROM pincodes WHERE state_code = ? AND district = ? COLLATE NOCASE AND lat IS NOT NULL`, state, district)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var o districtPost
			var kind sql.NullString
			if err := rows.Scan(&o.name, &kind, &o.lat, &o.lng); err != nil {
				rows.Close()
				return nil, err
			}
			place := officeKind.ReplaceAllString(o.name, "")
			o.name, o.part = foldCommodity(place), foldCommodity(officePart.ReplaceAllString(place, ""))
			o.rank = map[string]int{"Head Office": 0, "Post Office": 1, "Sub Office": 1}[kind.String]
			if kind.String == "Branch Office" {
				o.rank = 2
			}
			out = append(out, o)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// crowd is the middle of the place where most of a district's post offices are. A
// position that many offices share is a filler in the directory and counts for none; a
// scattered district has no crowd.
func crowd(offices []districtPost) ([2]float64, bool) {
	lats, lngs := map[float64]int{}, map[float64]int{}
	for _, o := range offices {
		lats[o.lat]++
		lngs[o.lng]++
	}
	filler := max(3, len(offices)/50)
	var real []districtPost
	for _, o := range offices {
		if lats[o.lat] <= filler && lngs[o.lng] <= filler {
			real = append(real, o)
		}
	}
	var best []districtPost
	for _, a := range real {
		var near []districtPost
		for _, b := range real {
			if distanceKm(a.lat, a.lng, b.lat, b.lng) < 50 {
				near = append(near, b)
			}
		}
		if len(near) > len(best) {
			best = near
		}
	}
	if len(best) < 3 || len(best)*2 < len(real) {
		return [2]float64{}, false
	}
	var centre [2]float64
	for _, o := range best {
		centre[0] += o.lat / float64(len(best))
		centre[1] += o.lng / float64(len(best))
	}
	return centre, true
}

var (
	// officeKind is the end of an office's name: "S.O", "H.O (Namakkal)", "SO Hardoi".
	officeKind = regexp.MustCompile(`(?i)\([^)]*\)|\b([shb]\.?\s?o|g\.?\s?p\.?\s?o)\b.*$`)
	officePart = regexp.MustCompile(`(?i)\s+(bazaa?r|court|city|town|fort|state|kty|r\.?s|north|south|east|west|\d+)\.?\s*$`)
	// marketWords are the words of a market's name that are not its town.
	marketWords = regexp.MustCompile(`(?i)\([^)]*\)?|\b(a\.?p\.?m\.?c|r\.?m|pmy|rbz|mandi|daily|market|yard|sub ?yard|grain|f\s?&\s?v|sabzi|sabji|new|main|regulated|rythu bazar|uzhavar sandhai|vfpck)\b\.?|[,/].*$`)
)

// town finds the post office that bears a market's town name, or the name of a part
// of the town, or (only an office above a branch office, and a long name) one letter off.
// Among several the highest kind of office counts; when those are far apart there is no
// telling which place is meant, so none is taken.
func (d district) town(market string) (lat, lng float64, ok bool) {
	town := foldCommodity(marketWords.ReplaceAllString(market, " "))
	if len(town) < 3 {
		return 0, 0, false
	}
	for _, same := range []func(o districtPost) bool{
		func(o districtPost) bool { return o.name == town },
		func(o districtPost) bool { return o.part == town },
		func(o districtPost) bool {
			return o.rank < 2 && len(town) >= 8 && editDistance([]rune(o.name), []rune(town)) == 1
		},
	} {
		var best []districtPost
		for _, o := range d.offices {
			if !same(o) || len(best) > 0 && o.rank > best[0].rank {
				continue
			}
			if len(best) > 0 && o.rank < best[0].rank {
				best = best[:0]
			}
			best = append(best, o)
		}
		if len(best) == 0 {
			continue
		}
		for _, o := range best {
			if distanceKm(best[0].lat, best[0].lng, o.lat, o.lng) > 10 {
				return 0, 0, false
			}
		}
		return best[0].lat, best[0].lng, true
	}
	return 0, 0, false
}
