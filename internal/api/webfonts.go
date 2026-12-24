package api

import (
	"embed"
	"net/http"
	"path"
	"strings"
)

// The website's typefaces, served from the binary itself so that no page loads anything
// from another host: Anek by Ek Type, one design drawn across the Indian scripts, and Red
// Hat Mono for code. Both SIL Open Font License 1.1; where they came from and what each
// file holds is in webfonts/SHA256SUMS.

//go:embed webfonts/*.woff2 webfonts/SHA256SUMS
var webFonts embed.FS

// fontFaces is the @font-face block at the top of the site's styles. A browser fetches an
// Indian script only when a page shows it (unicode-range).
const fontFaces = `@font-face{font-family:"Anek Latin";src:url(/fonts/anek-latin.woff2) format("woff2");font-weight:400 800;font-stretch:75% 125%;font-display:swap}
@font-face{font-family:"Poster Deva";src:url(/fonts/poster-devanagari.woff2) format("woff2");font-weight:800;font-stretch:75% 125%;font-display:block;unicode-range:U+0900-097F,U+200C-200D}
@font-face{font-family:"Poster Taml";src:url(/fonts/poster-tamil.woff2) format("woff2");font-weight:800;font-stretch:75% 125%;font-display:block;unicode-range:U+0B80-0BFF}
@font-face{font-family:"Digits";src:url(/fonts/digits-devanagari.woff2) format("woff2");font-display:swap;unicode-range:U+0900-097F}
@font-face{font-family:"Digits";src:url(/fonts/digits-bangla.woff2) format("woff2");font-display:swap;unicode-range:U+0980-09FF}
@font-face{font-family:"Digits";src:url(/fonts/digits-gurmukhi.woff2) format("woff2");font-display:swap;unicode-range:U+0A00-0A7F}
@font-face{font-family:"Digits";src:url(/fonts/digits-gujarati.woff2) format("woff2");font-display:swap;unicode-range:U+0A80-0AFF}
@font-face{font-family:"Digits";src:url(/fonts/digits-odia.woff2) format("woff2");font-display:swap;unicode-range:U+0B00-0B7F}
@font-face{font-family:"Digits";src:url(/fonts/digits-tamil.woff2) format("woff2");font-display:swap;unicode-range:U+0B80-0BFF}
@font-face{font-family:"Digits";src:url(/fonts/digits-telugu.woff2) format("woff2");font-display:swap;unicode-range:U+0C00-0C7F}
@font-face{font-family:"Digits";src:url(/fonts/digits-kannada.woff2) format("woff2");font-display:swap;unicode-range:U+0C80-0CFF}
@font-face{font-family:"Digits";src:url(/fonts/digits-malayalam.woff2) format("woff2");font-display:swap;unicode-range:U+0D00-0D7F}
@font-face{font-family:"Anek Text";src:url(/fonts/text-devanagari.woff2) format("woff2");font-weight:400 800;font-display:swap;unicode-range:U+0900-097F,U+200C-200D}
@font-face{font-family:"Anek Text";src:url(/fonts/text-tamil.woff2) format("woff2");font-weight:400 800;font-display:swap;unicode-range:U+0B80-0BFF}
@font-face{font-family:"Red Hat Mono";src:url(/fonts/red-hat-mono.woff2) format("woff2");font-weight:300 700;font-display:swap}
`

func (s *Server) handleFont(w http.ResponseWriter, r *http.Request) {
	name := path.Base(r.PathValue("file"))
	data, err := webFonts.ReadFile("webfonts/" + name)
	if err != nil || !strings.HasSuffix(name, ".woff2") {
		s.notFound(w, r, "No such font.")
		return
	}
	writeBody(w, r, http.StatusOK, data, "font/woff2", cacheLong, false)
}
