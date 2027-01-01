package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Retiring an endpoint: its catalog entry gets Retired, and everything else follows from
// that one field. Until the sunset date the endpoint answers exactly as before, with
// headers that say when it stops (RFC 9745, RFC 8594). It leaves every list, page,
// sitemap and tool list at once; the OpenAPI document keeps it, marked deprecated, and
// /retiring explains. Nothing stops by itself on the date: the code is removed by hand
// (CLAUDE.md, "Retiring an endpoint").

// retirement says when an endpoint was announced as going, when it goes, and what to use
// instead.
type retirement struct {
	Notice, Sunset time.Time
	Instead        string
}

// retirementPage explains what is being retired; the Link header of a retired endpoint's
// answers points at it.
const retirementPage = "/retiring"

// retiringMarch2027 is the round Dharun decided on 2027-01-02: generic tools that had 12
// or fewer successful uses in 28 days.
func retiringMarch2027(instead string) *retirement {
	return &retirement{
		Notice:  time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC),
		Sunset:  time.Date(2027, 3, 4, 0, 0, 0, 0, time.UTC),
		Instead: instead,
	}
}

// Until is the sunset date as the pages write it.
func (r *retirement) Until() string { return r.Sunset.Format("2 January 2006") }

// mark adds the headers that announce the end. It does nothing for an endpoint that stays.
func (r *retirement) mark(header http.Header) {
	if r == nil {
		return
	}
	header.Set("Deprecation", "@"+strconv.FormatInt(r.Notice.Unix(), 10))
	header.Set("Sunset", r.Sunset.Format(http.TimeFormat))
	header.Add("Link", "<"+retirementPage+`>; rel="sunset"; type="text/html"`)
}

// retiredPaths holds the endpoints being retired by their catalog path.
var retiredPaths = func() map[string]*retirement {
	paths := map[string]*retirement{}
	for _, group := range catalog {
		for _, e := range group.Endpoints {
			if e.Retired != nil {
				paths[e.Path] = e.Retired
			}
		}
	}
	return paths
}()

// retirementOf is the retirement of the route a router pattern names, or nil.
func retirementOf(pattern string) *retirement {
	_, path, _ := strings.Cut(pattern, " ")
	return retiredPaths[path]
}

// listed is the catalog as people and agents are shown it: without the endpoints being
// retired, and without an API that has no others.
var listed = func() []apiGroup {
	out := make([]apiGroup, 0, len(catalog))
	for _, group := range catalog {
		if group.Endpoints, _ = group.split(); len(group.Endpoints) > 0 {
			out = append(out, group)
		}
	}
	return out
}()

// split separates the endpoints that stay from those being retired.
func (g apiGroup) split() (kept, retired []endpoint) {
	for _, e := range g.Endpoints {
		if e.Retired == nil {
			kept = append(kept, e)
		} else {
			retired = append(retired, e)
		}
	}
	return kept, retired
}

// Retiring is the retirement of an API that goes as a whole, or nil when some of it stays.
func (g apiGroup) Retiring() *retirement {
	kept, retired := g.split()
	if len(kept) > 0 || len(retired) == 0 {
		return nil
	}
	return retired[0].Retired
}

// offeredTools are the MCP tools a client is shown. A tool whose endpoint is being
// retired still answers a call by name.
func offeredTools() []mcpTool {
	out := make([]mcpTool, 0, len(mcpTools))
	for _, tool := range mcpTools {
		if retiredPaths[tool.route] == nil {
			out = append(out, tool)
		}
	}
	return out
}

// retiringRow is one line of the table at /retiring.
type retiringRow struct {
	endpoint
	GroupID, GroupTitle string
}

func retiringRows() []retiringRow {
	var out []retiringRow
	for _, group := range catalog {
		_, retired := group.split()
		for _, e := range retired {
			out = append(out, retiringRow{e, group.ID, group.Title})
		}
	}
	return out
}
