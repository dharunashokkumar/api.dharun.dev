package api

// The playground (/play, growth plan Part 3 section 2): one bench for every endpoint.
// Find, build, send; share a request through the part of the address after #, which a
// browser never sends; history kept in the browser only; ready-made chains; a
// simulate switch that answers from the documented samples without calling the server.

import (
	"html/template"
	"net/http"
	"strings"
)

// playChains are the ready-made chains: each step names an endpoint and how to fill
// it from the answers before it (the "from" functions live in play.js).
var playChains = []map[string]any{
	{"id": "pincode-sky", "title": "Pincode → sunrise and panchang → share image",
		"about": "Look up a pincode, use its place for the sun and moon and the day's panchang, then draw a share card with what came back.",
		"steps": []map[string]string{
			{"path": "/v1/pincode/{pincode}", "set": "pincode=600001"},
			{"path": "/v1/sun-moon/{date}", "from": "pincodeToSky"},
			{"path": "/v1/panchang/{date}", "from": "pincodeToSky"},
			{"path": "/v1/og-image", "from": "skyToCard"},
		}},
	{"id": "gstin-holidays", "title": "GSTIN → format check → state → that state's bank holidays",
		"about": "A GSTIN starts with its state's code. Check the number, read the state, and list the bank holidays there this year.",
		"steps": []map[string]string{
			{"path": "/v1/validate/{kind}/{value}", "set": "kind=gstin&value=27AAPFU0939F1ZV"},
			{"path": "/v1/states/{code}", "from": "gstinToState"},
			{"path": "/v1/holidays/{year}", "from": "stateToHolidays"},
		}},
	{"id": "invoice-pdf", "title": "Invoice JSON → PDF → page image",
		"about": "Make a GST invoice PDF from JSON, then draw its first page as a picture.",
		"steps": []map[string]string{
			{"path": "/v1/invoice"},
			{"path": "/v1/pdf/render", "from": "blobToNext"},
		}},
	{"id": "domain", "title": "A domain → DNS → TLS → whois",
		"about": "Everything public about one domain: its records from four resolvers, its certificate, and who registered it.",
		"steps": []map[string]string{
			{"path": "/v1/dns/{name}", "set": "name=dharun.dev"},
			{"path": "/v1/tls/{host}", "from": "domainOn"},
			{"path": "/v1/whois/{query}", "from": "domainOn"},
		}},
	{"id": "notice", "title": "Photo of a Tamil notice → OCR → translation → speech",
		"about": "Read the text in a picture, translate it to English, and read it out. Uses model endpoints, which need a free key.",
		"steps": []map[string]string{
			{"path": "/v1/ocr", "set": "lang=eng+tam"},
			{"path": "/v1/translate", "from": "ocrToTranslate"},
			{"path": "/v1/tts", "from": "translateToSpeech"},
		}},
}

const playHTML = `
<noscript><p class="aside">The playground runs in your browser and needs JavaScript. Every endpoint is also described, with a working example address, in the <a href="/docs">API reference</a>.</p></noscript>
<div class="play" id="play">
<div class="bar"><label class="toggle"><input type="checkbox" id="play-simulate"> Simulate: answer from the documented samples, without calling the server</label><p id="play-key"></p><div id="play-allowance" role="status"></div></div>
<div class="finder">
<div class="switch"><button type="button" aria-pressed="true" data-part="play-ends">Endpoints</button><button type="button" aria-pressed="false" data-part="play-past">History</button></div>
<div class="part" id="play-ends"><label class="field"><span>Find an endpoint</span><input type="search" id="play-find" placeholder="pincode, pdf, tamil…" autocomplete="off"></label><p id="play-count" role="status"></p><ul id="play-list" aria-label="Endpoints"></ul></div>
<div class="part" id="play-past" hidden><p>Your last requests, kept in this browser only. Requests to private endpoints are never kept.</p><button class="key key--small" type="button" id="play-forget">Clear the history</button><ul id="play-history"></ul></div>
</div>
<div class="bencher">
<div id="play-bench"><p class="note">Pick an endpoint from the list, or start with a chain below.</p></div>
<details class="extra"><summary>Extra request headers</summary><label class="field"><span>One per line (Name: value)</span><textarea id="play-headers" rows="2" spellcheck="false"></textarea></label></details>
</div>
<div class="reply"><div class="reply-in"><h2>Answer</h2><div class="answer" id="play-out" aria-live="polite"><p class="note">Send the request to see the answer here.</p></div></div></div>
</div>
<section class="sec" id="chains"><h2>Chains</h2><p class="lead" style="margin-top:12px">Send one answer into the next request.</p><ul class="chains" id="play-chains">`

// chainsHTML lists the chains with their steps; play.js adds a button that runs each.
func chainsHTML() string {
	var b strings.Builder
	for _, chain := range playChains {
		b.WriteString(`<li data-chain="` + chain["id"].(string) + `"><div><h3>` + template.HTMLEscapeString(chain["title"].(string)) + `</h3><p class="note">` + template.HTMLEscapeString(chain["about"].(string)) + `</p></div><ol class="chain">`)
		for _, step := range chain["steps"].([]map[string]string) {
			b.WriteString(`<li><div>` + template.HTMLEscapeString(endpointSummary(step["path"])) + `<code>` + template.HTMLEscapeString(step["path"]) + `</code></div></li>`)
		}
		b.WriteString(`</ol></li>`)
	}
	return b.String() + `</ul></section>`
}

// endpointSummary is the catalog's name for the endpoint at a path.
func endpointSummary(path string) string {
	for _, group := range catalog {
		for _, e := range group.Endpoints {
			if e.Path == path {
				return e.Summary
			}
		}
	}
	return path
}

func (s *Server) handlePlay(w http.ResponseWriter, r *http.Request) {
	s.sendPage(w, r, "play", func(origin string) []byte {
		p := page{Origin: origin, Path: "/play", Nav: "play", Markdown: "/play.md", Title: "API playground: try every endpoint | " + productName, Heading: "Playground",
			Description: "Try every India API endpoint in your browser: search, build a request, share it, chain answers into the next request, or simulate the rate limit.",
			Body: appPage{Heading: "Playground", Lead: "Every endpoint on one bench. Find one, change its values, send it from your browser, share the request, or chain one answer into the next.",
				HTML: template.HTML(playHTML + chainsHTML()), Scripts: []string{"pow.js", "try.js", "play.js"},
				Data: pageData(map[string]any{"specs": s.allSpecs(), "chains": playChains, "limit": s.cfg.RateLimitPerMinute, "keyLimit": s.cfg.KeyRateLimitPerMinute})}}
		p.JSONLD = jsonLD(breadcrumbs(origin, [2]string{"Playground", "/play"}))
		return s.renderHTML("app", p)
	}, func(origin string) []byte {
		var out strings.Builder
		out.WriteString("# Playground\n\nThe playground at " + origin + "/play runs in a browser: it builds a request for any endpoint from the documented example, sends it, shows the answer and the rate-limit headers, and can chain one answer into the next request. Every endpoint is also described in " + origin + "/docs.md and " + origin + "/llms.txt.\n\n## Chains\n\n")
		for _, chain := range playChains {
			out.WriteString("- " + chain["title"].(string) + ": " + chain["about"].(string) + "\n")
		}
		return []byte(out.String())
	})
}

// handlePlaySamples serves the documented sample answers for the simulate switch.
func (s *Server) handlePlaySamples(w http.ResponseWriter, r *http.Request) {
	body := s.cached(r, "play-samples", func(origin string) []byte {
		host := strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
		samples := map[string]string{}
		for _, group := range catalog {
			for _, e := range group.Endpoints {
				if found := s.sample(host, e); found != nil {
					samples[specOf(group, e, 0).ID] = found.JSON
				}
			}
		}
		return []byte(string(pageData(samples)))
	})
	writeBody(w, r, http.StatusOK, body, typeJSON, cacheShort, true)
}
