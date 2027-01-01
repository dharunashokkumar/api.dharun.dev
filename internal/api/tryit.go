package api

// The request form on an API page and the playground (growth plan Part 3) are generated
// from the catalog: each endpoint becomes a spec for the scripts (assets/try.js,
// assets/play.js), filled with the endpoint's own Example. On an API page the form is the
// table of parameters itself, drawn here; the playground's form is built by the script.

import (
	"maps"
	"net/url"
	"slices"
	"strings"
)

type trySpec struct {
	ID          string     `json:"id"`
	Group       string     `json:"group"`
	GroupTitle  string     `json:"groupTitle"`
	Summary     string     `json:"summary"`
	Path        string     `json:"path"`
	Method      string     `json:"method"`
	Post        bool       `json:"post,omitempty"`
	Params      []tryParam `json:"params"`
	Example     string     `json:"example"`
	ExampleBody string     `json:"exampleBody,omitempty"`
	Upload      *tryUpload `json:"upload,omitempty"`
	Kind        string     `json:"kind,omitempty"` // image, PDF, audio
	Key         bool       `json:"key,omitempty"`
	KeyOnly     bool       `json:"keyOnly,omitempty"`
	Private     bool       `json:"private,omitempty"`
	Live        bool       `json:"live,omitempty"`
	Cost        int        `json:"cost"`
}

type tryParam struct {
	Name     string   `json:"name"`
	In       string   `json:"in"`
	Type     string   `json:"type"`
	Required bool     `json:"required,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Doc      string   `json:"doc"`
	Value    string   `json:"value,omitempty"` // from the Example
	// Multi: the example gives this parameter more than once, so Value holds one a line.
	Multi bool `json:"multi,omitempty"`
}

type tryUpload struct {
	Accepts string `json:"accepts"`
	Sample  string `json:"sample,omitempty"`
	Files   int    `json:"files,omitempty"`
	JSON    bool   `json:"json,omitempty"`
}

// exampleValues reads the path and query values out of an endpoint's Example. A value
// given more than once comes back as one line for each.
func exampleValues(e endpoint) (values map[string]string, repeated map[string]bool) {
	values, repeated = map[string]string{}, map[string]bool{}
	example, err := url.Parse(e.Example)
	if err != nil {
		return values, repeated
	}
	template := strings.Split(strings.Trim(e.Path, "/"), "/")
	actual := strings.Split(strings.Trim(example.EscapedPath(), "/"), "/")
	for i, part := range template {
		if i < len(actual) && strings.HasPrefix(part, "{") {
			name, suffix, _ := strings.Cut(strings.TrimPrefix(part, "{"), "}")
			if value, err := url.PathUnescape(strings.TrimSuffix(actual[i], suffix)); err == nil {
				values[strings.TrimSuffix(name, "...")] = value
			}
		}
	}
	for name, list := range example.Query() {
		if len(list) > 0 {
			values[name], repeated[name] = strings.Join(list, "\n"), len(list) > 1
		}
	}
	return values, repeated
}

func specOf(group apiGroup, e endpoint, cost int) trySpec {
	values, repeated := exampleValues(e)
	spec := trySpec{ID: group.ID + "-" + anchor(e.Summary), Group: group.ID, GroupTitle: group.Title, Summary: e.Summary, Path: e.Path,
		Method: e.Method(), Post: e.Post && e.Upload == nil, Example: e.Example, ExampleBody: e.ExampleBody, Kind: e.Kind(),
		Key: e.Key, KeyOnly: e.KeyOnly, Private: e.Private, Live: e.Live, Cost: cost, Params: []tryParam{}}
	for _, p := range append(slices.Clone(e.Params), unlistedParams(e, values)...) {
		spec.Params = append(spec.Params, tryParam{Name: p.Name, In: p.In, Type: p.Type, Required: p.Required, Enum: p.Enum, Doc: p.Doc,
			Value: values[p.Name], Multi: repeated[p.Name]})
	}
	if e.Upload != nil {
		spec.Upload = &tryUpload{Accepts: e.Upload.Accepts, Sample: e.Upload.Sample, Files: e.Upload.Files, JSON: e.Upload.JSON}
	}
	return spec
}

// unlistedParams are the values an Example carries that the catalog does not list as
// parameters: the id and secret of the databases, stores and collections a caller made.
// Without them the form could not send the example.
func unlistedParams(e endpoint, values map[string]string) []param {
	docs := map[string]string{
		"id":     "The id you got when you made it. demo is there for everyone to read.",
		"key":    "The note's name.",
		"secret": "The secret you got with the id. An X-Secret header works too, and keeps it out of the address.",
	}
	var out []param
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if slices.ContainsFunc(e.Params, func(p param) bool { return p.Name == name }) {
			continue
		}
		p := param{Name: name, In: "query", Type: "string", Doc: docs[name]}
		if strings.Contains(e.Path, "{"+name+"}") {
			p.In, p.Required = "path", true
		}
		if p.Doc == "" {
			p.Doc = "Only an example; send what you like."
		}
		out = append(out, p)
	}
	return out
}

// allSpecs lists every endpoint that is not being retired, for the playground.
func (s *Server) allSpecs() []trySpec {
	var specs []trySpec
	for _, group := range listed {
		for _, e := range group.Endpoints {
			specs = append(specs, specOf(group, e, s.costs[strings.TrimSuffix(e.Path, ".ics")]))
		}
	}
	return specs
}

// tryForm is what an API page needs to draw an endpoint's parameters as a form. The page
// shows the example values as text until the script is there to send them.
type tryForm struct {
	Spec  string // the trySpec as JSON, for try.js
	Rows  []tryRow
	Tries []string
	// Toggle offers to send the text parameter as a POST body; OwnBody is the example
	// body of an endpoint that takes POST but has no parameter that holds the text.
	// PlainBody: the catalog's words for the body do not say how to send it.
	Toggle      bool
	OwnBody     string
	PlainBody   bool
	Upload      *upload
	ExampleBody string
}

type tryRow struct {
	tryParam
	Control string // select, area or line
	Choices []string
	Numeric bool
	Wide    bool // the value needs the width of the table, under its description
}

// textParam names the parameter that a POST body can stand for, if there is one.
func textParam(spec trySpec) string {
	for _, p := range spec.Params {
		if p.Name == "text" || p.Name == "code" {
			return p.Name
		}
	}
	return ""
}

func (s *Server) tryForm(group apiGroup, e endpoint) *tryForm {
	spec := specOf(group, e, s.costs[strings.TrimSuffix(e.Path, ".ics")])
	form := &tryForm{Spec: string(pageData(spec)), Tries: wrongValues(spec), Upload: e.Upload, ExampleBody: e.ExampleBody}
	if spec.Post {
		form.Toggle = true
		if textParam(spec) == "" {
			form.OwnBody = e.ExampleBody
		}
		form.PlainBody = form.OwnBody == "" && !strings.Contains(e.Body, "text/plain") && !strings.Contains(e.Body, "Content-Type")
	}
	for _, p := range spec.Params {
		row := tryRow{tryParam: p, Control: "line", Choices: p.Enum, Numeric: p.Type == "integer" || p.Type == "number"}
		if p.Type == "boolean" && len(p.Enum) == 0 {
			row.Choices = []string{"true", "false"}
		}
		longest := len([]rune(p.Value))
		switch {
		case p.Name == "text" || p.Name == "code" || p.Multi:
			row.Control, row.Wide = "area", true
		case len(row.Choices) > 0:
			row.Control = "select"
			if p.Value != "" && !slices.Contains(row.Choices, p.Value) {
				row.Choices = append([]string{p.Value}, row.Choices...)
			}
			for _, choice := range row.Choices {
				longest = max(longest, len(choice))
			}
		}
		row.Wide = row.Wide || longest > 13
		form.Rows = append(form.Rows, row)
	}
	return form
}

// wrongValues labels the buttons that send a request which fails on purpose. errorDemos
// in try.js follows the same rules and does the work.
func wrongValues(spec trySpec) []string {
	var out []string
	first := func(match func(tryParam) bool) *tryParam {
		if i := slices.IndexFunc(spec.Params, match); i >= 0 {
			return &spec.Params[i]
		}
		return nil
	}
	if p := first(func(p tryParam) bool { return p.In == "path" }); p != nil {
		out = append(out, "Try a wrong "+p.Name)
	}
	if p := first(func(p tryParam) bool { return p.In == "query" && p.Type == "integer" }); p != nil {
		out = append(out, "Try a wrong "+p.Name)
	} else if p := first(func(p tryParam) bool { return p.In == "query" && p.Required }); p != nil {
		out = append(out, "Leave out "+p.Name)
	}
	return out
}
