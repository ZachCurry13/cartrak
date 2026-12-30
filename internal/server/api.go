package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	// poller.lastOk is when CarTrak last got an answer from Ford; carLastReport is when the car itself last had
	// something new (Ford's own update times). They differ when the car is asleep or out of signal.
	ok(w, map[string]any{"poller": s.P.Status(), "canLink": s.Link != nil, "configured": s.Cfg == nil || s.Cfg.Configured(), "carLastReport": s.S.CarLastReport()})
}

func (s *Server) latest(w http.ResponseWriter, r *http.Request) {
	x, err := s.S.LatestSample()
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	if x == nil {
		ok(w, nil) // null before the first reading
		return
	}
	// ?summary=1 is the small data-saver version. The ETag lets clients get a tiny
	// "304 unchanged" instead of the whole reading when nothing is new.
	sum := r.URL.Query().Get("summary") == "1"
	etag := fmt.Sprintf(`W/"%d-%t"`, x.TS, sum)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if sum {
		ok(w, summarize(x))
		return
	}
	ok(w, x)
}

func tripFilter(r *http.Request) store.TripFilter {
	q := r.URL.Query()
	f := store.TripFilter{Category: q.Get("category")}
	f.From, _ = strconv.ParseInt(q.Get("from"), 10, 64)
	f.To, _ = strconv.ParseInt(q.Get("to"), 10, 64)
	f.Limit, _ = strconv.Atoi(q.Get("limit"))
	f.Limit = min(f.Limit, 1000)
	f.Unlabeled = q.Get("unlabeled") == "1"
	return f
}

func (s *Server) listTrips(w http.ResponseWriter, r *http.Request) {
	ts, err := s.S.ListTrips(tripFilter(r))
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	out := s.tripsWithEnergy(ts)
	s.nameCities(out)
	s.markBase(out)
	ok(w, out)
}

// firstTrip says when the earliest recorded trip started (0 when there are none), so All time can name its start.
func (s *Server) firstTrip(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]int64{"ts": s.S.FirstTripTS()})
}

func (s *Server) tripDetail(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	t, err := s.S.GetTrip(id)
	if err != nil {
		fail(w, 404, "no such trip")
		return
	}
	end := time.Now().Unix()
	if t.EndTS != nil {
		end = *t.EndTS
	}
	if r.URL.Query().Get("samples") == "0" { // data saver: skip the (large) list of route points
		one := s.withFuelOne(s.placeNames(withEnergy(t, s.capacityKwh())))
		s.withTripCost(&one)
		one = s.withCity(one)
		ok(w, map[string]any{"trip": one, "samples": []any{}, "phone": []any{}, "samplesSkipped": true})
		return
	}
	ss, _ := s.S.TrackBetween(t.StartTS, end)
	phone := s.phoneRoute(t.StartTS, end)
	var est *estimateOut
	full := phoneFull(phone)
	if !full {
		est = s.estimateFor(t, true)
	}
	one := s.withFuelOne(s.placeNames(withEnergy(t, s.capacityKwh())))
	s.withTripCost(&one)
	one = s.withCity(one)
	ok(w, map[string]any{"trip": one, "samples": ss, "phone": phone, "phoneFull": full, "estimate": est})
}

func (s *Server) patchTrip(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var b struct{ Category, Notes string }
	if decode(r, &b) != nil || !s.S.CategoryExists(b.Category) {
		fail(w, 400, "choose one of your trip categories")
		return
	}
	if err := s.S.SetTripCategory(id, b.Category, b.Notes); err != nil {
		fail(w, 500, "db error")
		return
	}
	s.S.LogDecision("trip_category", fmt.Sprintf("trip %d: category set by hand to %s", id, b.Category))
	t, _ := s.S.GetTrip(id)
	ok(w, t)
}

// summary totals distance and trip counts per category for a date range.
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	f := tripFilter(r)
	f.Category, f.All = "", true // every trip in the range: All time must reach the first one
	ts, err := s.S.ListTrips(f)
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	type agg struct {
		Trips      int     `json:"trips"`
		DistanceKm float64 `json:"distanceKm"`
		KWh        float64 `json:"kwh"`
		EnergyKm   float64 `json:"energyKm"` // distance of the trips that have an energy figure, for efficiency
		Seconds    float64 `json:"seconds"`  // time spent driving
		Cost       float64 `json:"cost"`     // what the energy or fuel of its trips cost, about
		CostKm     float64 `json:"costKm"`   // distance of the trips that have a cost
		Currency   string  `json:"currency,omitempty"`
	}
	capacity := s.capacityKwh()
	done := make([]tripOut, 0, len(ts))
	for _, t := range ts {
		if !t.Open {
			done = append(done, withEnergy(t, capacity))
		}
	}
	s.withFuel(done) // a gas or hybrid car: the cost of its fuel
	price, currency := s.kwhPrice(f.From), s.currency()
	if s.fuelCar() {
		price = nil
	}
	out := map[string]*agg{"work": {}, "personal": {}}
	for _, t := range done {
		a := out[t.Category]
		if a == nil {
			a = &agg{}
			out[t.Category] = a
		}
		a.Trips++
		a.DistanceKm += t.DistanceKm
		if t.EndTS != nil && *t.EndTS > t.StartTS {
			a.Seconds += float64(*t.EndTS - t.StartTS)
		}
		if t.EnergyKwh != nil {
			a.KWh += *t.EnergyKwh
			a.EnergyKm += t.DistanceKm
			if price != nil && t.EstCost == nil {
				c := *t.EnergyKwh * *price
				t.EstCost = &c
			}
		}
		if t.EstCost != nil {
			a.Cost += *t.EstCost
			a.CostKm += t.DistanceKm
			a.Currency = currency
		}
	}
	ok(w, out)
}
