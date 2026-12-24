package api

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The name on the field is fitted on the server: every line has to fit the page's width
// at the size and letter width chosen, on a phone too, and wide screens get two lines at
// most.
func TestTitlesFit(t *testing.T) {
	names := []string{"API reference", "OCR", "An unusually long name for an API of this kind"}
	for _, group := range catalog {
		names = append(names, group.Title)
	}
	for _, name := range names {
		for _, c := range []struct {
			widest float64
			fewest []float64
		}{{10.4, []float64{4.7, 7.4}}, {5.4, []float64{2.4, 3.3, 4.2}}} {
			layout := fitTitle(name, c.widest, c.fewest)
			if strings.Join(layout.Lines, " ") != name || len(layout.Lines) > len(c.fewest) {
				t.Errorf("%s became %q", name, layout.Lines)
			}
			if layout.Stretch < 75 || layout.Stretch > 125 || widestLine(layout.Lines, layout.Stretch) > layout.Ems+0.001 {
				t.Errorf("%s: %q at %d%% is %.2f ems, more than %.2f", name, layout.Lines, layout.Stretch, widestLine(layout.Lines, layout.Stretch), layout.Ems)
			}
		}
	}
	if style := string(layTitle("Pincodes").Style); !strings.HasPrefix(style, "--w:4.705;--s:114%;--l:1;--t:0.0;") {
		t.Errorf("Pincodes style %s", style)
	}
}

var tagPattern = regexp.MustCompile(`<[^>]*>`)

func TestEveryAPIPage(t *testing.T) {
	directory := string(get(t, "/docs").body)
	for _, category := range siteCategories {
		if !strings.Contains(directory, `<section class="dircat" id="`+category.ID+`"`) {
			t.Errorf("/docs has no section %s", category.ID)
		}
	}
	for _, group := range catalog {
		got := request(t, http.MethodGet, "/docs/"+group.ID, "", "Accept", "text/html")
		page := string(got.body)
		if got.status != http.StatusOK || strings.Contains(page, "template error") {
			t.Fatalf("/docs/%s = %d: %s", group.ID, got.status, clip(page, 200))
		}
		_, rest, _ := strings.Cut(page, "<h1>")
		heading, _, _ := strings.Cut(rest, "</h1>")
		if text := html.UnescapeString(tagPattern.ReplaceAllString(heading, "")); text != group.Title+" API" {
			t.Errorf("/docs/%s: h1 reads %q", group.ID, text)
		}
		if n := strings.Count(page, `aria-current="page">`+html.EscapeString(group.Title)+"</a>"); n != 1 {
			t.Errorf("/docs/%s is marked %d times in the list of APIs", group.ID, n)
		}
		if n := strings.Count(page, `class="send-form"`); n != len(group.Endpoints) {
			t.Errorf("/docs/%s has %d forms for %d endpoints", group.ID, n, len(group.Endpoints))
		}
		for _, e := range group.Endpoints {
			if !strings.Contains(page, `id="`+e.Anchor()+`"`) || !strings.Contains(directory, `/docs/`+group.ID+`#`+e.Anchor()+`"`) {
				t.Errorf("%s: no anchor %s on its page, or no link to it", e.Path, e.Anchor())
			}
		}
	}
}

// The address a form starts with has to be the documented example, with nothing lost:
// every value the example carries has a field.
func TestFormsHoldTheWholeExample(t *testing.T) {
	for _, group := range catalog {
		for _, e := range group.Endpoints {
			form := testServer.tryForm(group, e)
			fields := map[string]bool{}
			for _, row := range form.Rows {
				fields[row.Name] = true
				if row.Control == "select" && row.Value != "" && !strings.Contains(strings.Join(row.Choices, "|"), row.Value) {
					t.Errorf("%s: %s is not a choice of %s", e.Path, row.Value, row.Name)
				}
			}
			values, _ := exampleValues(e)
			for name := range values {
				if !fields[name] {
					t.Errorf("%s: no field for %s", e.Path, name)
				}
			}
			for _, part := range strings.Split(e.Path, "/") {
				if strings.HasPrefix(part, "{") && !fields[strings.TrimPrefix(strings.Split(part, "}")[0], "{")] {
					t.Errorf("%s: no field for %s", e.Path, part)
				}
			}
			if strings.Contains(form.Spec, `"params":null`) {
				t.Errorf("%s: the scripts need a list of parameters, even an empty one", e.Path)
			}
		}
	}
}

func TestKeyEndpointsSaySo(t *testing.T) {
	for _, path := range []string{"/docs/ocr", "/docs/llm", "/docs/translate", "/docs/speech"} {
		page := html.UnescapeString(string(get(t, path).body))
		if !strings.Contains(page, `Needs a <a href="/signup">free API key</a>`) || strings.Contains(page, "will need") {
			t.Errorf("%s does not say plainly that it needs a key", path)
		}
		if !strings.Contains(page, `-H "X-API-Key: YOUR_KEY"`) {
			t.Errorf("%s: the curl sample sends no key", path)
		}
	}
	for _, group := range catalog {
		for _, d := range staticDocGroup(testOrigin, group, "docs").Endpoints {
			for _, sample := range d.Samples {
				if d.Key != strings.Contains(sample.Code, "X-API-Key") {
					t.Errorf("%s, %s: key %v, but the code is\n%s", d.Path, sample.Lang, d.Key, sample.Code)
				}
			}
		}
	}
}
