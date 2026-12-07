// Package costtype is what driving costs per mile for each kind of trip (work, personal, a long trip...), from the energy the
// trips used and what a kWh has cost lately.
package costtype

import "sort"

// Trip is one finished trip: its category, kilometers and the battery energy it used.
type Trip struct {
	Category string
	Km, Kwh  float64
}

// Row is one kind of trip.
type Row struct {
	Category  string  `json:"category"`
	Label     string  `json:"label"`
	Trips     int     `json:"trips"`
	Km        float64 `json:"km"`
	Kwh       float64 `json:"kwh"`
	Cost      float64 `json:"cost"`
	CostPerKm float64 `json:"costPerKm"`
	KmPerKwh  float64 `json:"kmPerKwh"`
	GasPerKm  float64 `json:"gasPerKm,omitempty"` // what the gas car would have cost per km, when it is known
}

// minKm is the least a kind of trip must add up to before its figure is worth showing.
const minKm = 16.0

// Build groups the trips by category, prices their energy at kwhPrice (per kWh) and orders the kinds by distance, longest first.
func Build(ts []Trip, kwhPrice float64, labels map[string]string) []Row {
	by := map[string]*Row{}
	for _, t := range ts {
		if t.Km <= 0 || t.Kwh <= 0 {
			continue
		}
		r := by[t.Category]
		if r == nil {
			l := labels[t.Category]
			if l == "" {
				l = t.Category
			}
			r = &Row{Category: t.Category, Label: l}
			by[t.Category] = r
		}
		r.Trips++
		r.Km += t.Km
		r.Kwh += t.Kwh
	}
	out := []Row{}
	for _, r := range by {
		if r.Km < minKm {
			continue
		}
		r.Cost = r.Kwh * kwhPrice
		r.CostPerKm = r.Cost / r.Km
		r.KmPerKwh = r.Km / r.Kwh
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Km > out[j].Km })
	return out
}
