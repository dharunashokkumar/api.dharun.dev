package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The "Current Rates" box of the Reserve Bank of India's home page: policy rates,
// reserve ratios, FBIL reference exchange rates, lending and deposit rate ranges, and
// treasury bill and government bond yields. Public statements of a public body (low
// risk; agreed 2026-11-11). A server's own copy: each refresh keeps the earlier days'
// exchange rates and yields, so history builds up.

func init() {
	register(&Spec{
		Name:   "rbi-rates",
		Schema: 1,
		DDL: `
CREATE TABLE rates (date TEXT NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL, value TEXT NOT NULL, number REAL, PRIMARY KEY (date, kind, name)) WITHOUT ROWID;`,
		Build:  buildRBIRates,
		Import: importRBIRates,
		Every:  3 * time.Hour,
		Main:   "rates", MaxShrink: 0.05,
		NoSeed: true,
	})
}

// RBIRate is one figure of the box. Kind is policy, ratio, fx, lending, money or bond.
type RBIRate struct {
	Date   string   `json:"date"`
	Kind   string   `json:"kind"`
	Name   string   `json:"name"`
	Value  string   `json:"value"`
	Number *float64 `json:"number,omitempty"`
}

func buildRBIRates(b *Builder) error {
	raw, err := os.ReadFile(b.Path("rbi-rates", "rates.json"))
	if err != nil {
		return err
	}
	var rates []RBIRate
	if err := json.Unmarshal(raw, &rates); err != nil {
		return err
	}
	insert, err := b.Tx.Prepare(`INSERT OR REPLACE INTO rates VALUES (?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, r := range rates {
		if _, err := insert.Exec(r.Date, r.Kind, r.Name, r.Value, r.Number); err != nil {
			return err
		}
		b.Add("rates", 1)
	}
	return nil
}

var (
	rbiNumber = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
	rbiDate   = regexp.MustCompile(`[A-Z][a-z]+ \d{1,2}, \d{4}`)
	// The page spells out the two facilities' short names since January 2027; the names
	// stay as they were, so each figure keeps one history.
	rbiNames = strings.NewReplacer(" (SDF)", "", " (MSF)", "")
	// rbiKinds sorts the box's tabs, and the groups inside Market Trends, by their heading
	// without spaces. Anything else, the Capital Market's share indices included, is left out.
	rbiKinds = map[string]string{
		"PolicyRates": "policy", "ReserveRatios": "ratio", "ExchangeRates": "fx", "Lending/DepositRates": "lending",
		"MoneyMarket": "money", "GovernmentSecuritiesMarket": "bond",
	}
)

// rbiGroup is a tab of the box, or a group of figures inside one.
type rbiGroup struct {
	Label string `json:"label"`
	Stamp struct {
		LastUpdated string `json:"lastUpdated"` // "1.00pm of January 1, 2027"
	} `json:"stamp"`
	Notes []string `json:"notes"` // "# as on January 1, 2027": the date of the figures so marked
	Rows  []struct {
		Label string `json:"label"`
		Value string `json:"value"`
		Mark  string `json:"mark"`
	} `json:"rows"`
	Groups []rbiGroup `json:"groups"`
}

// ParseRBIRates reads the box from the home page, which carries its figures as JSON for
// the page's own scripts (since January 2027; the HTML shows only the first tab). today
// is the date given to figures whose own date the page does not state.
func ParseRBIRates(page []byte, today string) ([]RBIRate, error) {
	_, rest, found := bytes.Cut(page, []byte(`"widget":"current_rates","data":`))
	if !found {
		return nil, errors.New("the page has no current rates box: it may have changed")
	}
	var box struct {
		Tabs []rbiGroup `json:"tabs"`
	}
	// The decoder stops at the end of the box; the rest of the page follows it.
	if err := json.NewDecoder(bytes.NewReader(rest)).Decode(&box); err != nil {
		return nil, fmt.Errorf("the current rates box cannot be read: %w", err)
	}
	var out []RBIRate
	for _, tab := range box.Tabs {
		for _, group := range append([]rbiGroup{tab}, tab.Groups...) {
			out = append(out, group.rates(today)...)
		}
	}
	if len(out) < 8 {
		return nil, errors.New("the rates box has fewer figures than usual: the page may have changed")
	}
	return out, nil
}

func (g rbiGroup) rates(today string) []RBIRate {
	kind := rbiKinds[strings.Join(strings.Fields(g.Label), "")]
	if kind == "" {
		return nil
	}
	// Figures carry a mark (none, * or #) saying which note dates them.
	dates := map[string]string{}
	note := func(mark, text string) {
		if d, err := time.Parse("January 2, 2006", rbiDate.FindString(text)); err == nil {
			dates[mark] = d.Format(time.DateOnly)
		}
	}
	note("", g.Stamp.LastUpdated)
	for _, text := range g.Notes {
		text = strings.TrimSpace(text)
		mark := ""
		if strings.HasPrefix(text, "*") || strings.HasPrefix(text, "#") {
			mark = text[:1]
		}
		note(mark, text)
	}
	var out []RBIRate
	for _, row := range g.Rows {
		label, value, mark := strings.TrimSpace(row.Label), strings.TrimSpace(row.Value), strings.TrimSpace(row.Mark)
		for _, m := range []string{"*", "#"} {
			if mark == "" && (strings.HasSuffix(label, m) || strings.HasSuffix(value, m)) {
				mark = m
			}
		}
		name := rbiNames.Replace(strings.Join(strings.Fields(strings.TrimRight(label, " *#")), " "))
		value = strings.TrimRight(value, " *#")
		if name == "" || value == "" || value == "-%" || value == "-" {
			continue
		}
		r := RBIRate{Date: today, Kind: kind, Name: name, Value: value}
		if date := dates[mark]; date != "" {
			r.Date = date
		}
		if strings.Contains(name, "T-bill") {
			r.Kind = "tbill" // the cut-off yield at the last auction: undated on the page
		}
		if n := rbiNumber.FindString(value); n != "" && !strings.Contains(value, " - ") {
			if f, err := strconv.ParseFloat(n, 64); err == nil {
				r.Number = &f
			}
		}
		out = append(out, r)
	}
	return out
}

func importRBIRates(im *Importer) (Source, error) {
	now := im.Now
	if now.IsZero() {
		now = time.Now()
	}
	today := now.In(time.FixedZone("IST", 5*3600+1800)).Format(time.DateOnly)
	page, err := im.Browse("https://www.rbi.org.in/")
	if err != nil {
		return Source{}, err
	}
	fresh, err := ParseRBIRates(page, today)
	if err != nil {
		return Source{}, err
	}
	all := map[string]RBIRate{}
	key := func(r RBIRate) string { return r.Date + "|" + r.Kind + "|" + r.Name }
	if im.Current != nil {
		if rows, err := im.Current.Query(`SELECT date, kind, name, value, number FROM rates`); err == nil {
			for rows.Next() {
				var r RBIRate
				// The reader of the page's old design saved its "(Source : FBIL)" line as a rate.
				if rows.Scan(&r.Date, &r.Kind, &r.Name, &r.Value, &r.Number) == nil && !strings.HasPrefix(r.Name, "(") {
					all[key(r)] = r
				}
			}
			rows.Close()
		}
	}
	for _, r := range fresh {
		all[key(r)] = r
	}
	list := make([]RBIRate, 0, len(all))
	for _, r := range all {
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool { return key(list[i]) < key(list[j]) })
	raw, _ := json.Marshal(list)
	version := digest(raw)[:12]
	if im.CurrentVersion() == version {
		return Source{}, ErrNotChanged
	}
	if err := im.Write("rbi-rates/rates.json", raw); err != nil {
		return Source{}, err
	}
	return Source{
		Name:        "RBI current rates",
		Publisher:   "Reserve Bank of India; reference exchange rates by Financial Benchmarks India (FBIL)",
		URL:         "https://www.rbi.org.in/",
		Licence:     "Public statements of the Reserve Bank of India, credited",
		Version:     version,
		Attribution: "Rates as shown by the Reserve Bank of India; exchange rates are FBIL reference rates.",
	}, nil
}
