package dataset

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Mandi prices keep every row for 30 days. Beyond that only a daily summary stays: one
// row for a commodity in a state (and in all of India) on a day, for three years.
//
// The source only gives the current day, so the history exists nowhere but in the
// server's own copy. The two tables below were therefore added without a new Schema
// number: a copy built before them stays in use (the API works the summary out from its
// 30 days of prices), and the first refresh after the release carries its days over.

const mandiSummaryYears = 3

// mandiDailyDDL: day is days since 1970-01-01; state 0 is all of India. Names are kept
// once, so a row takes about 25 bytes.
const mandiDailyDDL = `
CREATE TABLE daily_names (id INTEGER PRIMARY KEY, kind TEXT NOT NULL, name TEXT NOT NULL COLLATE NOCASE, UNIQUE (kind, name));
CREATE TABLE daily (commodity INTEGER NOT NULL, state INTEGER NOT NULL, day INTEGER NOT NULL, markets INTEGER NOT NULL,
  min_price REAL, max_price REAL, modal_price REAL, PRIMARY KEY (commodity, state, day)) WITHOUT ROWID;`

// MandiDaily is one day of a commodity in a state, or in all of India (State ""): how
// many markets reported it, their lowest and highest price, and the average of the
// markets' modal prices, each market counting once however many varieties it sold.
type MandiDaily struct {
	Date      string
	Commodity string
	State     string
	Markets   int
	Min       *float64
	Max       *float64
	Modal     *float64
}

// MandiDailyQuery works the daily summary out from the prices table, for the rows a
// condition on it picks. The condition is used twice, so its arguments are given twice.
// A price of zero is a market's way of leaving the field empty.
func MandiDailyQuery(where string) string {
	market := `SELECT date, commodity, state, min(CASE WHEN min_price > 0 THEN min_price END) AS lo, max(CASE WHEN max_price > 0 THEN max_price END) AS hi,
  avg(CASE WHEN modal_price > 0 THEN modal_price END) AS modal FROM prices WHERE ` + where + ` GROUP BY date, commodity COLLATE NOCASE, state COLLATE NOCASE, district, market`
	return `SELECT date, commodity, state, count(*), min(lo), max(hi), round(avg(modal), 2) FROM (` + market + `) GROUP BY date, commodity COLLATE NOCASE, state COLLATE NOCASE
UNION ALL
SELECT date, commodity, '', count(*), min(lo), max(hi), round(avg(modal), 2) FROM (` + market + `) GROUP BY date, commodity COLLATE NOCASE`
}

// ScanMandiDaily reads a row of MandiDailyQuery.
func ScanMandiDaily(rows *sql.Rows) (MandiDaily, error) {
	var d MandiDaily
	err := rows.Scan(&d.Date, &d.Commodity, &d.State, &d.Markets, &d.Min, &d.Max, &d.Modal)
	return d, err
}

// MandiDay is a date as the daily table stores it.
func MandiDay(date string) (int, error) {
	t, err := time.Parse(time.DateOnly, date)
	return int(t.Unix() / 86400), err
}

// MandiDate is the date of a stored day.
func MandiDate(day int) string { return time.Unix(int64(day)*86400, 0).UTC().Format(time.DateOnly) }

// HasMandiDaily reports whether a copy of the dataset holds the daily summary; one built
// before it was added does not.
func HasMandiDaily(db *sql.DB) bool {
	var n int
	return db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'daily'`).Scan(&n) == nil && n == 1
}

// mandiNames numbers the commodities and states of the daily summary.
type mandiNames struct {
	List []mandiName
	ids  map[string]int
}

type mandiName struct {
	ID   int    `json:"id"`
	Kind string `json:"kind"` // commodity or state
	Name string `json:"name"`
}

func (n *mandiNames) put(m mandiName) {
	if n.ids == nil {
		n.ids = map[string]int{}
	}
	n.ids[m.Kind+"|"+strings.ToLower(m.Name)] = m.ID
	n.List = append(n.List, m)
}

// id returns a name's number, giving it the next one when it is new. All of India is 0.
func (n *mandiNames) id(kind, name string) (id int, added bool) {
	if kind == "state" && name == "" {
		return 0, false
	}
	if id, ok := n.ids[kind+"|"+strings.ToLower(name)]; ok {
		return id, false
	}
	next := 1
	for _, m := range n.List {
		next = max(next, m.ID+1)
	}
	n.put(mandiName{next, kind, name})
	return next, true
}

// mandiWriter streams the prices as a JSON array into a file, and hashes what it writes.
type mandiWriter struct {
	file  *os.File
	out   *bufio.Writer
	hash  io.Writer
	sum   func() string
	wrote int
}

func newMandiWriter(im *Importer) (*mandiWriter, error) {
	path := im.Path("mandi", "prices.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	return &mandiWriter{file: file, out: bufio.NewWriterSize(file, 1<<16), hash: hash, sum: func() string { return hex.EncodeToString(hash.Sum(nil)) }}, nil
}

func (w *mandiWriter) write(p MandiPrice) error {
	line, err := json.Marshal(p)
	if err != nil {
		return err
	}
	lead := ",\n"
	if w.wrote == 0 {
		lead = "[\n"
	}
	w.wrote++
	w.hash.Write(line)
	w.hash.Write([]byte{'\n'})
	w.out.WriteString(lead)
	_, err = w.out.Write(line) // a bufio.Writer keeps its first error for the last write
	return err
}

func (w *mandiWriter) close() error {
	if w.wrote == 0 {
		w.out.WriteString("[")
	}
	w.out.WriteString("\n]\n")
	err := w.out.Flush()
	return errors.Join(err, w.file.Close())
}

// less orders prices as the table's primary key does.
func (p MandiPrice) less(q MandiPrice) bool {
	a := [...]string{p.Date, p.State, p.District, p.Market, p.Commodity, p.Variety, p.Grade}
	b := [...]string{q.Date, q.State, q.District, q.Market, q.Commodity, q.Variety, q.Grade}
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// mergeMandi writes the fresh prices (in order) and those of the copy in use after
// cutoff, in order; a fresh price replaces the same row of the copy. Half a million rows
// pass through without being held, so the job stays far below its memory limit.
func mergeMandi(current *sql.DB, cutoff string, fresh []MandiPrice, write func(MandiPrice) error) error {
	next := 0
	if current != nil {
		rows, err := current.Query(`SELECT date, state, district, market, commodity, variety, grade, min_price, max_price, modal_price FROM prices WHERE date > ?
ORDER BY date, state, district, market, commodity, variety, grade`, cutoff)
		if err != nil {
			return fmt.Errorf("reading the copy in use: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var p MandiPrice
			if err := rows.Scan(&p.Date, &p.State, &p.District, &p.Market, &p.Commodity, &p.Variety, &p.Grade, &p.Min, &p.Max, &p.Modal); err != nil {
				return fmt.Errorf("reading the copy in use: %w", err)
			}
			for next < len(fresh) && fresh[next].less(p) {
				if err := write(fresh[next]); err != nil {
					return err
				}
				next++
			}
			if next < len(fresh) && !p.less(fresh[next]) {
				continue // the same row, reported again: the fresh one is written in its turn
			}
			if err := write(p); err != nil {
				return err
			}
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("reading the copy in use: %w", err)
		}
	}
	for ; next < len(fresh); next++ {
		if err := write(fresh[next]); err != nil {
			return err
		}
	}
	return nil
}

// carryMandiDaily writes the summary of the days up to cutoff, whose prices are no longer
// kept: copied from the copy in use, or, when that was built before the summary existed,
// worked out from the prices it still holds. The days after cutoff are summed up when the
// new copy is built. Files: daily.csv.gz (ids) and daily-names.json.
func carryMandiDaily(im *Importer, newest, cutoff string) error {
	if im.Current == nil {
		return nil
	}
	last, err := MandiDay(cutoff)
	if err != nil {
		return err
	}
	end, err := time.Parse(time.DateOnly, newest)
	if err != nil {
		return err
	}
	first, err := MandiDay(end.AddDate(-mandiSummaryYears, 0, 0).Format(time.DateOnly))
	if err != nil {
		return err
	}
	file, err := os.Create(im.Path("mandi", "daily.csv.gz"))
	if err != nil {
		return err
	}
	defer file.Close()
	zipped, _ := gzip.NewWriterLevel(file, gzip.BestSpeed)
	out := bufio.NewWriter(zipped)
	var names mandiNames
	number := func(f *float64) string {
		if f == nil {
			return ""
		}
		return strconv.FormatFloat(*f, 'f', -1, 64)
	}
	line := func(commodity, state, day int, markets int, lo, hi, modal *float64) error {
		_, err := fmt.Fprintf(out, "%d,%d,%d,%d,%s,%s,%s\n", commodity, state, day, markets, number(lo), number(hi), number(modal))
		return err
	}

	if HasMandiDaily(im.Current) {
		rows, err := im.Current.Query(`SELECT id, kind, name FROM daily_names ORDER BY id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m mandiName
			if err := rows.Scan(&m.ID, &m.Kind, &m.Name); err != nil {
				return err
			}
			names.put(m)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		days, err := im.Current.Query(`SELECT commodity, state, day, markets, min_price, max_price, modal_price FROM daily WHERE day BETWEEN ? AND ?`, first, last)
		if err != nil {
			return err
		}
		defer days.Close()
		for days.Next() {
			var commodity, state, day, markets int
			var lo, hi, modal *float64
			if err := days.Scan(&commodity, &state, &day, &markets, &lo, &hi, &modal); err != nil {
				return err
			}
			if err := line(commodity, state, day, markets, lo, hi, modal); err != nil {
				return err
			}
		}
		if err := days.Err(); err != nil {
			return err
		}
	} else {
		rows, err := im.Current.Query(MandiDailyQuery("date <= ?"), cutoff, cutoff)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			d, err := ScanMandiDaily(rows)
			if err != nil {
				return err
			}
			day, err := MandiDay(d.Date)
			if err != nil {
				continue
			}
			commodity, _ := names.id("commodity", d.Commodity)
			state, _ := names.id("state", d.State)
			if err := line(commodity, state, day, d.Markets, d.Min, d.Max, d.Modal); err != nil {
				return err
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	if err := errors.Join(out.Flush(), zipped.Close()); err != nil {
		return err
	}
	raw, err := json.Marshal(names.List)
	if err != nil {
		return err
	}
	return im.Write("mandi/daily-names.json", raw)
}

// buildMandiDaily fills the summary: the older days as carried over, then the days whose
// prices are in the copy being built.
func buildMandiDaily(b *Builder) error {
	var names mandiNames
	insertName, err := b.Tx.Prepare(`INSERT INTO daily_names VALUES (?,?,?)`)
	if err != nil {
		return err
	}
	defer insertName.Close()
	insert, err := b.Tx.Prepare(`INSERT OR IGNORE INTO daily VALUES (?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer insert.Close()

	raw, err := os.ReadFile(b.Path("mandi", "daily-names.json"))
	if err == nil {
		var list []mandiName
		if err := json.Unmarshal(raw, &list); err != nil {
			return err
		}
		for _, m := range list {
			names.put(m)
			if _, err := insertName.Exec(m.ID, m.Kind, m.Name); err != nil {
				return err
			}
		}
		if err := readMandiDaily(b.Path("mandi", "daily.csv.gz"), insert); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	// A day at a time: each reads one stretch of the prices table and sorts little.
	dates, err := stringsOf(b.Tx, `SELECT DISTINCT date FROM prices ORDER BY date`)
	if err != nil {
		return err
	}
	for _, date := range dates {
		day, err := MandiDay(date)
		if err != nil {
			continue
		}
		rows, err := b.Tx.Query(MandiDailyQuery("date = ?"), date, date)
		if err != nil {
			return err
		}
		var list []MandiDaily
		for rows.Next() {
			d, err := ScanMandiDaily(rows)
			if err != nil {
				rows.Close()
				return err
			}
			list = append(list, d)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, d := range list {
			var ids [2]int
			for i, n := range [2][2]string{{"commodity", d.Commodity}, {"state", d.State}} {
				id, added := names.id(n[0], n[1])
				if added {
					if _, err := insertName.Exec(id, n[0], n[1]); err != nil {
						return err
					}
				}
				ids[i] = id
			}
			if _, err := insert.Exec(ids[0], ids[1], day, d.Markets, d.Min, d.Max, d.Modal); err != nil {
				return err
			}
		}
	}
	for name, query := range map[string]string{"daily": `SELECT count(*) FROM daily`, "daily_days": `SELECT count(DISTINCT day) FROM daily`} {
		var n int
		if err := b.Tx.QueryRow(query).Scan(&n); err != nil {
			return err
		}
		b.Count(name, n)
	}
	return nil
}

func readMandiDaily(path string, insert *sql.Stmt) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	scanner := bufio.NewScanner(unzipped)
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), ",")
		if len(parts) != 7 {
			return fmt.Errorf("daily summary: bad line %q", scanner.Text())
		}
		var args [7]any
		for i, part := range parts {
			if part == "" {
				continue // no price
			}
			if i < 4 {
				if args[i], err = strconv.Atoi(part); err != nil {
					return err
				}
			} else if args[i], err = strconv.ParseFloat(part, 64); err != nil {
				return err
			}
		}
		if _, err := insert.Exec(args[:]...); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func stringsOf(tx *sql.Tx, query string) ([]string, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// checkMandi refuses a fresh copy that lost days of history. The days in the copy in use
// that are older than three years may go; no others.
func checkMandi(current, fresh *sql.DB) error {
	query := `SELECT DISTINCT date FROM prices`
	if HasMandiDaily(current) {
		query = `SELECT DISTINCT date(day * 86400, 'unixepoch') FROM daily`
	}
	var newest int
	if err := fresh.QueryRow(`SELECT coalesce(max(day), 0) FROM daily`).Scan(&newest); err != nil {
		return err
	}
	end := time.Unix(int64(newest)*86400, 0).UTC()
	keep, _ := MandiDay(end.AddDate(-mandiSummaryYears, 0, 0).Format(time.DateOnly))
	have := map[int]bool{}
	days, err := fresh.Query(`SELECT DISTINCT day FROM daily`)
	if err != nil {
		return err
	}
	defer days.Close()
	for days.Next() {
		var day int
		if err := days.Scan(&day); err != nil {
			return err
		}
		have[day] = true
	}
	rows, err := current.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()
	var lost []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return err
		}
		if day, err := MandiDay(date); err == nil && day >= keep && !have[day] {
			lost = append(lost, date)
		}
	}
	if len(lost) > 0 {
		return fmt.Errorf("the daily summary lost %d days of history, such as %s", len(lost), lost[0])
	}
	return errors.Join(days.Err(), rows.Err())
}
