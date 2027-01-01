package api

import "github.com/dharunashokkumar/api.dharun.dev/internal/dataset"

// What official sources publish about a listed company, added to the company answers: its
// listing on NSE (the listings dataset) and its entry in the company register (the
// company-register dataset). Each names its source and the date of our copy, and is null
// when the source has nothing on the company: nothing here is ever guessed.

type companyListing struct {
	Exchange    string   `json:"exchange"`
	Board       string   `json:"board"` // main or sme
	Series      *string  `json:"series"`
	ListedOn    *string  `json:"listedOn"`
	FaceValue   *float64 `json:"faceValue"`
	PaidUpValue *float64 `json:"paidUpValue"`
	MarketLot   *int     `json:"marketLot"`
	Source      string   `json:"source"`
	AsOf        string   `json:"asOf,omitempty"`

	name string // the company's full name as NSE writes it
}

type companyRegistration struct {
	CIN               string           `json:"cin"`
	Name              string           `json:"name"`
	Status            string           `json:"status"`
	Category          *string          `json:"category"`
	SubCategory       *string          `json:"subCategory"`
	IncorporatedOn    *string          `json:"incorporatedOn"`
	AuthorizedCapital *float64         `json:"authorizedCapital"`
	PaidUpCapital     *float64         `json:"paidUpCapital"`
	RegisteredOffice  registeredOffice `json:"registeredOffice"`
	Registrar         *string          `json:"registrar"`
	Activity          *string          `json:"activity"`
	Source            string           `json:"source"`
	AsOf              string           `json:"asOf,omitempty"`
}

type registeredOffice struct {
	Address *string `json:"address"`
	City    *string `json:"city"`
	State   *string `json:"state"`
	Pincode *string `json:"pincode"`
}

// asOf is the day our copy of a dataset was fetched.
func (s *Server) asOf(name string) string {
	if source, ok := s.sourceOf(name); ok && len(source.Retrieved) >= 10 {
		return source.Retrieved[:10]
	}
	return ""
}

// listingOf finds a company by its ISIN, or for an NSE company by its ticker: a split
// gives the share a new ISIN, which the two sources take up on different days. It is nil
// for a company NSE does not list, and when this server has no copy of the lists.
func (s *Server) listingOf(c *company) *companyListing {
	set := s.data("listings")
	if set == nil {
		return nil
	}
	const fields = `SELECT company, board, series, listed_on, face_value, paid_up_value, market_lot FROM listings `
	out := companyListing{Exchange: "NSE", Source: "National Stock Exchange of India", AsOf: s.asOf("listings")}
	into := []any{&out.name, &out.Board, &out.Series, &out.ListedOn, &out.FaceValue, &out.PaidUpValue, &out.MarketLot}
	if c.ISIN == "" || set.row(fields+`WHERE isin = ?`, c.ISIN).Scan(into...) != nil {
		if c.Exchange != "NSE" || !c.Listed || set.row(fields+`WHERE symbol = ?`, c.Ticker).Scan(into...) != nil {
			return nil
		}
	}
	return &out
}

// registrationOf finds a company in the register by name: NSE's spelling of it first,
// which is the full legal name, then ours. Of companies that share a name, an active one
// comes before one in insolvency, then one whose CIN starts with L, which marks a listed
// company; when that does not settle it the name is left alone.
func (s *Server) registrationOf(c *company, listing *companyListing) *companyRegistration {
	if s.data("company-register") == nil {
		return nil
	}
	if listing != nil {
		if found := s.registered(listing.name); found != nil {
			return found
		}
	}
	return s.registered(c.Company)
}

func (s *Server) registered(name string) *companyRegistration {
	set, key := s.data("company-register"), dataset.CompanyKey(name)
	if set == nil || key == "" {
		return nil
	}
	rows, err := set.rows(`SELECT cin, name, status, category, sub_category, incorporated_on, authorized_capital, paid_up_capital,
  address, city, state, pincode, roc, activity, 2 * (status <> 'Active') + (substr(cin, 1, 1) <> 'L') AS rank
  FROM companies WHERE name_key = ? ORDER BY rank LIMIT 2`, key)
	if err != nil {
		logError("reading the company register", err)
		return nil
	}
	defer rows.Close()
	var found []companyRegistration
	var ranks [2]int
	for rows.Next() {
		r := companyRegistration{Source: "Ministry of Corporate Affairs, via data.gov.in", AsOf: s.asOf("company-register")}
		if err := rows.Scan(&r.CIN, &r.Name, &r.Status, &r.Category, &r.SubCategory, &r.IncorporatedOn, &r.AuthorizedCapital, &r.PaidUpCapital,
			&r.RegisteredOffice.Address, &r.RegisteredOffice.City, &r.RegisteredOffice.State, &r.RegisteredOffice.Pincode, &r.Registrar, &r.Activity, &ranks[len(found)]); err != nil {
			logError("reading the company register", err)
			return nil
		}
		found = append(found, r)
	}
	if rows.Err() != nil || len(found) == 0 || len(found) == 2 && ranks[0] == ranks[1] {
		return nil
	}
	return &found[0]
}
