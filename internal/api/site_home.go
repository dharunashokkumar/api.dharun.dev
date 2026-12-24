package api

// The home page: its template and the styles only it uses (loaded on / alone).

const cssHome = `
`

const htmlHome = `
{{define "home"}}{{template "top" .}}{{$origin := .Origin}}{{with .Body}}
<section class="container hero" aria-labelledby="hero-title">
<div>
<h1 id="hero-title">Free APIs for India.</h1>
<p class="lead">Pincodes, IFSC, GSTIN, holidays and Indian-language tools. No key needed to start; a free key raises the limits.</p>
<div class="actions"><a class="key key--primary" href="/docs">Browse the APIs</a><a class="key" href="/ai">Use with AI</a></div>
</div>
<figure class="console" aria-label="A request to this server and its answer">
<div class="codebox" data-label="Request"><pre><code>curl {{.Example}}</code></pre></div>
{{with .Sample}}<div class="codebox" data-label="Response"><pre class="sample" tabindex="0"><code>{{.JSON}}</code></pre></div>{{end}}
</figure>
</section>

<section class="container film" id="film" aria-labelledby="film-title">
<h2 id="film-title">See it in thirty seconds.</h2>
<video controls playsinline preload="none" width="1920" height="1080" poster="` + filmPoster + `" src="` + filmPath + `" aria-label="` + filmDescription + `"></video>
</section>

<section class="container facts">
<div><h2 class="t">No key to start</h2><p>Call it from your server or straight from a browser. CORS is open, and every answer has the same <code>{ data, meta }</code> shape. A <a href="/keys">free key</a> raises the limits.</p></div>
<div><h2 class="t">Open source</h2><p>The code is on GitHub under AGPL-3.0. Every response names its data source, its version and its licence.</p></div>
<div><h2 class="t">Private by default</h2><p>No cookies, no ads, no IP addresses in the logs. Personal values you send are never logged. <a href="/privacy">Details</a></p></div>
</section>

<section class="sec" id="apis"><div class="container">
<div class="head head-split"><h2>Every API.</h2><p class="lead">{{.Count}} APIs in one shape. Each has its own page with parameters, a real response and code to copy.</p></div>
{{range .Categories}}<div class="cat"><h3>{{.Title}}</h3><ul>{{range .Groups}}<li><a href="/docs/{{.ID}}"><strong>{{.Title}}</strong><span>{{.Tagline}}</span></a></li>{{end}}</ul></div>
{{end}}</div></section>

<section class="band"><div class="container split">
<div class="split-text">
<h2>Ready for AI assistants.</h2>
<p class="lead">Connect the MCP server and Claude, ChatGPT, Cursor or VS Code can look up Indian data on their own. Add the Agent Skill and your coding agent knows the whole API.</p>
<a class="key" href="/ai">Set it up</a>
</div>
<div class="split-visual">
<div class="codebox" data-label="MCP server"><pre><code>claude mcp add --transport http ` + mcpName + ` {{$origin}}/mcp</code></pre></div>
<div class="codebox" data-label="Agent Skill"><pre><code>npx skills add {{.Repo}}</code></pre></div>
</div>
</div></section>

<section class="sec-l"><div class="container">
<div class="head head-split"><h2>Guides.</h2><p class="lead">Real tasks, solved with code you can paste.</p></div>
<ul class="guides">{{range .Guides}}<li><a href="/guides/{{.Slug}}"><strong class="t">{{.Title}}</strong><span>{{.Description}}</span></a></li>{{end}}</ul>
</div></section>

<section class="sec"><div class="container faqs">
<h2>Questions.</h2>
<div class="faq-list">{{range .FAQs}}<details class="faq"><summary>{{.Question}}</summary><p>{{.Answer}}</p></details>
{{end}}</div>
</div></section>
{{end}}{{template "bottom" .}}{{end}}
`
