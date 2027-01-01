package dataset

import (
	"bytes"
	"os"
	"testing"
)

// The rates box of the RBI home page as it was on 2027-01-01, the first days of the
// page's new design.
func TestParseRBIRates(t *testing.T) {
	page, err := os.ReadFile("testdata/rbi-home.html")
	if err != nil {
		t.Fatal(err)
	}
	// Read a day later, so a date taken from the page differs from the day it was read.
	const today = "2027-01-02"
	rates, err := ParseRBIRates(page, today)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]RBIRate{}
	for _, r := range rates {
		got[r.Kind+"/"+r.Name] = r
	}
	check := func(key, value, date string) {
		t.Helper()
		if r := got[key]; r.Value != value || r.Date != date {
			t.Errorf("%s = %+v", key, r)
		}
	}
	check("policy/Policy Repo Rate", "6.00%", today)
	// The names the figures had before the redesign, so their history goes on.
	check("policy/Standing Deposit Facility Rate", "5.75%", today)
	check("policy/Marginal Standing Facility Rate", "6.25%", today)
	check("ratio/CRR", "3.00%", today)
	check("fx/INR / 1 USD", "93.6409", "2027-01-01")
	check("fx/INR / 100 JPY", "57.46", "2027-01-01")
	check("lending/Base Rate", "8.40% - 10.00%", today)
	check("money/Call Rates", "4.80% - 6.30%", "2027-01-01")
	check("bond/6.20% GS 2029", "6.9521%", "2027-01-01")
	check("tbill/182 day T-bills", "6.6192%", today)
	if got["fx/INR / 1 USD"].Number == nil || *got["fx/INR / 1 USD"].Number != 93.6409 {
		t.Error("number")
	}
	if got["lending/Base Rate"].Number != nil {
		t.Error("a range was read as one number")
	}
	if len(rates) != 26 {
		t.Errorf("%d figures, want 26 (the share indices left out)", len(rates))
	}

	if _, err := ParseRBIRates([]byte("<p>Policy Repo Rate</p>"), today); err == nil {
		t.Error("a page without the box was accepted")
	}
	if _, err := ParseRBIRates(bytes.Replace(page, []byte(`"rows"`), []byte(`"lines"`), -1), today); err == nil {
		t.Error("a box without figures was accepted")
	}
}
