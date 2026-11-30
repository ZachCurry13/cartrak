// Package tirepressure answers "which tire pressure gives me the best range?" from the car's own trips. Each trip's pressure is read
// from the car just before it started and scaled to 20 C, so a fill in summer and one in winter can be told apart from the weather.
// A trip's energy per kilometre is then set against the average of trips at the same outside temperature and speed, so the cold,
// the highway and the hills of a week are not blamed on the pressure. Only pressures the car has actually been driven at can be
// compared, and with too little driving it says so instead of guessing.
package tirepressure

import (
	"math"
	"sort"
)

const (
	CellC      = 5.0  // width of a temperature cell, degrees C
	HighwayKph = 72.0 // trips averaging at least this are "highway", the rest "city"
	BandPsi    = 2.0  // width of a pressure band
	minTripKm  = 3.0
	minTripKwh = 0.5
	minCellKm  = 20.0
	minCellN   = 3
	minBandKm  = 30.0
	minBandN   = 3
	okKm       = 150.0
	goodKm     = 400.0
	kpaPerPsi  = 6.894757
)

// Trip is one finished trip with what the analysis needs. Kpa is the mean of the four tires before the trip, scaled to 20 C.
type Trip struct {
	Km, Kwh, TempC, AvgKph, Kpa float64
	HasT, Wet                   bool
}

// Band is one stretch of pressures the car was driven at.
type Band struct {
	FromPsi  float64 `json:"fromPsi"`
	ToPsi    float64 `json:"toPsi"`
	Km       float64 `json:"km"`
	Trips    int     `json:"trips"`
	RelPct   float64 `json:"relPct"` // energy per km against trips at the same temperature and speed: negative is better than average
	Eligible bool    `json:"eligible"`
}

// Result is the analysis.
type Result struct {
	Bands     []Band  `json:"bands"`
	Verdict   string  `json:"verdict"` // "none", "fair" or "good"
	UsedKm    float64 `json:"usedKm"`
	Excluded  int     `json:"excluded"`  // wet-road trips left out
	Best      int     `json:"best"`      // index of the best eligible band, -1 for none
	PerPsiPct float64 `json:"perPsiPct"` // the trend over all the driving: percent of energy per extra psi (negative: more pressure helps)
	MinPsi    float64 `json:"minPsi"`    // the range of pressures driven at
	MaxPsi    float64 `json:"maxPsi"`
}

type cellKey struct {
	lo      float64
	highway bool
}

// Analyze looks at finished trips.
func Analyze(trips []Trip) Result {
	res := Result{Bands: []Band{}, Best: -1, MinPsi: math.Inf(1), MaxPsi: math.Inf(-1)}
	type use struct {
		km, rel, psi float64
	}
	cells := map[cellKey][]Trip{}
	for _, t := range trips {
		if !t.HasT || t.Km < minTripKm || t.Kwh < minTripKwh || t.AvgKph <= 0 || t.Kpa < 100 || t.Kpa > 600 {
			continue
		}
		if t.Wet {
			res.Excluded++
			continue
		}
		k := cellKey{math.Floor(t.TempC/CellC) * CellC, t.AvgKph >= HighwayKph}
		cells[k] = append(cells[k], t)
	}
	var uses []use
	for _, ts := range cells {
		var km, kwh float64
		for _, t := range ts {
			km += t.Km
			kwh += t.Kwh
		}
		if len(ts) < minCellN || km < minCellKm {
			continue
		}
		mean := kwh / km
		for _, t := range ts {
			psi := t.Kpa / kpaPerPsi
			uses = append(uses, use{t.Km, (t.Kwh/t.Km)/mean - 1, psi})
			res.UsedKm += t.Km
			res.MinPsi, res.MaxPsi = math.Min(res.MinPsi, psi), math.Max(res.MaxPsi, psi)
		}
	}
	if len(uses) == 0 {
		res.Verdict, res.MinPsi, res.MaxPsi = "none", 0, 0
		return res
	}
	bands := map[float64]*Band{}
	var sw, sx, sy, sxy, sxx float64
	for _, u := range uses {
		lo := math.Floor(u.psi/BandPsi) * BandPsi
		b := bands[lo]
		if b == nil {
			b = &Band{FromPsi: lo, ToPsi: lo + BandPsi}
			bands[lo] = b
		}
		b.Km += u.km
		b.RelPct += u.km * u.rel * 100 // a distance-weighted sum for now
		b.Trips++
		sw += u.km
		sx += u.km * u.psi
		sy += u.km * u.rel
		sxy += u.km * u.psi * u.rel
		sxx += u.km * u.psi * u.psi
	}
	eligible := 0
	for _, b := range bands {
		b.RelPct /= b.Km
		b.Eligible = b.Km >= minBandKm && b.Trips >= minBandN
		if b.Eligible {
			eligible++
		}
		res.Bands = append(res.Bands, *b)
	}
	sort.Slice(res.Bands, func(i, j int) bool { return res.Bands[i].FromPsi < res.Bands[j].FromPsi })
	for i, b := range res.Bands {
		if b.Eligible && (res.Best < 0 || b.RelPct < res.Bands[res.Best].RelPct) {
			res.Best = i
		}
	}
	if den := sw*sxx - sx*sx; den > 1e-9 {
		res.PerPsiPct = (sw*sxy - sx*sy) / den * 100
	}
	switch {
	case eligible < 2 || res.UsedKm < okKm:
		res.Verdict, res.Best = "none", -1
	case res.UsedKm >= goodKm && eligible >= 3:
		res.Verdict = "good"
	default:
		res.Verdict = "fair"
	}
	return res
}

// ScaleToTwenty is a pressure in kilopascals at an outside temperature, as it would read at 20 C.
func ScaleToTwenty(kpa, outsideC float64) float64 { return kpa * 293.15 / (outsideC + 273.15) }
