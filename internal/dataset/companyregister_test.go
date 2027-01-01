package dataset

import (
	"encoding/csv"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCompanyKey(t *testing.T) {
	for _, pair := range [][2]string{
		{"Delta Corp. Ltd.", "DELTA CORPORATION LIMITED"},
		{"Mahindra & Mahindra Ltd.", "MAHINDRA AND MAHINDRA LIMITED"},
		{"The Tata Power Co. Ltd.", "TATA POWER COMPANY LIMITED"},
		{"Dr. Reddy's Laboratories Ltd", "DR REDDYS LABORATORIES LIMITED"},
		{"A-One Steels India Limited", "A ONE STEELS INDIA LIMITED"},
	} {
		if a, b := CompanyKey(pair[0]), CompanyKey(pair[1]); a != b || a == "" {
			t.Errorf("%q and %q: %q, %q", pair[0], pair[1], a, b)
		}
	}
	for _, pair := range [][2]string{{"Tata Steel Limited", "Tata Power Limited"}, {"Capital Trust Ltd.", "Capital Infra Trust"}, {"Adani Green Energy", "Adani Energy"}} {
		if CompanyKey(pair[0]) == CompanyKey(pair[1]) {
			t.Errorf("%q and %q share a key", pair[0], pair[1])
		}
	}
}

func TestSplitAddress(t *testing.T) {
	for address, want := range map[string][3]string{
		"3 RD FLOOR 222 NARIMAN POINT,MUMBAI,Maharashtra,400021-India": {"MUMBAI", "Maharashtra", "400021"},
		"SCO 815, CHANDIGARH,Chandigarh,000000-India":                  {"CHANDIGARH", "Chandigarh", ""},
		"1 High Street,London,England,SW1-United Kingdom":              {},
		"somewhere": {},
	} {
		if city, state, pincode := splitAddress(address); [3]string{city, state, pincode} != want {
			t.Errorf("%q: %q %q %q", address, city, state, pincode)
		}
	}
}

// registerPage answers like data.gov.in, refusing the first requests, as it does when
// they come quickly.
type registerPage struct {
	refuse int
	body   string
}

func (p *registerPage) RoundTrip(r *http.Request) (*http.Response, error) {
	if p.refuse > 0 {
		p.refuse--
		return &http.Response{StatusCode: http.StatusTooManyRequests, Status: "429", Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(p.body)), Request: r}, nil
}

func TestImportCompanyRegister(t *testing.T) {
	waits := registerRetry
	registerRetry = []time.Duration{time.Millisecond, time.Millisecond}
	defer func() { registerRetry = waits }()
	t.Setenv("DATA_GOV_IN_KEY", "secret-key")
	run := func(page *registerPage) ([][]string, error) {
		im := &Importer{Dir: t.TempDir(), Now: time.Now(), client: &http.Client{Transport: page}}
		if _, err := importCompanyRegister(im); err != nil {
			return nil, err
		}
		file, err := os.Open(im.Path("company-register", "companies.csv"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		return csv.NewReader(file).ReadAll()
	}
	two := `"records":[{"CIN":"L1","CompanyName":"A  LIMITED","CompanyStatus":"Active"},{"CIN":"L2","CompanyName":"B LIMITED","CompanyStatus":"Strike Off"}]`
	rows, err := run(&registerPage{refuse: 2, body: `{"status":"ok","total":2,` + two + `}`})
	// The header, and the active company from each of the two passes; Build drops the repeat.
	if err != nil || len(rows) != 3 || rows[1][1] != "A LIMITED" {
		t.Errorf("%v %v", err, rows)
	}
	// Fewer records than promised must fail, not pass for a smaller register.
	_, err = run(&registerPage{body: `{"status":"ok","total":9,` + two + `}`})
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("a short page gave %v", err)
	}
	_, err = run(&registerPage{refuse: 99})
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("a refusing source gave %v", err)
	}
}
