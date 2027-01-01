package api

// The layout every HTML page shares: head, header, footer, styles and the small script
// for code tabs, copy buttons, JSON colouring and the footer's address. The design is
// "Scripts" (2026-12-24): one dark ink, three flat fields (pink, citron, ink), white for
// reading, and one type family, Anek, drawn across the Indian scripts. A page opens on a
// field that holds the navigation and its title; below it, everything is ink on white.
// Styles for one kind of page live beside its template: site_home.go, site_docs.go,
// site_text.go and site_app.go. The fonts are served from this binary (webfonts.go); the
// one thing loaded from elsewhere is the cookieless page counter (analyticsTag).

const cssTokens = `:root {
  color-scheme: light;
  --space-3xs: 2px; --space-2xs: 4px; --space-xs: 8px; --space-sm: 12px; --space-md: 16px; --space-lg: 24px; --space-xl: 40px; --space-2xl: 56px; --space-3xl: 96px;
  --text-xs: 0.9rem; --text-sm: 1rem; --text-md: 1.125rem; --text-lg: 1.25rem; --text-xl: 1.5rem; --text-2xl: clamp(1.75rem, 1.2vw + 1.2rem, 2.25rem);
  --text-section: clamp(2rem, 3.6vw, 3.375rem); --text-display: clamp(2.75rem, 7.2vw, 6.75rem); --text-title: 1.25rem; --text-lead: clamp(1.125rem, 0.6vw + 0.95rem, 1.375rem);
  --ease-out: cubic-bezier(0.2, 0.7, 0.2, 1); --dur-micro: 120ms; --dur-short: 200ms;
  --gutter: clamp(16px, 2.6vw, 40px); --gap-columns: clamp(24px, 3.4vw, 56px); --section-gap: clamp(56px, 7vw, 104px); --side-w: 260px;
  --z-sticky: 200; --z-menu: 300; --z-toast: 500;
  --color-ink: #05302F; --color-soft: #3C5C5A; --color-rule: #C9D6D2; --color-edge: #6F8B87; --color-tint: #EFF4F1; --color-paper: #fff;
  --color-pink: #FF8ABA; --color-citron: #E9E42B; --color-error: #A3122F; --color-success: #0B6B3A;
  --font-text: "Anek Latin", "Anek Text", "Digits", system-ui, sans-serif;
  --font-code: "Red Hat Mono", "Anek Text", ui-monospace, "SF Mono", Menlo, Consolas, monospace;
}
`

const cssBase = `*, *::before, *::after { box-sizing: border-box; }
html, body { overflow-x: clip; }
html { -webkit-text-size-adjust: 100%; scroll-padding-top: var(--space-lg); }
body { margin: 0; background: var(--color-paper); color: var(--color-ink); font: 400 var(--text-md)/1.5 var(--font-text); font-kerning: normal; }
::selection { background: var(--color-citron); color: var(--color-ink); }
:focus-visible { outline: 3px solid currentColor; outline-offset: 3px; }
a { color: inherit; text-decoration-thickness: 1px; text-underline-offset: 0.18em; }
a:hover { text-decoration-thickness: 3px; }
h1, h2, h3 { margin: 0; font-weight: 800; font-stretch: 88%; letter-spacing: -0.015em; line-height: 1.02; overflow-wrap: break-word; min-width: 0; text-wrap: balance; }
h1 { font-size: var(--text-display); } h2 { font-size: var(--text-section); } h3 { font-size: var(--text-title); font-weight: 700; font-stretch: 100%; letter-spacing: 0; line-height: 1.25; }
p { margin: 0; text-wrap: pretty; }
.lead { font-size: var(--text-lead); line-height: 1.35; max-width: 38em; }
b, strong { font-weight: 700; }
img, video { max-width: 100%; height: auto; display: block; }
svg { display: block; }
[hidden] { display: none !important; }
button, input, select, textarea { font: inherit; color: inherit; border-radius: 0; }
.container { width: 100%; padding-inline: var(--gutter); }
.visually-hidden { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
.skip { position: absolute; left: var(--space-md); top: -100px; z-index: var(--z-toast); padding: var(--space-sm) var(--space-md); background: var(--color-ink); color: #fff; }
.skip:focus-visible { top: var(--space-md); }
@media (prefers-reduced-motion: reduce) { *, *::before, *::after { animation-duration: 0.01ms !important; animation-iteration-count: 1 !important; transition-duration: 0.01ms !important; scroll-behavior: auto !important; } }
`

const cssPage = `
/* The three fields. Anything on a field uses its --bg and --fg. */
.f-pink { --bg: var(--color-pink); --fg: var(--color-ink); } .f-citron { --bg: var(--color-citron); --fg: var(--color-ink); } .f-ink { --bg: var(--color-ink); --fg: var(--color-citron); }
.field-bg { background: var(--bg); color: var(--fg); }

/* navigation, on the page's field */
.nav { display: flex; align-items: center; gap: 8px 26px; padding: 10px var(--gutter); font-weight: 600; font-size: 17px; }
.nav a { display: inline-flex; align-items: center; min-height: 44px; text-decoration: none; white-space: nowrap; }
.nav a:hover, .nav a[aria-current] { text-decoration: underline; text-decoration-thickness: 3px; text-underline-offset: 0.25em; }
.nav .brand { margin-right: auto; font-weight: 800; font-size: 24px; font-stretch: 88%; letter-spacing: -0.01em; }
.nav .brand:hover { text-decoration: none; }
.nav .nav-key { padding: 0 14px; border: 2px solid currentColor; }
.nav .nav-key:hover, .nav .nav-key[aria-current] { background: var(--fg); color: var(--bg); text-decoration: none; }
.nav details { display: none; position: relative; }
.nav summary { display: flex; align-items: center; min-height: 44px; padding: 0 4px; cursor: pointer; list-style: none; text-decoration: underline; text-underline-offset: 0.2em; }
.nav summary::-webkit-details-marker { display: none; }
.nav details div { position: absolute; right: 0; top: 48px; z-index: var(--z-menu); display: grid; width: 210px; padding: 8px 20px; border: 2px solid var(--color-ink); background: var(--color-paper); color: var(--color-ink); }

/* a page's title, on the same field as the navigation */
.pagehead { margin-top: -1px; padding: clamp(16px, 2.4vw, 36px) var(--gutter) clamp(28px, 3.4vw, 52px); }
.pagehead h1 { max-width: 16em; line-height: 0.96; }
.pagehead .lead { margin-top: var(--space-md); }
.crumbs { margin-bottom: var(--space-sm); font-size: var(--text-sm); font-weight: 600; }
.crumbs a { display: inline-flex; align-items: center; min-height: 32px; }
.page { padding-top: var(--space-xl); }
.sec { padding-top: var(--section-gap); }

/* buttons */
.key { display: inline-flex; align-items: center; justify-content: center; min-height: 48px; padding: 0 22px; border: 2px solid var(--color-ink); background: var(--color-paper); color: var(--color-ink); font: 700 var(--text-md)/1.1 var(--font-text); text-decoration: none; cursor: pointer; transition: background-color var(--dur-micro), color var(--dur-micro); }
.key:hover, .key--primary { background: var(--color-ink); color: #fff; }
.key--primary:hover { background: var(--color-citron); color: var(--color-ink); }
.key:focus-visible, .copy:focus-visible { outline-color: var(--color-ink); }
.f-ink .key:focus-visible, .f-ink .copy:focus-visible { outline-color: var(--color-citron); }
.key--small { min-height: 44px; padding: 0 var(--space-md); font-size: var(--text-sm); }
.key--danger { border-color: var(--color-error); color: var(--color-error); }
.key--danger:hover { background: var(--color-error); color: #fff; }
.key:disabled, .copy:disabled { opacity: 0.55; cursor: not-allowed; }
.key[aria-busy=true] { opacity: 1; cursor: progress; }
.key[aria-busy=true]::before { content: ""; width: 1em; height: 1em; margin-right: 10px; border: 2px solid; border-right-color: transparent; border-radius: 50%; animation: key-busy 0.8s linear infinite; }
@keyframes key-busy { to { transform: rotate(1turn); } }
.actions, .row { display: flex; flex-wrap: wrap; gap: var(--space-sm); align-items: center; }

/* code: ink on white in an ink frame; answers on the tint */
code, pre, kbd { font-family: var(--font-code); font-stretch: 100%; }
code { font-size: 0.89em; overflow-wrap: anywhere; }
pre { margin: 0; padding: var(--space-md) 18px; background: var(--color-tint); font-size: 0.95rem; line-height: 1.6; tab-size: 2; overflow: auto; }
pre code { font-size: inherit; overflow-wrap: normal; }
pre.sample { max-height: 27.5rem; white-space: pre-wrap; overflow-wrap: anywhere; }
pre.sample code { overflow-wrap: anywhere; }
.j-s { font-weight: 600; } .j-n { color: var(--color-success); font-weight: 600; }
.codebox { min-width: 0; border: 2px solid var(--color-ink); background: var(--color-paper); }
.codebox pre { background: none; }
.codebox pre.sample { background: var(--color-tint); }
.strip { display: flex; align-items: stretch; justify-content: space-between; gap: var(--space-sm); min-height: 46px; border-bottom: 2px solid var(--color-ink); font-size: var(--text-sm); font-weight: 600; }
.strip > span { display: flex; align-items: center; padding: 4px var(--space-md); min-width: 0; }
.copy { min-height: 44px; padding: 0 var(--space-md); border: 2px solid currentColor; background: none; color: inherit; font: 600 var(--text-sm)/1 var(--font-text); cursor: pointer; flex: none; }
.copy:hover { background: var(--color-ink); color: #fff; }
.strip .copy { border-width: 0 0 0 2px; border-color: var(--color-ink); }
.tabs { display: none; flex-wrap: wrap; border: 2px solid var(--color-ink); border-bottom: 0; background: var(--color-paper); }
.js .tabs { display: flex; }
.tabs button { min-height: 46px; padding: 0 15px; border: 0; background: none; font-weight: 600; font-size: var(--text-sm); cursor: pointer; }
.tabs button:hover { text-decoration: underline; text-underline-offset: 0.2em; }
.tabs button[aria-selected=true] { background: var(--color-ink); color: #fff; }
.tabs button:focus-visible { outline-offset: -5px; }
.panel { margin-top: var(--space-sm); }
.js .panel { display: none; margin-top: 0; } .js .panel.on { display: block; } .js .panel-label { display: none; }
.label, .panel-label { margin: var(--space-lg) 0 var(--space-xs); font-weight: 700; }

/* text parts */
.note { max-width: 44em; color: var(--color-soft); font-size: var(--text-sm); }
.aside { max-width: 46em; padding-left: 18px; border-left: 6px solid var(--color-citron); }
.links-plain { margin: 0; padding: 0; list-style: none; }
table { width: 100%; border-collapse: collapse; line-height: 1.4; }
th, td { padding: 12px 14px 12px 0; border-top: 1px solid var(--color-rule); text-align: left; vertical-align: top; font-weight: 400; }
thead th { border-top: 0; color: var(--color-soft); font-size: var(--text-sm); }
tbody th { font-weight: 600; }
.faq { border-bottom: 1px solid var(--color-rule); }
.faq summary { display: flex; justify-content: space-between; gap: 20px; padding: 15px 0; cursor: pointer; list-style: none; font-size: 22px; font-weight: 700; line-height: 1.25; }
.faq summary::-webkit-details-marker { display: none; }
.faq summary::after { content: "+"; font-weight: 400; font-size: 28px; line-height: 1; }
.faq[open] summary::after { content: "\2013"; }
.faq p { max-width: 40em; padding: 0 40px 22px 0; }

/* footer: a citron field that ends in the address */
.foot { margin-top: clamp(64px, 8vw, 120px); padding: 44px var(--gutter) 0; overflow: hidden; }
.foot .links { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 20px 32px; }
.foot h2 { font-size: var(--text-sm); font-weight: 400; font-stretch: 100%; letter-spacing: 0; line-height: 1.4; }
.foot .links a { display: flex; align-items: center; min-height: 44px; font-size: 19px; font-weight: 600; text-decoration: none; }
.foot .links a:hover { text-decoration: underline; text-decoration-thickness: 3px; }
.foot .fine { max-width: 60em; margin-top: 26px; font-size: var(--text-sm); }
/* "api.dharun.dev" at weight 800 and full width is 8.47 ems wide, so it spans the page without a script */
.foot .host { margin: 34px 0 0 -0.02em; font-weight: 800; font-stretch: 125%; font-size: calc((100vw - 2 * var(--gutter)) / 8.5); line-height: 0.95; letter-spacing: 0; white-space: nowrap; }

@media (max-width: 61.25rem) {
  .nav > a:not(.brand):not(.nav-key) { display: none; }
  .nav details { display: block; }
}
@media (max-width: 43.75rem) {
  .nav { gap: 14px; } .nav .nav-key { padding: 0 10px; font-size: 16px; }
  .foot .links { grid-template-columns: 1fr 1fr; }
  .tabs button { padding: 0 12px; }
  .faq p { padding-right: 0; }
}
`

const siteCSS = fontFaces + cssTokens + cssBase + cssPage + cssApp + cssDocs + cssText

// siteJS adds code tabs (the chosen language is remembered in this browser only), a
// strip with a copy button over every code block, and colour for JSON answers. Without
// it every code sample is simply shown.
const siteJS = `
(function () {
  var key = "india-api-lang", chosen = null;
  try { chosen = localStorage.getItem(key); } catch (e) {}
  function pick(lang) {
    document.querySelectorAll(".example").forEach(function (example) {
      var panels = example.querySelectorAll(".panel");
      var use = example.querySelector('.panel[data-lang="' + lang + '"]') ? lang : panels[0].getAttribute("data-lang");
      panels.forEach(function (panel) { panel.classList.toggle("on", panel.getAttribute("data-lang") === use); });
      example.querySelectorAll(".tabs button").forEach(function (button) {
        button.setAttribute("aria-selected", button.getAttribute("data-lang") === use ? "true" : "false");
      });
    });
  }
  function escape(text) { return text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;"); }
  document.querySelectorAll("pre.sample code").forEach(function (code) {
    var text = code.textContent, out = "", last = 0, match;
    var token = /("(?:\\.|[^"\\])*")(\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g;
    while ((match = token.exec(text))) {
      out += escape(text.slice(last, match.index));
      if (match[2]) out += escape(match[0]);
      else out += '<span class="' + (match[1] ? "j-s" : "j-n") + '">' + escape(match[0]) + "</span>";
      last = token.lastIndex;
    }
    code.innerHTML = out + escape(text.slice(last));
  });
  document.querySelectorAll(".prose > pre").forEach(function (pre) {
    var box = document.createElement("div"), language = pre.querySelector("code[class*=language-]");
    box.className = "codebox";
    if (language) box.setAttribute("data-label", language.className.replace(/.*language-(\S+).*/, "$1"));
    pre.parentNode.insertBefore(box, pre);
    box.appendChild(pre);
  });
  document.querySelectorAll(".codebox").forEach(function (box) {
    var strip = document.createElement("div"), label = document.createElement("span"), button = document.createElement("button");
    strip.className = "strip";
    label.textContent = box.getAttribute("data-label") || "";
    button.type = "button";
    button.className = "copy";
    button.textContent = "Copy";
    strip.appendChild(label);
    strip.appendChild(button);
    box.insertBefore(strip, box.firstChild);
  });
  document.addEventListener("click", function (event) {
    var tab = event.target.closest(".tabs button");
    if (tab) {
      pick(tab.getAttribute("data-lang"));
      try { localStorage.setItem(key, tab.getAttribute("data-lang")); } catch (e) {}
    }
    var copy = event.target.closest(".copy");
    if (copy && navigator.clipboard) {
      navigator.clipboard.writeText(copy.closest(".codebox").querySelector("pre").innerText).then(function () {
        copy.textContent = "Copied";
        setTimeout(function () { copy.textContent = "Copy"; }, 1500);
      });
    }
  });
  pick(chosen || "curl");
})();
`

// analyticsTag is the one script the site loads from another host: page view counts
// (self-hosted Umami, no cookies). Query strings are left out of the stats, since they
// can carry keys. It goes only into HTML pages, never into an API answer.
const analyticsTag = `<script defer src="https://stats.dharun.dev/script.js" data-website-id="c6f2910c-f2de-49fe-8872-4b50fb7928ff" data-domains="api.dharun.dev" data-exclude-search="true"></script>`

const htmlLayout = `
{{define "top"}}<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
{{with .Robots}}<meta name="robots" content="{{.}}">
{{end}}
<link rel="canonical" href="{{.Canonical}}">
<meta name="theme-color" content="{{.ThemeColor}}">
<meta name="author" content="` + authorName + `">
<meta property="og:type" content="website">
<meta property="og:site_name" content="` + productName + `">
<meta property="og:locale" content="en_IN">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.Canonical}}">
<meta property="og:image" content="{{.OGImage}}">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="preload" href="/fonts/anek-latin.woff2" as="font" type="font/woff2" crossorigin>
{{if .Markdown}}<link rel="alternate" type="text/markdown" href="{{.Markdown}}">
{{end}}<link rel="alternate" type="text/plain" href="/llms.txt" title="llms.txt">
<link rel="service-desc" type="application/openapi+json" href="/openapi.json">
<script>document.documentElement.className = "js";</script>
` + analyticsTag + `
<style>` + siteCSS + `</style>
{{if eq .Path "/"}}<link rel="preload" href="/fonts/poster-tamil.woff2" as="font" type="font/woff2" crossorigin>
<style>` + cssHome + `</style>
{{end}}{{if .JSONLD}}<script type="application/ld+json">{{.JSONLD}}</script>
{{end}}</head>
<body>
<a class="skip" href="#main">Skip to content</a>
<header class="{{.Field}} field-bg"><nav class="nav" aria-label="Main">
<a class="brand" href="/" aria-label="` + productName + ` home">` + productName + `</a>
{{template "navlinks" .}}
<details><summary>Menu</summary><div>{{template "navlinks" .}}</div></details>
<a class="nav-key" href="/account"{{if eq .Nav "account"}} aria-current="page"{{end}}>API key</a>
</nav></header>
<main id="main">
{{end}}

{{define "navlinks"}}<a href="/docs"{{if eq .Nav "docs"}} aria-current="page"{{end}}>Docs</a>
<a href="/tools"{{if eq .Nav "tools"}} aria-current="page"{{end}}>Tools</a>
<a href="/play"{{if eq .Nav "play"}} aria-current="page"{{end}}>Playground</a>
<a href="/guides"{{if eq .Nav "guides"}} aria-current="page"{{end}}>Guides</a>
<a href="/ai"{{if eq .Nav "ai"}} aria-current="page"{{end}}>AI and MCP</a>
<a href="` + repoURL + `">GitHub</a>{{end}}

{{define "bottom"}}</main>
<footer class="foot f-citron field-bg">
<div class="links">
<div><h2>Build</h2><a href="/docs">API reference</a><a href="/play">Playground</a><a href="/account">API keys</a><a href="/keys">How keys work</a><a href="/guides">Guides</a></div>
<div><h2>Try</h2><a href="/tools">Free tools</a><a href="/demos">Demos</a><a href="/changelog">Changelog</a><a href="/healthz">Status</a></div>
<div><h2>For machines</h2><a href="/ai">AI and MCP</a><a href="/openapi.json">OpenAPI</a><a href="/llms.txt">llms.txt</a></div>
<div><h2>The project</h2><a href="/about">About and licences</a><a href="/privacy">Privacy</a><a href="/security">Security</a><a href="` + repoURL + `">Source code</a><a href="` + repoURL + `/issues">Report a problem</a></div>
</div>
<p class="fine">Built by <a href="` + authorURL + `">` + authorName + `</a>. The code is <a href="` + repoURL + `/blob/main/LICENSE">AGPL-3.0</a>. Company logos and trademarks belong to their owners. Data belongs to the sources named on each API page. Type: Anek by Ek Type.</p>
<p class="host" aria-hidden="true">` + siteName + `</p>
</footer>
<script>` + siteJS + `</script>
</body>
</html>
{{end}}
`
