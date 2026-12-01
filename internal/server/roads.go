package server

import (
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/ZachCurry13/cartrak/internal/insights"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/trips"
)

const (
	roughDefaultPct = 30.0 // what a gravel or dirt road costs before the car's own tagged trips say otherwise
	roadMinTagged   = 3    // tagged trips needed before trusting the measurement
	roadMinPlain    = 8    // and untagged ones to compare them with
)

// roadRatios is how each past trip's efficiency compared with what its speed and temperature predicted (above 1 is better), grouped by
// its road tag; untagged trips are under "". It is nil when no trip is tagged.
func (s *Server) roadRatios() map[string][]float64 {
	tags := s.S.AllRoadTags()
	if len(tags) == 0 {
		return nil
	}
	from := time.Now().AddDate(0, 0, -366).Unix()
	ts, err := s.S.EnergyTrips(from)
	if err != nil {
		return nil
	}
	temps, _ := s.S.TripTemps(from)
	base, capacity := s.whyBaseline(), s.capacityKwh()
	out := map[string][]float64{}
	for _, t := range ts {
		if t.Open || t.EndTS == nil || t.DistanceKm < 3 {
			continue
		}
		e, ok := trips.EnergyUsed(t, capacity)
		hours := float64(*t.EndTS-t.StartTS) / 3600
		if !ok || e.Kwh <= 0 || hours <= 0 {
			continue
		}
		group := ""
		if tc, has := temps[t.ID]; has {
			group = insights.BandName(tc)
		}
		if exp := base.ExpectedKmPerKwh(t.DistanceKm/hours, group); exp > 0 {
			out[tags[t.ID]] = append(out[tags[t.ID]], (t.DistanceKm/e.Kwh)/exp)
		}
	}
	return out
}

func medianOf(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// learnedRoad is the extra energy a tagged road costs, measured from the car's own tagged trips against its ordinary ones: percent, how
// many trips it rests on, and whether there are enough of them to say.
func (s *Server) learnedRoad(tag string) (pct float64, n int, learned bool) {
	r := s.roadRatios()
	tagged, plain := r[tag], r[""]
	if n = len(tagged); n < roadMinTagged || len(plain) < roadMinPlain {
		return 0, n, false
	}
	return math.Min(80, math.Max(0, (medianOf(plain)/medianOf(tagged)-1)*100)), n, true
}

// roughEffectPct is what gravel or dirt costs on the way to or from a place: learned, or the usual estimate.
func (s *Server) roughEffectPct() float64 {
	if pct, _, ok := s.learnedRoad("rough"); ok && pct > 0 {
		return pct
	}
	return roughDefaultPct
}

// roughKm is, for each stop, how much of the way to or from it is gravel or dirt: from the named place the stop is at, or 0.
func (s *Server) roughKm(stops []stopPoint) []float64 {
	out := make([]float64, len(stops))
	ps, err := s.S.ListNamedPlaces()
	if err != nil {
		return out
	}
	for i, st := range stops {
		for _, p := range ps {
			if p.RoughKm > 0 && trips.Haversine(st.Lat, st.Lon, p.Lat, p.Lon) <= math.Max(p.RadiusM, 200) {
				out[i] = p.RoughKm
			}
		}
	}
	return out
}

type roadEffectOut struct {
	Trips     int      `json:"trips"`
	Learned   bool     `json:"learned"`
	EffectPct *float64 `json:"effectPct,omitempty"`
}

// tripRoadTag: GET /api/trips/{id}/surface. The trip's tag, and what each kind of road costs this car so far.
func (s *Server) tripRoadTag(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	out := map[string]any{"tag": s.S.RoadTag(id)}
	for _, tag := range store.RoadTags {
		pct, n, ok := s.learnedRoad(tag)
		e := roadEffectOut{Trips: n, Learned: ok}
		if ok {
			e.EffectPct = &pct
		}
		out[tag] = e
	}
	ok(w, out)
}

// setTripRoadTag: PUT /api/trips/{id}/surface {"tag": "snow" | "rough" | ""}. Admin only.
func (s *Server) setTripRoadTag(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var in struct {
		Tag string `json:"tag"`
	}
	if t, err := s.S.GetTrip(id); err != nil || t == nil || decode(r, &in) != nil || !store.ValidRoadTag(in.Tag) {
		fail(w, 400, "choose snow or ice, rough or dirt, or an ordinary road")
		return
	}
	if err := s.S.SetRoadTag(id, in.Tag); err != nil {
		fail(w, 500, "db error")
		return
	}
	ok(w, "saved")
}
