package api

// The API reference: the directory at /docs and one page per API, with their styles.

const cssDocs = `
`

const htmlDocs = `
{{define "docs"}}{{template "top" .}}{{with .Body}}
<header class="pagehead {{$.Field}} field-bg">
<h1>API reference</h1>
<p class="lead">Every endpoint is under <code>/v1</code>. Lookups use GET; endpoints that take a file or a document use POST. JSON answers come as <code>{ "data": ..., "meta": ... }</code>; image, PDF and audio endpoints return the file itself. No key needed for most: {{.Limit}} units a minute per address, more with a <a href="/keys">free key</a>.</p>
<p><img src="/v1/badge/requests" alt="Requests this API has served"></p>
<nav class="chips" aria-label="Categories">{{range .Categories}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}</nav>
</header>
<div class="container page">
{{range .Categories}}<section class="dircat" id="{{.ID}}"><h2>{{.Title}}</h2><div class="dirs">
{{range .Groups}}<div class="dir"><h3><a href="/docs/{{.ID}}">{{.Title}}</a></h3><p>{{.Tagline}}</p>
<ul>{{range .Endpoints}}<li><code>{{.Methods}} {{.Path}}</code><span>{{.Summary}}{{with .Kind}} (returns {{.}}){{end}}</span></li>{{end}}</ul></div>
{{end}}</div></section>
{{end}}
</div>
{{end}}{{template "bottom" .}}{{end}}

{{define "group"}}{{template "top" .}}{{with .Body}}
<header class="pagehead {{$.Field}} field-bg">
<p class="crumbs"><a href="/docs">Docs</a> / {{.CategoryTitle}}</p>
<h1>{{.Title}} API</h1>
<p class="lead">{{.Tagline}}</p>
</header>
<div class="container docs">
<article class="article">
<p>{{.Intro}}</p>
<div class="facts-row"><span>Base URL <code>{{.Origin}}</code></span><span><a href="/keys">No key needed</a> for most</span><span>{{.Limit}} units a minute, {{.KeyLimit}} with a free key</span><span><a href="/docs/{{.ID}}.md">This page as Markdown</a></span></div>
{{if gt (len .Endpoints) 1}}<nav class="chips" aria-label="Endpoints">{{range .Endpoints}}<a href="#{{.Anchor}}">{{.Summary}}</a>{{end}}</nav>{{end}}
{{range .Endpoints}}
<section class="endpoint" id="{{.Anchor}}">
<h2>{{.Summary}}</h2>
<p class="route"><span class="method">{{.Method}}</span><span>{{.Path}}</span>{{if .Post}}<span class="method">POST</span>{{end}}</p>
{{if .Doc}}<p>{{.Doc}}</p>{{end}}
{{if .Post}}<p>Also takes POST: {{.Body}} Send it as <code>text/plain</code>, or as JSON <code>{"text": "..."}</code> with the other options beside it, up to {{$.Body.BodyLimit}}.</p>{{end}}
{{with .Upload}}<p>Send: {{.Accepts}}{{if not .JSON}} Post the file as the request body, or as <code>multipart/form-data</code>{{if gt .Files 1}} with one field per file{{end}}.{{end}}{{if .Sample}} Try it with <a href="/samples/{{.Sample}}">this sample</a>.{{end}}</p>{{end}}
{{if .Returns}}<p>The answer {{.Returns}}; errors are JSON as everywhere else.</p>{{end}}
{{if .KeyOnly}}<p class="aside">Needs a <a href="/signup">free API key</a>, sent as <code>Authorization: Bearer &lt;key&gt;</code> or <code>X-API-Key</code>, from the start. With a key: {{$.Body.Quota}} model requests and {{$.Body.LLMTokens}} tokens a day.</p>{{else if .Key}}<p class="aside">Model endpoint: it will need a <a href="/signup">free API key</a>, sent as <code>Authorization: Bearer &lt;key&gt;</code> or <code>X-API-Key</code>. Until the date on <a href="/keys">API keys</a> it answers without one and says so in the <code>X-Key-Notice</code> header. With a key: {{$.Body.Quota}} model requests a day.</p>{{end}}
{{if .Private}}<p class="note">What you send here is never written to the log, and the answer is not cached.</p>{{end}}
{{if or .PathParams .Query}}<table class="params"><thead><tr><th>Parameter</th><th>Description</th></tr></thead><tbody>
{{range .PathParams}}<tr><th><code>{{.Name}}</code><small>path, required</small></th><td>{{.Doc}}{{if .Enum}} One of: {{join .Enum ", "}}.{{end}}</td></tr>
{{end}}{{range .Query}}<tr><th><code>{{.Name}}</code><small>query{{if .Required}}, required{{end}}</small></th><td>{{.Doc}}{{if .Enum}} One of: {{join .Enum ", "}}.{{end}}</td></tr>
{{end}}</tbody></table>{{end}}
<div class="example">
<div class="tabs" role="tablist">{{range .Samples}}<button type="button" role="tab" data-lang="{{.Lang}}">{{.Label}}</button>{{end}}</div>
{{range .Samples}}<div class="panel" data-lang="{{.Lang}}"><p class="panel-label">{{.Label}}</p><div class="codebox" data-label="{{.Label}}"><pre><code>{{.Code}}</code></pre></div></div>
{{end}}</div>
{{if and .Upload .Upload.JSON}}<p class="label">invoice.json</p><div class="codebox" data-label="invoice.json"><pre><code>{{.ExampleBody}}</code></pre></div>{{end}}
{{.TryIt}}
{{if and .Image (not .Upload)}}<p class="label">Result</p><div class="preview"><img src="{{.Preview}}" alt="Example: {{.Summary}}" loading="lazy"></div>
{{else if .Sample}}<p class="label">Response{{if .Sample.Shortened}}, with lists and long text shortened{{end}}</p><div class="codebox" data-label="JSON"><pre class="sample" tabindex="0"><code>{{.Sample.JSON}}</code></pre></div>
{{end}}</section>
{{end}}
{{if .Sources}}<section class="sources"><h2>Data source</h2>{{range .Sources}}<p><a href="{{.URL}}">{{.Name}}</a>{{if .Version}}, {{.Version}}{{end}}. Retrieved {{.Retrieved}}. Licence: {{.Licence}}.{{if .Attribution}} {{.Attribution}}{{end}}</p>{{end}}</section>{{end}}
{{if .Guides}}<section class="sources"><h2>Guides</h2>{{range .Guides}}<p><a href="/guides/{{.Slug}}">{{.Title}}</a></p>{{end}}</section>{{end}}
<p class="aside">Using an AI assistant? <a href="/ai">Connect the MCP server</a> and it can call this API by itself. Want every endpoint on one bench? <a href="/play">Open the playground</a>.</p>
<script src="/assets/try.js" defer></script>
</article>
<aside class="side" aria-label="All APIs">{{range .Categories}}<h2>{{.Title}}</h2>{{range .Groups}}<a href="/docs/{{.ID}}"{{if eq .ID $.Body.ID}} aria-current="page"{{end}}>{{.Title}}</a>{{end}}{{end}}</aside>
</div>
{{end}}{{template "bottom" .}}{{end}}
`
