package geocode

import (
	"regexp"
	"strings"
)

// The place lookup matches words in a name, so asking for a "beach" or a "historic site" can bring back anything with that word in or
// near it: a power plant on a beach road, a missile site. A result is only a suggestion when OpenStreetMap says it is the kind of
// thing asked for (its class and type), and never when its name says it is industrial or military.
var kindTypes = map[string][]string{
	"state park":     {"boundary/national_park", "boundary/protected_area", "boundary/state_park", "leisure/nature_reserve", "leisure/park"},
	"beach":          {"natural/beach", "leisure/beach_resort"},
	"lake":           {"water/lake", "natural/water", "natural/lake"},
	"zoo":            {"tourism/zoo"},
	"aquarium":       {"tourism/aquarium"},
	"museum":         {"tourism/museum"},
	"waterfall":      {"waterway/waterfall", "natural/waterfall"},
	"national park":  {"boundary/national_park", "boundary/protected_area"},
	"historic site":  {"historic/*"},
	"amusement park": {"tourism/theme_park", "leisure/water_park"},
}

// queryFor is the word the place lookup is asked with. It answers "lakes" with lakes and "lake" with nothing at all.
func queryFor(kind string) string {
	if kind == "lake" {
		return "lakes"
	}
	return kind
}

// A plain park is only a "state park" when its name says it is a larger public area, not the lot behind a school.
var bigParkName = regexp.MustCompile(`(?i)\b(state|county|regional|national|provincial|conservation|recreation area|forest)\b`)

// never suggested for a day out, whatever they are tagged as
var notForADayOut = regexp.MustCompile(`(?i)nuclear|atomic|reactor|power (plant|station)|generating (station|plant)|missile|silo|launch (facility|site)|test site|weapons|military|armory|arsenal|ordnance|landfill|waste|sewage|quarry|refinery|prison|correctional`)

// Fits says whether a result of a lookup for kind is that kind of place.
func Fits(kind, category, typ, name string) bool {
	if notForADayOut.MatchString(name) {
		return false
	}
	want, known := kindTypes[kind]
	if !known {
		return false
	}
	got := category + "/" + typ
	for _, w := range want {
		if w == got || (strings.HasSuffix(w, "/*") && strings.HasPrefix(got, strings.TrimSuffix(w, "*"))) {
			if got == "leisure/park" && !bigParkName.MatchString(name) {
				return false
			}
			if kind == "national park" && !strings.Contains(strings.ToLower(name), "national") {
				return false
			}
			return true
		}
	}
	return false
}
