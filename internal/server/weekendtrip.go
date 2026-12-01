package server

import (
	"context"
	"fmt"
	"time"

	"github.com/ZachCurry13/cartrak/internal/daytrip"
	"github.com/ZachCurry13/cartrak/internal/push"
)

const (
	kvWeekendFor   = "weekend_trip_for"
	weekendFrom    = 15 // the heads-up goes out on a Friday from 3 pm...
	weekendUntil   = 20 // ...until 8 pm
	homeWetScore   = 55 // a day at Home scoring this or less is a poor one
	betterByPoints = 25 // and a place has to beat it by this much to be worth the drive
	goodScore      = 75
)

// weekendTripOnce looks at the weekend on a Friday afternoon, once. When either day is poor at Home and a place within one charge
// is clearly better, it says where, and what to charge to. Needs the Weather lookup, a Home place and recorded trips, like Day trips.
func (s *Server) weekendTripOnce(ctx context.Context, now time.Time) {
	if s.Cfg == nil || !s.Cfg.WeatherLookup() {
		return
	}
	loc := s.carLoc()
	local := now.In(loc)
	key := local.Format("2006-01-02")
	if s.Cfg.AlertsPaused(local) || local.Weekday() != time.Friday || local.Hour() < weekendFrom || local.Hour() >= weekendUntil || s.S.GetKV(kvWeekendFor) == key {
		return
	}
	_ = s.S.SetKV(kvWeekendFor, key) // looked at once on a Friday, whatever the answer
	var bestIdea *dayTripIdea
	var bestDay time.Time

	for _, d := range s.Cfg.WeekendDayOffsets() {
		day := time.Date(local.Year(), local.Month(), local.Day()+d, 0, 0, 0, 0, loc)
		res, _, _ := s.planDayTrips(ctx, day, dayTripOpts{Buffer: dayTripBuffer, MaxMin: 180, LeaveMin: s.Cfg.DayTripLeaveMin(), Roads: daytrip.RoadsMixed})
		if res == nil || len(res.Ideas) == 0 {
			continue
		}
		hs, _ := res.Home["score"].(float64)
		top := res.Ideas[0]
		if hs <= homeWetScore && top.Score >= goodScore && top.Score >= hs+betterByPoints && (bestIdea == nil || top.Score > bestIdea.Score) {
			bestIdea, bestDay = &top, day
		}
	}
	if bestIdea == nil {
		return
	}
	us := s.Cfg.LiveGasUnits()
	temp := fmt.Sprintf("%.0f°C", bestIdea.Day.TempC)
	if us {
		temp = fmt.Sprintf("%.0f°F", bestIdea.Day.TempC*9/5+32)
	}
	s.tell(ctx, push.Alert{Kind: push.WeekendTrip, Title: "A better day is a drive away",
		Body: fmt.Sprintf("%s looks poor at home. About %s %s there is %s, %s: charge to %d%% tonight for there and back, with about %d%% left.",
			bestDay.Format("Monday"), hoursText(bestIdea.DriveMin), bestIdea.Toward, bestIdea.Name, temp, int(bestIdea.ChargeTo), int(dayTripBuffer)),
		URL: "#/plan/trips"})
}
