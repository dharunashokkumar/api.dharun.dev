package api

// Pages that are mostly read: AI tools, the guides and the trust pages, with their styles.

const cssText = `
`

const htmlText = `
{{define "ai"}}{{template "top" .}}{{with .Body}}
<header class="pagehead {{$.Field}} field-bg">
<h1>Use ` + productName + ` from your AI assistant</h1>
<p class="lead">Connect the MCP server and your assistant can look up pincodes, IFSC codes, holidays and more by itself. No key needed for most tools, nothing to install.</p>
</header>
<div class="container page">
<div class="article wide">
<div class="codebox" data-label="MCP server address"><pre><code>{{.Endpoint}}</code></pre></div>
<p class="note">Streamable HTTP, stateless, no authentication. Each of the {{len .Tools}} tools returns exactly what the matching REST endpoint returns.</p>
<div class="clients">{{range .Clients}}<section class="client"><h2 class="t">{{.Name}}</h2><p>{{.Note}}</p><div class="codebox" data-label="{{.Name}}"><pre><code>{{.Code}}</code></pre></div>{{if .Button}}<a class="key" href="{{.ButtonURL}}">{{.Button}}</a>{{end}}</section>
{{end}}</div>
<div class="measure">
<h2>Teach your coding agent the API</h2>
<p>The Agent Skill tells Claude Code, Codex, Copilot, Cursor, Gemini CLI and other agents when to use this API and how to call it. It is generated from the same catalog as these pages.</p>
<div class="codebox" data-label="Agent Skill"><pre><code>npx skills add {{.Repo}}</code></pre></div>
<p>Or download it and upload it where your assistant takes skills, such as claude.ai: <a href="/skills/{{.Name}}.zip">{{.Name}}.zip</a>. Read it first at <a href="/.well-known/agent-skills/{{.Name}}/SKILL.md">SKILL.md</a>. The skill is MIT-0.</p>
<h2>Try asking</h2>
<ul><li>Which district and state is pincode 637001 in?</li><li>Which bank branch is IFSC SBIN0000001, and does it support RTGS?</li><li>Is 26 January 2026 a bank holiday in Tamil Nadu? What is the next working day?</li><li>Write 1,25,000.50 rupees in words in Hindi.</li><li>Is GSTIN 27AAPFU0939F1ZV well formed, and which state is it from?</li><li>Make a GST invoice PDF for 4 bags of rice at ₹2,150 each, 5% GST, from my Tamil Nadu shop to a buyer in Bengaluru.</li><li>Read the Tamil text in this photo.</li><li>Pull the text out of pages 2 to 4 of this PDF.</li><li>Remove the background from this product photo.</li><li>Translate this notice into Tamil and Hindi.</li><li>Is this Hinglish comment abusive?</li></ul>
</div>
<h2>Tools</h2>
<table class="params"><thead><tr><th>Tool</th><th>What it does</th></tr></thead><tbody>
{{range .Tools}}<tr><th><code>{{.Name}}</code></th><td>{{.Description}}</td></tr>
{{end}}</tbody></table>
<div class="measure">
<h2>For other programs</h2>
<ul>
<li><a href="/openapi.json">OpenAPI 3.1 description</a> for code generators and API clients</li>
<li><a href="/llms.txt">llms.txt</a> and <a href="/llms-full.txt">llms-full.txt</a>: the documentation for language models</li>
<li><a href="/mcp/server-card">MCP server card</a>, <a href="/.well-known/ai-catalog.json">AI catalog</a>, <a href="/.well-known/api-catalog">API catalog</a> and <a href="/.well-known/agent-skills/index.json">skills index</a> for automatic discovery</li>
<li>Every page is also Markdown: add <code>.md</code> to its address or send <code>Accept: text/markdown</code></li>
</ul>
</div>
</div>
</div>
{{end}}{{template "bottom" .}}{{end}}

{{define "guides"}}{{template "top" .}}
<header class="pagehead {{$.Field}} field-bg">
<h1>Guides</h1>
<p class="lead">Real tasks solved with ` + productName + `. Every request in them is tested, and the code is MIT-0: paste it anywhere.</p>
</header>
<div class="container page">
<ul class="rows">{{range .Body}}<li><a href="/guides/{{.Slug}}"><strong class="t">{{.Title}}</strong><span>{{.Description}}</span></a></li>{{end}}</ul>
</div>
{{template "bottom" .}}{{end}}

{{define "guide"}}{{template "top" .}}{{with .Body}}
<div class="container page">
<div class="article prose">
<p class="crumbs"><a href="/guides">Guides</a></p>
<h1>{{.Guide.Title}}</h1>
<p class="lead">{{.Guide.Description}}</p>
<p class="byline">By <a href="` + authorURL + `" rel="author">` + authorName + `</a> · published {{.Guide.Published}}{{if ne .Guide.Updated .Guide.Published}}, updated {{.Guide.Updated}}{{end}}</p>
{{.Guide.HTML}}
<p class="note">` + guideLicenceLine + ` Updated {{.Guide.Updated}}.</p>
{{if .Related}}<p class="aside">APIs used: {{range $i, $g := .Related}}{{if $i}}, {{end}}<a href="/docs/{{$g.ID}}">{{$g.Title}}</a>{{end}}.</p>{{end}}
</div>
</div>
{{end}}{{template "bottom" .}}{{end}}

{{define "prose"}}{{template "top" .}}
<div class="container page">
<div class="article prose">
<p class="crumbs"><a href="/">` + productName + `</a></p>
{{.Body}}
</div>
</div>
{{template "bottom" .}}{{end}}
`
