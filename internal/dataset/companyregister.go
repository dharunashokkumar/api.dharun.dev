package dataset

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The public companies in the company register of the Ministry of Corporate Affairs, from
// data.gov.in (Government Open Data License - India; agreed by Dharun on 2027-01-02, issue
// 6). Of the register's 3.7 million companies only public ones are kept, as only those can
// be listed: the active ones, and listed ones in insolvency or behind with their filings.
// A server's own copy (NoSeed), with DATA_GOV_IN_KEY.
//
// The register knows no ticker and no ISIN, so a listed company is found in it by name:
// CompanyKey gives the same key for the spellings the exchanges and the register use.

const registerResource = "4dbe5667-7b6b-41d7-82af-211562424d9a"

// registerStates are the states a listed company can be in besides Active. One that was
// struck off, dissolved or merged away is left out: the name may be another company's now.
var registerStates = map[string]bool{
	"Active": true, "Under CIRP": true, "Under Liquidation": true, "Inactive for e-filing": true,
}

// registerFields are the source's columns, in the order the tables keep them.
var registerFields = []string{"CIN", "CompanyName", "CompanyStatus", "CompanyCategory", "CompanySubCategory", "CompanyROCcode",
	"CompanyRegistrationdate_date", "AuthorizedCapital", "PaidupCapital", "Registered_Office_Address", "CompanyIndustrialClassification"}

func init() {
	register(&Spec{
		Name:   "company-register",
		Schema: 1,
		DDL: `
CREATE TABLE companies (
  cin TEXT PRIMARY KEY, name_key TEXT NOT NULL, name TEXT NOT NULL, status TEXT NOT NULL, category TEXT, sub_category TEXT, roc TEXT,
  incorporated_on TEXT, authorized_capital REAL, paid_up_capital REAL, address TEXT, city TEXT, state TEXT, pincode TEXT, activity TEXT
) WITHOUT ROWID;
CREATE INDEX companies_name ON companies(name_key);`,
		Build:  buildCompanyRegister,
		Import: importCompanyRegister,
		Every:  30 * 24 * time.Hour,
		Main:   "companies", MaxShrink: 0.1,
		NoSeed: true,
	})
}

var (
	keyDropped  = regexp.MustCompile(`[.'’]`)
	keySplit    = regexp.MustCompile(`[^A-Z0-9]+`)
	keyShortens = map[string]string{"LIMITED": "", "LTD": "", "THE": "", "AND": "", "CORPORATION": "CORP", "CORPN": "CORP", "COMPANY": "CO", "PRIVATE": "PVT"}
)

// CompanyKey reduces a company's name to what its spellings share: "Delta Corp. Ltd." and
// "DELTA CORPORATION LIMITED" have one key.
func CompanyKey(name string) string {
	var key strings.Builder
	for _, word := range keySplit.Split(keyDropped.ReplaceAllString(strings.ToUpper(name), ""), -1) {
		if short, ok := keyShortens[word]; ok {
			word = short
		}
		key.WriteString(word)
	}
	return key.String()
}

// splitAddress takes the city, state and pincode off the end of the register's address,
// "..., MUMBAI, Maharashtra, 400021-India". A part that is not there is "".
func splitAddress(address string) (city, state, pincode string) {
	parts := strings.Split(address, ",")
	if len(parts) < 4 {
		return "", "", ""
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	code, country, found := strings.Cut(last, "-")
	if !found || !strings.EqualFold(country, "India") {
		return "", "", ""
	}
	if len(code) == 6 && code[0] != '0' && strings.Trim(code, "0123456789") == "" {
		pincode = code
	}
	return strings.TrimSpace(parts[len(parts)-3]), strings.TrimSpace(parts[len(parts)-2]), pincode
}

func buildCompanyRegister(b *Builder) error {
	file, err := os.Open(b.Path("company-register", "companies.csv"))
	if err != nil {
		return err
	}
	defer file.Close()
	insert, err := b.Tx.Prepare(`INSERT OR IGNORE INTO companies VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer insert.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = len(registerFields)
	for first := true; ; first = false {
		row, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if first {
			continue
		}
		incorporated := row[6]
		if _, err := time.Parse(time.DateOnly, incorporated); err != nil {
			incorporated = ""
		}
		city, state, pincode := splitAddress(row[9])
		result, err := insert.Exec(row[0], CompanyKey(row[1]), row[1], row[2], nullable(row[3]), nullable(row[4]), nullable(row[5]),
			nullable(incorporated), positive(row[7]), positive(row[8]), nullable(row[9]), nullable(city), nullable(state), nullable(pincode), nullable(row[10]))
		if err != nil {
			return err
		}
		if added, _ := result.RowsAffected(); added > 0 {
			b.Add("companies", 1)
		}
	}
}

// registerRetry is how long to wait before asking again; the platform refuses requests
// that follow each other quickly, and now and then drops the connection.
var registerRetry = []time.Duration{3 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute}

func importCompanyRegister(im *Importer) (Source, error) {
	key := strings.TrimSpace(os.Getenv("DATA_GOV_IN_KEY"))
	if key == "" {
		im.Logf("company-register: %v; skipped", errNoKey)
		return Source{}, ErrNotChanged
	}
	if err := im.Write("company-register/companies.csv", nil); err != nil {
		return Source{}, err
	}
	file, err := os.Create(im.Path("company-register", "companies.csv"))
	if err != nil {
		return Source{}, err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write(registerFields); err != nil {
		return Source{}, err
	}
	updated := ""
	for _, filters := range []url.Values{
		{"filters[CompanyClass]": {"Public"}, "filters[CompanyStatus]": {"Active"}},
		{"filters[CompanyClass]": {"Public"}, "filters[Listingstatus]": {"Listed"}},
	} {
		if updated, err = registerPages(im, key, filters, writer); err != nil {
			return Source{}, err
		}
	}
	writer.Flush()
	if err := errors.Join(writer.Error(), file.Close()); err != nil {
		return Source{}, err
	}
	return govSource("Company master data (public companies)", "Ministry of Corporate Affairs", registerResource, updated,
		"Company details from the Ministry of Corporate Affairs' company master data, via data.gov.in."), nil
}

// registerPages writes every record the filters match, a page at a time so that the
// register is never held in memory, and returns when the platform last updated it. It
// fails when records are missing: half a register would look like companies gone.
func registerPages(im *Importer, key string, filters url.Values, writer *csv.Writer) (string, error) {
	const page = 2000
	for offset := 0; ; offset += page {
		query := url.Values{"api-key": {key}, "format": {"json"}, "limit": {strconv.Itoa(page)}, "offset": {strconv.Itoa(offset)}}
		for name, value := range filters {
			query[name] = value
		}
		var answer struct {
			Status  string           `json:"status"`
			Total   int              `json:"total"`
			Updated string           `json:"updated_date"`
			Records []map[string]any `json:"records"`
		}
		for attempt := 0; ; attempt++ {
			raw, err := im.Get("https://api.data.gov.in/resource/" + registerResource + "?" + query.Encode())
			if err == nil {
				err = json.Unmarshal(raw, &answer)
			}
			if err == nil && (answer.Status != "ok" || len(answer.Records) < min(page, answer.Total-offset)) {
				err = fmt.Errorf("status %q, %d records at %d of %d", answer.Status, len(answer.Records), offset, answer.Total)
			}
			if err == nil {
				break
			}
			if attempt == len(registerRetry) {
				return "", errors.New(strings.ReplaceAll("the company register: "+err.Error(), key, "REDACTED"))
			}
			time.Sleep(registerRetry[attempt])
		}
		for _, record := range answer.Records {
			if !registerStates[govText(record, "CompanyStatus")] || govText(record, "CIN") == "" {
				continue
			}
			row := make([]string, len(registerFields))
			for i, name := range registerFields {
				row[i] = strings.Join(strings.Fields(govText(record, name)), " ")
			}
			if err := writer.Write(row); err != nil {
				return "", err
			}
		}
		if offset+page >= answer.Total {
			return answer.Updated, nil
		}
	}
}
