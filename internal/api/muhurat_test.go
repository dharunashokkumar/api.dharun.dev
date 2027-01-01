package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func init() {
	mcpTestCalls["get_muhurat"] = `{"date":"2026-10-13","pincode":"600001"}`
}

func TestMuhurat(t *testing.T) {
	data := expectStatus(t, "/v1/muhurat/2026-10-13?pincode=600001", http.StatusOK).data(t)
	if data["place"].(map[string]any)["pincode"] != "600001" || data["date"] != "2026-10-13" {
		t.Errorf("place and date: %v %v", data["place"], data["date"])
	}
	parts := data["choghadiya"].(map[string]any)
	if first := parts["day"].([]any)[0].(map[string]any); first["name"] != "Rog" || first["quality"] != "bad" || first["lord"] != "Mars" || first["start"] != data["sunrise"] {
		t.Errorf("a Tuesday's first choghadiya: %v", first)
	}
	if night := parts["night"].([]any); len(night) != 8 || night[7].(map[string]any)["end"] != data["nextSunrise"] {
		t.Errorf("night choghadiya: %v", night)
	}
	if hours := data["hora"].([]any); len(hours) != 24 {
		t.Errorf("%d horas", len(hours))
	}
	if avoid := data["inauspicious"].(map[string]any); len(avoid["durMuhurtam"].([]any)) != 2 {
		t.Errorf("a Tuesday has two dur muhurtams: %v", avoid)
	}
	// A Wednesday has no Abhijit, and says so with null.
	wednesday := expectStatus(t, "/v1/muhurat/2026-01-14", http.StatusOK).data(t)
	if value, given := wednesday["auspicious"].(map[string]any)["abhijitMuhurta"]; !given || value != nil {
		t.Errorf("Abhijit on a Wednesday: %v", value)
	}
	if list, ok := wednesday["inauspicious"].(map[string]any)["varjyam"].([]any); !ok || len(list) != 0 {
		t.Errorf("a day without a varjyam gives an empty list: %v", wednesday["inauspicious"])
	}
	expectStatus(t, "/v1/muhurat/today", http.StatusOK)
	for _, bad := range []string{
		"/v1/muhurat/2026-10", "/v1/muhurat/2026-13-01", "/v1/muhurat/1899-12-31", "/v1/muhurat/2101-01-01",
		"/v1/muhurat/2026-10-13?lat=80&lng=10", "/v1/muhurat/2026-10-13?tz=Mars/Base",
	} {
		expectStatus(t, bad, http.StatusBadRequest)
	}
	expectStatus(t, "/v1/muhurat/2026-06-21?lat=66&lng=25&tz=Europe/Helsinki", http.StatusUnprocessableEntity)
}

func TestPanchangMonth(t *testing.T) {
	month := expectStatus(t, "/v1/panchang/2046-11?pincode=600001", http.StatusOK).data(t)
	days := month["days"].([]any)
	if month["month"] != "2046-11" || len(days) != 30 || len(month) != 3 {
		t.Fatalf("month %v with %d days and %d fields", month["month"], len(days), len(month))
	}
	// Each day, and the place, are what a request for that day answers.
	for i, got := range days {
		date := "2046-11-" + strconv.Itoa(100 + i + 1)[1:]
		alone := expectStatus(t, "/v1/panchang/"+date+"?pincode=600001", http.StatusOK).data(t)
		if !reflect.DeepEqual(alone["place"], month["place"]) {
			t.Errorf("%s: place %v, in the month %v", date, alone["place"], month["place"])
		}
		delete(alone, "place")
		if !reflect.DeepEqual(got, any(alone)) {
			t.Errorf("%s in the month is\n%v\nbut alone\n%v", date, got, alone)
		}
	}
	if days := expectStatus(t, "/v1/panchang/2100-12", http.StatusOK).data(t)["days"].([]any); len(days) != 31 {
		t.Errorf("December 2100 has %d days", len(days))
	}
	expectStatus(t, "/v1/panchang/1900-01", http.StatusOK)
	for _, bad := range []string{
		"2046-13", "2046-00", "1899-12", "2101-01", "2046-1", "2046", "2046-11-", "-2046-11", "2046-11-31", "2046-11?lat=80&lng=10",
	} {
		expectStatus(t, "/v1/panchang/"+bad, http.StatusBadRequest)
	}
	refused := expectStatus(t, "/v1/panchang/2026-06?lat=66&lng=25&tz=Europe/Helsinki", http.StatusUnprocessableEntity)
	if !strings.Contains(string(refused.body), "no_sunrise") || !strings.Contains(string(refused.body), "2026-06-") {
		t.Errorf("a month with days without sunrise: %s", refused.body)
	}
}

// A month counts as 100 and a wrong one as 10, as the documentation says.
func TestPanchangMonthCost(t *testing.T) {
	server := newTestServer(Config{Version: "t", RateLimitPerMinute: 115})
	defer server.Close()
	ask := func(path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		return recorder
	}
	for _, c := range []struct {
		path   string
		status int
	}{
		{"/v1/panchang/2046-13", http.StatusBadRequest}, {"/v1/panchang/2046-11", http.StatusOK}, {"/v1/muhurat/2046-11-01", http.StatusOK},
		{"/v1/panchang/2046-12", http.StatusTooManyRequests},
	} {
		if got := ask(c.path); got.Code != c.status {
			t.Errorf("%s = %d, want %d: %s", c.path, got.Code, c.status, clip(got.Body.String(), 200))
		}
	}
	small := newTestServer(Config{Version: "t", RateLimitPerMinute: 50})
	defer small.Close()
	server = small
	if got := ask("/v1/panchang/2046-11"); got.Code != http.StatusTooManyRequests || !strings.Contains(got.Body.String(), "a month of panchang counts as 100") {
		t.Errorf("a month over the limit = %d %s", got.Code, got.Body)
	}
}

// The OpenAPI document describes both answers of the panchang.
func TestPanchangSchema(t *testing.T) {
	recorder := expectStatus(t, "/openapi.json", http.StatusOK)
	var document struct {
		Paths map[string]struct {
			Get struct {
				Responses map[string]struct {
					Content map[string]struct {
						Schema struct {
							AllOf []struct {
								Properties struct {
									Data struct {
										Properties map[string]struct {
											Type  string
											Items struct{ Properties map[string]any }
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(recorder.body, &document); err != nil {
		t.Fatal(err)
	}
	data := document.Paths["/v1/panchang/{date}"].Get.Responses["200"].Content["application/json"].Schema.AllOf[1].Properties.Data.Properties
	days := data["days"].Items.Properties
	if data["sunrise"].Type != "string" || data["month"].Type != "string" || data["days"].Type != "array" || days["sunrise"] == nil || days["place"] != nil {
		t.Errorf("panchang schema: %v", data)
	}
}
