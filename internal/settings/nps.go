package settings

import "strings"

// NPSKeyKey is a free key from the National Park Service, for the closures and alerts at a national park.
const NPSKeyKey = "CARTRAK_NPS_KEY"

func init() {
	Defs = append(Defs, Def{Key: NPSKeyKey, Label: "National Park Service key (park closures and alerts)", Secret: true,
		Help: "Free at nps.gov/subjects/developer/get-started.htm. With it, a national park among the day trips can show its current closures and alerts when you tap. Only the park's name is sent."})
}

// NPSKey is the key, "" when not set.
func (s *Settings) NPSKey() string { return strings.TrimSpace(s.Value(NPSKeyKey)) }
