package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The endpoints Dharun chose on 2027-01-02. Nothing else may be marked, and nothing here
// may lose its mark before it is removed.
var retiredIn2027 = []string{
	"/v1/avatar/{name}", "/v1/chart", "/v1/color/contrast", "/v1/color/palette", "/v1/color/{color}", "/v1/hash",
	"/v1/hook/{id}", "/v1/hooks", "/v1/hooks/{id}", "/v1/hooks/{id}/delete", "/v1/jwt/decode",
	"/v1/kv", "/v1/kv/{id}", "/v1/kv/{id}/{key}", "/v1/kv/{id}/{key}/delete", "/v1/markdown",
	"/v1/media/convert", "/v1/media/thumbnail", "/v1/media/trim", "/v1/media/waveform", "/v1/placeholder/{size}",
	"/v1/read", "/v1/rerank", "/v1/text/moderate", "/v1/unfurl",
}

const marchSunset = "Thu, 04 Mar 2027 00:00:00 GMT"

func retiredHeaders(header http.Header) bool {
	return header.Get("Deprecation") == "@1798848000" && header.Get("Sunset") == marchSunset &&
		slices.Contains(header.Values("Link"), `</retiring>; rel="sunset"; type="text/html"`)
}

func noRetiredHeaders(header http.Header) bool {
	return header.Get("Deprecation") == "" && header.Get("Sunset") == "" && !strings.Contains(strings.Join(header.Values("Link"), ","), "sunset")
}

func TestRetiredList(t *testing.T) {
	var marked []string
	for path, retired := range retiredPaths {
		marked = append(marked, path)
		if retired.Instead == "" || retired.Sunset.Sub(retired.Notice).Hours() < 60*24 {
			t.Errorf("%s: no alternative, or less than 60 days' notice", path)
		}
		if _, registered := testServer.costs[path]; !registered {
			t.Errorf("%s is being retired but has no route: remove it from the catalog", path)
		}
	}
	slices.Sort(marked)
	if !slices.Equal(marked, retiredIn2027) {
		t.Errorf("marked as retired:\n%v", marked)
	}
}

// Every endpoint is called: the ones going carry the headers on answers and on errors, the
// others never do.
func TestRetiredHeaders(t *testing.T) {
	placeholder := regexp.MustCompile(`\{[^}]*\}`)
	for _, group := range catalog {
		for _, e := range group.Endpoints {
			bare := placeholder.ReplaceAllString(e.Path, "x")
			for _, method := range []string{http.MethodDelete, http.MethodOptions} {
				got := request(t, method, bare, "")
				if (e.Retired != nil && !retiredHeaders(got.header)) || (e.Retired == nil && !noRetiredHeaders(got.header)) {
					t.Errorf("%s %s: %v", method, bare, got.header)
				}
			}
			if e.Retired == nil && (e.Live || e.Upload != nil || e.Key) {
				continue
			}
			path, method := e.Example, e.Method()
			if path == "" {
				path = bare
			}
			got := request(t, method, path, "")
			if got.status == http.StatusNotFound && e.Example != "" {
				t.Errorf("%s %s = 404", method, path)
			}
			if (e.Retired != nil && !retiredHeaders(got.header)) || (e.Retired == nil && !noRetiredHeaders(got.header)) {
				t.Errorf("%s %s = %d: Deprecation %q, Sunset %q, Link %q", method, path, got.status,
					got.header.Get("Deprecation"), got.header.Get("Sunset"), got.header.Values("Link"))
			}
		}
	}
	for _, path := range []string{"/", "/docs", "/retiring", "/v1", "/v1/nothing", "/docs/colors"} {
		if got := get(t, path); !noRetiredHeaders(got.header) {
			t.Errorf("%s is announced as going", path)
		}
	}
	if exposed := get(t, "/v1/color/ff9933").header.Get("Access-Control-Expose-Headers"); !strings.Contains(exposed, "Deprecation, Sunset, Link") {
		t.Errorf("a web page cannot read the headers: %q", exposed)
	}
}

// They still work: one plain call of each that needs no model, program or other site.
func TestRetiredStillAnswer(t *testing.T) {
	for path, want := range map[string]string{
		"/v1/color/ff9933":                    `"hex":"#ff9933"`,
		"/v1/color/contrast?fg=000000&bg=fff": `"ratio"`,
		"/v1/hash?text=abc":                   "ba7816bf8f01cfea",
		"/v1/avatar/Priya%20Raman":            "<svg",
		"/v1/placeholder/600x400":             "<svg",
		"/v1/chart?values=1,3,2":              "<svg",
		"/v1/hooks/demo?secret=demo":          `"id":"demo"`,
		"/v1/markdown?text=%23%20Hi&to=html":  "Hi",
	} {
		if got := expectStatus(t, path, http.StatusOK); !strings.Contains(string(got.body), want) || !retiredHeaders(got.header) {
			t.Errorf("%s: %s", path, clip(string(got.body), 200))
		}
	}
}

// A path of an endpoint being retired, as a text would name it. /v1/hash must not match
// /v1/hashtag, nor /v1/read match /v1/readme.
func namesRetired(text string) []string {
	var found []string
	for path := range retiredPaths {
		fixed, _, _ := strings.Cut(path, "{")
		if regexp.MustCompile(regexp.QuoteMeta(strings.TrimSuffix(fixed, "/")) + `($|[^a-z0-9-])`).MatchString(text) {
			found = append(found, path)
		}
	}
	return found
}

func TestRetiredAreListedNowhere(t *testing.T) {
	// What readers, search engines and agents are given.
	skill := "/.well-known/agent-skills/" + mcpName
	pages := []string{"/", "/index.md", "/docs", "/docs.md", "/llms.txt", "/sitemap.xml", "/v1", "/play", "/play/samples.json", "/tools", "/demos",
		"/ai", "/ai.md", "/guides", "/about", "/keys", skill + "/SKILL.md", "/mcp/server-card"}
	for _, g := range guides {
		pages = append(pages, "/guides/"+g.Slug, "/guides/"+g.Slug+".md")
	}
	for _, entry := range tools {
		pages = append(pages, "/tools/"+entry.Slug)
	}
	for _, d := range demos {
		pages = append(pages, "/demos/"+d.Slug)
	}
	for _, path := range pages {
		if found := namesRetired(string(expectStatus(t, path, http.StatusOK).body)); len(found) > 0 {
			t.Errorf("%s names %v", path, found)
		}
	}
	for path, content := range repoFiles() {
		if strings.HasSuffix(path, "pagedates.json") {
			continue
		}
		if found := namesRetired(string(content)); len(found) > 0 {
			t.Errorf("%s names %v", path, found)
		}
	}
	// llms-full.txt holds the privacy page, which lists every private endpoint for as long
	// as it answers.
	full, _, _ := strings.Cut(string(get(t, "/llms-full.txt").body), "# Privacy")
	if found := namesRetired(full); len(found) > 0 {
		t.Errorf("/llms-full.txt names %v", found)
	}
}

// Nothing in the sitemap links to a page that asks not to be indexed, except the page and
// the changelog that explain the retirement.
func TestNoLinksToNoindexPages(t *testing.T) {
	gone := map[string]bool{}
	for _, group := range catalog {
		if group.Retiring() != nil {
			gone["/docs/"+group.ID] = true
		}
	}
	if len(gone) != 5 {
		t.Errorf("APIs that go as a whole: %v", gone)
	}
	link := regexp.MustCompile(`href="(/docs/[a-z0-9-]+)|\]\(` + regexp.QuoteMeta(testOrigin) + `(/docs/[a-z0-9-]+)`)
	for _, entry := range testServer.siteMap() {
		if gone[entry.Path] {
			t.Errorf("%s is in the sitemap", entry.Path)
		}
		if entry.Path == retirementPage || entry.Path == "/changelog" {
			continue
		}
		got := request(t, http.MethodGet, entry.Path, "", "Accept", "text/html")
		if got.header.Get("X-Robots-Tag") != "" {
			t.Errorf("%s is in the sitemap but sends X-Robots-Tag", entry.Path)
		}
		for _, match := range link.FindAllStringSubmatch(string(got.body), -1) {
			if gone[match[1]] || gone[match[2]] {
				t.Errorf("%s links to %s", entry.Path, match[0])
			}
		}
	}
}

func TestRetiredPages(t *testing.T) {
	overview := string(get(t, "/retiring.md").body)
	for _, group := range catalog {
		kept, retired := group.split()
		if len(retired) == 0 {
			continue
		}
		html := request(t, http.MethodGet, "/docs/"+group.ID, "", "Accept", "text/html")
		markdown := expectStatus(t, "/docs/"+group.ID+".md", http.StatusOK)
		page, going := string(html.body), group.Retiring() != nil
		for _, got := range []result{html, markdown} {
			if noindex := got.header.Get("X-Robots-Tag") == "noindex"; got.status != http.StatusOK || noindex != going {
				t.Errorf("/docs/%s = %d, noindex %v, want %v", group.ID, got.status, noindex, going)
			}
			if strings.Contains(string(got.body), "template error") || !strings.Contains(string(got.body), "4 March 2027") {
				t.Errorf("/docs/%s does not say when", group.ID)
			}
		}
		if strings.Contains(page, `<meta name="robots" content="noindex">`) != going {
			t.Errorf("/docs/%s: wrong robots tag", group.ID)
		}
		if strings.Contains(page, `id="being-retired"`) == going || strings.Contains(string(markdown.body), "## Being retired") == going {
			t.Errorf("/docs/%s: wrong notice", group.ID)
		}
		forms := len(kept)
		if going {
			forms = len(retired)
		}
		if n := strings.Count(page, `class="send-form"`); n != forms {
			t.Errorf("/docs/%s has %d forms, want %d", group.ID, n, forms)
		}
		for _, e := range retired {
			if !strings.Contains(page, `id="`+e.Anchor()+`"`) || !strings.Contains(page, e.Path) {
				t.Errorf("/docs/%s lost %s", group.ID, e.Path)
			}
			if !strings.Contains(overview, e.Path+"`](") || !strings.Contains(overview, e.Retired.Instead) {
				t.Errorf("/retiring does not list %s", e.Path)
			}
		}
	}
	if robots := string(get(t, "/robots.txt").body); strings.Contains(robots, "/docs") {
		t.Error("robots.txt hides the noindex from crawlers")
	}
}

func TestRetiredInOpenAPI(t *testing.T) {
	var document struct {
		Paths map[string]map[string]struct {
			Deprecated  bool
			Description string
		}
	}
	if err := json.Unmarshal(get(t, "/openapi.json").body, &document); err != nil {
		t.Fatal(err)
	}
	for path, operations := range document.Paths {
		for method, operation := range operations {
			going := retiredPaths[path] != nil
			if operation.Deprecated != going || strings.Contains(operation.Description, "4 March 2027") != going {
				t.Errorf("%s %s: deprecated %v: %s", method, path, operation.Deprecated, clip(operation.Description, 100))
			}
		}
	}
	for path := range retiredPaths {
		if len(document.Paths[path]) == 0 {
			t.Errorf("openapi.json lost %s", path)
		}
	}
}

// A tool is hidden exactly when the request it makes goes to an endpoint being retired,
// and a hidden one still answers a call by name.
func TestRetiredTools(t *testing.T) {
	offered := map[string]bool{}
	for _, tool := range offeredTools() {
		offered[tool.Name] = true
	}
	var hidden []string
	for _, tool := range mcpTools {
		if !offered[tool.Name] {
			hidden = append(hidden, tool.Name)
		}
	}
	for _, tool := range mcpTools {
		var args map[string]any
		if err := json.Unmarshal([]byte(mcpTestCalls[tool.Name]), &args); err != nil {
			continue // TestMCP adds the arguments of the oldest tools itself
		}
		var call toolRequest
		var err error
		if tool.send != nil {
			call, err = tool.send(args)
		} else {
			call.path, err = tool.path(args)
		}
		if err != nil {
			t.Errorf("%s: %v", tool.Name, err)
			continue
		}
		going := false
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			probe, _ := http.NewRequest(method, call.path, nil)
			_, pattern := testServer.mux.Handler(probe)
			going = going || retirementOf(pattern) != nil
		}
		if going == offered[tool.Name] {
			t.Errorf("%s calls %s, and offered is %v: set its route", tool.Name, call.path, offered[tool.Name])
		}
	}
	slices.Sort(hidden)
	if want := []string{"agent_notes", "check_color_contrast", "decode_jwt", "hash_text", "make_chart_image", "moderate_text", "preview_link", "read_web_page", "rerank_documents"}; !slices.Equal(hidden, want) {
		t.Errorf("hidden tools: %v", hidden)
	}
	for _, body := range []string{string(request(t, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, "Content-Type", "application/json").body), mcpInstructions(t)} {
		for _, name := range hidden {
			if strings.Contains(body, name) {
				t.Errorf("%s is still offered", name)
			}
		}
	}
	for _, query := range []string{"hash", "jwt", "contrast", "chart", "moderate", "rerank", "notes", "web page", "link preview"} {
		found := string(expectStatus(t, "/v1/mcp-tools?q="+url.QueryEscape(query), http.StatusOK).body)
		for _, name := range hidden {
			if strings.Contains(found, `"`+name+`"`) {
				t.Errorf("find_tool offers %s for %q", name, query)
			}
		}
	}
	for name, arguments := range map[string]string{"hash_text": `{"text":"abc"}`, "make_chart_image": mcpTestCalls["make_chart_image"]} {
		got := request(t, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+name+`","arguments":`+arguments+`}}`, "Content-Type", "application/json")
		if text := string(got.body); strings.Contains(text, "nknown tool") || !strings.Contains(text, `"result"`) || !noRetiredHeaders(got.header) {
			t.Errorf("%s: %s", name, clip(text, 200))
		}
	}
}

func mcpInstructions(t *testing.T) string {
	t.Helper()
	got := request(t, http.MethodPost, "/mcp", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`, "Content-Type", "application/json")
	text, _ := got.json(t)["result"].(map[string]any)["instructions"].(string)
	for _, word := range []string{"moderation", "rerank", "JWT", "hash", "colour", "notes", "chart"} {
		if strings.Contains(text, word) {
			t.Errorf("the MCP instructions still speak of %s", word)
		}
	}
	return text
}
