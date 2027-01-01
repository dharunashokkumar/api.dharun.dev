package api

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/dharunashokkumar/api.dharun.dev/internal/panchang"
)

type muhuratView struct {
	Place panchangPlace `json:"place"`
	panchang.Muhurat
}

// handleMuhurat answers the named windows of a day, with the panchang's place rules.
func (s *Server) handleMuhurat(w http.ResponseWriter, r *http.Request) {
	place, view, ok := s.panchangPlace(w, r)
	if !ok {
		return
	}
	date, cache, ok := s.almanacDate(w, r, place.Zone, ", or today.")
	if !ok {
		return
	}
	day, err := panchang.ComputeMuhurat(date, place)
	if errors.Is(err, panchang.ErrNoSunrise) {
		s.fail(w, r, http.StatusUnprocessableEntity, "no_sunrise", "The sun does not rise and set there on that date or a day beside it, so the day cannot be divided.")
		return
	}
	if err != nil {
		s.fail(w, r, http.StatusInternalServerError, "internal_error", "Internal error.")
		return
	}
	s.ok(w, r, muhuratView{Place: view, Muhurat: day}, meta{Note: muhuratNote + s.origin(r) + "/docs/muhurat."}, cache)
}

const muhuratNote = "Computed from sunrise, sunset and the moon's nakshatra at the place. The day runs from sunrise to the next sunrise, so " +
	"windows of the night carry the next date. Almanacs differ in their conventions; the ones used here are listed at "

func init() {
	mcpTools = append(mcpTools, mcpTool{
		Name:        "get_muhurat",
		Description: "Auspicious and inauspicious times of a day at a place: choghadiya of the day and night, the 24 planetary hours (hora), Brahma muhurta, Abhijit, Vijaya, Godhuli, Nishita, the two sandhyas, Amrit kalam, Rahu kalam, Yamagandam, Gulika kalam, Dur muhurtam and Varjyam, with start and end times. Does not choose dates for weddings or other ceremonies.",
		InputSchema: schema([]string{"date"}, map[string]any{
			"date":    text("YYYY-MM-DD or today."),
			"pincode": text("Indian pincode of the place."),
			"lat":     map[string]any{"type": "number"},
			"lng":     map[string]any{"type": "number"},
			"tz":      text("IANA time zone. Default Asia/Kolkata."),
		}),
		path: func(args map[string]any) (string, error) {
			date, err := required(args, "date")
			return "/v1/muhurat/" + url.PathEscape(date) + query(args, map[string]string{"pincode": "pincode", "lat": "lat", "lng": "lng", "tz": "tz"}), err
		},
	})
}
