package analytics

import (
	"sort"
	"time"

	"github.com/ZachCurry13/cartrak/internal/fuel"
)

// ladderBadges are the next rungs of ladders that already have a first rung (see js/pages/trophies.js): streaks, trips and regulars.
func ladderBadges(ts []Trip, loc *time.Location) []*tracker {
	streak7 := newBadge("streak7", "7-day streak", "📆", "Drive 7 days in a row", "days", 7)
	streak100 := newBadge("streak100", "100-day streak", "🔥", "Drive 100 days in a row", "days", 100)
	trips5000 := newBadge("trips5000", "5,000 trips", "🏅", "Make 5,000 trips", "count", 5000)
	regular50 := newBadge("regular50", "Regular, 50 visits", "📌", "Visit the same named place 50 times", "count", 50)
	regular100 := newBadge("regular100", "Regular, 100 visits", "📍", "Visit the same named place 100 times", "count", 100)
	var tripN float64
	runVisits := map[string]int{}
	var dayInts []int
	seenDays := map[int]bool{}
	for i := range ts {
		t := &ts[i]
		if t.Km < 0.3 {
			continue
		}
		tripN++
		trips5000.see(tripN, t.End)
		if t.To != "" && t.To != "Home" {
			runVisits[t.To]++
			regular50.see(float64(runVisits[t.To]), t.End)
			regular100.see(float64(runVisits[t.To]), t.End)
		}
		d := time.Unix(t.Start, 0).In(loc)
		n := int(time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, loc).Unix() / 86400)
		if !seenDays[n] {
			seenDays[n] = true
			dayInts = append(dayInts, n)
			sort.Ints(dayInts)
			run := float64(runOf(dayInts))
			streak7.see(run, t.End)
			streak100.see(run, t.End)
		}
	}
	return []*tracker{streak7, streak100, trips5000, regular50, regular100}
}

// chargeBadges are the trophies about charging sessions and the energy added.
func chargeBadges(cs []Charge, loc *time.Location) []*tracker {
	quick := newBadge("quick", "Quick charge", "⏱️", "Add 40 kWh or more in under half an hour", "count", 1)
	detective := newBadge("detective", "Loss detective", "🔍", "Enter the charger's own kWh on 10 sessions, so CarTrak can measure charging loss", "count", 10)
	plug := newBadge("plugstreak", "Plugged-in streak", "🔌", "Start a charge in the evening or night on 14 days in a row", "count", 14)
	var measured float64
	var plugDays []int
	seenDay := map[int]bool{}
	sorted := append([]Charge(nil), cs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })
	for _, c := range sorted {
		if c.Kwh >= 40 && c.End > c.Start && c.End-c.Start <= 1800 {
			quick.see(1, c.End)
		}
		if c.Eff != nil {
			measured++
			detective.see(measured, c.End)
		}
		s := time.Unix(c.Start, 0).In(loc)
		if s.Hour() >= 17 || s.Hour() < 5 {
			d := time.Date(s.Year(), s.Month(), s.Day(), 12, 0, 0, 0, loc)
			if s.Hour() < 5 {
				d = d.AddDate(0, 0, -1) // after midnight counts for the evening before
			}
			if n := int(d.Unix() / 86400); !seenDay[n] {
				seenDay[n] = true
				plugDays = append(plugDays, n)
				sort.Ints(plugDays)
				plug.see(float64(runOf(plugDays)), c.End)
			}
		}
	}
	mwh100 := newBadge("mwh100", "100 MWh", "🏭", "Charge 100,000 kWh in all", "kwh", 100000)
	var kwhTotal float64
	for _, c := range sorted {
		kwhTotal += c.Kwh
		mwh100.see(kwhTotal, c.End)
	}
	return []*tracker{quick, detective, plug, mwh100}
}

// fuelBadges are the trophies about the tank: distance between fill-ups and the price paid.
func fuelBadges(fills []fuel.Fill) []*tracker {
	muncher := newBadge("muncher", "Mile muncher", "⛽", "Drive 400 miles between two fill-ups", "km", 400*kmPerMile)
	thrifty := newBadge("thrifty", "Thrifty fill", "💰", "Fill up at a price 10% under your average, once you have 5 fill-ups priced", "count", 1)
	var paid, gal float64
	nPriced := 0
	for i, f := range fills {
		if i > 0 {
			if km, _, _ := fuel.Between(fills[i-1], f, 0); km > 0 {
				muncher.see(km, f.TS)
			}
		}
		if f.Gallons != nil && f.PricePerGal != nil && *f.Gallons > 0 {
			if nPriced >= 5 && *f.PricePerGal <= 0.9*paid/gal {
				thrifty.see(1, f.TS)
			}
			paid += *f.Gallons * *f.PricePerGal
			gal += *f.Gallons
			nPriced++
		}
	}
	return []*tracker{muncher, thrifty}
}
