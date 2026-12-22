package server

import (
	"context"
	"net/http"
	"time"
)

// searchPlaces turns a typed address into a few places to choose from: GET /api/named-places/search?q=... Admin only. The address
// goes to Google when there is a Google Places key, else to the city lookup service (OpenStreetMap by default), and is not kept. The latter
// stops when City names is switched off.
func (s *Server) searchPlaces(w http.ResponseWriter, r *http.Request) {
	l := s.placeLookup(nil, "") // anywhere: a trip can cross a border
	if l.off() {
		fail(w, 400, "Address lookup is off: City names is switched off in Settings, so nothing is sent to OpenStreetMap")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if x, _ := s.S.LatestSample(); x != nil && x.Lat != nil && x.Lon != nil {
		l.near = &[2]float64{*x.Lat, *x.Lon} // where the car is, so matches in your own region come first
	}
	found, why := l.find(ctx, r.URL.Query().Get("q"))
	switch {
	case why != "":
		fail(w, upstreamFailed, why)
	case len(found) == 0 && l.key == "":
		fail(w, http.StatusNotFound, "Not found on OpenStreetMap, which lists few small businesses. Add the town, type the address, or add a Google Places key (More, Integrations) to find companies by name.")
	default:
		ok(w, found)
	}
}
