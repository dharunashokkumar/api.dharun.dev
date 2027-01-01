package api

import (
	"net/http"
	"testing"
)

func TestCompanyOfficialDetails(t *testing.T) {
	data := expectStatus(t, "/v1/companies/RELIANCE", http.StatusOK).data(t)
	// The fields that were there before stay as they were.
	if data["ticker"] != "RELIANCE" || data["isin"] != "INE002A01018" || data["logo"] == nil {
		t.Errorf("earlier fields changed: %v", data)
	}
	listing, _ := data["listing"].(map[string]any)
	if listing["listedOn"] != "1995-11-29" || listing["faceValue"] != 10.0 || listing["board"] != "main" || listing["asOf"] == nil {
		t.Errorf("listing: %v", listing)
	}
	registration, _ := data["registration"].(map[string]any)
	office, _ := registration["registeredOffice"].(map[string]any)
	if registration["cin"] != "L17110MH1973PLC019786" || registration["incorporatedOn"] != "1973-05-08" || registration["status"] != "Active" ||
		registration["paidUpCapital"] != 135325387220.0 || office["pincode"] != "400021" || office["state"] != "Maharashtra" {
		t.Errorf("registration: %v", registration)
	}
	// "M&M" is "Mahindra & Mahindra Limited" at NSE and "... AND ..." or "&" in the register.
	if data := expectStatus(t, "/v1/companies/M%26M", http.StatusOK).data(t); data["registration"] == nil {
		t.Error("M&M was not found in the register")
	}
	// Two active companies have this name; the CIN of the listed one starts with L.
	if found := testServer.registered("Zensar Technologies Ltd."); found == nil || found.CIN != "L72200PN1963PLC012621" {
		t.Errorf("Zensar: %+v", found)
	}
	// Two listed entries of one name cannot be told apart.
	if found := testServer.registered("Jamna Auto Industries Limited"); found != nil {
		t.Errorf("an ambiguous name gave %s", found.CIN)
	}
	// A bank set up by an Act has no entry in the register, and a BSE company none at NSE:
	// null, never a guess.
	if data := expectStatus(t, "/v1/companies/SBIN", http.StatusOK).data(t); data["registration"] != nil || data["listing"] == nil {
		t.Errorf("SBIN: %v", data["registration"])
	}
	if data := expectStatus(t, "/v1/companies/BSE:AAIL", http.StatusOK).data(t); data["listing"] != nil {
		t.Errorf("a BSE company has an NSE listing: %v", data["listing"])
	}
}
