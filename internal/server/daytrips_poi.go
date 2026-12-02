package server

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// dayTripInterests are the kinds of place a day trip can be chosen for, in the order they are tried when none is chosen. They are what is
// sent to the place lookup, so only these are ever asked for.
var dayTripInterests = []string{"state park", "beach", "lake", "small town", "zoo", "aquarium", "museum", "waterfall", "national park", "historic site", "amusement park"}

var defaultInterests = []string{"state park", "beach", "lake"}

// A small town for a day out: from 1,000 to 15,000 people, within 35 km of the point (the biggest in reach has the most to see).
const (
	smallTownKm  = 35.0
	smallTownMin = 1000
	smallTownMax = 15000
)

// validInterests keeps the kinds that are on the list, once each, in the order given.
func validInterests(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, k := range in {
		for _, ok := range dayTripInterests {
			if k == ok && !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	return out
}

type poi struct {
	Name string  `json:"name"`
	Kind string  `json:"kind"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// poiVersion is part of the key an answer is kept under. Raising it makes every answer kept before it be asked for again: 2 is when
// results began to be checked against the kind of place asked for, so an answer that held a power plant is not kept for six months.
const poiVersion = "#2"

// placesFor is the named places of one kind near a point. Answers are kept in the database for six months, a cell with none included,
// so the place service is asked about a corner of the map once. asked says whether the service had to be asked this time.
func (s *Server) placesFor(ctx context.Context, lat, lon float64, kind string) (found []poi, asked bool, err error) {
	cell := cellKey(lat, lon)
	if b, fresh := s.S.GetPOI(cell, kind+poiVersion, time.Now()); fresh {
		_ = json.Unmarshal([]byte(b), &found)
		return found, false, nil
	}
	geo := s.geoClient()
	if geo == nil {
		return nil, false, fmt.Errorf("city lookup is off")
	}
	ms, err := geo.Nearby(ctx, kind, lat, lon)
	if err != nil {
		return nil, true, err // not answered: nothing is kept, so it is tried again next time
	}
	for _, m := range ms[:min(len(ms), 2)] {
		found = append(found, poi{Name: m.Name, Kind: kind, Lat: m.Lat, Lon: m.Lon})
	}
	b, _ := json.Marshal(found)
	_ = s.S.PutPOI(cell, kind+poiVersion, string(b), time.Now())
	return found, true, nil
}

// nameDayTrip turns a point into the first park, beach, zoo or other place of the kinds wanted that is near it. named is false when none
// is: the idea is left as a direction and a time. asked counts the lookups that went to the place service (the rest came from the database).
func (s *Server) nameDayTrip(ctx context.Context, x *dayTripIdea, kinds []string) (named bool, asked int) {
	x.Name = fmt.Sprintf("About %s %s", hoursText(x.DriveMin), x.Toward)
	for _, kind := range kinds {
		if kind == "small town" { // from the kept list of towns, not the place service
			if t := s.S.TownsNear(x.Lat, x.Lon, smallTownKm, smallTownMin, smallTownMax, 1); len(t) > 0 {
				x.Name, x.Kind, x.Lat, x.Lon = t[0].Name+", "+t[0].State, kind, t[0].Lat, t[0].Lon
				return true, asked
			}
			continue
		}
		found, fetched, err := s.placesFor(ctx, x.Lat, x.Lon, kind)
		if fetched {
			asked++
		}
		if err != nil {
			return false, asked
		}
		if len(found) > 0 {
			x.Name, x.Kind, x.Lat, x.Lon = found[0].Name, found[0].Kind, found[0].Lat, found[0].Lon
			return true, asked
		}
	}
	return false, asked
}

func hoursText(min float64) string {
	if min < 90 {
		return "an hour"
	}
	return fmt.Sprintf("%d hours", int(math.Round(min/60)))
}

// cellKey is the 0.1 degree cell of a point, the form in which a place is looked up and kept.
func cellKey(lat, lon float64) string {
	return fmt.Sprintf("%.1f,%.1f", math.Round(lat*10)/10, math.Round(lon*10)/10)
}
