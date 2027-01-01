package api

import "testing"

// Every API page has its own search text: a title short enough to be shown whole, and a
// description that says what the API answers. No two may be the same.
func TestSEOTexts(t *testing.T) {
	titles := map[string]string{}
	for id, text := range seoTexts {
		if _, ok := groupByID(id); !ok {
			t.Errorf("search text for unknown API %s", id)
		}
		if n := len(text.Description); n > 160 || n < 110 {
			t.Errorf("%s: description is %d characters, want 110 to 160", id, n)
		}
		if n := len(text.Title); n > 62 || n < 30 {
			t.Errorf("%s: title is %d characters, want 30 to 62", id, n)
		}
		if other, seen := titles[text.Title]; seen {
			t.Errorf("%s and %s have one title", id, other)
		}
		titles[text.Title] = id
	}
	for _, group := range listed {
		if _, ok := seoTexts[group.ID]; !ok {
			t.Errorf("%s has no search text in seo.go", group.ID)
		}
	}
}
