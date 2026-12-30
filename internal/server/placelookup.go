package server

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ZachCurry13/cartrak/internal/companylist"
	"github.com/ZachCurry13/cartrak/internal/geocode"
	"github.com/ZachCurry13/cartrak/internal/googleplaces"
)

// placeLookup finds places by name or address for one request: with Google first when there is a key (it knows far more businesses), then
// with the map's own search. A service that fails is not asked again in the same request, so a list of ten does not wait for it ten times.
type placeLookup struct {
	s           *Server
	geo         *geocode.Client // nil when City names is off
	key         string          // Google's; "" for none
	near        *[2]float64
	country     string // "us", or "" for anywhere
	google, osm error  // why that service did not answer
}

func (s *Server) placeLookup(near *[2]float64, country string) *placeLookup {
	l := &placeLookup{s: s, geo: s.geoClient(), near: near, country: country}
	if s.Cfg != nil {
		l.key = s.Cfg.GooglePlacesKey()
	}
	return l
}

func (l *placeLookup) off() bool { return l.geo == nil && l.key == "" }

// find is the places a name or address could mean, never nil. When there are none because a service did not answer, why says so: that is
// not the same as there being no such place.
func (l *placeLookup) find(ctx context.Context, q string) (found []geocode.Match, why string) {
	q = strings.TrimSpace(q)
	none := []geocode.Match{}
	if len(q) < 2 || len(q) > 200 {
		return none, "Type a business name, or a street and a town."
	}
	if l.key != "" && l.google == nil {
		found, l.google = googleplaces.Search(ctx, nil, l.s.PlacesURL, l.key, q, strings.ToUpper(l.s.lookupCountry()), l.near)
		l.s.noteUse("places", l.google)
		if len(found) > 0 {
			return found, ""
		}
	}
	names := []string{companylist.SearchName(q), q} // the map finds nothing for "Acme, Inc."; the text as typed is tried too, in case that hid it
	if names[0] == q {
		names = names[:1]
	}
	for _, name := range names {
		if l.geo == nil || l.osm != nil || len(name) < 3 {
			continue
		}
		if found, l.osm = l.geo.SearchIn(ctx, name, l.near, l.country); len(found) > 0 {
			return found, ""
		}
	}
	say := func(err error) string {
		if errors.Is(err, context.DeadlineExceeded) {
			return "it took too long"
		}
		return strings.TrimRight(err.Error(), ". ")
	}
	switch {
	case l.google != nil && l.osm != nil:
		return none, fmt.Sprintf("Neither lookup is working. Google Places: %s. OpenStreetMap: %s.", say(l.google), say(l.osm))
	case l.google != nil && l.geo == nil:
		return none, fmt.Sprintf("Google Places is not working (%s). Check it under More, Integrations.", say(l.google))
	case l.google != nil:
		return none, fmt.Sprintf("Google Places is not working (%s), and OpenStreetMap, which lists few small businesses, found nothing. Check Google Places under More, Integrations.", say(l.google))
	case l.osm != nil:
		return none, fmt.Sprintf("The address search is not working right now (%s). Try again in a minute.", say(l.osm))
	}
	return none, ""
}
