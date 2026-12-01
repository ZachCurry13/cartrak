package server

import (
	"math"
	"time"

	"github.com/ZachCurry13/cartrak/internal/superchargers"
	"github.com/ZachCurry13/cartrak/internal/trips"

	"github.com/ZachCurry13/cartrak/internal/tzlookup"

	"github.com/ZachCurry13/cartrak/internal/daytrip"
)

// carLoc is the time zone where the car is, so "leaving at 9:00" on a vacation is nine o'clock there, not at home. It falls back to the
// default time zone setting when the car's position is not known.
func (s *Server) carLoc() *time.Location {
	fallback := s.Cfg.Location()
	if x, _ := s.S.LatestSample(); x != nil && x.Lat != nil && x.Lon != nil {
		if s.ZoneAt != nil {
			return s.ZoneAt(*x.Lat, *x.Lon, fallback)
		}
		return tzlookup.Location(*x.Lat, *x.Lon, fallback)
	}
	return fallback
}

// dayWeather averages the forecast over the four hours from a moment at a place (the time spent out there); false when there is none.
func dayWeather(fc *forecast, lat, lon float64, from time.Time) (daytrip.Day, bool) {
	var d daytrip.Day
	var pops, popSum, n float64
	for h := 0; h <= 4; h++ {
		x, ok := fc.look(lat, lon, from.Add(time.Duration(h)*time.Hour).Unix())
		if !ok || x.TempC == nil {
			continue
		}
		n++
		d.TempC += *x.TempC
		d.RainMm += x.RainMm
		d.SnowCm += x.SnowCm
		d.SunWm2 += x.Sun
		d.WindKph += x.SpeedKm
		if x.PopPct != nil {
			popSum += *x.PopPct
			pops++
		}
	}
	if n == 0 {
		return d, false
	}
	d.TempC, d.RainMm, d.SnowCm, d.SunWm2, d.WindKph = d.TempC/n, d.RainMm/n, d.SnowCm/n, d.SunWm2/n, d.WindKph/n
	d.PopPct = -1
	if pops > 0 {
		d.PopPct = popSum / pops
	}
	return d, true
}

// legPct is how much of the battery a drive between two places uses, from the forecast on it and how the car drives in that weather.
func (s *Server) legPct(fc *forecast, a, b stopPoint, depart int64, km, kph, capacity float64) float64 {
	minutes := km / kph * 60
	lw, factor := s.weatherForLeg(fc, a, b, depart, km, minutes)
	base := s.whyBaseline()
	exp := base.ExpectedKmPerKwh(kph, lw.TempBand)
	if exp <= 0 {
		exp = base.Overall
	}
	if factor == 0 {
		factor = 1
	}
	return km / exp * factor / capacity * 100
}

// backupCharger names the nearest known charger to a trip's far end (within 40 km): a plan B on a trip that fits one charge, because
// winter range is what is most likely to be worse than the estimate.
func (s *Server) backupCharger(x *dayTripIdea, sites []superchargers.Site) {
	if site, found := superchargers.Nearest(sites, x.Lat, x.Lon, 40000); found {
		x.BackupCharger, x.BackupChargerKm = site.Name, math.Round(trips.Haversine(x.Lat, x.Lon, site.Lat, site.Lon)/100)/10
	}
}
