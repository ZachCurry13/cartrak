// Package daytrip works out where a day trip could go from Home: places about one, two and three hours away in every direction, how
// pleasant the weather is at each on the day, and how much charge the round trip needs. The weather and the road come from the caller.
package daytrip

import "math"

const earthKm = 6371.0

// Roads is the kind of road a trip is driven on: how fast it goes on average, and how much longer the road is than the straight line.
type Roads struct {
	Name string
	Kph  float64
	Bend float64
}

// The kinds of road: the usual mix, mostly highway, or back roads.
var (
	RoadsMixed   = Roads{"mixed", 80, 1.3}
	RoadsHighway = Roads{"highway", 95, 1.25}
	RoadsBack    = Roads{"back", 60, 1.4}
)

// RoadsNamed is the kind of road for a name ("highway", "back"); anything else is the usual mix.
func RoadsNamed(name string) Roads {
	switch name {
	case "highway":
		return RoadsHighway
	case "back":
		return RoadsBack
	}
	return RoadsMixed
}

// Candidate is a point to look at.
type Candidate struct {
	Bearing    float64 `json:"bearing"` // degrees clockwise from north
	DriveMin   float64 `json:"driveMin"`
	StraightKm float64 `json:"straightKm"`
	RoadKm     float64 `json:"roadKm"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
}

// Candidates are points one, two and three hours' drive from Home toward each of eight directions, up to maxMin minutes away, on the
// kind of road given (back roads take longer to cover the same distance).
func Candidates(lat, lon, maxMin float64, roads Roads) []Candidate {
	var out []Candidate
	for _, mins := range []float64{60, 120, 180} {
		if mins > maxMin {
			continue
		}
		road := mins / 60 * roads.Kph
		straight := road / roads.Bend
		for b := 0.0; b < 360; b += 45 {
			la, lo := Dest(lat, lon, b, straight)
			out = append(out, Candidate{Bearing: b, DriveMin: mins, StraightKm: straight, RoadKm: road, Lat: la, Lon: lo})
		}
	}
	return out
}

// Dest is the point km away from (lat, lon) along a bearing, on the great circle.
func Dest(lat, lon, bearing, km float64) (float64, float64) {
	r, b, d := math.Pi/180, bearing*math.Pi/180, km/earthKm
	la1, lo1 := lat*r, lon*r
	la2 := math.Asin(math.Sin(la1)*math.Cos(d) + math.Cos(la1)*math.Sin(d)*math.Cos(b))
	lo2 := lo1 + math.Atan2(math.Sin(b)*math.Sin(d)*math.Cos(la1), math.Cos(d)-math.Sin(la1)*math.Sin(la2))
	return la2 / r, math.Mod(lo2/r+540, 360) - 180
}

// Compass names a bearing: "north", "northwest".
func Compass(deg float64) string {
	names := []string{"north", "northeast", "east", "southeast", "south", "southwest", "west", "northwest"}
	return names[int(math.Mod(math.Round(deg/45), 8))]
}

// Day is the weather at a place over the middle of a day. PopPct is -1 when no chance of rain is known.
type Day struct {
	TempC   float64 `json:"tempC"`
	RainMm  float64 `json:"rainMm"`
	SnowCm  float64 `json:"snowCm"`
	PopPct  float64 `json:"popPct"`
	SunWm2  float64 `json:"sunWm2"`
	WindKph float64 `json:"windKph"`
}

// Score is how pleasant a day for being out is, 0 to 100: dry, sunny, comfortable and not windy.
func Score(d Day) float64 {
	s := 80.0
	s -= math.Min(50, d.RainMm*15)
	if d.PopPct >= 0 {
		s -= math.Min(30, d.PopPct*0.3)
	}
	if d.SnowCm > 0 {
		s -= 25
	}
	switch {
	case d.TempC < 14:
		s -= math.Min(40, (14-d.TempC)*2.5)
	case d.TempC > 27:
		s -= math.Min(40, (d.TempC-27)*3)
	}
	s -= math.Max(0, d.WindKph-25) * 0.8
	s += math.Min(20, d.SunWm2/40)
	return math.Max(0, math.Min(100, math.Round(s)))
}

// Fine says whether a day is good enough to suggest at all: not wet, not snowing and not stormy. Cloudy and cool are fine; the better days
// come first in the list, this only keeps the bad ones out.
func Fine(d Day) bool {
	return Score(d) >= 50 && d.TempC > -8 && d.TempC < 36 && d.RainMm < 0.3 && d.SnowCm <= 0 && (d.PopPct < 0 || d.PopPct < 50)
}

// RoadKmBetween is the road distance between two points, from the straight line on this kind of road.
func RoadKmBetween(lat1, lon1, lat2, lon2 float64, roads Roads) float64 {
	r := math.Pi / 180
	a := math.Sin((lat2-lat1)*r/2)*math.Sin((lat2-lat1)*r/2) + math.Cos(lat1*r)*math.Cos(lat2*r)*math.Sin((lon2-lon1)*r/2)*math.Sin((lon2-lon1)*r/2)
	return earthKm * 2 * math.Asin(math.Sqrt(a)) * roads.Bend
}

// ChargeTo is the charge to leave with so that the round trip and the buffer fit in one charge. oneCharge is false when it comes to
// more than a full battery.
func ChargeTo(roundTripPct, bufferPct float64) (to float64, oneCharge bool) {
	to = math.Ceil(roundTripPct + bufferPct)
	return math.Min(to, 100), to <= 100
}
