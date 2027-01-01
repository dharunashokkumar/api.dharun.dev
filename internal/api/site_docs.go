package api

// The API reference: the directory at /docs and one page per API, with their styles.
// Both open on the citron field with the name set across it (docs_title.go). On an API
// page the table of parameters is also the form that sends the request (tryit.go,
// assets/try.js); assets/docs.js filters the two lists of APIs, which are complete
// without it.

func endpointCount() int {
	count := 0
	for _, group := range listed {
		count += len(group.Endpoints)
	}
	return count
}

// Anchor is where the endpoint is on its API's page.
func (e endpoint) Anchor() string { return anchor(e.Summary) }

const cssDocs = `
html:not(.js) .if-js, .js .if-plain { display: none !important; }
/* the name on the lower edge of the field; --w ems fit across the page (docs_title.go) */
.mast { --size: min(calc(100cqw / var(--w)), 26rem); container-type: inline-size; margin: -1px 0 calc(min((100vw - 2 * var(--gutter)) / var(--w), 26rem) * var(--t)); padding: 8px var(--gutter) 0; }
.mast h1 { height: calc((var(--l) * 0.9 - 0.102) * 1em); clip-path: inset(-1em -1em calc(var(--t) * -2em) -1em); margin: clamp(14px, 1.6vw, 28px) 0 0 calc(var(--b) * -1em); max-width: none; font-size: var(--size); font-weight: 800; font-stretch: var(--s); line-height: 0.9; letter-spacing: 0; text-wrap: nowrap; white-space: nowrap; }
.mast .on-narrow { display: none; }
.mast .intro { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 8px 40px; align-items: start; }
.mast .tag { font-size: 26px; line-height: 1.2; font-weight: 700; font-stretch: 92%; text-wrap: balance; }
.mast .intro > :only-child { grid-column: 1 / -1; }
.mast .crumbs { margin-bottom: 2px; }
.mast .badge { margin-top: 12px; }
.ref-frame { display: grid; grid-template-columns: var(--side-w) minmax(0, 1fr); gap: 0 32px; }
.ref-side { min-width: 0; border-right: 1px solid var(--color-rule); }
.ref-stick { position: sticky; top: 0; padding: 32px 18px 0 0; }
.ref-scroll { max-height: calc(100vh - 142px); margin: 12px 0 0 -8px; padding: 0 0 24px 8px; overflow-y: auto; overscroll-behavior: contain; scrollbar-width: thin; }
.ref-side summary, .ref-side .cap { list-style: none; font-weight: 700; font-size: 19px; }
.ref-side summary { cursor: pointer; }
.ref-side summary::-webkit-details-marker { display: none; }
.ref-find { width: 100%; height: 46px; margin: 12px 0 4px; padding: 0 12px; border: 2px solid var(--color-ink); background: var(--color-paper); font-size: 17px; font-weight: 600; }
.ref-find::placeholder { color: var(--color-soft); font-weight: 400; opacity: 1; }
.ref-find:focus-visible, .send-form :is(input, select, textarea):focus-visible { outline: 3px solid var(--color-ink); outline-offset: 0; }
.ref-side section + section { margin-top: 20px; }
.ref-side h2 { margin: 4px 0 2px; font-size: 16px; font-weight: 400; font-stretch: 100%; letter-spacing: 0; line-height: 1.3; color: var(--color-soft); }
.ref-side ul { margin: 0; padding: 0; list-style: none; }
.ref-side li a { display: flex; align-items: center; min-height: 34px; margin-left: -8px; padding: 4px 8px; font-size: 17px; font-weight: 500; line-height: 1.2; text-decoration: none; }
.ref-side li a:hover { text-decoration: underline; text-decoration-thickness: 2px; }
.ref-side a[aria-current] { background: var(--color-citron); font-weight: 700; }
.ref-none { padding: 14px 0; }
.ref-main { min-width: 0; padding-top: 36px; }
.ref-main h2 { font-size: clamp(1.75rem, 2.5vw, 2.25rem); font-stretch: 90%; line-height: 1.08; letter-spacing: -0.01em; }
.ref-intro { max-width: 44em; margin-bottom: 36px; font-size: var(--text-lg); line-height: 1.45; }
.ref-facts { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 7fr); gap: 24px 48px; padding-bottom: 44px; }
.ref-facts h2 { font-size: 19px; font-weight: 700; font-stretch: 100%; letter-spacing: 0; }
.ref-facts ul { margin: 4px 0 0; padding: 0; list-style: none; }
.ref-facts li a { display: inline-flex; align-items: center; min-height: 38px; line-height: 1.25; font-weight: 500; }
.ref-facts dl { margin: 0; }
.ref-facts dl div { display: grid; grid-template-columns: 90px minmax(0, 1fr); gap: 16px; padding: 9px 0; border-bottom: 1px solid var(--color-rule); }
.ref-facts dl div:last-child { border: 0; }
.ref-facts dt { font-weight: 700; } .ref-facts dd { margin: 0; }
.endpoint { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 28px 48px; align-items: start; padding: 36px 0 56px; border-top: 2px solid var(--color-ink); }
.endpoint > div { min-width: 0; }
.about p { margin-top: 10px; }
.endpoint .route { margin: 12px 0 0; font-size: 17px; line-height: 1.6; }
.endpoint .route code { font-size: 17px; font-weight: 600; }
.endpoint .method { display: inline-block; margin-right: 4px; padding: 5px 7px 4px; background: var(--color-citron); font: 700 15px/1 var(--font-code); }
.endpoint .quiet { color: var(--color-soft); font-size: var(--text-sm); }
.send-form table { margin-top: 20px; font-size: 17px; line-height: 1.35; }
.send-form caption { padding-bottom: 8px; text-align: left; color: var(--color-soft); font-size: 16px; }
.send-form thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
.send-form tbody th { width: 128px; }
.send-form tbody th code { display: block; font-size: 17px; font-weight: 700; }
.send-form small { display: block; color: var(--color-soft); font-size: 14.5px; font-weight: 400; }
.send-form td { padding-right: 14px; }
.send-form td.val { width: 164px; padding-right: 0; } .send-form tr.wide td { padding-right: 0; }
.send-form tr.wide td > span + * { margin-top: 8px; }
.send-form :is(td input, td select, td textarea) { display: block; width: 100%; height: 44px; padding: 0 10px; border: 1.5px solid var(--color-edge); background: var(--color-paper); font: 500 16px/1.3 var(--font-code); }
.send-form td select { padding-right: 4px; }
.send-form td textarea { height: auto; min-height: 84px; max-height: 420px; padding: 10px; line-height: 1.5; resize: vertical; field-sizing: content; }
.send-form td input[type=file] { padding: 8px; font-family: var(--font-text); }
.send-form input[type=file]::file-selector-button { margin-right: 10px; border: 0; background: var(--color-tint); color: inherit; font: 600 16px/1.6 var(--font-text); cursor: pointer; }
.send-form ::placeholder { color: #5A7672; opacity: 1; }
.send-form [aria-invalid=true] { border-color: var(--color-error); }
.send-form .toggle { display: flex; align-items: center; gap: 10px; min-height: 44px; margin-top: 8px; font-size: 17px; cursor: pointer; }
.send-form td .toggle input { width: 20px; height: 20px; margin: 0; accent-color: var(--color-ink); flex: none; }
.send-form pre { margin-top: 8px; } .send-form .wide .if-plain:not(span) { display: block; margin-top: 8px; }
.send-row { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 20px; margin-top: 16px; }
.linklike { min-height: 44px; padding: 0; border: 0; background: none; font-size: 16px; font-weight: 500; text-decoration: underline; text-underline-offset: 0.18em; cursor: pointer; }
.linklike:hover { text-decoration-thickness: 3px; }
.send-state { min-height: 1.5em; font-size: 16px; font-weight: 600; } .send-state.error { color: var(--color-error); }
.codebar { display: flex; align-items: stretch; justify-content: space-between; border: 2px solid var(--color-ink); border-bottom: 0; }
.codebar .tabs { border: 0; }
.codebar button { white-space: nowrap; }
.copycode { flex: none; min-height: 46px; padding: 0 15px; border: 0; border-left: 2px solid var(--color-ink); background: none; font-weight: 600; font-size: var(--text-sm); cursor: pointer; }
.copycode:hover { background: var(--color-ink); color: #fff; } .copycode:focus-visible { outline-offset: -5px; }
.proof pre { border: 2px solid var(--color-ink); background: var(--color-paper); max-height: 24rem; white-space: pre-wrap; overflow-wrap: anywhere; }
.proof pre code { overflow-wrap: anywhere; }
.js .example:not(:has(.panel.on)) .codebar + .panel { display: block; }
.resbar { display: flex; align-items: flex-end; justify-content: space-between; gap: 12px; margin: 22px 0 8px; }
.resbar h3 { font-size: 18px; } .resbar h3 span { margin-left: 6px; color: var(--color-soft); font-size: 16px; font-weight: 400; }
.resbar .linklike { flex: none; min-height: 32px; }
.proof .out pre { max-height: 27.5rem; border: 0; background: var(--color-tint); }
.proof .out > * + * { margin-top: 12px; }
.out :is(img, iframe) { border: 1px solid var(--color-rule); background: var(--color-paper); }
.out img { max-height: 30rem; width: auto; } .out iframe { width: 100%; height: 30rem; } .out audio { width: 100%; }
.out .meta { display: flex; flex-wrap: wrap; gap: 2px 18px; font-size: 16px; }
.out .empty { padding: var(--space-md) 18px; background: var(--color-tint); }
.sources { padding: 36px 0 44px; border-top: 2px solid var(--color-ink); }
.sources p { max-width: 42em; margin-top: 10px; }
.sources .guide { margin-top: 18px; } .sources .guide a { font-size: 20px; font-weight: 700; line-height: 1.25; } .sources .guide span { display: block; margin-top: 2px; color: var(--color-soft); font-size: 17px; }
.ref-main > .aside { margin: 0 0 44px; }
.ref-next { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; border-top: 2px solid var(--color-ink); }
.ref-next a { min-width: 0; padding: 22px 0 10px; font-size: 28px; font-weight: 800; font-stretch: 88%; line-height: 1.1; text-decoration: none; }
.ref-next a span { display: block; margin-bottom: 4px; font-size: 16px; font-weight: 400; font-stretch: 100%; }
.ref-next .after { grid-column: 2; text-align: right; }
.ref-next a:hover { text-decoration: underline; text-decoration-thickness: 3px; }
/* the directory */
.dircat + .dircat { margin-top: 64px; }
.ref-main .dircat h2 { padding-bottom: 14px; font-size: clamp(2rem, 3vw, 2.75rem); }
.api { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 6px 40px; padding: 18px 0 20px; border-top: 1px solid var(--color-rule); }
.dircat h2 + .api { border-top: 2px solid var(--color-ink); }
.api h3 { font-size: 22px; font-stretch: 92%; font-weight: 800; }
.api h3 a { display: inline-block; padding: 2px 0; }
.api p { margin-top: 2px; font-size: 17px; line-height: 1.35; color: var(--color-soft); }
.api ul { margin: 0; padding: 0; list-style: none; }
.api li { display: grid; grid-template-columns: minmax(0, 11fr) minmax(0, 9fr); gap: 0 24px; padding: 4px 0; font-size: 17px; line-height: 1.4; }
.api li a { text-decoration: none; } .api li a:hover { text-decoration: underline; text-decoration-thickness: 2px; }
.api code { font-size: 15.5px; font-weight: 500; }
@media (max-width: 77.5rem) { .endpoint { grid-template-columns: minmax(0, 1fr); } .proof .out pre { max-height: 22.5rem; } }
@media (min-width: 77.51rem) { .to-answer { display: none; } }
@media (max-width: 62.5rem) {
  .ref-frame { grid-template-columns: minmax(0, 1fr); }
  .ref-side { border: 0; border-bottom: 2px solid var(--color-ink); }
  .ref-stick { position: static; max-height: none; margin: 0; padding: 0; overflow: visible; }
  .ref-side summary { display: flex; align-items: center; justify-content: space-between; min-height: 56px; }
  .ref-side summary::after { content: "+"; font-size: 28px; font-weight: 400; } .ref-side [open] summary::after { content: "\2013"; }
  .ref-side details nav { padding: 0 4px 18px; } .ref-scroll { max-height: 55vh; margin: 0; padding: 0; }
  .ref-side li a { min-height: 44px; margin-left: 0; }
  .ref-cats { padding: 24px 0; } .ref-cats .cap { display: none; } .ref-cats .ref-find { margin-top: 0; }
  .ref-cats ul { display: flex; flex-wrap: wrap; gap: 0 20px; margin-top: 8px; } .ref-cats li a { padding: 0; text-decoration: underline; text-underline-offset: 0.18em; }
}
@media (max-width: 43.75rem) {
  .mast { --size: min(calc(100cqw / var(--nw)), 26rem); margin-bottom: calc(min((100vw - 2 * var(--gutter)) / var(--nw), 26rem) * var(--nt)); }
  .mast h1 { height: calc((var(--nl) * 0.9 - 0.102) * 1em); clip-path: inset(-1em -1em calc(var(--nt) * -2em) -1em); font-stretch: var(--ns); }
  .mast .on-narrow { display: inline; } .mast .on-wide { display: none; }
  .mast .intro, .ref-facts { grid-template-columns: minmax(0, 1fr); } .mast .tag { font-size: 23px; }
  .ref-main { padding-top: 28px; }
  .ref-facts li a { min-height: 44px; } .ref-facts dl div { grid-template-columns: 76px minmax(0, 1fr); }
  .send-form tbody tr { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 150px); gap: 4px 14px; padding: 12px 0; border-top: 1px solid var(--color-rule); }
  .send-form tbody :is(th, td, td.val) { width: auto; padding: 0; border: 0; }
  .send-form tbody td:nth-child(2) { grid-row: 2; grid-column: 1 / -1; }
  .api { grid-template-columns: minmax(0, 1fr); } .api li { grid-template-columns: minmax(0, 1fr); padding: 7px 0; }
  .api li a { padding: 4px 0; }
  .ref-next a { font-size: 22px; }
}
`

const htmlDocs = `
{{define "docs"}}{{template "top" .}}{{with .Body}}
<header class="mast {{$.Field}} field-bg" style="{{.Mast.Style}}">
<div class="intro">
<div><p class="tag">{{.Count}} APIs with {{.EndpointCount}} endpoints, every one under /v1.</p>
<p class="badge"><img src="/v1/badge/requests" alt="Requests this API has served" height="20"></p></div>
<p>Lookups use GET; endpoints that take a file or a document use POST. JSON answers come as <code>{ "data": ..., "meta": ... }</code>; image, PDF and audio endpoints return the file itself. No key needed for most: {{.Limit}} units a minute per address, {{.KeyLimit}} with a <a href="/keys">free key</a>.</p>
</div>
<h1>{{.Mast.HTML}}</h1>
</header>
<div class="container ref-frame">
<aside class="ref-side" aria-label="Find an API"><div class="ref-stick ref-cats">
<label class="cap if-js" for="docs-find">Find an API</label>
<input class="ref-find if-js" id="docs-find" type="search" placeholder="A name, a path or a word" autocomplete="off" data-filter="docs-list">
<nav aria-label="Categories"><ul>{{range .Categories}}<li><a href="#{{.ID}}">{{.Title}}</a></li>{{end}}</ul></nav>
</div></aside>
<div class="ref-main" id="docs-list">
<p class="ref-none" data-none role="status" hidden></p>
{{range .Categories}}<section class="dircat" id="{{.ID}}" data-section><h2>{{.Title}}</h2>
{{range .Groups}}<div class="api" data-item="{{.ID}}"><div><h3><a href="/docs/{{.ID}}">{{.Title}}</a></h3><p>{{.Tagline}}</p></div>
<ul>{{$id := .ID}}{{range .Endpoints}}<li><a href="/docs/{{$id}}#{{.Anchor}}"><code>{{.Methods}} {{.Path}}</code></a><span>{{.Summary}}{{with .Kind}} (returns {{.}}){{end}}</span></li>{{end}}</ul></div>
{{end}}</section>
{{end}}
</div>
</div>
<script src="/assets/docs.js" defer></script>
{{end}}{{template "bottom" .}}{{end}}

{{define "control"}}{{if eq .Control "select"}}{{$value := .Value}}<select class="if-js" name="{{.Name}}" aria-label="{{.Name}}">{{if not .Required}}<option value="">not set</option>{{end}}{{range .Choices}}<option{{if eq . $value}} selected{{end}}>{{.}}</option>{{end}}</select>
{{- else if eq .Control "area"}}<textarea class="if-js" name="{{.Name}}" aria-label="{{.Name}}" rows="3" spellcheck="false" placeholder="not set">{{.Value}}</textarea>
{{- else}}<input class="if-js" name="{{.Name}}" aria-label="{{.Name}}" value="{{.Value}}"{{if .Numeric}} inputmode="decimal"{{end}} spellcheck="false" autocapitalize="off" placeholder="not set">{{end}}{{with .Value}}<code class="if-plain">{{.}}</code>{{end}}{{end}}

{{define "tryform"}}<form class="send-form" autocomplete="off" novalidate onsubmit="return false" data-spec="{{.TryIt.Spec}}">
{{if or .TryIt.Rows .Upload .TryIt.Toggle}}<table>
<caption>Parameters<span class="if-js">. Change a value and send the request</span>.</caption>
<thead><tr><th scope="col">Name</th><th scope="col">What it is</th><th scope="col">Value</th></tr></thead>
<tbody>
{{range .TryIt.Rows}}<tr{{if .Wide}} class="wide"{{end}}><th scope="row"><code>{{.Name}}</code><small>in the {{.In}}{{if .Required}}, required{{end}}</small></th>
{{- if .Wide}}<td colspan="2"><span>{{.Doc}}{{if .Enum}} One of: {{join .Enum ", "}}.{{end}}{{if .Multi}} Here, one a line.{{end}}</span>{{template "control" .}}</td>
{{- else}}<td>{{.Doc}}{{if .Enum}} One of: {{join .Enum ", "}}.{{end}}</td><td class="val">{{template "control" .}}</td>{{end}}</tr>
{{end}}
{{- with .Upload}}<tr class="wide">
{{- if .JSON}}<th scope="row"><code>body</code><small>JSON</small></th><td colspan="2"><span>{{.Accepts}}</span><textarea class="if-js" data-body aria-label="JSON body" rows="5" spellcheck="false">{{$.ExampleBody}}</textarea><pre class="if-plain"><code>{{$.ExampleBody}}</code></pre></td>
{{- else}}<th scope="row"><code>file</code><small>the body, required</small></th><td colspan="2"><span>{{.Accepts}} Post the file as the request body, or as <code>multipart/form-data</code>{{if gt .Files 1}} with one field per file{{end}}.{{if .Sample}} <span class="if-js">Choose none to send </span><a href="/samples/{{.Sample}}">{{.Sample}}</a><span class="if-plain"> is a sample to try</span>.{{end}}</span><input class="if-js" type="file" data-file aria-label="File"{{if gt .Files 1}} multiple{{end}}></td>
{{- end}}</tr>
{{end}}
{{- if .TryIt.Toggle}}<tr class="wide"><th scope="row"><code>body</code><small>with POST</small></th><td colspan="2"><span>{{.Body}}{{if .TryIt.PlainBody}} Send it as <code>text/plain</code>, or as JSON <code>{"text": "..."}</code> with the other options beside it.{{end}}</span>
<label class="toggle if-js"><input type="checkbox" data-post> {{if .TryIt.OwnBody}}Send a body with POST{{else}}Send the text with POST, not in the address{{end}}</label>
{{- if .TryIt.OwnBody}}<textarea data-own aria-label="Body" rows="3" spellcheck="false" hidden>{{.TryIt.OwnBody}}</textarea>{{end}}</td></tr>
{{end}}</tbody></table>{{end}}
<div class="send-row if-js"><button type="submit" class="key key--primary">Send request</button>
{{range $i, $label := .TryIt.Tries}}<button type="button" class="linklike" data-demo="{{$i}}">{{$label}}</button>{{end}}
{{if or .TryIt.Rows .Upload}}<button type="button" class="linklike" data-reset>Back to the example</button>{{end}}</div>
<p class="send-state if-js" role="status"></p>
{{if and (not .Upload) (not .Key)}}<p class="if-plain"><a href="{{.URL}}">Open the example</a></p>{{end}}
</form>{{end}}

{{define "group"}}{{template "top" .}}{{with .Body}}
<header class="mast {{$.Field}} field-bg" style="{{.Mast.Style}}">
<div class="intro"><div><p class="crumbs"><a href="/docs">Docs</a> / <a href="/docs#{{.Category}}">{{.CategoryTitle}}</a></p><p class="tag">{{.Tagline}}</p></div>{{if .IntroOnField}}<p>{{.Intro}}</p>{{end}}</div>
<h1>{{.Mast.HTML}}<span class="visually-hidden"> API</span></h1>
</header>
<div class="container ref-frame">
<aside class="ref-side" aria-label="All APIs"><div class="ref-stick">
<details id="ref-all"><summary>All {{.Count}} APIs</summary><nav id="ref-list" aria-label="All APIs">
<label class="visually-hidden" for="ref-find">Find an API</label><input class="ref-find if-js" id="ref-find" type="search" placeholder="Find an API" autocomplete="off" data-filter="ref-list">
<div class="ref-scroll"><p class="ref-none" data-none role="status" hidden></p>
{{range .Categories}}<section data-section><h2>{{.Title}}</h2><ul>{{range .Groups}}<li data-item="{{.ID}} {{.Tagline}}"><a href="/docs/{{.ID}}"{{if eq .ID $.Body.ID}} aria-current="page"{{end}}>{{.Title}}</a></li>{{end}}</ul></section>
{{end}}</div></nav></details>
<script>if (matchMedia("(min-width: 62.51rem)").matches) document.getElementById("ref-all").open = true;</script>
</div></aside>
<article class="ref-main">
{{with .Going}}<p class="aside" id="retiring"><strong>This API is being retired. It works as before until {{.Until}}, and then stops.</strong> Few people use it. Each endpoint below says what to use instead. <a href="` + retirementPage + `">Everything that is going, and why</a></p>
{{end}}{{if not .IntroOnField}}<p class="ref-intro">{{.Intro}}</p>{{end}}
<div class="ref-facts">
<nav aria-label="On this page"><h2>On this page</h2><ul>{{range .Endpoints}}<li><a href="#{{.Anchor}}">{{.Summary}}</a></li>{{end}}{{if .Sources}}<li><a href="#source">Data source and licence</a></li>{{end}}{{if .Guides}}<li><a href="#guides">Guides</a></li>{{end}}{{if .Leaving}}<li><a href="#being-retired">Being retired</a></li>{{end}}</ul></nav>
<dl>
<div><dt>Base URL</dt><dd><code>{{.Origin}}</code></dd></div>
<div><dt>Key</dt><dd>{{if eq .KeyNeed "all"}}Needs a <a href="/signup">free API key</a>, sent as <code>X-API-Key</code> or <code>Authorization: Bearer &lt;key&gt;</code>.{{else if .KeyNeed}}Some endpoints here need a <a href="/signup">free API key</a>; they say so.{{else}}Not needed. <a href="/keys">A free key</a> raises the limit.{{end}}</dd></div>
<div><dt>Limit</dt><dd>{{.Limit}} units a minute per address, {{.KeyLimit}} per key. The <code>RateLimit-*</code> headers say what is left.</dd></div>
<div><dt>Answers</dt><dd>JSON: <code>{ "data", "meta" }</code>.{{if .ReturnsFiles}} Pictures and other files come back as they are.{{end}} Errors are <code>{ "error": { "code", "message" } }</code> with a matching HTTP status.</dd></div>
<div><dt>For AI</dt><dd><a href="/docs/{{.ID}}.md">This page as Markdown</a></dd></div>
</dl>
</div>
{{range .Endpoints}}
<section class="endpoint" id="{{.Anchor}}" aria-labelledby="{{.Anchor}}-h">
<div class="about">
<h2 id="{{.Anchor}}-h">{{.Summary}}</h2>
<p class="route"><span class="method">{{.Method}}</span>{{if .Post}}<span class="method">POST</span>{{end}} <code>{{.Path}}</code></p>
{{with .Retired}}<p class="aside">Stops on {{.Until}}. Instead: {{.Instead}}</p>{{end}}
{{if .Doc}}<p>{{.Doc}}</p>{{end}}
{{if .Returns}}<p>It {{.Returns}}; errors are JSON as everywhere else.</p>{{end}}
{{if .Key}}<p class="aside">Needs a <a href="/signup">free API key</a>, sent as <code>X-API-Key</code> or <code>Authorization: Bearer &lt;key&gt;</code>. A key gives {{$.Body.Quota}} model requests{{if .KeyOnly}} and {{$.Body.LLMTokens}} tokens{{end}} a day.<span class="if-js" data-key-note> Save one in this browser at <a href="/account">your account</a> and this page sends it too.</span></p>{{end}}
{{template "tryform" .}}
{{if .Private}}<p class="quiet">What you send here is never written to the log, and the answer is not cached.</p>{{end}}
{{if gt .Cost 1}}<p class="quiet">One request counts as {{.Cost}} units.</p>{{end}}
{{if .Post}}<p class="quiet">A POST body may be up to {{$.Body.BodyLimit}}.</p>{{end}}
</div>
<div class="proof">
<div class="example" data-url="{{.URL}}">
<div class="codebar if-js"><div class="tabs" role="tablist" aria-label="Request in">{{range $i, $s := .Samples}}<button type="button" role="tab" data-lang="{{.Lang}}" aria-selected="{{if $i}}false{{else}}true{{end}}">{{.Label}}</button>{{end}}</div><button type="button" class="copycode" data-copy="code">Copy</button></div>
{{range .Samples}}<div class="panel" data-lang="{{.Lang}}"><p class="panel-label">{{.Label}}</p><pre tabindex="0"><code>{{.Code}}</code></pre></div>
{{end}}</div>
<div class="result" id="{{.Anchor}}-answer">
<div class="resbar"><h3>Answer <span data-which>{{if and .Image (not .Upload)}}to the example{{else if .Sample}}sample{{if .Sample.Shortened}}, lists and long text shortened{{end}}{{end}}</span></h3><button type="button" class="linklike if-js" data-copy="answer"{{if not .Sample}} hidden{{end}}>Copy</button></div>
<div class="out">{{if and .Image (not .Upload)}}<img src="{{.Preview}}" alt="Example: {{.Summary}}" loading="lazy">
{{- else if .Sample}}<pre class="sample" tabindex="0"><code>{{.Sample.JSON}}</code></pre>
{{- else}}<p class="empty">{{.NoSample}}<span class="if-js"> Send the request to see one.</span></p>{{end}}</div>
</div>
</div>
</section>
{{end}}
{{if .Sources}}<section class="sources" id="source"><h2>Data source and licence</h2>{{range .Sources}}<p><a href="{{.URL}}">{{.Name}}</a>{{if .Version}}, {{.Version}}{{end}}. Retrieved {{.Retrieved}}. Licence: {{.Licence}}.{{if .Attribution}} {{.Attribution}}{{end}}</p>{{end}}</section>{{end}}
{{if .Guides}}<section class="sources" id="guides"><h2>Guides</h2>{{range .Guides}}<p class="guide"><a href="/guides/{{.Slug}}">{{.Title}}</a><span>{{.Description}}</span></p>{{end}}</section>{{end}}
{{if .Leaving}}<section class="sources" id="being-retired"><h2>Being retired</h2><p>These work as before until the date given, and then stop. <a href="` + retirementPage + `">What is going, and why</a></p>{{range .Leaving}}<p class="guide" id="{{.Anchor}}"><code>{{.Methods}} {{.Path}}</code><span>{{.Summary}}. Stops on {{.Retired.Until}}. Instead: {{.Retired.Instead}}</span></p>{{end}}</section>{{end}}
{{if not .Going}}<p class="aside">Using an AI assistant? <a href="/ai">Connect the MCP server</a> and it can call this API by itself. Want every endpoint on one bench? <a href="/play">Open the playground</a>.</p>{{end}}
<nav class="ref-next" aria-label="Previous and next API">{{with .Previous}}<a href="/docs/{{.ID}}"><span>Before</span>{{.Title}}</a>{{end}}{{with .Next}}<a class="after" href="/docs/{{.ID}}"><span>Next</span>{{.Title}}</a>{{end}}</nav>
</article>
</div>
<script src="/assets/docs.js" defer></script>
<script src="/assets/pow.js" defer></script>
<script src="/assets/try.js" defer></script>
{{end}}{{template "bottom" .}}{{end}}
`
