package server

import (
	"math"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/tzlookup"
)

// zoneOf is the time zone of a point, or fallback where there is none.
func (s *Server) zoneOf(lat, lon float64, fallback *time.Location) *time.Location {
	if s.ZoneAt != nil {
		return s.ZoneAt(lat, lon, fallback)
	}
	return tzlookup.Location(lat, lon, fallback)
}

// chargeZones says which time zone a charge's times are shown in: the one where the car was plugged in, as a trip's is the one where it
// started. With no position it is the default time zone once somebody has set it, else "", and each device shows its own time: the default
// of the default is UTC, which is nobody's clock.
func (s *Server) chargeZones() func(*store.Charge) string {
	unknown := ""
	if s.Cfg != nil {
		if v, from := s.Cfg.Get("CARTRAK_TZ"); from != "default" {
			unknown = v
		}
	}
	kept := map[[2]float64]string{} // most charges are at the same few places
	return func(c *store.Charge) string {
		if c.Lat == nil || c.Lon == nil {
			return unknown
		}
		at := [2]float64{math.Round(*c.Lat * 100), math.Round(*c.Lon * 100)}
		z, ok := kept[at]
		if !ok {
			z = unknown
			if l := s.zoneOf(*c.Lat, *c.Lon, nil); l != nil {
				z = l.String()
			}
			kept[at] = z
		}
		return z
	}
}
