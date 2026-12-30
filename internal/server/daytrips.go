package server

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"

	"github.com/ZachCurry13/cartrak/internal/daytrip"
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

// withinTen says whether a day (its midnight) is today, on the clock where it is, or one of the ten days after.
func withinTen(day, now time.Time) bool {
	y, m, d := now.In(day.Location()).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, day.Location())
	return !day.Before(today) && !day.After(today.AddDate(0, 0, 10))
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
	if err != nil || !withinTen(day, time.Now()) {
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

// dayTripOptions: GET /api/day-trips/options. What the Day trips tab starts from: the usual leaving time, as set under More, Settings.
func (s *Server) dayTripOptions(w http.ResponseWriter, r *http.Request) {
	m := 9 * 60
	if s.Cfg != nil {
		m = s.Cfg.DayTripLeaveMin()
	}
	ok(w, map[string]any{"leave": fmt.Sprintf("%02d:%02d", m/60, m%60), "buffer": dayTripBuffer})
}
