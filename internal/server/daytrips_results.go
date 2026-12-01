package server

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

const (
	kvDayTripPlans = "daytrip_plans"
	keepDayPlans   = 30
)

// plannedTrip is a day trip the owner chose to plan, with what CarTrak estimated for it.
type plannedTrip struct {
	Date     string  `json:"date"`
	Name     string  `json:"name"`
	EstPct   float64 `json:"estPct"`
	ChargeTo float64 `json:"chargeTo"`
}

func (s *Server) loadPlans() []plannedTrip {
	var l []plannedTrip
	_ = json.Unmarshal([]byte(s.S.GetKV(kvDayTripPlans)), &l)
	return l
}

// dayTripPlanned: POST /api/day-trips/planned {date, name, roundTripPct, chargeTo}. Remembers the estimate for a trip that was planned, so
// that afterwards it can be set against what the day really used.
func (s *Server) dayTripPlanned(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Date     string  `json:"date"`
		Name     string  `json:"name"`
		EstPct   float64 `json:"roundTripPct"`
		ChargeTo float64 `json:"chargeTo"`
	}
	if decode(r, &in) != nil || strings.TrimSpace(in.Name) == "" || len(in.Name) > 120 || in.EstPct <= 0 || in.EstPct > 150 {
		fail(w, 400, "that trip did not read")
		return
	}
	if _, err := time.Parse("2006-01-02", in.Date); err != nil {
		fail(w, 400, "that trip did not read")
		return
	}
	p := plannedTrip{Date: in.Date, Name: strings.TrimSpace(in.Name), EstPct: math.Round(in.EstPct), ChargeTo: math.Round(in.ChargeTo)}
	plans := s.loadPlans()
	kept := plans[:0]
	for _, x := range plans {
		if x.Date != p.Date || x.Name != p.Name {
			kept = append(kept, x)
		}
	}
	kept = append(kept, p)
	if len(kept) > keepDayPlans {
		kept = kept[len(kept)-keepDayPlans:]
	}
	b, _ := json.Marshal(kept)
	_ = s.S.SetKV(kvDayTripPlans, string(b))
	ok(w, "kept")
}

// dayTripResults: GET /api/day-trips/results. For each planned trip whose day is over: what was estimated and what that day's driving
// used of the battery (all of the day's trips, not only the outing), so the estimate can be judged.
func (s *Server) dayTripResults(w http.ResponseWriter, r *http.Request) {
	loc := s.carLoc()
	today := time.Now().In(loc).Format("2006-01-02")
	type row struct {
		plannedTrip
		ActualPct *float64 `json:"actualPct"`
		Trips     int      `json:"trips"`
	}
	out := []row{}
	plans := s.loadPlans()
	for i := len(plans) - 1; i >= 0; i-- {
		p := plans[i]
		if p.Date >= today {
			continue
		}
		day, _ := time.ParseInLocation("2006-01-02", p.Date, loc)
		ts, err := s.S.ListTrips(store.TripFilter{From: day.Unix(), To: day.Add(24 * time.Hour).Unix(), All: true})
		if err != nil {
			continue
		}
		x := row{plannedTrip: p}
		var used float64
		for _, t := range ts {
			if t.Open || t.StartSoC == nil || t.EndSoC == nil || *t.StartSoC < *t.EndSoC {
				continue
			}
			used += *t.StartSoC - *t.EndSoC
			x.Trips++
		}
		if x.Trips > 0 {
			used = math.Round(used)
			x.ActualPct = &used
		}
		out = append(out, x)
	}
	ok(w, out)
}
