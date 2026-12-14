package places

import (
	"testing"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestOnlyRepeatedUnnamedStopsAreSuggested(t *testing.T) {
	home := []*store.NamedPlace{{Name: "Home", Lat: 44.0, Lon: -85.0, RadiusM: 150}}
	var stops []Stop
	for i := 0; i < 4; i++ { // the gym, with a little GPS wobble
		stops = append(stops, Stop{44.1 + float64(i)*0.0002, -85.1, int64(100 + i)})
	}
	stops = append(stops, Stop{44.0, -85.0, 1}, Stop{44.0001, -85.0, 2}, Stop{44.0, -85.0001, 3}) // Home: already named
	stops = append(stops, Stop{44.5, -85.5, 4}, Stop{44.5, -85.5, 5})                             // twice only
	got := Suggest(stops, home, 3, 3)
	if len(got) != 1 || got[0].Visits != 4 || got[0].Last != 103 {
		t.Fatalf("one spot, the gym: %+v", got)
	}
}
