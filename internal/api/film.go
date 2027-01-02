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
// API, and so did the voice; the music is original. The film's source is its own project, not here.

//go:embed film/*
var filmFiles embed.FS

var filmTypes = map[string]string{".mp4": "video/mp4", ".webp": "image/webp"}

const (
	filmPath        = "/film/india-api-4.mp4"
	filmPoster      = "/film/india-api-4-poster.webp"
	filmPublished   = "2027-01-02"
	filmDescription = "India API in thirty seconds, told with one shop receipt. It is read, and its ink becomes what each line means: pincode 637001 on a map of India, the GSTIN checked part by part, the total in Tamil, Hindi and English, a QR code, the calendar and the moon, and a spoken welcome. Gold, company logos, banks, laws, market prices and more follow, then an AI assistant does it all. Every request is billed at 0.00, and the bill for all the APIs comes to ₹0.00."
)

// handleFilm serves the film in byte ranges: Safari plays no video without them, and
// seeking needs them everywhere.
func (s *Server) handleFilm(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	switch name { // earlier films, whose addresses others may have kept
	case "india-api.mp4", "india-api-2.mp4", "india-api-3.mp4":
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
