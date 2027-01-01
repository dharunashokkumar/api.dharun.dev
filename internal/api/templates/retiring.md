{{define "retiring"}}# Being retired

{{if .Retiring}}These endpoints of India API are going away. Each one works exactly as before until its date, and then stops. They are general tools that few people use here and that good libraries already cover; the work goes into the Indian data and documents instead.

## What is going, and what to use instead

| Endpoint | Works until | Instead |
|---|---|---|
{{range .Retiring}}| [`{{.Methods}} {{.Path}}`]({{$.Origin}}/docs/{{.GroupID}}#{{.Anchor}}) | {{.Retired.Until}} | {{.Retired.Instead}} |
{{end}}
Every other endpoint stays.

## How to notice in a program

Every answer of these endpoints, errors included, carries three headers:

- `Deprecation`: when this was announced, as a Unix time after an `@` (RFC 9745).
- `Sunset`: when the endpoint stops, as an HTTP date (RFC 8594).
- `Link` with `rel="sunset"`: the address of this page.

In [openapi.json]({{.Origin}}/openapi.json) they are marked `deprecated`. Their MCP tools are no longer listed, but a call by name is answered until the same date.

## If you need one of them

Say so in an [issue]({{.Repo}}/issues) before the date, with what you use it for.
{{else}}No endpoint of India API is being retired. When one is, this page lists it with the date it stops and what to use instead, at least 60 days before.
{{end}}{{end}}
