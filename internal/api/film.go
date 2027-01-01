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
	filmPath        = "/film/india-api-3.mp4"
	filmPoster      = "/film/india-api-3-poster.webp"
	filmPublished   = "2027-01-02"
	filmDescription = "India API in thirty seconds: an amount typed on the home page, ₹25,00,000, fills the screen in words in Tamil, English and Hindi, then in the digits of nine scripts. The pincode page answers 637001 with Namakkal. Then an IFSC, an RTO code, a Thirukkural, an HSN code and a greeting moved into Tamil script, the company logos, a GST invoice made from a form, the page for AI assistants and the list of all the APIs."
)

// handleFilm serves the film in byte ranges: Safari plays no video without them, and
// seeking needs them everywhere.
func (s *Server) handleFilm(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if name == "india-api.mp4" || name == "india-api-2.mp4" { // earlier films, whose addresses others may have kept
		http.Redirect(w, r, filmPath, http.StatusFound)
		return
	}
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
