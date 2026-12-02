package tripchain

import (
	"math"
	"sort"
)

// segment finds the best chargers between two places: the nodes (start, chargers, end) and the energy of the last leg.
func segment(p Params, from, to Station, startPct float64, stations []Station) ([]Station, float64, error) {
	direct := haversineKm(from, to)
	nodes := []Station{from}
	for _, s := range stations {
		if haversineKm(from, s)+haversineKm(s, to) <= direct*corridorX+corridorKm {
			nodes = append(nodes, s)
		}
	}
	nodes = append(nodes, to)
	n := len(nodes)
	toDest := make([]float64, n)
	for i := range nodes {
		toDest[i] = haversineKm(nodes[i], to)
	}
	avail := func(pct float64) float64 { return (pct - p.ReservePct) / 100 * p.CapacityKwh } // kWh above the reserve
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return toDest[order[a]] > toDest[order[b]] })
	best := make([]float64, n)
	prev := make([]int, n)
	for i := range best {
		best[i], prev[i] = math.Inf(1), -1
	}
	best[0] = 0
	for _, u := range order {
		if math.IsInf(best[u], 1) {
			continue
		}
		reach := avail(p.TargetPct)
		if u == 0 {
			reach = avail(startPct)
		}
		for _, v := range order {
			if v == u || v == 0 || toDest[v] >= toDest[u] {
				continue
			}
			km, m, kwh := p.legFull(nodes[u], nodes[v])
			if kwh > reach || (p.MaxLegKm > 0 && km > p.MaxLegKm) || (p.MaxLegMin > 0 && m > p.MaxLegMin) {
				continue
			}
			cost := best[u] + m
			if v != n-1 {
				cost += chargeMin(p, nodes[v], kwh) + nodes[v].Penalty
			}
			if cost < best[v] {
				best[v], prev[v] = cost, u
			}
		}
	}
	if math.IsInf(best[n-1], 1) {
		return nil, 0, ErrNoChain
	}
	var seg []Station
	for v := n - 1; v != -1; v = prev[v] {
		seg = append([]Station{nodes[v]}, seg...)
	}
	_, _, lastKwh := p.legFull(seg[len(seg)-2], seg[len(seg)-1])
	return seg, lastKwh, nil
}

func minutes(p Params, km float64) float64 { return km / p.SpeedKph * 60 }

// chargeMin is what a stop costs when it replaces the energy the leg into it used: the time to park and plug in, plus that energy
// (kWh) at what the charger and the car allow.
func chargeMin(p Params, s Station, legKwh float64) float64 {
	kw := p.CarKw
	if s.Kw > 0 && float64(s.Kw) < kw {
		kw = float64(s.Kw)
	}
	return overhead + legKwh/kw*60
}

// margin is the percent of battery kept above the reserve on leaving a charger.
const margin = 5.0

// split cuts the chain into days: when the next leg would pass the day limit, the night is spent at the stop already reached.
// It also carries the battery along: a stop charges only as far as the next leg needs (never past the target), at the power of the
// charger or the car, whichever is lower.
func split(p Params, chain []link) []Day {
	drop := func(kwh float64) float64 { return kwh / p.CapacityKwh * 100 }
	day := Day{StartPct: p.StartPct, Stops: []Stop{{Station: chain[0].Station, Kind: "start", DepartPct: p.StartPct, ArrivePct: p.StartPct}}}
	days := []Day{}
	elapsed, pct := 0.0, p.StartPct
	for i := 1; i < len(chain); i++ {
		a, b := chain[i-1], chain[i]
		km, m, kwh := p.legFull(a.Station, b.Station)
		if i > 1 && (a.night || (p.DayMin > 0 && elapsed+m > p.DayMin)) {
			day.Stops[len(day.Stops)-1].Kind = "overnight"
			days = append(days, day)
			if a.kind == "charge" { // a night at a charger fills the battery
				pct = p.TargetPct
			}
			day = Day{StartPct: pct, Stops: []Stop{{Station: a.Station, Kind: "overnight", ArrivePct: pct, DepartPct: pct}}}
			elapsed = 0
		}
		arrive := pct - drop(kwh)
		day.Km += km
		day.DriveMin += m
		elapsed += m
		st := Stop{Station: b.Station, Kind: b.kind, ArriveMin: elapsed, ArrivePct: arrive, DepartPct: arrive, LegKm: km}
		if b.kind == "charge" {
			depart := p.TargetPct
			if i+1 < len(chain) {
				_, _, nextKwh := p.legFull(b.Station, chain[i+1].Station)
				next := drop(nextKwh)
				depart = math.Min(p.TargetPct, math.Max(arrive, p.ReservePct+next+margin))
			}
			kw := p.CarKw
			if b.Kw > 0 && float64(b.Kw) < kw {
				kw = float64(b.Kw)
			}
			st.Kwh = math.Max(0, (depart-arrive)/100*p.CapacityKwh)
			st.ChargeMin = overhead + st.Kwh/kw*60
			st.DepartPct = depart
			day.ChargeMin += st.ChargeMin
			day.ChargeStops++
			elapsed += st.ChargeMin
		}
		st.DepartMin = elapsed
		pct = st.DepartPct
		day.Stops = append(day.Stops, st)
	}
	return append(days, day)
}
