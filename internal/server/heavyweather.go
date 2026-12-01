package server

import (
	"context"
	"fmt"
	"time"

	"github.com/ZachCurry13/cartrak/internal/push"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

const (
	kvHeavyFor    = "heavy_wx_for"
	heavyFromHour = 19 // the evening before, from 7 pm
	heavyDayFrom  = 6  // the hours of tomorrow that count: 6 am to 8 pm
	heavyDayTo    = 20
)

// heavyWeatherOnce looks at tomorrow's driving hours each evening, once, and warns of heavy rain, heavy snow, freezing rain or a
// thunderstorm where the car is (or Home): the evening before, so there is time to move a day or leave early. Needs the Weather lookup.
func (s *Server) heavyWeatherOnce(ctx context.Context, now time.Time) {
	if s.Cfg == nil || !s.Cfg.WeatherLookup() {
		return
	}
	loc := s.carLoc()
	local := now.In(loc)
	tomorrow := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, loc)
	if s.Cfg.AlertsPaused(local) || local.Hour() < heavyFromHour || s.S.GetKV(kvHeavyFor) == tomorrow.Format("2006-01-02") {
		return
	}
	lat, lon, found := s.whereToWatch()
	if !found {
		return
	}
	fc := s.newForecast(ctx)
	var hs []weather.Hour
	for h := heavyDayFrom; h < heavyDayTo; h++ {
		ts := tomorrow.Add(time.Duration(h) * time.Hour).Unix()
		if x, ok := fc.look(lat, lon, ts); ok && abs64(x.TS-ts) <= 1800 {
			hs = append(hs, x)
		}
	}
	if len(hs) < 6 {
		return // no forecast yet: try again on the next look
	}
	_ = s.S.SetKV(kvHeavyFor, tomorrow.Format("2006-01-02"))
	o := weather.Look(hs)
	kind := o.Heavy()
	if kind == "" {
		return
	}
	us := s.Cfg.LiveGasUnits()
	title, body := heavyText(kind, o, us, time.Unix(o.PeakTS, 0).In(loc))
	body += s.appointmentsTomorrow(ctx, tomorrow, loc)
	s.tell(ctx, push.Alert{Kind: push.HeavyWeather, Title: title, Body: body, URL: "#/"})
}

// whereToWatch is where the weather is read: where the car last was, else Home.
func (s *Server) whereToWatch() (lat, lon float64, found bool) {
	if x, _ := s.S.LatestSample(); x != nil && x.Lat != nil && x.Lon != nil {
		return *x.Lat, *x.Lon, true
	}
	if h := s.homePoint(); h != nil {
		return h.Lat, h.Lon, true
	}
	return 0, 0, false
}

func heavyText(kind string, o weather.Outlook, us bool, peak time.Time) (title, body string) {
	at := peak.Format("3 pm")
	snow, rain, unit := o.SnowCm, o.RainMm, "cm"
	rainUnit := "mm"
	if us {
		snow, rain, unit, rainUnit = o.SnowCm/2.54, o.RainMm/25.4, "in", "in"
	}
	switch kind {
	case "snow":
		return "Heavy snow tomorrow", fmt.Sprintf("About %s %s of snow, heaviest around %s. Roads will be slow: consider staying home, or leave early.", trim1(snow), unit, at)
	case "ice":
		return "Freezing rain tomorrow", fmt.Sprintf("Freezing rain is expected, around %s. Roads can be icy: consider staying home.", at)
	case "thunder":
		return "Thunderstorms tomorrow", fmt.Sprintf("A thunderstorm is expected, around %s. Consider moving what you can, or leaving early.", at)
	}
	return "Heavy rain tomorrow", fmt.Sprintf("About %s %s of rain, heaviest around %s. Allow extra time: consider staying home, or leave early.", trim1(rain), rainUnit, at)
}

func trim1(v float64) string {
	if v >= 10 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

// appointmentsTomorrow is a sentence about tomorrow's appointments when the calendar is on and has some, so a warning says what it
// puts at risk: " You have 3 appointments tomorrow, the first at 9:00 am."
func (s *Server) appointmentsTomorrow(ctx context.Context, tomorrow time.Time, loc *time.Location) string {
	list, _, on := s.appointments(ctx, tomorrow)
	if !on {
		return ""
	}
	n, first := 0, int64(0)
	for _, a := range list {
		if a.AllDay {
			continue
		}
		if n == 0 || a.Start < first {
			first = a.Start
		}
		n++
	}
	switch n {
	case 0:
		return ""
	case 1:
		return fmt.Sprintf(" You have an appointment tomorrow, at %s.", time.Unix(first, 0).In(loc).Format("3:04 pm"))
	}
	return fmt.Sprintf(" You have %d appointments tomorrow, the first at %s.", n, time.Unix(first, 0).In(loc).Format("3:04 pm"))
}
