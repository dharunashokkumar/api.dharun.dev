package api

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/dharunashokkumar/api.dharun.dev/internal/traffic"
)

// The home page: its template, the styles only it uses (loaded on / alone) and what it
// shows. The page is a poster of one rupee amount in words, made by this API: home.js
// asks for the amount a visitor types and sets the words to fill the field. Everything
// that can be read is in the HTML already, with real answers for the starting amount.

// homeAmount is the amount on the poster when the page opens.
const homeAmount = "2500000"

// homeTry are the amounts offered under the field.
var homeTry = []string{"1", "99,999", "1,25,000.50", "48,00,00,000"}

// homeLanguages are the languages of /v1/words in the order they are first shown: the
// poster, then the two stripes. home.js knows the field of each language too.
var homeLanguages = []struct{ Lang, Name, Field string }{
	{"ta", "Tamil", "f-pink"}, {"en", "English", "f-ink"}, {"hi", "Hindi", "f-citron"},
}

// homeScripts are the nine digit scripts of /v1/format/number, each with its own name.
var homeScripts = []struct{ Script, Name, Own, Lang string }{
	{"taml", "Tamil", "தமிழ்", "ta"},
	{"deva", "Devanagari", "देवनागरी", "hi"},
	{"telu", "Telugu", "తెలుగు", "te"},
	{"knda", "Kannada", "ಕನ್ನಡ", "kn"},
	{"mlym", "Malayalam", "മലയാളം", "ml"},
	{"beng", "Bengali", "বাংলা", "bn"},
	{"gujr", "Gujarati", "ગુજરાતી", "gu"},
	{"guru", "Gurmukhi", "ਗੁਰਮੁਖੀ", "pa"},
	{"orya", "Odia", "ଓଡ଼ିଆ", "or"},
}

type homeWords struct{ Lang, Name, Field, Text string }

type homeDigits struct{ Script, Name, Own, Lang, Text string }

// homeAPI is one line of the API list. URL is empty when a plain link cannot make the
// call: it needs a POST or a key. Sample is the name of the documented answer in
// /play/samples.json, empty when there is none to show.
type homeAPI struct{ ID, Title, Tagline, Call, URL, Sample string }

type homeCategory struct {
	Title string
	APIs  []homeAPI
}

func homeWordsPath(number, lang string) string {
	return "/v1/words/" + number + "?style=currency&lang=" + lang
}

// homeData is what the template shows. The answers come from the router, like the
// samples in the documentation, so the page cannot say anything the API does not.
func (s *Server) homeData(origin string) map[string]any {
	host := strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
	ask := func(path string, into any) string {
		found := s.sample(host, endpoint{Example: path})
		if found == nil {
			return ""
		}
		json.Unmarshal([]byte(found.JSON), into)
		return found.JSON
	}

	var spoken []homeWords
	var before, mark, after string
	answers := map[string]string{} // what home.js shows when a stripe is chosen
	for i, l := range homeLanguages {
		var answer struct{ Data struct{ Words string } }
		shown := ask(homeWordsPath(homeAmount, l.Lang), &answer)
		answers[l.Lang] = shown
		spoken = append(spoken, homeWords{l.Lang, l.Name, l.Field, answer.Data.Words})
		if i == 0 {
			mark = scalarJSON(answer.Data.Words)
			before, after, _ = strings.Cut(shown, mark)
		}
	}

	var formatted struct {
		Data struct {
			Indian  string
			Scripts map[string]string
		}
	}
	digitsPath := "/v1/format/number/" + homeAmount
	ask(digitsPath, &formatted)
	var digits []homeDigits
	for _, script := range homeScripts {
		digits = append(digits, homeDigits{script.Script, script.Name, script.Own, script.Lang, formatted.Data.Scripts[script.Script]})
	}

	var try []map[string]string
	for _, amount := range homeTry {
		number := strings.ReplaceAll(amount, ",", "")
		try = append(try, map[string]string{"Text": amount, "URL": traffic.Tag(homeWordsPath(number, homeLanguages[0].Lang), "home")})
	}

	return map[string]any{
		"Count":      len(listed),
		"Categories": homeList(origin),
		"Amount":     formatted.Data.Indian,
		"Try":        try,
		"Words":      spoken,
		"Request":    traffic.Tag(origin+homeWordsPath(homeAmount, homeLanguages[0].Lang), "home"),
		"Before":     before,
		"Mark":       mark,
		"After":      after,
		"Answers":    pageData(answers),
		"Digits":     digits,
		"DigitsPath": digitsPath,
		"DigitsURL":  traffic.Tag(digitsPath, "home"),
		"Limit":      s.cfg.RateLimitPerMinute,
		"KeyLimit":   s.cfg.KeyRateLimitPerMinute,
		"Tools":      len(offeredTools()),
		"Guides":     guides,
		"FAQs":       s.faqs(),
		"Repo":       repoSlug,
	}
}

// homeList is every API with the call its first endpoint documents.
func homeList(origin string) []homeCategory {
	var list []homeCategory
	for _, category := range categorised() {
		view := homeCategory{Title: category.Title}
		for _, group := range category.Groups {
			first := group.Endpoints[0]
			api := homeAPI{ID: group.ID, Title: group.Title, Tagline: group.Tagline, Call: first.Method() + " " + readable(first.Example)}
			if first.Method() == "GET" && !first.Key {
				api.URL = traffic.Tag(origin+first.Example, "home")
			}
			if !first.Image && !first.Live && first.Output == "" {
				api.Sample = specOf(group, first, 0).ID
			}
			view.APIs = append(view.APIs, api)
		}
		list = append(list, view)
	}
	return list
}

// readable undoes the escaping of an example address, for showing it: %E0%AE%85 is no
// use to a reader. Line breaks inside a value become spaces.
func readable(address string) string {
	if plain, err := url.QueryUnescape(address); err == nil {
		address = plain
	}
	return strings.Join(strings.Fields(address), " ")
}

const cssHome = `
/* poster: the amount field, then the words set to fill what is left of the screen.
   The navigation above is on the same field; the two stripes below are 88 px each. */
.h-poster { display: flex; flex-direction: column; min-height: max(560px, calc(100svh - 240px)); margin-top: -1px; }
.h-top { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 20px 40px; align-items: start; padding: 10px var(--gutter) 18px; }
.h-top h1 { font-size: clamp(30px, 3.3vw, 50px); line-height: 1; }
.h-top .lead { margin-top: 12px; font-size: clamp(17px, 1.35vw, 20px); max-width: 34em; }
.h-amount label { display: block; font-weight: 600; font-size: 17px; }
.h-box { cursor: text; display: flex; align-items: baseline; min-height: calc(1.18em + 4px); border-bottom: 4px solid currentColor; font-weight: 800; font-stretch: 88%; font-size: clamp(44px, 4.6vw, 68px); line-height: 1; }
.h-box:focus-within { min-height: calc(1.18em + 8px); border-bottom-width: 8px; margin-bottom: -4px; }
.h-box span { padding-right: 0.08em; }
.h-box input { flex: 1; min-width: 0; height: 1.18em; margin: 0; padding: 0.08em 0 0; border: 0; outline: 0; background: none; font: inherit; line-height: 1; letter-spacing: -0.01em; }
.h-try { display: flex; flex-wrap: wrap; align-items: center; gap: 0 20px; margin-top: 4px; font-size: 16px; }
.h-try a { display: inline-flex; align-items: center; min-height: 44px; margin: 0 -8px; padding: 0 8px; font-weight: 600; text-underline-offset: 0.2em; }
.h-say { min-height: 1.4em; font-size: 16px; line-height: 1.4; font-weight: 600; }

/* The words. Without the script they wrap at one size; with it they are placed line by
   line, and the box then takes no height of its own, so that nothing below it moves. */
.h-words { flex: 1; position: relative; min-height: 300px; margin: 0 var(--gutter) 16px; font-weight: 800; font-size: clamp(56px, 11.2vw, 190px); line-height: 1.24; text-wrap: balance; }
.js .h-words { contain: size layout; }
.h-words .ln { position: absolute; left: 0; height: 0; line-height: 0; white-space: nowrap; text-wrap: nowrap; }
.h-words[lang=ta], .h-stripe [lang=ta] { font-family: "Poster Taml", "Anek Latin", sans-serif; }
.h-words[lang=hi], .h-stripe [lang=hi] { font-family: "Poster Deva", "Anek Latin", sans-serif; }
.h-stripe { display: flex; align-items: center; gap: 6px 24px; width: 100%; min-height: 88px; padding: 8px var(--gutter); border: 0; overflow: hidden; text-align: left; cursor: pointer; }
.h-stripe .t { flex: 1; min-width: 0; font-weight: 800; font-size: 54px; font-stretch: 100%; line-height: 1.3; }
.js .h-stripe .t { white-space: nowrap; }
.js .h-stripe .t.wrap { white-space: normal; font-size: 22px !important; font-stretch: 80% !important; }
.h-stripe .n { flex: none; font-size: 16px; font-weight: 600; text-decoration: underline; text-underline-offset: 0.2em; }
.h-stripe:hover .n { text-decoration-thickness: 3px; }
.h-stripe:disabled { cursor: default; opacity: 1; }
.h-stripe:focus-visible { outline-offset: -6px; }
/* Hidden until the script has set them, and shown anyway if it never comes. */
.js .wait .h-words, .js .wait .h-stripe .t { visibility: hidden; animation: h-show 0s 3s forwards; }
@keyframes h-show { to { visibility: visible; } }
html:not(.js) .h-try, html:not(.js) .h-stripe .n, html:not(.js) .h-copy, html:not(.js) .h-finder, html:not(.js) .h-list details { display: none; }
::view-transition-group(*) { animation-duration: 0.32s; animation-timing-function: var(--ease-out); }

.h-sec { padding: var(--section-gap) var(--gutter) 0; }
.h-sec > h2 + p { margin-top: 12px; max-width: 38em; }
.h-split { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 20px 56px; }
.h-copy { flex: none; min-height: 44px; padding: 0 14px; border: 2px solid currentColor; background: none; font: 600 16px/1 var(--font-text); cursor: pointer; }
.h-copy:hover { background: var(--color-ink); color: #fff; }

/* the request and its answer */
.h-call { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); gap: 28px 56px; padding: 44px var(--gutter) 0; }
.h-call h2 { margin-bottom: 10px; font-size: 20px; font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.5; }
.h-call p { max-width: 34em; margin-top: 12px; color: var(--color-soft); }
.h-req { display: flex; gap: 12px; align-items: flex-start; }
.h-req code { flex: 1; min-width: 0; padding-top: 8px; font-size: 17px; line-height: 1.55; }
.h-json { min-height: 16.5em; padding: 0; background: none; font-size: 16px; line-height: 1.65; white-space: pre-wrap; overflow-wrap: anywhere; }
.h-json b { background: var(--color-pink); }
.l-hi .h-json b { background: var(--color-citron); } .l-en .h-json b { background: var(--color-ink); color: var(--color-citron); }

/* Digits: --fit is the size at which the longest of the nine fills one pixel of width,
   so one rule sizes them for every page width. */
.h-digits { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 30px 48px; margin: 34px 0 0; padding: 0; list-style: none; overflow-x: clip; }
.h-digits li { min-width: 0; container-type: inline-size; }
.h-digits .num { display: block; font-family: "Digits", "Anek Latin", sans-serif; font-weight: 700; font-size: clamp(13px, calc(100cqw * var(--fit, 0.162)), 84px); line-height: 1.35; white-space: nowrap; }
.h-digits .who { display: block; font-size: 17px; color: var(--color-soft); }
.h-digits .who span { margin-right: 8px; font-family: "Digits", sans-serif; font-weight: 700; font-size: 18px; color: var(--color-ink); }

/* The list. Names run on in lines; Details shows what each one does. The markup is the
   same, and without the script it stays in Details, where everything can be read. */
.h-finder { position: sticky; top: 0; z-index: var(--z-sticky); display: grid; grid-template-columns: minmax(240px, 340px) minmax(0, 1fr) auto; gap: 6px 32px; align-items: center; margin: 26px calc(var(--gutter) * -1) 0; padding: 10px var(--gutter); border-bottom: 2px solid var(--color-ink); background: var(--color-paper); }
.h-finder input { width: 100%; height: 48px; padding: 0 14px; border: 2px solid var(--color-ink); background: #fff; font-size: 18px; font-weight: 600; }
.h-finder input:focus { outline: 3px solid var(--color-ink); outline-offset: 0; }
.h-finder input::placeholder { color: var(--color-soft); font-weight: 400; opacity: 1; }
.h-cap { display: flex; flex-direction: column; justify-content: center; min-width: 0; min-height: 2.7em; font-size: 17px; line-height: 1.3; }
.h-cap > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.h-cap b { margin-right: 0.5em; }
.h-cap code { font-size: 14.5px; color: var(--color-soft); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.h-view { display: flex; }
.h-view button { min-height: 48px; padding: 0 16px; border: 2px solid var(--color-ink); background: none; font-weight: 600; font-size: 16px; cursor: pointer; }
.h-view button + button { border-left: 0; }
.h-view button:hover { text-decoration: underline; text-underline-offset: 0.2em; }
.h-view button[aria-pressed=true] { background: var(--color-ink); color: #fff; }
.h-cat { display: grid; grid-template-columns: minmax(0, 250px) minmax(0, 1fr); gap: 6px 40px; padding: 26px 0 30px; border-bottom: 1px solid var(--color-rule); }
.h-cat:last-of-type { border-bottom: 0; }
.h-cat h3 { padding-top: 12px; font-size: 19px; }
.h-cat h3 span { font-weight: 400; color: var(--color-soft); }
.h-cat ul { margin: 0; padding: 0; list-style: none; }
.h-cat li { display: grid; grid-template-columns: minmax(0, 15em) minmax(0, 1fr); gap: 0 28px; align-items: start; padding: 10px 0; border-top: 1px solid var(--color-rule); }
.h-cat li:first-child { border-top: 0; }
.h-cat .name { display: inline-flex; align-items: center; justify-self: start; min-height: 44px; font-weight: 700; font-stretch: 88%; font-size: 22px; line-height: 1.2; }
.h-cat .what { min-width: 0; padding-top: 9px; }
.h-cat .path { display: block; margin-top: 2px; font: 400 14.5px/1.5 var(--font-code); color: var(--color-soft); overflow-wrap: anywhere; }
.h-cat summary { display: inline-flex; align-items: center; min-height: 44px; font-weight: 600; font-size: 16px; text-decoration: underline; text-underline-offset: 0.2em; cursor: pointer; list-style: none; }
.h-cat summary::-webkit-details-marker { display: none; }
.h-cat summary:hover { text-decoration-thickness: 3px; }
.h-cat pre { max-height: 360px; margin-bottom: 8px; font-size: 14.5px; white-space: pre-wrap; overflow-wrap: anywhere; }
.js .h-list:not(.rows) ul { display: flex; flex-wrap: wrap; gap: 0 0.16em; font-weight: 700; font-stretch: 84%; font-size: clamp(25px, 2.75vw, 40px); line-height: 1.1; letter-spacing: -0.012em; }
.js .h-list:not(.rows) li { display: flex; gap: 0; align-items: center; max-width: 100%; padding: 0; border: 0; }
.js .h-list:not(.rows) li:not(:last-child)::after { content: "/"; padding: 0 0.02em; font-weight: 400; color: #7E9A96; }
.js .h-list:not(.rows) .what { display: none; }
.js .h-list:not(.rows) .name { display: flex; padding: 0.13em 0.1em 0.07em; font: inherit; font-stretch: inherit; text-decoration: none; }
.js .h-list:not(.rows) .name:hover, .js .h-list:not(.rows) .name:focus-visible { background: var(--color-citron); outline-offset: -3px; }
.h-none { padding: 34px 0; font-size: 20px; }

.h-film video { width: 100%; border: 2px solid var(--color-ink); background: var(--color-ink); }
.h-film video:focus-visible { outline-color: var(--color-ink); }
.h-facts p { max-width: 40em; } .h-facts p + p { margin-top: 14px; }

/* AI, on ink, with the first letter of the Tamil alphabet */
.h-ai { position: relative; display: grid; grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); margin-top: clamp(64px, 8vw, 120px); padding: clamp(48px, 6vw, 84px) var(--gutter); overflow: hidden; }
.h-ai .big { position: absolute; right: -9vw; top: 50%; font: 800 clamp(300px, 46vw, 720px)/0 "Poster Taml"; font-stretch: 100%; pointer-events: none; user-select: none; }
.h-ai > div { position: relative; z-index: 1; }
.h-ai p { max-width: 32em; margin-top: 14px; color: #fff; }
.h-ai h3 { margin: 28px 0 4px; font-size: 18px; }
.h-cmd { display: flex; gap: 16px; align-items: center; max-width: 760px; padding: 10px 0; border-top: 1px solid currentColor; border-bottom: 1px solid currentColor; background: var(--color-ink); }
.h-cmd code { flex: 1; min-width: 0; font-size: 17px; line-height: 1.5; color: #fff; }
.h-ai .h-copy:hover { background: var(--color-citron); color: var(--color-ink); }

.h-guides { columns: 2; column-gap: 56px; margin: 22px 0 0; padding: 0; list-style: none; }
.h-guides li { break-inside: avoid; }
.h-guides a { display: flex; align-items: center; min-height: 52px; padding: 8px 0; border-bottom: 1px solid var(--color-rule); font-size: 20px; line-height: 1.25; font-weight: 600; text-decoration: none; }
.h-guides a:hover { text-decoration: underline; text-decoration-thickness: 3px; }

@media (max-width: 62.5rem) {
  .h-call { grid-template-columns: minmax(0, 1fr); } .h-ai .big { right: -24vw; }
  .h-digits { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .h-finder { grid-template-columns: minmax(0, 1fr) auto; } .h-cap { display: none; }
  .h-cat { grid-template-columns: minmax(0, 1fr); } .h-cat h3 { padding: 0; }
}
@media (max-width: 43.75rem) {
  .h-poster { min-height: max(536px, calc(100svh - 188px)); }
  .h-top { grid-template-columns: minmax(0, 1fr); gap: 12px; padding: 2px var(--gutter) 8px; }
  .h-top .lead { margin-top: 8px; }
  .h-try span { display: none; }
  .h-words { min-height: 230px; margin-bottom: 12px; font-size: clamp(40px, 16.4vw, 110px); }
  .h-stripe { justify-content: space-between; gap: 14px; min-height: 62px; padding: 6px var(--gutter); }
  .h-stripe .t { font-size: 24px; font-stretch: 80%; } .js .h-stripe .t.wrap { font-size: 18px !important; line-height: 1.25; }
  .h-split, .h-ai { grid-template-columns: minmax(0, 1fr); }
  .h-digits { grid-template-columns: minmax(0, 1fr); gap: 6px; margin-top: 20px; }
  .h-digits li { display: flex; align-items: center; justify-content: space-between; gap: 14px; border-bottom: 1px solid var(--color-rule); }
  .h-digits .num { order: 2; font-size: clamp(13px, calc((100cqw - 104px) * var(--fit, 0.162)), 38px); }
  .h-digits .who span { display: block; margin: 0; }
  .h-digits.long li { display: block; padding: 6px 0; } .h-digits.long .who span { display: inline; margin-right: 8px; }
  .h-digits.long .num { font-size: clamp(13px, calc(100cqw * var(--fit)), 38px); }
  .h-finder { gap: 8px 10px; } .h-view button { padding: 0 11px; }
  .h-cat li { grid-template-columns: minmax(0, 1fr); } .h-cat .what { padding-top: 0; }
  .h-guides { columns: 1; }
  .h-ai { padding-bottom: 0; }
  .h-ai .big { position: relative; order: 2; right: auto; top: auto; height: 250px; margin: 34px 0 0 -10px; padding-top: 200px; font-size: 430px; white-space: nowrap; }
  .h-cmd { align-items: flex-start; } .h-cmd code { padding-top: 8px; font-size: 16px; }
}
`

const htmlHome = `
{{define "home"}}{{template "top" .}}{{$origin := .Origin}}{{with .Body}}
<script src="/assets/home.js" defer></script>
<div class="wait" id="show">
<div class="h-poster f-pink field-bg" id="poster">
<div class="h-top">
<div>
<h1>{{.Count}} free APIs for Indian data and languages</h1>
<p class="lead">Pincodes, IFSC, GSTIN, holidays, OCR, translation. Most need no key. This one writes a rupee amount in words.</p>
</div>
<form class="h-amount" id="amount" autocomplete="off">
<label for="n">Type an amount in rupees</label>
<div class="h-box"><span aria-hidden="true">₹</span><input id="n" inputmode="decimal" value="{{.Amount}}" maxlength="40" spellcheck="false" aria-describedby="say"></div>
<div class="h-try"><span>Or try</span>{{range .Try}}<a href="{{.URL}}" data-n="{{.Text}}" rel="nofollow">{{.Text}}</a>{{end}}</div>
<p class="h-say" id="say" role="status"><noscript>Typing here needs JavaScript. The request below works without it.</noscript></p>
<p class="visually-hidden" id="heard" role="status"></p>
</form>
</div>
{{with index .Words 0}}<p class="h-words" id="words" lang="{{.Lang}}">{{.Text}}</p>{{end}}
</div>
<div id="stripes" role="group" aria-label="The same amount in the other languages">{{range $i, $w := .Words}}{{if $i}}<button type="button" class="h-stripe {{.Field}} field-bg" data-l="{{.Lang}}" disabled><span class="t" lang="{{.Lang}}">{{.Text}}</span><span class="n">Show {{.Name}}</span></button>{{end}}{{end}}</div>
</div>

<section class="h-call" aria-label="The request and its answer">
<div>
<h2>The request</h2>
<div class="h-req"><code id="req">curl "{{.Request}}"</code><button class="h-copy" type="button" data-copy="#req">Copy</button></div>
<p>Call it from your server or straight from a browser: CORS is open, and this one needs no key and no sign-up. Each address gets {{.Limit}} units a minute, {{.KeyLimit}} with a <a href="/keys">free key</a>. This call costs one unit.</p>
</div>
<div>
<h2>The answer</h2>
<pre class="h-json" id="json" tabindex="0" aria-label="JSON answer">{{.Before}}<b>{{.Mark}}</b>{{.After}}</pre>
<script type="application/json" id="answers">{{.Answers}}</script>
</div>
</section>

<section class="h-sec" aria-labelledby="digits-title">
<h2 id="digits-title">The same amount in the digits of nine scripts</h2>
<p>One request returns all nine, with the Indian and the international grouping: <a id="dreq" href="{{.DigitsURL}}" rel="nofollow"><code>GET {{.DigitsPath}}</code></a></p>
<ul class="h-digits" id="digits">{{range .Digits}}<li><span class="num" lang="{{.Lang}}" data-s="{{.Script}}">₹{{.Text}}</span><span class="who"><span lang="{{.Lang}}">{{.Own}}</span>{{.Name}}</span></li>{{end}}</ul>
</section>

<section class="h-sec" id="apis" aria-labelledby="apis-title">
<h2 id="apis-title">All {{.Count}} APIs</h2>
<div class="h-finder">
<div><label class="visually-hidden" for="q">Find an API</label><input id="q" type="search" placeholder="Find an API" autocomplete="off" spellcheck="false"></div>
<div class="h-cap" id="cap" aria-hidden="true">Point at a name to see what it does. Every name opens its reference page.</div>
<div class="h-view" role="group" aria-label="How to show the list"><button type="button" data-v="names" aria-pressed="true">Names</button><button type="button" data-v="rows" aria-pressed="false">Details</button></div>
</div>
<p class="visually-hidden" id="found" role="status"></p>
<div class="h-list" id="list">
{{range .Categories}}<section class="h-cat"><h3>{{.Title}} <span>{{len .APIs}}</span></h3><ul>
{{range .APIs}}<li><a class="name" href="/docs/{{.ID}}">{{.Title}}</a><div class="what"><span class="tagline">{{.Tagline}}</span>{{if .URL}}<a class="path" href="{{.URL}}" rel="nofollow">{{.Call}}</a>{{else}}<span class="path">{{.Call}}</span>{{end}}{{if .Sample}}<details data-sample="{{.Sample}}"><summary>See an answer</summary><pre tabindex="0" aria-label="Sample answer of {{.Title}}"></pre></details>{{end}}</div></li>
{{end}}</ul></section>
{{end}}<p class="h-none" id="none" hidden>No API matches “<span></span>”. <a href="` + repoURL + `/issues">Ask for it on GitHub</a>.</p>
</div>
</section>

<section class="h-sec h-split h-facts" aria-labelledby="facts-title">
<h2 id="facts-title">One shape for all of them</h2>
<div>
<p>Every JSON answer is <code>{ data, meta }</code>. When the data comes from a published source, <code>meta</code> names it with its version and its licence. The LLM's chat endpoints are the one exception: they answer in OpenAI's shape, so existing clients work.</p>
<p>No cookies, no ads and no IP addresses in the logs. Personal values you send, such as phone numbers and email addresses, are never logged. <a href="/privacy">What is logged and kept</a></p>
<p>The code is open source under AGPL-3.0, so you can read it or run it yourself. <a href="` + repoURL + `">Source code on GitHub</a></p>
</div>
</section>

<section class="h-sec h-split h-film" id="film" aria-labelledby="film-title">
<h2 id="film-title">See it in thirty seconds</h2>
<video controls playsinline preload="none" width="1920" height="1080" poster="` + filmPoster + `" src="` + filmPath + `" aria-label="` + filmDescription + `"></video>
</section>

<section class="h-ai f-ink field-bg" id="ai" aria-labelledby="ai-title">
<span class="big" lang="ta" aria-hidden="true">அ</span>
<div>
<h2 id="ai-title">Use it from Claude, Cursor or VS Code</h2>
<p>The MCP server offers the APIs as {{.Tools}} tools and asks for no login. The Agent Skill teaches a coding agent which API to call and how.</p>
<h3>Add the MCP server to Claude Code</h3>
<div class="h-cmd"><code id="c1">claude mcp add --transport http ` + mcpName + ` {{$origin}}/mcp</code><button class="h-copy" type="button" data-copy="#c1">Copy</button></div>
<h3>Add the skill</h3>
<div class="h-cmd"><code id="c2">npx skills add {{.Repo}}</code><button class="h-copy" type="button" data-copy="#c2">Copy</button></div>
<p><a href="/ai">Set up other AI clients</a></p>
</div>
</section>

<section class="h-sec" id="guides" aria-labelledby="guides-title">
<h2 id="guides-title">Guides</h2>
<p>Each one solves a single task, with code you can paste.</p>
<ul class="h-guides">{{range .Guides}}<li><a href="/guides/{{.Slug}}">{{.Title}}</a></li>{{end}}</ul>
</section>

<section class="h-sec h-split" id="questions" aria-labelledby="faq-title">
<h2 id="faq-title">Questions</h2>
<div>{{range $i, $f := .FAQs}}<details class="faq"{{if not $i}} open{{end}}><summary>{{.Question}}</summary><p>{{.Answer}}</p></details>
{{end}}</div>
</section>
{{end}}{{template "bottom" .}}{{end}}
`
