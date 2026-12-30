package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/googleplaces"
	"github.com/ZachCurry13/cartrak/internal/nps"
)

const (
	openKeep   = 24 * time.Hour // hours and closures change: kept for a day, not for months
	parkKeep   = 3 * time.Hour
	kvOpenFor  = "daytrip_open:"
	kvParkFor  = "daytrip_park:"
	nearTownKm = 25.0
)

func point(r *http.Request) (lat, lon float64, ok bool) {
	lat, e1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, e2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	return lat, lon, e1 == nil && e2 == nil && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// kept reads a cached answer that is not older than keep into out.
func (s *Server) kept(key string, keep time.Duration, out any) bool {
	var e struct {
		TS   int64           `json:"ts"`
		Body json.RawMessage `json:"body"`
	}
	if b := s.S.GetKV(key); b == "" || json.Unmarshal([]byte(b), &e) != nil || time.Since(time.Unix(e.TS, 0)) > keep {
		return false
	}
	return json.Unmarshal(e.Body, out) == nil
}

func (s *Server) keep(key string, v any) {
	body, _ := json.Marshal(v)
	b, _ := json.Marshal(map[string]any{"ts": time.Now().Unix(), "body": json.RawMessage(body)})
	_ = s.S.SetKV(key, string(b))
}

// dayTripNearby: GET /api/day-trips/nearby?lat=&lon=&skip=zoo. The other kinds of place near a point, and the small towns around it, so a
// trip to one thing shows what else is there. The places come from what is kept for six months, asking only for the kinds not yet known.
func (s *Server) dayTripNearby(w http.ResponseWriter, r *http.Request) {
	lat, lon, ok2 := point(r)
	if !ok2 {
		fail(w, 400, "CarTrak does not know where that is")
		return
	}
	skip := r.URL.Query().Get("skip")
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	places := []poi{}
	asked := 0
	for _, kind := range dayTripInterests {
		if kind == "small town" || kind == skip || ctx.Err() != nil {
			continue
		}
		found, fetched, err := s.placesFor(ctx, lat, lon, kind)
		if fetched {
			asked++
		}
		if err != nil {
			break
		}
		places = append(places, found[:min(len(found), 2)]...)
	}
	towns := []map[string]any{}
	for _, t := range s.S.TownsNear(lat, lon, nearTownKm, smallTownMin, smallTownMax, 4) {
		towns = append(towns, map[string]any{"name": t.Name + ", " + t.State, "pop": t.Pop})
	}
	ok(w, map[string]any{"places": places, "towns": towns, "asked": asked})
}

// dayTripOpen: GET /api/day-trips/open?name=&lat=&lon=&date=. Whether a place is open that day: Google's status and hours. One billed lookup
// on the owner's own key, only when asked, and kept for a day.
func (s *Server) dayTripOpen(w http.ResponseWriter, r *http.Request) {
	lat, lon, ok2 := point(r)
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if s.Cfg == nil || s.Cfg.GooglePlacesKey() == "" {
		fail(w, 400, "Checking hours uses your Google Places key: add it under More, Integrations")
		return
	}
	if !ok2 || len(name) < 2 || len(name) > 200 {
		fail(w, 400, "say which place")
		return
	}
	var info *googleplaces.PlaceInfo
	key := kvOpenFor + cellKey(lat, lon) + "|" + strings.ToLower(name)
	var cached struct {
		Info *googleplaces.PlaceInfo `json:"info"`
	}
	if s.kept(key, openKeep, &cached) {
		info = cached.Info
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		var err error
		info, err = googleplaces.Details(ctx, nil, s.PlacesURL, s.Cfg.GooglePlacesKey(), name, lat, lon)
		s.noteUse("places", err)
		if err != nil {
			fail(w, upstreamFailed, err.Error())
			return
		}
		s.keep(key, map[string]any{"info": info})
	}
	if info == nil {
		ok(w, map[string]any{"found": false})
		return
	}
	out := map[string]any{"found": true, "name": info.Name, "address": info.Address, "status": info.Status, "mapsLink": info.MapsLink, "website": info.Website}
	if day, err := time.ParseInLocation("2006-01-02", r.URL.Query().Get("date"), s.carLoc()); err == nil && len(info.Weekday) == 7 {
		out["hours"] = info.Weekday[(int(day.Weekday())+6)%7] // Google lists Monday first
		if day.Format("2006-01-02") == time.Now().In(s.carLoc()).Format("2006-01-02") && info.OpenNow != nil {
			out["openNow"] = *info.OpenNow
		}
	}
	ok(w, out)
}

// dayTripPark: GET /api/day-trips/park?name=. The National Park Service's current closures and alerts for a national park (a free key
// under More, Integrations); kept for three hours.
func (s *Server) dayTripPark(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if s.Cfg == nil || s.Cfg.NPSKey() == "" {
		fail(w, 400, "Park alerts need a free National Park Service key: add it under More, Integrations")
		return
	}
	if len(name) < 3 || len(name) > 120 {
		fail(w, 400, "say which park")
		return
	}
	var res struct {
		Park   *nps.Park   `json:"park"`
		Alerts []nps.Alert `json:"alerts"`
	}
	key := kvParkFor + strings.ToLower(name)
	if !s.kept(key, parkKeep, &res) {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		var err error
		res.Park, res.Alerts, err = nps.Alerts(ctx, nil, s.NPSURL, s.Cfg.NPSKey(), name)
		s.noteUse("nps", err)
		if err != nil {
			fail(w, upstreamFailed, err.Error())
			return
		}
		s.keep(key, res)
	}
	if res.Alerts == nil {
		res.Alerts = []nps.Alert{}
	}
	ok(w, map[string]any{"found": res.Park != nil, "park": res.Park, "alerts": res.Alerts})
}
