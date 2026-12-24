package api

// The interactive parts of the site (growth plan Parts 2 and 3): the account pages,
// the try-it panel, the playground, the tool pages and the demos. Each page is
// rendered here like the rest of the site; its behaviour is a plain JavaScript file
// from internal/api/assets, served from this binary. No framework, no build step,
// nothing from other hosts. Every page explains itself and shows the API call
// without JavaScript.

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"path"
	"strings"
)

//go:embed assets/*.js
var assetFiles embed.FS

// handleAsset serves a script from assets/.
func (s *Server) handleAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if path.Ext(name) != ".js" || strings.Contains(name, "/") {
		s.notFound(w, r, "No such file.")
		return
	}
	body, err := assetFiles.ReadFile("assets/" + name)
	if err != nil {
		s.notFound(w, r, "No such file.")
		return
	}
	writeBody(w, r, http.StatusOK, body, "text/javascript; charset=utf-8", cacheShort, true)
}

// appPage is the Body of an interactive page.
type appPage struct {
	Crumbs  [][2]string // name, address
	Heading string
	Lead    string
	HTML    template.HTML // the page's own markup
	Scripts []string      // files in assets/, loaded at the end
	Data    template.JS   // JSON the scripts read, from <script id="page-data">
}

// pageData encodes a value for <script type="application/json">: json.Marshal
// escapes <, > and &, so it cannot close the element.
func pageData(value any) template.JS {
	encoded, _ := json.Marshal(value)
	return template.JS(encoded)
}

const htmlApp = `
{{define "app"}}{{template "top" .}}{{with .Body}}
<header class="pagehead {{$.Field}} field-bg">
{{if .Crumbs}}<p class="crumbs">{{range $i, $c := .Crumbs}}{{if $i}} / {{end}}<a href="{{index $c 1}}">{{index $c 0}}</a>{{end}}</p>
{{end}}<h1>{{.Heading}}</h1>
{{with .Lead}}<p class="lead">{{.}}</p>{{end}}
</header>
<div class="container page">
{{.HTML}}
{{if .Data}}<script type="application/json" id="page-data">{{.Data}}</script>{{end}}
{{range .Scripts}}<script src="/assets/{{.}}" defer></script>
{{end}}</div>
{{end}}{{template "bottom" .}}{{end}}
`

// cssApp styles forms and their results, the lists of tools and demos, the playground,
// the logo pages and the account pages. The form parts (.fields, .field, .check, .answer
// and .status) are also what assets/try.js draws, on an API page and in the playground.
const cssApp = `
/* forms */
.form { display: grid; gap: 18px; align-content: start; min-width: 0; }
.form h2 { margin-top: var(--space-sm); padding-top: var(--space-md); border-top: 2px solid var(--color-ink); font-size: 1.375rem; font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.2; }
.form h2:first-child { margin-top: 0; padding-top: 0; border-top: 0; }
.fields { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 12.5rem), 1fr)); gap: 16px 18px; align-items: end; }
.field, .form label { display: grid; gap: 6px; min-width: 0; font-weight: 600; line-height: 1.3; }
.field small, .form small { color: var(--color-soft); font-size: var(--text-xs); font-weight: 400; }
.form input, .form select, .form textarea, .field input, .field select, .field textarea { width: 100%; min-width: 0; min-height: 48px; padding: 8px 12px; border: 2px solid var(--color-ink); background: var(--color-paper); color: var(--color-ink); font: 500 var(--text-md)/1.4 var(--font-text); }
.form textarea, .field textarea { min-height: 7rem; resize: vertical; }
.form select, .field select { appearance: none; padding-right: 40px; background: var(--color-paper) url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='14' height='9'%3E%3Cpath d='M1 1l6 6 6-6' fill='none' stroke='%2305302F' stroke-width='2'/%3E%3C/svg%3E") no-repeat right 14px center; text-overflow: ellipsis; }
.form :is(input, select, textarea):focus-visible, .field :is(input, select, textarea):focus-visible { outline: 3px solid var(--color-ink); outline-offset: 0; }
.form ::placeholder, .field ::placeholder { color: var(--color-soft); font-weight: 400; opacity: 1; }
.form input[type=file], .field input[type=file] { padding: 0; line-height: 44px; }
::file-selector-button { height: 44px; margin: 0 12px 0 0; padding: 0 var(--space-md); border: 0; border-right: 2px solid var(--color-ink); background: var(--color-paper); color: inherit; font: inherit; font-weight: 700; cursor: pointer; }
::file-selector-button:hover { background: var(--color-ink); color: #fff; }
.fields .all { grid-column: 1 / -1; }
.item { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 2fr) minmax(0, 2fr) minmax(0, 2.4fr) minmax(0, 2fr); gap: 12px; }
.item + .item { margin-top: 16px; }
.form .check, .check, .toggle { display: flex; align-items: center; gap: 12px; min-height: 48px; font-weight: 600; line-height: 1.3; cursor: pointer; }
.check input, .toggle input, .form .check input, .field input[type=checkbox] { flex: none; width: 24px; height: 24px; min-height: 0; margin: 0; padding: 0; border: 0; accent-color: var(--color-ink); }
.status { min-height: 1.5em; font-weight: 600; }
.status:empty { min-height: 0; margin-bottom: -18px; }
.status.error { color: var(--color-error); } .status.good { color: var(--color-success); }

/* a form beside its result */
.tool { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); gap: 28px var(--gap-columns); align-items: start; }
.tool--form { grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); }
.wait { display: none; padding: 22px 24px; background: var(--color-tint); color: var(--color-soft); }
.js .wait { display: block; }
.js .tool .wait { min-height: 13rem; }
.answer { display: grid; grid-template-columns: minmax(0, 1fr); gap: 18px; min-width: 0; }
.answer:empty { display: none; }
.hero { padding: 22px 24px 24px; }
.hero > p:first-child { font-weight: 600; }
.hero .big { margin-top: 6px; } .hero .big + p { margin-top: 12px; max-width: 34em; }
.big { font-weight: 800; font-stretch: 88%; font-size: clamp(2.5rem, 5.4vw, 5.25rem); line-height: 1.02; letter-spacing: -0.015em; }
/* the poster fonts are drawn for number words only; other letters fall to the text face */
.big[lang=hi] { font-family: "Poster Deva", var(--font-text); font-stretch: 100%; letter-spacing: 0; line-height: 1.2; }
.big[lang=ta] { font-family: "Poster Taml", var(--font-text); font-stretch: 84%; letter-spacing: 0; line-height: 1.16; }
.big--text { font-size: clamp(1.75rem, 3vw, 2.75rem); font-stretch: 100%; letter-spacing: 0; line-height: 1.35; }
.answer .meta { display: flex; flex-wrap: wrap; gap: 4px 20px; font-size: var(--text-sm); }
.answer img, .answer iframe, .answer audio { max-width: 100%; }
.answer img { border: 2px solid var(--color-ink); background: var(--color-paper); }
.answer .qr { width: min(100%, 420px); image-rendering: pixelated; }
.answer iframe { width: 100%; height: min(46rem, 80vh); border: 2px solid var(--color-ink); background: var(--color-tint); }
.answer textarea { width: 100%; min-height: 20rem; padding: 14px 16px; border: 2px solid var(--color-ink); background: var(--color-paper); }
.answer > .key { justify-self: start; }
.answer h3 { margin-top: 10px; }
.pairs { margin: 0; border-bottom: 1px solid var(--color-rule); }
.pairs > div { display: grid; grid-template-columns: minmax(0, 13rem) minmax(0, 1fr); gap: 2px 20px; padding: 11px 0; border-top: 1px solid var(--color-rule); line-height: 1.4; }
.pairs dt { font-weight: 600; }
.pairs dd { margin: 0; overflow-wrap: anywhere; }
.scroll { overflow-x: auto; }
.scroll table { border-bottom: 1px solid var(--color-rule); }
.scroll td:first-child { font-weight: 700; } .scroll table:not(.stack) td:first-child { min-width: 6.4rem; }
td.num, th.num { padding-right: 0; text-align: right; font-variant-numeric: tabular-nums; }
td.num + td.num, th.num + th.num { padding-left: 16px; }
.toolinfo { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 16px var(--gap-columns); padding-top: clamp(48px, 5.4vw, 80px); }
.toolinfo > div > p + p { margin-top: 14px; } .toolinfo > div > p { max-width: 42em; }
.toolinfo .faq:first-child summary { padding-top: 4px; }
.calls { margin: 14px 0 0; padding: 0; list-style: none; border-bottom: 1px solid var(--color-rule); }
.calls li { padding: 11px 0; border-top: 1px solid var(--color-rule); }
.calls code { font-weight: 600; }
.names { display: flex; flex-wrap: wrap; margin: 0; padding: 0; list-style: none; font-weight: 700; font-stretch: 84%; font-size: clamp(1.4rem, 2vw, 1.875rem); line-height: 1.1; }
.names li { display: flex; align-items: center; }
.names a { display: flex; align-items: center; min-height: 44px; padding: 2px 4px 0 0; text-decoration: none; }
.names a:hover { background: var(--color-citron); }
.names li:not(:last-child)::after { content: "/"; padding: 0 8px 0 4px; color: var(--color-edge); font-weight: 400; }

/* the lists at /tools and /demos: a name in large type and one line about it */
.toolfind { display: none; max-width: 26rem; margin-bottom: 18px; }
.js .toolfind { display: grid; }
.toolgroup { display: grid; grid-template-columns: minmax(0, 230px) minmax(0, 1fr); gap: 4px 40px; padding: 22px 0 30px; border-top: 2px solid var(--color-ink); }
.toolgroup h2 { padding-top: 16px; font-size: 1.2rem; font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.25; }
.toolrows { margin: 0; padding: 0; list-style: none; min-width: 0; }
.toolrows li + li { border-top: 1px solid var(--color-rule); }
.toolrows a { display: grid; grid-template-columns: minmax(0, 13.2em) minmax(0, 1fr); gap: 2px 32px; align-items: baseline; padding: 11px 10px 10px; margin-inline: -10px; font-size: clamp(1.6rem, 2.35vw, 2.125rem); line-height: 1.1; text-decoration: none; }
.toolrows b { font-weight: 700; font-stretch: 84%; letter-spacing: -0.012em; }
.toolrows span { font-size: var(--text-md); line-height: 1.4; }
.toolrows a:hover { background: var(--color-citron); }
.toolrows a:focus-visible { outline-offset: -3px; }

/* the playground: one frame, ruled into endpoints, request and answer */
.play { display: none; border: 2px solid var(--color-ink); }
.js .play { display: grid; grid-template-columns: 292px minmax(0, 5fr) minmax(0, 6fr); }
.play .bar { grid-column: 1 / -1; display: flex; flex-wrap: wrap; align-items: center; gap: 4px 28px; padding: 6px 20px; border-bottom: 2px solid var(--color-ink); background: var(--color-tint); font-size: var(--text-sm); }
.play .bar .toggle { min-height: 44px; } .play .bar p { flex: 1 1 20rem; }
.play .finder { position: sticky; top: 0; display: flex; flex-direction: column; min-width: 0; height: 100vh; max-height: 100vh; }
.play .bencher, .play .reply { min-width: 0; padding: 22px 22px 28px; border-left: 2px solid var(--color-ink); }
.play .reply-in { position: sticky; top: 22px; }
.play .switch { display: grid; grid-template-columns: 1fr 1fr; border-bottom: 2px solid var(--color-ink); }
.play .switch button { min-height: 48px; border: 0; background: none; font-weight: 700; cursor: pointer; }
.play .switch button:hover { text-decoration: underline; text-underline-offset: 0.2em; }
.play .switch button[aria-pressed=true] { background: var(--color-ink); color: #fff; }
.play .part { display: flex; flex-direction: column; flex: 1; min-height: 0; padding: 14px 0 0; }
.play .part > .field, .play .part > p { margin: 0 16px 8px; }
.play .part > p { font-size: var(--text-xs); color: var(--color-soft); }
.play .part ul { flex: 1; min-height: 0; margin: 0; padding: 0 0 12px; overflow: auto; list-style: none; border-top: 1px solid var(--color-rule); }
.play .part li.of { padding: 16px 16px 4px; color: var(--color-soft); font-size: var(--text-sm); }
.play .part li button { display: block; width: 100%; min-height: 44px; padding: 7px 16px 8px; border: 0; background: none; font-size: var(--text-sm); font-weight: 600; line-height: 1.25; text-align: left; cursor: pointer; }
.play .part li button:hover { text-decoration: underline; text-underline-offset: 0.2em; }
.play .part li button[aria-current] { background: var(--color-citron); }
.play .part li button:focus-visible, .play .switch button:focus-visible { outline-offset: -4px; }
.play .part code { display: block; margin-top: 2px; font-size: 0.875rem; font-weight: 400; }
.play .part .key { margin: 0 16px 14px; }
.play .bencher h2 { font-size: clamp(1.75rem, 2.3vw, 2.25rem); }
#play-bench { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
#play-bench .route { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 10px; }
#play-bench .route b { padding: 5px 7px 4px; background: var(--color-citron); font: 700 0.9375rem/1 var(--font-code); }
#play-bench .route code { font-size: 1.0625rem; font-weight: 600; }
#play-bench .field input, #play-bench .field select, #play-bench .field textarea { font-family: var(--font-code); font-size: 1rem; }
#play-bench .fields { align-items: start; }
.play .code .strip { align-items: stretch; }
.play .langs { display: flex; flex-wrap: wrap; }
.play .langs button { min-height: 44px; padding: 0 13px; border: 0; background: none; font-weight: 600; cursor: pointer; }
.play .langs button:hover { text-decoration: underline; text-underline-offset: 0.2em; }
.play .langs button[aria-pressed=true] { background: var(--color-ink); color: #fff; }
.play .langs button:focus-visible { outline-offset: -5px; }
.play .code pre { max-height: 17rem; white-space: pre-wrap; overflow-wrap: anywhere; }
.play .code pre code { overflow-wrap: anywhere; }
.play .extra { margin-top: 18px; border-top: 1px solid var(--color-rule); }
.play .extra summary { display: flex; align-items: center; min-height: 48px; font-weight: 600; cursor: pointer; text-decoration: underline; text-underline-offset: 0.2em; list-style: none; }
.play .extra summary::-webkit-details-marker { display: none; }
.play .reply h2 { margin-bottom: 12px; font-size: 1.375rem; font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.2; }
.play .reply pre.sample { max-height: min(46rem, calc(100vh - 190px)); }
.chains { margin: 26px 0 0; padding: 0; list-style: none; }
.chains > li { display: grid; grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); gap: 12px var(--gap-columns); padding: 24px 0 28px; border-top: 2px solid var(--color-ink); }
.chains h3 { font-size: clamp(1.4rem, 2vw, 1.75rem); font-stretch: 88%; line-height: 1.12; }
.chains .note { margin: 8px 0 16px; }
.chains .answer { grid-column: 1 / -1; }
.chains .answer .step { min-width: 0; padding-top: 14px; border-top: 1px solid var(--color-rule); }
.chains .answer .step h3 { margin: 0 0 10px; font-size: 1.2rem; font-stretch: 100%; }
.chain { counter-reset: step; margin: 0; padding: 0; list-style: none; border-bottom: 1px solid var(--color-rule); }
.chain:empty { border: 0; }
.chain li { counter-increment: step; display: grid; grid-template-columns: 2rem minmax(0, 1fr); padding: 10px 0; border-top: 1px solid var(--color-rule); line-height: 1.4; overflow-wrap: anywhere; }
.chain li::before { content: counter(step); font-weight: 800; }
.chain code { display: block; color: var(--color-soft); font-size: 0.9rem; }

/* logos: always on white, with room around them */
.logo-wall { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(9.5rem, 44vw), 1fr)); gap: 2px; padding: 2px; }
.logo-wall figure { position: relative; display: grid; gap: 14px; justify-items: center; margin: -1px; padding: 26px 10px 14px; outline: 1px solid var(--color-rule); outline-offset: -1px; background: var(--color-paper); }
.logo-wall a::after { content: ""; position: absolute; inset: 0; }
.logo-wall a:focus-visible { outline: 0; } .logo-wall a:focus-visible::after { outline: 3px solid var(--color-ink); outline-offset: -3px; }
.logo-wall figure:hover figcaption { background: var(--color-citron); }
.logo-wall img { width: 80px; height: 80px; object-fit: contain; }
.logo-wall figcaption { padding: 2px 6px; font-size: var(--text-sm); font-weight: 600; line-height: 1.2; text-align: center; overflow-wrap: anywhere; }
.logo-find { display: grid; grid-template-columns: minmax(0, 28rem) auto; gap: 12px; align-items: end; justify-content: start; }
.logo-hero { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); gap: 28px var(--gap-columns); align-items: start; }
.logo-hero > div:first-child { display: grid; place-items: center; min-height: 22rem; padding: 40px; border: 2px solid var(--color-ink); }
.logo-hero img { width: min(100%, 15rem); height: auto; aspect-ratio: 1; object-fit: contain; }
.logo-hero .actions { margin-top: 22px; }

/* demos */
.demo-field { padding: clamp(24px, 4vw, 56px) clamp(20px, 3.4vw, 52px); }
.demo-field .big { font-size: clamp(3rem, 13.6vw, 13rem); line-height: 0.9; }
.demo-field .lead { margin-top: 22px; }
.demo-field .lead + p { margin-top: 6px; }
.demo-api { margin-top: var(--space-xl); }
.scripts { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); gap: 0 var(--gap-columns); margin-top: 28px; border-bottom: 1px solid var(--color-rule); }
.scripts div { min-width: 0; padding: 12px 0 16px; border-top: 1px solid var(--color-rule); }
.scripts small { color: var(--color-soft); font-size: var(--text-sm); }
/* not --font-text: its digit faces hold a few letters of each script, which would mix with the system font */
.scripts p { min-height: 1.4em; font-family: "Anek Latin", "Anek Text", system-ui, sans-serif; font-size: clamp(1.75rem, 3vw, 2.75rem); font-weight: 400; line-height: 1.4; overflow-wrap: anywhere; }
.dial { display: grid; place-items: center; padding: 28px; } .dial svg { width: min(100%, 25rem); height: auto; }
.days { margin: 0; padding: 0; list-style: none; border-bottom: 1px solid var(--color-rule); }
.days li { display: grid; grid-template-columns: minmax(0, 9rem) minmax(0, 8rem) minmax(0, 1fr); gap: 4px 24px; align-items: center; min-height: 68px; padding: 10px 0; border-top: 1px solid var(--color-rule); }
.days b { font-size: 1.375rem; }
.days .track { position: relative; height: 40px; background: var(--color-ink); }
.days .track span { position: absolute; inset-block: 0; display: flex; align-items: center; justify-content: space-between; padding: 0 10px; background: var(--color-citron); font-size: var(--text-sm); font-weight: 600; }

/* account */
.keybox { display: flex; flex-wrap: wrap; gap: 14px 20px; align-items: center; justify-content: space-between; margin-top: 14px; padding: 18px 20px; border: 2px solid var(--color-ink); background: var(--color-citron); }
.keybox code { flex: 1 1 18rem; font-size: 1.125rem; font-weight: 600; user-select: all; }
.keylist { margin: 0 0 24px; padding: 0; list-style: none; border-bottom: 1px solid var(--color-rule); }
.keylist li { display: flex; flex-wrap: wrap; gap: 10px 20px; align-items: center; justify-content: space-between; min-height: 64px; padding: 10px 0; border-top: 1px solid var(--color-rule); }
.keylist b { margin-right: 10px; font-size: 1.2rem; } .keylist small { color: var(--color-soft); font-size: var(--text-sm); margin-left: 8px; }
#new-key { margin-bottom: 28px; }
#key-form { align-items: end; } #key-form .field { flex: 0 1 22rem; }
.account-part { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 14px var(--gap-columns); padding: 28px 0 48px; border-top: 2px solid var(--color-ink); }
.account-part > div { min-width: 0; }
.account-part .actions { margin-top: 16px; }
.usage-key { padding: 0 0 22px; } .usage-key p { margin-top: 8px; }
.meter { height: 16px; margin-top: 10px; border: 2px solid var(--color-ink); background: var(--color-paper); }
.meter > span { display: block; height: 100%; background: var(--color-ink); }
.danger { margin-top: 32px; }
.danger summary { display: inline-flex; align-items: center; min-height: 44px; color: var(--color-error); font-weight: 600; cursor: pointer; text-decoration: underline; text-underline-offset: 0.2em; list-style: none; }
.danger summary::-webkit-details-marker { display: none; }
.danger form { max-width: 34rem; margin-top: 10px; padding: 20px; border: 2px solid var(--color-error); }
.gives { margin: 0; padding: 0; list-style: none; border-bottom: 1px solid var(--color-rule); }
.gives li { display: grid; grid-template-columns: minmax(0, 11.5rem) minmax(0, 1fr); gap: 2px 24px; align-items: baseline; padding: 14px 0; border-top: 1px solid var(--color-rule); }
.gives b { font-weight: 800; font-stretch: 88%; font-size: clamp(2rem, 3vw, 2.75rem); line-height: 1; }
.tool > div > h2 { margin-bottom: 16px; font-size: 1.375rem; font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.2; }

@media (max-width: 80rem) {
  .js .play { grid-template-columns: 270px minmax(0, 1fr); }
  .play .finder { grid-row: 2 / span 2; }
  .play .reply { border-top: 2px solid var(--color-ink); }
  .play .reply-in { position: static; }
}
@media (max-width: 61.25rem) {
  .toolgroup, .toolinfo, .account-part { grid-template-columns: minmax(0, 1fr); }
  .toolgroup h2 { padding-top: 0; }
}
@media (max-width: 53.75rem) {
  .tool, .tool--form, .logo-hero, .chains > li { grid-template-columns: minmax(0, 1fr); }
  .js .tool .wait { display: none; }
  .logo-hero > div:first-child { min-height: 15rem; padding: 28px; }
  .js .play { grid-template-columns: minmax(0, 1fr); margin-inline: calc(-1 * var(--gutter)); border-inline: 0; }
  .play .finder { position: static; grid-row: auto; height: auto; max-height: none; }
  .play .bencher, .play .reply { padding: 22px var(--gutter) 28px; border-left: 0; border-top: 2px solid var(--color-ink); }
  .play .part ul { max-height: 38vh; }
  .play .bar { padding-inline: var(--gutter); }
  .play .part > .field, .play .part > p, .play .part .key { margin-inline: var(--gutter); }
  .play .part li.of, .play .part li button { padding-inline: var(--gutter); }
  .play .part li button { min-height: 48px; }
  /* once an endpoint is open the list folds away until the search is used again */
  .play.picked #play-list { display: none; }
}
@media (max-width: 43.75rem) {
  .toolrows a { grid-template-columns: minmax(0, 1fr); padding-block: 13px; }
  .hero { padding: 18px 18px 20px; margin-inline: calc(-1 * var(--gutter)); padding-inline: var(--gutter); }
  .demo-field { margin-inline: calc(-1 * var(--gutter)); padding-inline: var(--gutter); }
  .pairs > div { grid-template-columns: minmax(0, 1fr); }
  .gives li { grid-template-columns: minmax(0, 8.6rem) minmax(0, 1fr); gap: 2px 16px; }
  .play .bar p { flex-basis: 100%; padding-bottom: 8px; }
  .item { grid-template-columns: 1fr 1fr; padding-bottom: 16px; border-bottom: 1px solid var(--color-rule); } .item .field:first-child { grid-column: 1 / -1; }
  th, td { padding-right: 10px; }
  .logo-find { grid-template-columns: minmax(0, 1fr); }
  .days li { grid-template-columns: 1fr auto; } .days .track { grid-column: 1 / -1; }
  /* a table with many columns becomes one block per row, each value with its label */
  .stack thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .stack tr { display: grid; gap: 2px; padding: 12px 0; border-top: 1px solid var(--color-rule); }
  .stack td { display: grid; grid-template-columns: 7.5rem minmax(0, 1fr); gap: 12px; padding: 0; border: 0; text-align: left; overflow-wrap: anywhere; }
  .stack td.num, .stack td.num + td.num { padding-left: 0; }
  .stack td::before { content: attr(data-th); color: var(--color-soft); font-size: var(--text-sm); font-weight: 400; }
  .stack td:first-child { display: block; font-size: 1.2rem; } .stack td:first-child::before, .stack td:empty { content: none; display: none; }
}
`

// ---- account pages ----

var accountPages = map[string]struct{ Title, Heading, Lead, View string }{
	"/signup":  {"Get a free API key | " + productName, "Get a free API key", "An account is free and holds up to three keys. A key raises your limits on every endpoint and is needed for the model endpoints (OCR, speech, translation, embeddings and the rest). No password: we mail you a code.", "code"},
	"/login":   {"Log in | " + productName, "Log in", "Type your email address and we mail you a six-digit code. No password to remember.", "code"},
	"/account": {"Your account and API keys | " + productName, "Your API keys", "", "account"},
}

const accountForms = `
<noscript><p class="aside">The account pages need JavaScript: they talk to the account service from your browser. Everything else on this site works without it.</p></noscript>
<div id="account-app" data-view="{{.View}}">
{{if eq .View "code"}}
<div class="tool">
<div>
<form class="form" id="email-form">
<label>Your email address <input type="email" name="email" autocomplete="email" required></label>
<p class="status" id="code-status" role="status"></p>
<div class="row"><button class="key key--primary" type="submit">Send me a code</button></div>
<p class="note">One step for both: a new address gets an account, a known one logs in. A short check runs in your browser first (a small sum it works out, instead of a puzzle for you).</p>
</form>
<form class="form" id="code-form" hidden>
<p class="status" id="code-status-2" role="status"></p>
<label>The six-digit code from the mail <input name="code" inputmode="numeric" autocomplete="one-time-code" pattern="[0-9]{6}" maxlength="6" required></label>
<div class="row"><button class="key key--primary" type="submit">Log in</button><button class="key" type="button" id="code-again">Use another address</button></div>
<p class="note">It works once, for 10 minutes. Not there? Look in spam, or ask again in a minute.</p>
</form>
</div>
<div><h2>What a key gives you</h2><ul class="gives">
<li><b>{{.KeyLimit}}</b><span>units a minute per key instead of {{.Limit}} per address, on every endpoint, logos included.</span></li>
<li><b>{{.Quota}}</b><span>requests a day to the model endpoints, one at a time. They do not answer without a key.</span></li>
<li><b>Your own</b><span>allowance: apps on a shared address no longer share one.</span></li></ul>
<p class="note" style="margin-top:14px">How to send a key: <a href="/keys">API keys</a>. Login with Google or GitHub is planned.</p></div>
</div>
{{else if eq .View "account"}}
<p class="status" id="account-status" role="status">Loading your account…</p>
<div id="account-body" hidden>
<section class="account-part"><h2>Keys</h2><div>
<div id="new-key" hidden><p><b>Your new key.</b> This is the only time it is shown: copy it now.</p><div class="keybox"><code id="new-key-value"></code><button class="key" type="button" id="copy-key">Copy the key</button></div></div>
<ul class="keylist" id="keys"></ul>
<form class="row" id="key-form"><label class="field"><span>Name for a new key</span><input name="name" maxlength="60" placeholder="my app"></label><button class="key key--primary" type="submit">Make a key</button></form>
<p class="note" style="margin-top:18px">Send a key as <code>Authorization: Bearer &lt;key&gt;</code> or <code>X-API-Key: &lt;key&gt;</code>, never in the address. <a href="/keys">How keys work</a>.</p>
</div></section>
<section class="account-part"><h2>Use</h2><div id="usage"><p class="note">Counted per key and day (India time), by API group.</p></div></section>
<section class="account-part"><h2>Account</h2><div>
<p id="account-email"></p>
<div class="actions"><button class="key" type="button" id="logout">Log out</button><button class="key" type="button" id="logout-all">Log out everywhere</button></div>
<details class="danger"><summary>Delete my account</summary><form class="form" id="delete-form"><p>This removes your account, every key and their usage counts at once. It cannot be undone.</p><label>Type your email address to confirm <input name="confirm" autocomplete="off"></label><div class="row"><button class="key key--danger" type="submit">Delete everything</button></div></form></details>
</div></section>
</div>
{{end}}
</div>`

var accountFormsTemplate = template.Must(template.New("forms").Parse(accountForms))

func (s *Server) handleAccountPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/signup.md" || r.URL.Path == "/signup" && wantsMarkdown(r) {
		addVary(w.Header(), "Accept")
		body := "# Get a free API key\n\n" + accountPages["/signup"].Lead + " Sign up in a browser at " + s.origin(r) + "/signup; how keys work: " + s.origin(r) + "/keys.md\n"
		writeBody(w, r, http.StatusOK, []byte(body), "text/markdown; charset=utf-8", cacheShort, false)
		return
	}
	meta, ok := accountPages[r.URL.Path]
	if !ok {
		s.notFound(w, r, "Not found.")
		return
	}
	var forms strings.Builder
	accountFormsTemplate.Execute(&forms, map[string]any{"View": meta.View, "Limit": s.cfg.RateLimitPerMinute,
		"KeyLimit": s.cfg.KeyRateLimitPerMinute, "Quota": s.cfg.ModelQuotaPerDay})
	origin := s.origin(r)
	p := page{Origin: origin, Path: r.URL.Path, Title: meta.Title, Heading: meta.Heading, Nav: "account",
		Description: "Free API keys for India API: higher limits on every endpoint and access to the model endpoints.",
		Body: appPage{Heading: meta.Heading, Lead: meta.Lead, HTML: template.HTML(forms.String()), Scripts: []string{"pow.js", "account.js"},
			Data: pageData(map[string]any{"view": meta.View, "accounts": s.cfg.AccountsURL != ""})}}
	if r.URL.Path != "/signup" {
		p.Robots = "noindex"
	} else {
		p.Markdown = "/signup.md"
		p.JSONLD = jsonLD(breadcrumbs(origin, [2]string{"Get a free API key", "/signup"}))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeBody(w, r, http.StatusOK, s.renderHTML("app", p), "text/html; charset=utf-8", cacheNone, true)
}
