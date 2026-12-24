package api

// Pages that are mostly read: AI tools, the guides and the trust pages, with their styles.

const cssText = `
/* a reading page: contents at the side, a calm column, code and tables a little wider */
.pagehead h1.long { max-width: 20em; font-size: clamp(2.25rem, 5vw, 4.75rem); line-height: 1; }
.byline { margin-top: var(--space-md); font-size: var(--text-sm); }
.byline a { font-weight: 600; }
.reading { display: grid; grid-template-columns: var(--side-w) minmax(0, 1fr); gap: 0 var(--gap-columns); padding-top: var(--space-2xl); }
.reading > .contents { position: sticky; top: var(--space-lg); align-self: start; max-height: calc(100vh - 48px); overflow: auto; font-size: var(--text-sm); }
.contents h2 { padding-bottom: var(--space-xs); font-size: var(--text-sm); font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.4; }
.contents a { display: flex; align-items: center; min-height: 44px; padding: 6px 0; border-top: 1px solid var(--color-rule); line-height: 1.3; text-decoration: none; }
.contents a:hover { text-decoration: underline; text-decoration-thickness: 3px; }
.contents a:focus-visible { outline-offset: -3px; }
.reading > .prose { grid-column: 2; }
.prose { min-width: 0; }
.prose > * { max-width: 38em; }
.prose > :first-child { margin-top: 0; }
.prose > .codebox, .prose > pre, .prose > table, .prose > .paths { max-width: 60rem; }
.prose p, .prose li { line-height: 1.6; }
.prose p, .prose ul, .prose ol { margin: 1em 0 0; }
.prose ul, .prose ol { padding-left: 1.3em; }
.prose li + li { margin-top: 0.55em; }
.prose li::marker { color: var(--color-soft); }
.prose h2 { margin-top: 1.9em; font-size: var(--text-2xl); line-height: 1.1; }
.prose h3 { margin-top: 1.8em; }
.prose h2 + *, .prose h3 + * { margin-top: 0.7em; }
.prose p code, .prose li code, .prose td code { padding: 0.08em 0.18em; background: var(--color-tint); }
.prose > .codebox, .prose > pre, .prose > table { margin-top: 1.4em; margin-bottom: 1.6em; }
.prose > pre { border: 2px solid var(--color-ink); background: var(--color-paper); }
/* the script adds a 48px strip over a code box: hold its room so nothing below moves */
.js .prose > pre { margin-top: calc(1.4rem + 48px); }
.js .aibox .codebox:not(:has(> .strip)) { padding-top: 48px; }
.prose td, .prose th { padding-right: var(--space-lg); }
.prose td:last-child, .prose th:last-child { padding-right: 0; }
.prose td:first-child { font-weight: 600; }
.prose tbody tr:last-child td { border-bottom: 1px solid var(--color-rule); }
.prose .paths { columns: 2; column-gap: var(--gap-columns); padding: 0; list-style: none; }
.prose .paths li { margin: 0; padding: 7px 0; border-top: 1px solid var(--color-rule); break-inside: avoid; }
.prose .paths li code { padding: 0; background: none; }
.prose .endnote { margin-top: 3em; padding-top: var(--space-md); border-top: 2px solid var(--color-ink); }

/* the list of guides */
.guides { margin: 0; padding: 0; list-style: none; border-bottom: 1px solid var(--color-rule); }
.guides a { display: grid; grid-template-columns: minmax(0, 6fr) minmax(0, 7fr); gap: 4px var(--gap-columns); align-items: baseline; padding: 20px 0 21px; border-top: 1px solid var(--color-rule); text-decoration: none; }
.guides li:first-child a { border-top: 0; }
.guides strong { font-size: 1.5rem; font-weight: 700; font-stretch: 88%; line-height: 1.15; text-wrap: balance; }
.guides a:hover strong { text-decoration: underline; text-decoration-thickness: 3px; text-underline-offset: 0.18em; }
.guides span { max-width: 38em; color: var(--color-soft); line-height: 1.45; }

/* the AI page: the letter is the one on the home page's AI band */
.aihead { position: relative; overflow: hidden; }
.aihead > :not(.letter) { position: relative; }
.aihead .lead { max-width: min(30em, 52vw); } .aihead .address { max-width: min(46rem, 52vw); }
.letter { position: absolute; right: -5vw; top: 52%; font: 800 clamp(300px, 42vw, 720px)/0 "Poster Taml"; pointer-events: none; user-select: none; }
.address { max-width: 46rem; margin-top: var(--space-xl); }
.address .codebox { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; min-height: 64px; border-width: 1px 0; border-color: currentColor; background: none; }
.address .codebox pre { padding: 14px 12px 14px 0; font-size: clamp(1.05rem, 2vw, 1.5rem); font-weight: 500; white-space: pre-wrap; }
.address .codebox code { overflow-wrap: anywhere; }
.address .strip { order: 2; min-height: 0; border: 0; }
.address .strip > span { display: none; }
.address .strip .copy { border: 2px solid currentColor; }
.address .strip .copy:hover { background: var(--color-citron); color: var(--color-ink); }
.address .copy { min-width: 88px; }
.address p { margin-top: var(--space-md); color: #fff; font-size: var(--text-sm); max-width: 44em; }
.jump { display: flex; flex-wrap: wrap; gap: 0 26px; margin-top: var(--space-md); }
.jump a { display: inline-flex; align-items: center; min-height: 44px; font-weight: 600; }
.aibox > .lede { max-width: 38em; margin-top: var(--space-md); }
.client, .aihalf { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); gap: var(--space-md) var(--gap-columns); }
.client { padding: 28px 0 32px; border-top: 1px solid var(--color-rule); }
.jump + .client { margin-top: var(--space-md); border-top: 2px solid var(--color-ink); }
.client h3 { font-size: 1.625rem; font-weight: 800; font-stretch: 88%; line-height: 1.1; text-wrap: balance; }
.client p { max-width: 32em; margin-top: var(--space-xs); }
.client .key { margin-top: var(--space-md); }
.aibox pre { white-space: pre-wrap; overflow-wrap: anywhere; }
.aihalf p { max-width: 34em; margin-top: var(--space-md); }
.aihalf .codebox { align-self: start; }
.ask { columns: 2; column-gap: var(--gap-columns); margin: var(--space-lg) 0 0; padding: 0; list-style: none; }
.ask li { padding: 13px 0 14px; border-top: 1px solid var(--color-rule); font-size: var(--text-lg); font-weight: 500; line-height: 1.3; break-inside: avoid; }
.toolfind { display: none; }
.js .toolfind { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-xs) var(--space-md); margin-top: var(--space-lg); }
.toolfind label { font-weight: 700; }
.toolfind input { width: 20rem; max-width: 100%; min-height: 48px; padding: 0 14px; border: 2px solid var(--color-ink); background: var(--color-paper); }
.toolset { border-bottom: 2px solid var(--color-ink); }
.toolfind + .toolset { margin-top: var(--space-lg); border-top: 2px solid var(--color-ink); }
.toolset summary { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 14px; padding: 15px 40px 15px 0; position: relative; cursor: pointer; list-style: none; }
.toolset summary::-webkit-details-marker { display: none; }
.toolset summary::after { content: "+"; position: absolute; right: 0; top: 14px; font-size: 28px; line-height: 1; }
.toolset[open] summary::after { content: "\2013"; }
.toolset h3 { font-size: 1.625rem; font-weight: 800; font-stretch: 88%; line-height: 1.15; }
.toolset summary span { color: var(--color-soft); font-size: var(--text-sm); }
.toolset dl { margin: 0; }
.toolset dl > div { display: grid; grid-template-columns: 17rem minmax(0, 1fr); gap: 2px var(--gap-columns); padding: 12px 0; border-top: 1px solid var(--color-rule); }
.toolset dt { font-weight: 600; } .toolset dd { margin: 0; max-width: 52em; line-height: 1.45; }
.files { margin: var(--space-lg) 0 0; padding: 0; list-style: none; }
.files li { padding: 13px 0; border-top: 1px solid var(--color-rule); }
.files li a { font-weight: 600; }

@media (max-width: 61.25rem) {
  .reading { display: block; padding-top: var(--space-xl); }
  .reading > .contents { display: none; }
  .letter { display: none; }
  .aihead .lead, .aihead .address { max-width: 46rem; }
  .client, .aihalf { grid-template-columns: minmax(0, 1fr); }
  .guides a { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 43.75rem) {
  .prose .paths, .ask { columns: 1; }
  .prose > pre, .prose .codebox pre { font-size: 0.875rem; }
  .guides strong { font-size: 1.375rem; }
  .toolset dl > div { grid-template-columns: minmax(0, 1fr); }
  /* a table becomes a list of rows, each value under its column's name */
  .prose table, .prose tbody, .prose tr, .prose td { display: block; }
  .prose thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .prose tr { padding: 14px 0; border-top: 1px solid var(--color-rule); }
  .prose tbody tr:last-child { border-bottom: 1px solid var(--color-rule); }
  .prose td, .prose tbody tr:last-child td { padding: 0; border: 0; }
  .prose td + td { margin-top: 6px; }
  .prose td[data-label]::before { content: attr(data-label) ": "; color: var(--color-soft); font-size: var(--text-sm); }
}
`

const htmlText = `
{{define "ai"}}{{template "top" .}}{{with .Body}}
<header class="pagehead aihead {{$.Field}} field-bg">
<span class="letter" lang="ta" aria-hidden="true">அ</span>
<h1>Use ` + productName + ` from your AI assistant</h1>
<p class="lead">Connect the MCP server and your assistant can look up pincodes, IFSC codes, holidays and more by itself. Nothing to install, and no key for most tools.</p>
<div class="address">
<div class="codebox" data-label="MCP server address"><pre><code>{{.Endpoint}}</code></pre></div>
<p>Streamable HTTP, stateless, no login. Each of the {{len .Tools}} tools returns exactly what the matching REST endpoint returns. The model tools (OCR, speech, translation, embeddings and the like) need a <a href="/signup">free API key</a>, sent as a header: <a href="/guides/mcp-client">how to add it</a>.</p>
</div>
</header>
<div class="container">
<section class="sec aibox">
<h2>Add it to your client</h2>
<nav class="jump" aria-label="Clients">{{range .Clients}}<a href="#{{.ID}}">{{.Name}}</a>{{end}}</nav>
{{range .Clients}}<section class="client" id="{{.ID}}"><div><h3>{{.Name}}</h3><p>{{.Note}}</p>{{if .Button}}<a class="key" href="{{.ButtonURL}}">{{.Button}}</a>{{end}}</div><div class="codebox" data-label="{{.File}}"><pre><code>{{.Code}}</code></pre></div></section>
{{end}}</section>
<section class="sec aibox">
<div class="aihalf"><div>
<h2>Teach your coding agent the API</h2>
<p>The Agent Skill tells Claude Code, Codex, Copilot, Cursor, Gemini CLI and other agents when to use this API and how to call it. It is generated from the same catalog as these pages.</p>
</div><div>
<div class="codebox" data-label="Terminal"><pre><code>npx skills add {{.Repo}}</code></pre></div>
<p>Or download it and upload it where your assistant takes skills, such as claude.ai: <a href="/skills/{{.Name}}.zip">{{.Name}}.zip</a>. Read it first at <a href="/.well-known/agent-skills/{{.Name}}/SKILL.md">SKILL.md</a>. The skill is MIT-0.</p>
</div></div>
</section>
<section class="sec">
<h2>Try asking</h2>
<ul class="ask"><li>Which district and state is pincode 637001 in?</li><li>Which bank branch is IFSC SBIN0000001, and does it support RTGS?</li><li>Is 26 January 2026 a bank holiday in Tamil Nadu? What is the next working day?</li><li>Write 1,25,000.50 rupees in words in Hindi.</li><li>Is GSTIN 27AAPFU0939F1ZV well formed, and which state is it from?</li><li>Make a GST invoice PDF for 4 bags of rice at ₹2,150 each, 5% GST, from my Tamil Nadu shop to a buyer in Bengaluru.</li><li>Read the Tamil text in this photo.</li><li>Pull the text out of pages 2 to 4 of this PDF.</li><li>Remove the background from this product photo.</li><li>Translate this notice into Tamil and Hindi.</li><li>Is this Hinglish comment abusive?</li></ul>
</section>
<section class="sec aibox" id="tools">
<h2>All {{len .Tools}} tools</h2>
<p class="lede">To give your assistant fewer of them, name the sets you want in the address, such as <code>{{.Endpoint}}?tools=money,dates</code>.</p>
<div class="toolfind"><label for="toolfind">Find a tool</label><input id="toolfind" type="search" placeholder="gold, pdf, holiday" autocomplete="off"><span role="status" id="toolfound"></span></div>
{{range $i, $set := .Sets}}<details class="toolset"{{if not $i}} open{{end}}><summary><h3>{{.Title}}</h3><span>{{len .Tools}} tools, <code>tools={{.ID}}</code></span></summary><dl>
{{range .Tools}}<div><dt><code>{{.Name}}</code></dt><dd>{{.Description}}</dd></div>
{{end}}</dl></details>
{{end}}
<script>
(function () {
  var input = document.getElementById("toolfind"), found = document.getElementById("toolfound");
  var sets = Array.prototype.map.call(document.querySelectorAll(".toolset"), function (set) {
    return { el: set, first: set.open, rows: Array.prototype.map.call(set.querySelectorAll("dl > div"), function (row) {
      return { el: row, text: row.textContent.toLowerCase().replace(/_/g, " ") };
    }) };
  });
  input.addEventListener("input", function () {
    var words = input.value.toLowerCase().replace(/_/g, " ").split(/\s+/).filter(Boolean), total = 0;
    sets.forEach(function (set) {
      var shown = 0;
      set.rows.forEach(function (row) {
        var match = words.every(function (word) { return row.text.indexOf(word) >= 0; });
        row.el.hidden = !match;
        if (match) shown++;
      });
      set.el.hidden = !shown;
      set.el.open = words.length > 0 || set.first;
      total += shown;
    });
    found.textContent = !words.length ? "" : total ? total + (total === 1 ? " tool" : " tools") : "No tool matches. Try a shorter word.";
  });
})();
</script>
</section>
<section class="sec">
<h2>For other programs</h2>
<ul class="files">
<li><a href="/openapi.json">OpenAPI 3.1 description</a> for code generators and API clients</li>
<li><a href="/llms.txt">llms.txt</a> and <a href="/llms-full.txt">llms-full.txt</a>: the documentation for language models</li>
<li><a href="/mcp/server-card">MCP server card</a>, <a href="/.well-known/ai-catalog.json">AI catalog</a>, <a href="/.well-known/api-catalog">API catalog</a> and <a href="/.well-known/agent-skills/index.json">skills index</a> for automatic discovery</li>
<li>Every page is also Markdown: add <code>.md</code> to its address or send <code>Accept: text/markdown</code></li>
</ul>
</section>
</div>
{{end}}{{template "bottom" .}}{{end}}

{{define "contents"}}{{if gt (len .Contents) 1}}<nav class="contents" aria-labelledby="contents"><h2 id="contents">On this page</h2>{{range .Contents}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}</nav>
{{end}}{{end}}

{{define "guides"}}{{template "top" .}}
<header class="pagehead {{$.Field}} field-bg">
<h1>Guides</h1>
<p class="lead">Real tasks solved with ` + productName + `. Every request in them is tested, and the code is MIT-0: paste it anywhere.</p>
</header>
<div class="container page">
<ul class="guides">{{range .Body}}<li><a href="/guides/{{.Slug}}"><strong>{{.Title}}</strong><span>{{.Description}}</span></a></li>
{{end}}</ul>
</div>
{{template "bottom" .}}{{end}}

{{define "guide"}}{{template "top" .}}{{with .Body}}
<header class="pagehead {{$.Field}} field-bg">
<p class="crumbs"><a href="/guides">Guides</a></p>
<h1 class="long">{{.Guide.Title}}</h1>
<p class="lead">{{.Guide.Description}}</p>
<p class="byline">By <a href="` + authorURL + `" rel="author">` + authorName + `</a>, published {{.Guide.Published}}{{if ne .Guide.Updated .Guide.Published}}, updated {{.Guide.Updated}}{{end}}</p>
</header>
<div class="container reading">
{{template "contents" .Guide.Article}}<div class="prose">
{{.Guide.Article.HTML}}
{{if .Related}}<p class="endnote">APIs used: {{range $i, $g := .Related}}{{if $i}}, {{end}}<a href="/docs/{{$g.ID}}">{{$g.Title}}</a>{{end}}.</p>{{end}}
<p class="note">` + guideLicenceLine + ` Updated {{.Guide.Updated}}.</p>
</div>
</div>
{{end}}{{template "bottom" .}}{{end}}

{{define "prose"}}{{template "top" .}}{{with .Body}}
<header class="pagehead {{$.Field}} field-bg">
<h1 id="{{.TitleID}}">{{.Title}}</h1>
{{with .Lead}}<p class="lead">{{.}}</p>{{end}}
</header>
<div class="container reading">
{{template "contents" .}}<div class="prose">
{{.HTML}}
</div>
</div>
{{end}}{{template "bottom" .}}{{end}}
`
