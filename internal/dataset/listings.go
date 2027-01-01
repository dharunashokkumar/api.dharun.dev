package dataset

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// When each company was listed on NSE, with its face and paid-up value a share, from the
// two lists of securities NSE publishes for download: the main board and NSE Emerge (the
// SME board). Agreed by Dharun on 2027-01-02 (issue 6). BSE offers no such file to a
// program, so a company listed only there has no record.

var nseLists = []struct{ board, file, url string }{
	{"main", "nse-main.csv", "https://nsearchives.nseindia.com/content/equities/EQUITY_L.csv"},
	{"sme", "nse-sme.csv", "https://nsearchives.nseindia.com/emerge/corporates/content/SME_EQUITY_L.csv"},
}

func init() {
	register(&Spec{
		Name:   "listings",
		Schema: 1,
		DDL: `
CREATE TABLE listings (
  isin TEXT PRIMARY KEY, symbol TEXT NOT NULL, company TEXT NOT NULL, board TEXT NOT NULL, series TEXT,
  listed_on TEXT, face_value REAL, paid_up_value REAL, market_lot INTEGER
) WITHOUT ROWID;
CREATE INDEX listings_symbol ON listings(symbol);`,
		Build:  buildListings,
		Import: importListings,
		Every:  7 * 24 * time.Hour,
		Main:   "listings", MaxShrink: 0.05,
	})
}

type listing struct {
	isin, symbol, company, series, listedOn string
	faceValue, paidUp                       *float64
	lot                                     *int
}

func buildListings(b *Builder) error {
	insert, err := b.Tx.Prepare(`INSERT OR IGNORE INTO listings VALUES (?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, list := range nseLists {
		raw, err := os.ReadFile(b.Path("listings", list.file))
		if err != nil {
			return err
		}
		rows, err := readNSEList(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", list.file, err)
		}
		for _, row := range rows {
			if _, err := insert.Exec(row.isin, row.symbol, row.company, list.board, nullable(row.series), nullable(row.listedOn), row.faceValue, row.paidUp, row.lot); err != nil {
				return err
			}
			b.Add("listings", 1)
		}
	}
	return nil
}

// readNSEList reads either list. Columns are found by name: the two files spell them
// differently (ISIN NUMBER, ISIN_NUMBER) and the SME one has no market lot.
func readNSEList(raw []byte) ([]listing, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, errors.New("an empty list")
	}
	column := map[string]int{}
	for i, name := range records[0] {
		column[strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(name), "_", " "))] = i
	}
	for _, name := range []string{"SYMBOL", "NAME OF COMPANY", "DATE OF LISTING", "ISIN NUMBER", "FACE VALUE", "PAID UP VALUE"} {
		if _, ok := column[name]; !ok {
			return nil, fmt.Errorf("not a list of securities (no %s column)", name)
		}
	}
	var rows []listing
	for _, record := range records[1:] {
		field := func(name string) string {
			if i, ok := column[name]; ok && i < len(record) {
				return strings.TrimSpace(record[i])
			}
			return ""
		}
		row := listing{isin: strings.ToUpper(field("ISIN NUMBER")), symbol: field("SYMBOL"), company: field("NAME OF COMPANY"), series: field("SERIES"),
			faceValue: positive(field("FACE VALUE")), paidUp: positive(field("PAID UP VALUE"))}
		if len(row.isin) != 12 || row.symbol == "" {
			continue
		}
		// The main board writes 06-OCT-2008, the SME list 29-Dec-26.
		for _, layout := range []string{"02-Jan-2006", "02-Jan-06"} {
			if date, err := time.Parse(layout, field("DATE OF LISTING")); err == nil {
				row.listedOn = date.Format(time.DateOnly)
				break
			}
		}
		if lot, err := strconv.Atoi(field("MARKET LOT")); err == nil && lot > 0 {
			row.lot = &lot
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// positive reads a figure above zero, or nil: the lists leave some out as 0 or a dash.
func positive(value string) *float64 {
	figure, err := strconv.ParseFloat(strings.ReplaceAll(value, ",", ""), 64)
	if err != nil || !(figure > 0) {
		return nil
	}
	return &figure
}

func importListings(im *Importer) (Source, error) {
	var all bytes.Buffer
	for _, list := range nseLists {
		raw, err := im.Browse(list.url)
		if err != nil {
			return Source{}, err
		}
		rows, err := readNSEList(raw)
		if err != nil {
			return Source{}, fmt.Errorf("%s: %w", list.url, err)
		}
		if len(rows) < 100 {
			return Source{}, fmt.Errorf("%s: only %d securities", list.url, len(rows))
		}
		if err := im.Write(filepath.Join("listings", list.file), raw); err != nil {
			return Source{}, err
		}
		all.Write(raw)
	}
	version := digest(all.Bytes())[:12]
	if im.CurrentVersion() == version {
		return Source{}, ErrNotChanged
	}
	return Source{
		Name:        "Securities available for trading at NSE (main board and NSE Emerge)",
		Publisher:   "National Stock Exchange of India Limited",
		URL:         "https://www.nseindia.com/market-data/securities-available-for-trading",
		Licence:     "Published by NSE for download; reused under this project's data rule, credited",
		Version:     version,
		SHA256:      digest(all.Bytes()),
		Attribution: "Listing dates and face values as published by the National Stock Exchange of India (nseindia.com).",
	}, nil
}
