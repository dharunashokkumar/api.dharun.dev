package api

import (
	"bytes"
	"crypto/sha1"
	"embed"
	"encoding/base64"
	"net/http"
	"path"
	"time"
)

// The thirty-second film on the home page and its poster, served from the binary like the
// fonts, so the page loads nothing from another host. Every answer in it came from this
// API; the music and sound are original. The film's source is its own project, not here.

//go:embed film/*
var filmFiles embed.FS

var filmTypes = map[string]string{".mp4": "video/mp4", ".webp": "image/webp"}

const (
	filmPath        = "/film/india-api.mp4"
	filmPoster      = "/film/india-api-poster.webp"
	filmPublished   = "2026-12-23"
	filmDescription = "India API in thirty seconds: typing pincode 637001 narrows 19,299 pincodes to one town, Namakkal. The same town answers to its number plate code, its station code and its bank's IFSC, and its name is written in nine scripts. Then 5,354 company logos, a GST invoice made from JSON, and an AI assistant checking a bank holiday through the MCP server."
)

// handleFilm serves the film in byte ranges: Safari plays no video without them, and
// seeking needs them everywhere.
func (s *Server) handleFilm(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	kind, known := filmTypes[path.Ext(name)]
	data, err := filmFiles.ReadFile("film/" + path.Base(name))
	if err != nil || !known {
		s.notFound(w, r, "No such file.")
		return
	}
	// A slow connection may take longer over the film than the server allows an answer.
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
	sum := sha1.Sum(data)
	header := w.Header()
	header.Set("Content-Type", kind)
	header.Set("Cache-Control", cacheLong)
	header.Set("ETag", `"`+base64.RawURLEncoding.EncodeToString(sum[:15])+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}
