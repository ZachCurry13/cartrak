package server

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/trips"

	"github.com/ZachCurry13/cartrak/internal/daytrip"
	"github.com/ZachCurry13/cartrak/internal/superchargers"
)

const (
	dayTripBuffer     = 15.0 // percent of battery to keep in hand
	dayTripChargeKw   = 100.0
	dayTripMaxIdeas   = 10 // the page shows five and "Show more" the rest, so asking for more costs no new lookup
	dayTripPerDir     = 2
	dayTripChargerKm  = 30.0
	dayTripMaxLookups = 14             // lookups to the place service in one search: it asks about one place a second, and what it learns is kept
	dayTripStay       = 4 * time.Hour  // time spent at the far end: the forecast is read for these hours, and the way home starts after them
	kvDayTripPOI      = "daytrip_poi:" // places found near a point, kept so the lookup is not asked every time
)

var dayTripKinds = []string{"state park", "beach", "lake"}

type dayTripIdea struct {
	Name            string      `json:"name"`
	Kind            string      `json:"kind,omitempty"`
	Toward          string      `json:"toward"`
	DriveMin        float64     `json:"driveMin"`
	RoadKm          float64     `json:"roadKm"`
	Lat             float64     `json:"lat"`
	Lon             float64     `json:"lon"`
	Score           float64     `json:"score"`
	Day             daytrip.Day `json:"day"`
	TripPct         float64     `json:"roundTripPct"`
	ChargeTo        float64     `json:"chargeTo"`
	OneCharge       bool        `json:"oneCharge"`
	ChargeAt        string      `json:"chargeAt,omitempty"`
	ChargeMin       float64     `json:"chargeMin,omitempty"`
	BackupCharger   string      `json:"backupCharger,omitempty"` // the nearest charger to the far end, as a plan B on a trip that fits one charge
	BackupChargerKm float64     `json:"backupChargerKm,omitempty"`
	bearing         float64
}

// dayTrips: GET /api/day-trips?date=2026-06-13&mode=one|long&buffer=15&hours=3. Places up to three hours away that suit the weather on a
// day, with the charge the round trip needs. Admin only: it asks the weather and place services about points around Home.
func (s *Server) dayTrips(w http.ResponseWriter, r *http.Request) {
	if s.Cfg == nil {
		fail(w, 400, "Day trips are not available")
		return
	}
	loc := s.carLoc()
	day, err := time.ParseInLocation("2006-01-02", r.URL.Query().Get("date"), loc)
	if now := time.Now(); err != nil || day.Before(now.In(loc).Truncate(24*time.Hour).Add(-time.Minute)) || day.After(now.AddDate(0, 0, 10)) {
		fail(w, 400, "choose a day from today to ten days ahead")
		return
	}
	buffer, _ := strconv.ParseFloat(r.URL.Query().Get("buffer"), 64)
	if buffer < 5 || buffer > 35 {
		buffer = dayTripBuffer
	}
	maxMin, _ := strconv.ParseFloat(r.URL.Query().Get("hours"), 64)
	if maxMin *= 60; maxMin < 60 || maxMin > 180 {
		maxMin = 180
	}
	ctx, cancel := context.WithTimeout(r.Context(), 80*time.Second)
	defer cancel()
	o := dayTripOpts{Long: r.URL.Query().Get("mode") == "long", Buffer: buffer, MaxMin: maxMin, LeaveMin: s.Cfg.DayTripLeaveMin(),
		Roads: daytrip.RoadsNamed(r.URL.Query().Get("roads")), Interests: validInterests(strings.Split(r.URL.Query().Get("interests"), ","))}
	if m, ok := settings.ParseLeave(r.URL.Query().Get("leave")); ok {
		o.LeaveMin = m
	}
	res, code, msg := s.planDayTrips(ctx, day, o)
	if res == nil {
		fail(w, code, msg)
		return
	}
	ok(w, res)
}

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
	// Trips start from where the car is: usually Home, but on a vacation or after church it is wherever it is parked. Home is the fallback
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
		leaveMin = leaveAt.Hour()*60 + leaveAt.Minute()
	}
	out := leaveAt.Unix()
	here := stopPoint{Name: oName, Lat: oLat, Lon: oLon}
	homeDay, known := dayWeather(fc, oLat, oLon, leaveAt.Add(time.Hour))
	if !known {
		return nil, 502, "The weather service did not answer for that day: try again in a moment"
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
	if slices.Contains(wanted, "small town") && s.S.TownCount() == 0 {
		notes = append(notes, "The small-town list has not been downloaded: tap Update on Small towns under More, Data updates (about 10 MB, from GeoNames).")
		wanted = slices.DeleteFunc(slices.Clone(wanted), func(k string) bool { return k == "small town" })
	}
	kinds := wanted
	if len(kinds) == 0 {
		kinds = defaultInterests
	}
	var top []dayTripIdea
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
		notes = append(notes, "No charger list yet: download the Supercharger list (More, Data updates) so longer trips can be matched to a charger.")
	}
	return &dayTripResult{Date: day.Format("2006-01-02"), Mode: map[bool]string{true: "long", false: "one"}[long], Buffer: buffer, Roads: o.Roads.Name, Wanted: wanted, Leave: fmt.Sprintf("%02d:%02d", leaveMin/60, leaveMin%60),
		Home: map[string]any{"day": homeDay, "score": daytrip.Score(homeDay), "name": oName}, Ideas: top, Notes: notes}, 0, ""
}

// dayTripOptions: GET /api/day-trips/options. What the Day trips tab starts from: the usual leaving time, as set under More, Settings.
func (s *Server) dayTripOptions(w http.ResponseWriter, r *http.Request) {
	m := 9 * 60
	if s.Cfg != nil {
		m = s.Cfg.DayTripLeaveMin()
	}
	ok(w, map[string]any{"leave": fmt.Sprintf("%02d:%02d", m/60, m%60), "buffer": dayTripBuffer})
}
