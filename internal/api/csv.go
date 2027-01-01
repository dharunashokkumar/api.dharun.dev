package api

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
)

// wantsCSV reads format=; it writes the error response itself and returns ok false for a
// format there is none of.
func (s *Server) wantsCSV(w http.ResponseWriter, r *http.Request) (wants, ok bool) {
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format"))) {
	case "", "json":
		return false, true
	case "csv":
		return true, true
	}
	s.badRequest(w, r, "format is json or csv.")
	return false, false
}

// csvText keeps a spreadsheet from running a name as a formula: a cell that starts like
// one gets an apostrophe in front.
func csvText(cell string) string {
	if len(cell) > 1 && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}
	return cell
}

// csvNumber writes a number, or nothing when there is none.
func csvNumber(f *float64) string {
	if f == nil {
		return ""
	}
	return strconv.FormatFloat(*f, 'f', -1, 64)
}

// sendCSV answers with a CSV file to save under a name. Callers bound the rows: the
// whole file is held while it is written.
func sendCSV(w http.ResponseWriter, r *http.Request, name string, records [][]string, cacheControl string) {
	var out bytes.Buffer
	writer := csv.NewWriter(&out)
	writer.WriteAll(records) // a buffer takes every write
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	writeBody(w, r, http.StatusOK, out.Bytes(), "text/csv; charset=utf-8", cacheControl, true)
}
