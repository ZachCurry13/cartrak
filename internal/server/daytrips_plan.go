package server

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/ZachCurry13/cartrak/internal/trips"

	"github.com/ZachCurry13/cartrak/internal/daytrip"
	"github.com/ZachCurry13/cartrak/internal/superchargers"
)

// dayTripOpts is what a search asks for.
type dayTripOpts struct {
	Long      bool
	Buffer    float64
	MaxMin    float64
	LeaveMin  int
	Roads     daytrip.Roads
	Interests []string // the kinds of place wanted; none means a park, beach or lake if one is near, else just a direction
}

type dayTripResult struct {
	Date   string         `json:"date"`
	Mode   string         `json:"mode"`
	Leave  string         `json:"leave"` // when the trip sets out, "09:30"
	Roads  string         `json:"roads"`
	Wanted []string       `json:"interests"`
	Buffer float64        `json:"buffer"`
	Home   map[string]any `json:"home"`
	Ideas  []dayTripIdea  `json:"ideas"`
	Notes  []string       `json:"notes"`
	Needs  string         `json:"needs,omitempty"` // "towns": the small-town list has to be downloaded first
}

// planDayTrips is the places that suit a day, best first, or nil with an HTTP status and a message when it cannot be worked out.
func (s *Server) planDayTrips(ctx context.Context, day time.Time, o dayTripOpts) (*dayTripResult, int, string) {
	long, buffer, leaveMin := o.Long, o.Buffer, o.LeaveMin
	home, capacity := s.homePoint(), s.capacityKwh()
	switch {
	case s.Cfg == nil || !s.Cfg.WeatherLookup():
		return nil, 400, "Day trips need the Weather lookup: turn it on under More, Integrations"
	case capacity == nil || s.fuelCar() || s.whyBaseline().Overall <= 0:
		return nil, 400, "Day trips need a battery size and some recorded trips first"
	}
	loc := s.carLoc()
	fc := s.newForecast(ctx)
	notes := []string{}
	// Trips start from where the car is: usually Home, but on a trip away it is wherever it is parked. Home is the fallback
	// when the car's position is not known, and the way back ends where the trip started.
	var oLat, oLon float64
	oName := "Here"
	if x, _ := s.S.LatestSample(); x != nil && x.Lat != nil && x.Lon != nil {
		oLat, oLon = *x.Lat, *x.Lon
		if home != nil && trips.Haversine(oLat, oLon, home.Lat, home.Lon) <= 400 {
			oName = "Home"
		}
	} else if home != nil {
		oLat, oLon, oName = home.Lat, home.Lon, "Home"
		notes = append(notes, "CarTrak does not know where the car is: starting from Home.")
	} else {
		return nil, 400, "CarTrak does not know where the car is yet, and no place is named Home (More, Places)"
	}
	leaveAt := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc).Add(time.Duration(leaveMin) * time.Minute)
	if now := time.Now().In(loc); leaveAt.Before(now) && leaveAt.Format("2006-01-02") == now.Format("2006-01-02") {
		leaveAt = now.Truncate(30 * time.Minute).Add(30 * time.Minute) // today, and that time has gone: from the next half hour
		if leaveAt.Format("2006-01-02") != now.Format("2006-01-02") {
			leaveAt = now // that half hour is tomorrow: leave now, rather than at midnight of the wrong day
		}
		leaveMin = leaveAt.Hour()*60 + leaveAt.Minute()
	}
	out := leaveAt.Unix()
	here := stopPoint{Name: oName, Lat: oLat, Lon: oLon}
	homeDay, known := dayWeather(fc, oLat, oLon, leaveAt.Add(time.Hour))
	if !known {
		return nil, upstreamFailed, "The weather service did not answer for that day: try again in a moment"
	}
	skipped := 0
	sites := s.knownChargers()
	var ideas []dayTripIdea
	for _, c := range daytrip.Candidates(oLat, oLon, o.MaxMin, o.Roads) {
		arrive := leaveAt.Add(time.Duration(c.DriveMin) * time.Minute)
		d, ok := dayWeather(fc, c.Lat, c.Lon, arrive) // the hours it would be spent out there
		if !ok {
			continue
		}
		if !daytrip.Fine(d) {
			skipped++ // wet, stormy, snowing or too hot or cold: left out, whatever the weather at the start
			continue
		}
		back := arrive.Add(dayTripStay).Unix()
		there := stopPoint{Lat: c.Lat, Lon: c.Lon}
		pct := s.legPct(fc, here, there, out, c.RoadKm, o.Roads.Kph, *capacity) + s.legPct(fc, there, here, back, c.RoadKm, o.Roads.Kph, *capacity)
		to, one := daytrip.ChargeTo(pct, buffer)
		idea := dayTripIdea{Toward: daytrip.Compass(c.Bearing), DriveMin: c.DriveMin, RoadKm: c.RoadKm, Lat: c.Lat, Lon: c.Lon, Score: daytrip.Score(d), Day: d,
			TripPct: math.Round(pct), ChargeTo: to, OneCharge: one, bearing: c.Bearing}
		if one == long {
			continue // a one-charge day wants the trips that fit one charge; a longer trip is one that does not
		}
		if long { // needs a charge at the far end: only where there is a charger, and the way out fits
			site, found := superchargers.Nearest(sites, c.Lat, c.Lon, dayTripChargerKm*1000)
			outPct := s.legPct(fc, here, there, out, c.RoadKm, o.Roads.Kph, *capacity)
			if !found || outPct+buffer > 100 {
				continue
			}
			need := math.Max(0, pct-outPct+buffer-(100-outPct)) / 100 * *capacity
			idea.ChargeAt, idea.ChargeMin = site.Name, math.Round(need/dayTripChargeKw*60)
		}
		ideas = append(ideas, idea)
	}
	sort.SliceStable(ideas, func(i, j int) bool { return ideas[i].Score > ideas[j].Score })
	if len(ideas) == 0 && skipped > 0 {
		notes = append(notes, "Everything within reach looks wet, stormy, or too hot or cold that day.")
	}
	wanted := o.Interests
	if wanted == nil {
		wanted = []string{}
	}
	if len(wanted) > 0 && s.geoClient() == nil {
		notes = append(notes, "City names are off, so places cannot be looked up: showing directions and times. Turn City names on under More, Integrations.")
		wanted = nil
	}
	needs := ""
	if slices.Contains(wanted, "small town") && s.S.TownCount() == 0 {
		needs = "towns"
		notes = append(notes, "The small-town list has not been downloaded yet. It is about 14 MB from GeoNames, fetched once and kept in CarTrak.")
		wanted = slices.DeleteFunc(slices.Clone(wanted), func(k string) bool { return k == "small town" })
		if len(wanted) == 0 {
			ideas = nil // only small towns were asked for: say what is missing, and do not hand back something else instead
		}
	}
	kinds := wanted
	if len(kinds) == 0 {
		kinds = defaultInterests
	}
	top := []dayTripIdea{} // never nil: the page reads ideas.length
	perDir := map[float64]int{}
	seen := map[string]bool{}
	lookups := 0
	for _, x := range ideas {
		if len(top) >= dayTripMaxIdeas || ctx.Err() != nil || lookups >= dayTripMaxLookups {
			break
		}
		if perDir[x.bearing] >= dayTripPerDir {
			continue
		}
		named, asked := s.nameDayTrip(ctx, &x, kinds)
		if lookups += asked; !named && len(wanted) > 0 {
			continue // asked for a zoo: a point without one is no use
		}
		if named { // two points can land on the same park: suggest it once
			key := fmt.Sprintf("%s|%.2f|%.2f", x.Name, x.Lat, x.Lon)
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		if x.OneCharge {
			s.backupCharger(&x, sites)
		}
		perDir[x.bearing]++
		top = append(top, x)
	}
	if len(wanted) > 0 && len(top) < dayTripMaxIdeas && lookups >= dayTripMaxLookups {
		notes = append(notes, "Only some of the places were checked this time. Search again and it carries on from what it already knows.")
	}
	if long && len(sites) == 0 {
		notes = append(notes, "No charger list yet: download the Supercharger list (More, Integrations, Data updates) so longer trips can be matched to a charger.")
	}
	return &dayTripResult{Date: day.Format("2006-01-02"), Mode: map[bool]string{true: "long", false: "one"}[long], Buffer: buffer, Roads: o.Roads.Name, Wanted: wanted, Leave: fmt.Sprintf("%02d:%02d", leaveMin/60, leaveMin%60),
		Home: map[string]any{"day": homeDay, "score": daytrip.Score(homeDay), "name": oName}, Ideas: top, Notes: notes, Needs: needs}, 0, ""
}
