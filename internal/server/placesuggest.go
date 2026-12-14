package server

import (
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/places"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// placeSuggestions: GET /api/place-suggestions. The spots the car ended trips at three or more times in the last six months that
// are not inside a named place, to be named with one tap. Admin only.
func (s *Server) placeSuggestions(w http.ResponseWriter, r *http.Request) {
	named, err := s.S.ListNamedPlaces()
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	ts, err := s.S.ListTrips(store.TripFilter{From: time.Now().AddDate(0, -6, 0).Unix(), All: true})
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	var stops []places.Stop
	for _, t := range ts {
		if !t.Open && t.EndLat != nil && t.EndLon != nil {
			stops = append(stops, places.Stop{Lat: *t.EndLat, Lon: *t.EndLon, TS: t.StartTS})
		}
	}
	out := places.Suggest(stops, named, 3, 3)
	if out == nil {
		out = []places.Suggestion{}
	}
	ok(w, out)
}
