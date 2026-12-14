package places

import (
	"sort"

	"github.com/ZachCurry13/cartrak/internal/store"
)

// Stop is where a trip ended and when.
type Stop struct {
	Lat, Lon float64
	TS       int64
}

// Suggestion is a spot the car stops at again and again that has no name yet.
type Suggestion struct {
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Visits int     `json:"visits"`
	Last   int64   `json:"last"`
}

const clusterM = 150.0 // stops this close together are the same place

// Suggest groups the stops that are outside every named place and returns the spots with at least minVisits stops, the most
// visited first, at most max of them.
func Suggest(stops []Stop, named []*store.NamedPlace, minVisits, max int) []Suggestion {
	var cs []Suggestion
	for _, s := range stops {
		if Match(s.Lat, s.Lon, named) != nil {
			continue
		}
		hit := -1
		for i := range cs {
			if meters(s.Lat, s.Lon, cs[i].Lat, cs[i].Lon) <= clusterM {
				hit = i
				break
			}
		}
		if hit < 0 {
			cs = append(cs, Suggestion{s.Lat, s.Lon, 1, s.TS})
			continue
		}
		c := &cs[hit]
		n := float64(c.Visits)
		c.Lat, c.Lon = (c.Lat*n+s.Lat)/(n+1), (c.Lon*n+s.Lon)/(n+1)
		c.Visits++
		if s.TS > c.Last {
			c.Last = s.TS
		}
	}
	out := cs[:0]
	for _, c := range cs {
		if c.Visits >= minVisits {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Visits != out[j].Visits {
			return out[i].Visits > out[j].Visits
		}
		return out[i].Last > out[j].Last
	})
	if len(out) > max {
		out = out[:max]
	}
	return out
}
