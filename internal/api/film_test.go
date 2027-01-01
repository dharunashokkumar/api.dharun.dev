package api

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
)

func TestFilm(t *testing.T) {
	whole := expectStatus(t, filmPath, http.StatusOK)
	if kind := whole.header.Get("Content-Type"); kind != "video/mp4" {
		t.Errorf("film type %q", kind)
	}
	if len(whole.body) < 12 || string(whole.body[4:8]) != "ftyp" {
		t.Fatal("the film is not an MP4 file")
	}
	// The index has to come before the pictures, or a browser downloads everything first.
	if moov, mdat := bytes.Index(whole.body, []byte("moov")), bytes.Index(whole.body, []byte("mdat")); moov < 0 || moov > mdat {
		t.Errorf("the film cannot start while it downloads: moov at %d, mdat at %d", moov, mdat)
	}
	if poster := expectStatus(t, filmPoster, http.StatusOK); poster.header.Get("Content-Type") != "image/webp" {
		t.Errorf("poster type %q", poster.header.Get("Content-Type"))
	}

	part := request(t, http.MethodGet, filmPath, "", "Range", "bytes=0-99")
	if part.status != http.StatusPartialContent || !bytes.Equal(part.body, whole.body[:100]) || !strings.HasPrefix(part.header.Get("Content-Range"), "bytes 0-99/") {
		t.Errorf("range = %d, %d bytes, %q", part.status, len(part.body), part.header.Get("Content-Range"))
	}
	if again := request(t, http.MethodGet, filmPath, "", "If-None-Match", whole.header.Get("ETag")); again.status != http.StatusNotModified {
		t.Errorf("same ETag = %d, want 304", again.status)
	}
	if old := expectStatus(t, "/film/india-api.mp4", http.StatusFound); old.header.Get("Location") != filmPath {
		t.Errorf("the first film's address leads to %q", old.header.Get("Location"))
	}
	expectStatus(t, "/film/nothing.mp4", http.StatusNotFound)
	expectStatus(t, "/film/..%2ffilm.go", http.StatusNotFound)

	home := string(get(t, "/").body)
	for _, want := range []string{`src="` + filmPath + `"`, `poster="` + filmPoster + `"`, "controls", `"@type":"VideoObject"`, `"contentUrl":"` + testOrigin + filmPath + `"`} {
		if !strings.Contains(home, want) {
			t.Errorf("the home page lacks %s", want)
		}
	}
	if strings.Contains(home, "autoplay") {
		t.Error("the film has sound, so it must wait to be played")
	}
}
