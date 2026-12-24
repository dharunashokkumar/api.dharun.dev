package api

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/dharunashokkumar/api.dharun.dev/internal/words"
)

// The poster fonts hold only the glyphs that the number words need. For each of the two
// this records the letters the file has (its cmap) and the words that were drawn with it
// and compared, at five widths, with the whole Anek font (2026-12-24). The words matter
// beside the letters: a new one can need a joined form that was cut away although each of
// its letters is there.
var posterFonts = map[string]struct{ letters, words string }{
	"hi": { // poster-devanagari.woff2
		"\u0901\u0902\u0905\u0906\u0907\u0908\u0909\u090B\u090F\u0914\u0915\u0916\u0917\u091A\u091B\u091C\u091F\u0920\u0921\u0923\u0924\u0926\u0928\u092A\u092C\u092E\u092F\u0930\u0931\u0932\u0935\u0936\u0938\u0939\u093C\u093E\u093F\u0940\u0941\u0942\u0947\u0948\u094B\u094C\u094D\u0958\u095B\u095C",
		`
		अट्ठाईस अट्ठानवे अट्ठावन अट्ठासी अठहत्तर अठारह अड़तालीस अड़तीस अड़सठ अस्सी आठ इकतालीस इकतीस
		इकसठ इकहत्तर इक्कीस इक्यानवे इक्यावन इक्यासी उनचास उनतालीस उनतीस उनसठ उनहत्तर उनासी उन्नीस
		ऋण एक और करोड़ ग्यारह चार चालीस चौंतीस चौंसठ चौदह चौबीस चौरानवे चौरासी चौवन चौवालीस चौहत्तर
		छत्तीस छप्पन छब्बीस छह छियानवे छियालीस छियासठ छियासी छिहत्तर तिरानवे तिरासी तिरेपन तिरेसठ
		तिहत्तर तीन तीस तेईस तेरह तैंतालीस तैंतीस दशमलव दस दो नब्बे नवासी निन्यानवे नौ पंचानवे
		पंद्रह पचपन पचहत्तर पचास पचासी पच्चीस पाँच पैंतालीस पैंतीस पैंसठ पैसा पैसे बत्तीस बयालीस
		बयासी बहत्तर बाईस बानवे बारह बावन बासठ बीस मात्र रुपया रुपये लाख शून्य सड़सठ सतहत्तर सत्तर
		सत्ताईस सत्तानवे सत्तावन सत्तासी सत्रह साठ सात सैंतालीस सैंतीस सोलह सौ हज़ार`,
	},
	"ta": { // poster-tamil.woff2
		"\u0B85\u0B86\u0B87\u0B8E\u0B8F\u0B90\u0B92\u0B95\u0B9A\u0B9C\u0B9F\u0BA3\u0BA4\u0BA8\u0BA9\u0BAA\u0BAE\u0BAF\u0BB0\u0BB1\u0BB2\u0BB3\u0BB4\u0BB5\u0BBE\u0BBF\u0BC1\u0BC2\u0BC6\u0BC7\u0BC8\u0BCA\u0BCB\u0BCD",
		`
		அறுநூறு அறுநூற்று அறுபது அறுபத்து ஆயிரத்து ஆயிரம் ஆறாயிரத்து ஆறாயிரம் ஆறு இரண்டாயிரத்து
		இரண்டாயிரம் இரண்டு இருநூறு இருநூற்று இருபது இருபத்து எட்டாயிரத்து எட்டாயிரம் எட்டு எண்ணூறு
		எண்ணூற்று எண்பது எண்பத்து எழுநூறு எழுநூற்று எழுபது எழுபத்து ஏழாயிரத்து ஏழாயிரம் ஏழு ஐநூறு
		ஐநூற்று ஐந்து ஐம்பது ஐம்பத்து ஐயாயிரத்து ஐயாயிரம் ஒன்பதாயிரத்து ஒன்பதாயிரம் ஒன்பது ஒன்று ஒரு
		கழித்தல் கோடி கோடியே தொண்ணூறு தொண்ணூற்று தொள்ளாயிரத்து தொள்ளாயிரம் நானூறு நானூற்று
		நான்காயிரத்து நான்காயிரம் நான்கு நாற்பது நாற்பத்து நூறு நூற்று பதினான்கு பதினாறு பதினெட்டு
		பதினேழு பதினைந்து பதினொன்று பதின்மூன்று பத்தாயிரத்து பத்தாயிரம் பத்து பத்தொன்பது பன்னிரண்டு
		புள்ளி பூஜ்ஜியம் பைசா மட்டும் மற்றும் முந்நூறு முந்நூற்று முப்பது முப்பத்து மூன்று
		மூவாயிரத்து மூவாயிரம் ரூபாய் லட்சத்து லட்சம்`,
	},
}

// Words added to or changed in internal/words must be in the fonts that show them.
func TestPosterFontsHoldEveryNumberWord(t *testing.T) {
	for lang, font := range posterFonts {
		known := map[string]bool{}
		for _, word := range strings.Fields(font.words) {
			known[word] = false
		}
		check := func(text string, err error) {
			if err != nil {
				t.Fatal(err)
			}
			for _, word := range strings.Fields(text) {
				if seen, ok := known[word]; ok && seen {
					continue
				} else if !ok {
					t.Errorf("%s: the poster font was not cut for %q; cut it again (webfonts/SHA256SUMS), look at the word and add it here", lang, word)
				}
				known[word] = true
				for _, r := range word {
					if !strings.ContainsRune(font.letters, r) {
						t.Errorf("%s: %q needs %U, which the poster font does not have", lang, word, r)
					}
				}
			}
		}
		// Every count of every unit, alone and with more behind it, which changes the
		// form of the Tamil words.
		check(words.Number(lang, true, 1, "0123456789"))
		for _, unit := range []int64{1, 100, 1000, 100_000, 10_000_000} {
			for n := int64(0); n < 100; n++ {
				check(words.Number(lang, false, n*unit, ""))
				check(words.Number(lang, false, n*unit+1, ""))
				check(words.Currency(lang, n*unit, int(n)))
			}
		}
		check(words.Currency(lang, words.MaxValue, 99))
		check(words.Currency(lang, 1, 1))
		for word, seen := range known {
			if !seen {
				t.Errorf("%s: no number uses %q any more, or this test does not reach it", lang, word)
			}
		}
	}
}

// Everything on the home page can be read without its script.
func TestHomePageIsCompleteWithoutScript(t *testing.T) {
	raw := string(expectStatus(t, "/", http.StatusOK).body)
	page := html.UnescapeString(raw)
	want := []string{`src="/assets/home.js"`, `id="film"`, `src="` + filmPath + `"`, `href="/privacy"`, "{ data, meta }", "CORS",
		`value="25,00,000"`, "₹२५,००,०००", testOrigin + homeWordsPath(homeAmount, "ta") + "&utm_medium=home", "claude mcp add --transport http " + mcpName + " " + testOrigin + "/mcp"}
	for _, language := range homeLanguages {
		text, err := words.Currency(language.Lang, 2_500_000, 0)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, `lang="`+language.Lang+`">`+text+"<")
	}
	for _, group := range catalog {
		want = append(want, `href="/docs/`+group.ID+`">`+group.Title+"<", group.Tagline)
	}
	for _, g := range guides {
		want = append(want, `href="/guides/`+g.Slug+`">`+g.Title+"<")
	}
	for _, text := range want {
		if !strings.Contains(page, text) {
			t.Errorf("the home page lacks %q", text)
		}
	}
	if got := strings.Count(page, `<span class="num" lang=`); got != 9 || regexp.MustCompile(`data-s="\w+">₹<`).MatchString(page) {
		t.Errorf("the home page shows %d digit scripts, or an empty one", got)
	}
	if strings.Contains(page, "template error") {
		t.Error(page[strings.Index(page, "template error"):])
	}

	// The script looks sample answers up by the names the page carries.
	if name := `"pincode-post-offices-for-a-pincode"`; !strings.Contains(page, "data-sample="+name) || !strings.Contains(string(get(t, "/play/samples.json").body), name+":") {
		t.Error("the pincode sample has another name on the home page than in /play/samples.json")
	}
	expectStatus(t, "/assets/home.js", http.StatusOK)

	// Its styles are not sent with other pages.
	if strings.Contains(string(get(t, "/docs").body), ".h-poster") {
		t.Error("/docs carries the home page's styles")
	}
}
