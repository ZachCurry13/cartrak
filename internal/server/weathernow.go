package server

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/insights"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

// nowHour is one hour of the forecast where the car is.
type nowHour struct {
	TS     int64    `json:"ts"`
	TempC  *float64 `json:"tempC"`
	WindKm float64  `json:"windKph"`
	GustKm float64  `json:"gustKph"`
	RainMm float64  `json:"rainMm"`
	SnowCm float64  `json:"snowCm"`
	PopPct *float64 `json:"popPct,omitempty"`
	Label  string   `json:"label"`
}

const (
	nowHours      = 12   // how far ahead Home looks
	coldSnapC     = 0.0  // a low at or under this is a cold night
	coldSnapDropC = 10.0 // or a fall of this much from now
	psiPerC       = 0.18 // tire pressure falls about 1 psi for every 10 F, so 0.18 psi for every degree C
)

// weatherNow: GET /api/weather/now. The next twelve hours where the car is, what the cold costs in range by the car's own trips, and a
// heads-up when a cold night is coming. Only a position rounded to a map cell goes to the weather service.
func (s *Server) weatherNow(w http.ResponseWriter, r *http.Request) {
	if s.Cfg == nil || !s.Cfg.WeatherLookup() {
		ok(w, map[string]any{"on": false})
		return
	}
	x, _ := s.S.LatestSample()
	if x == nil || x.Lat == nil || x.Lon == nil {
		ok(w, map[string]any{"on": true, "hours": []nowHour{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	fc := s.newForecast(ctx)
	start := time.Now().Truncate(time.Hour)
	hours := make([]nowHour, 0, nowHours)
	var low *float64
	var lowTS int64
	var now *float64
	for i := 0; i < 24; i++ {
		ts := start.Add(time.Duration(i) * time.Hour).Unix()
		h, found := fc.look(*x.Lat, *x.Lon, ts)
		if !found || abs64(h.TS-ts) > 1800 {
			continue
		}
		if i == 0 {
			now = h.TempC
		}
		if h.TempC != nil && (low == nil || *h.TempC < *low) {
			v := *h.TempC
			low, lowTS = &v, ts
		}
		if i < nowHours {
			hours = append(hours, nowHour{TS: ts, TempC: h.TempC, WindKm: h.SpeedKm, GustKm: h.GustKm, RainMm: h.RainMm, SnowCm: h.SnowCm, PopPct: h.PopPct, Label: weather.CodeLabel(h.Code)})
		}
	}
	out := map[string]any{"on": true, "hours": hours}
	if now != nil {
		if pct, learned := s.coldRangeLoss(*now); learned {
			out["rangeLossPct"] = pct
		}
	}
	if low != nil && now != nil && (*low <= coldSnapC || *now-*low >= coldSnapDropC) {
		out["cold"] = map[string]any{"lowC": *low, "lowTs": lowTS, "tirePsi": math.Round(math.Max(0, *now-*low)*psiPerC*10) / 10}
	}
	ok(w, out)
}

// coldRangeLoss is how much less range the car gets at this temperature than in mild weather, by its own trips: 0 to 100 (a negative
// number means more). It says false when the car's history is too thin to know.
func (s *Server) coldRangeLoss(tempC float64) (float64, bool) {
	base := s.whyBaseline()
	if base.Overall <= 0 || len(base.TempKmPKwh) == 0 {
		return 0, false
	}
	here, mild := insights.BandName(tempC), insights.BandName(mildC)
	if here == "" || mild == "" || here == mild {
		return 0, false
	}
	a, b := base.ExpectedKmPerKwh(80, here), base.ExpectedKmPerKwh(80, mild)
	if a <= 0 || b <= 0 {
		return 0, false
	}
	return math.Round((1-a/b)*1000) / 10, true
}

// mildC is a mild day, the yardstick for what cold costs.
const mildC = 18.0
