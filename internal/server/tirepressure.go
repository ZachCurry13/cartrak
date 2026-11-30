package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/tirepressure"
)

// tirePressureRange says which tire pressure the car has used least energy at, among the pressures it has been driven at, with the
// weather, speed and wet roads taken out. Only trips on the tires now on the car count, once tires are logged. GET /api/tire-pressure/range
func (s *Server) tirePressureRange(w http.ResponseWriter, r *http.Request) {
	from := time.Now().AddDate(0, 0, -366).Unix()
	trips, err := s.S.EnergyTrips(from)
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	temps, _ := s.S.TripTemps(from)
	sets, _ := s.S.TireSets()
	cur := store.TireAt(sets, time.Now().Unix())
	var in []tirepressure.Trip
	for _, t := range trips {
		if t.EndTS == nil || t.StartKwh == nil || t.EndKwh == nil || *t.EndTS <= t.StartTS {
			continue
		}
		if cur != nil {
			if set := store.TireAt(sets, t.StartTS); set == nil || set.ID != cur.ID {
				continue // other tires drive differently: only the set on the car now
			}
		}
		p, outside, found := s.S.TireBefore(t.StartTS)
		if !found {
			continue
		}
		var sum float64
		n := 0
		for _, v := range p {
			if v != nil && *v > 50 {
				sum += *v
				n++
			}
		}
		if n < 4 {
			continue
		}
		x := tirepressure.Trip{Km: t.DistanceKm, Kwh: *t.StartKwh - *t.EndKwh, AvgKph: t.DistanceKm / (float64(*t.EndTS-t.StartTS) / 3600), Kpa: sum / float64(n)}
		if c, has := temps[t.ID]; has {
			x.TempC, x.HasT = c, true
		}
		if outside != nil {
			x.Kpa = tirepressure.ScaleToTwenty(x.Kpa, *outside)
		} else if x.HasT {
			x.Kpa = tirepressure.ScaleToTwenty(x.Kpa, x.TempC)
		}
		if t.StartLat != nil && t.StartLon != nil {
			if mm, known := s.rainDuring(*t.StartLat, *t.StartLon, t.StartTS, *t.EndTS); known && mm >= wetFromMm {
				x.Wet = true
			}
		}
		in = append(in, x)
	}
	out := map[string]any{"result": tirepressure.Analyze(in), "trips": len(in)}
	if cur != nil {
		out["set"] = cur.Name
	}
	if x, _ := s.S.LatestSample(); x != nil {
		f := map[string]any{}
		_ = json.Unmarshal(x.Extra, &f)
		out["placardFront"], out["placardRear"] = ford.Number(f, "wheelPlacardFront"), ford.Number(f, "wheelPlacardRear")
	}
	ok(w, out)
}
