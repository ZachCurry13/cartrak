package server

import (
	"context"
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

const (
	autoRoutesKey   = "auto_route_estimates" // "on" or empty: off until an admin switches it on
	autoRoutesEvery = 10 * time.Minute
	autoRoutesBatch = 5                // trips per round
	autoRoutesGap   = 10 * time.Second // between two trips: the public routing server is for light use
)

func (s *Server) autoRoutesOn() bool { return s.core().GetKV(autoRoutesKey) == "on" }

// pendingRoutes lists the older trips that are still a straight line and could get an estimated road, newest first.
func (s *Server) pendingRoutes() []*store.Trip {
	have := s.S.RouteEstimateIDs()
	list, err := s.S.ListTrips(store.TripFilter{All: true})
	if err != nil {
		return nil
	}
	var pending []*store.Trip
	for _, t := range list {
		if t.Open || t.EndTS == nil || t.DistanceKm < 0.5 || have[t.ID] || s.hasPhoneTrack(t) {
			continue
		}
		pending = append(pending, t)
	}
	return pending
}

// estimateRound, when switched on and the road lookup is on, estimates the roads of old trips a few at a time. A trip that fails
// is not tried again for an hour (estimateFor) and one the service has no road for is given up on. It says how many it tried.
func (s *Server) estimateRound(ctx context.Context, gap time.Duration) int {
	if !s.autoRoutesOn() || !s.routeLookupOn() {
		return 0
	}
	n := 0
	for _, t := range s.pendingRoutes() {
		if n >= autoRoutesBatch {
			break
		}
		if s.failedLately(t.ID) {
			continue // it must not hold up the trips behind it
		}
		s.estimateFor(t, true)
		n++
		select {
		case <-ctx.Done():
			return n
		case <-time.After(gap):
		}
	}
	return n
}

func (s *Server) RouteEstimateLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(autoRoutesEvery):
		}
		s.estimateRound(ctx, autoRoutesGap)
	}
}

// setAutoRoutes: POST /api/trips/estimate-routes/auto {"enabled": bool}. Admin only.
func (s *Server) setAutoRoutes(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Enabled bool `json:"enabled"`
	}
	if decode(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	v := ""
	if b.Enabled {
		v = "on"
	}
	if saved(w, s.core().SetKV(autoRoutesKey, v)) {
		ok(w, map[string]bool{"enabled": b.Enabled})
	}
}
