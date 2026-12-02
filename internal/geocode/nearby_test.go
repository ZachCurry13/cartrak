package geocode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOnlyPlacesOfTheKindAskedForAreSuggestedAndNothingMilitaryOrIndustrial(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[
		 {"lat":"45.1","lon":"-93.1","name":"Harbor Nuclear Plant","display_name":"x","category":"power","type":"plant"},
		 {"lat":"45.1","lon":"-93.1","name":"Prairie Missile Site","display_name":"x","category":"historic","type":"military"},
		 {"lat":"45.1","lon":"-93.1","name":"Beach Road Landfill","display_name":"x","category":"landuse","type":"landfill"},
		 {"lat":"45.2","lon":"-93.2","name":"Crescent Beach","display_name":"x","category":"natural","type":"beach"},
		 {"lat":"45.3","lon":"-93.3","name":"Beachview Elementary School","display_name":"x","category":"amenity","type":"school"},
		 {"lat":"45.4","lon":"-93.4","name":"Sunny Beach Resort","display_name":"x","category":"leisure","type":"beach_resort"},
		 {"lat":"45.5","lon":"-93.5","name":"","display_name":"x","category":"natural","type":"beach"}]`))
	}))
	defer ts.Close()
	c := &Client{UserAgent: "test", MinGap: 1}
	c.SetBaseURL(ts.URL)
	got, err := c.Nearby(context.Background(), "beach", 45.2, -93.2)
	if err != nil || len(got) != 2 || got[0].Name != "Crescent Beach" || got[1].Name != "Sunny Beach Resort" {
		t.Fatalf("only the two real beaches: %v %+v", err, got)
	}
}

func TestEachKindAcceptsItsOwnTypesAndRefusesPowerPlantsAndSmallParks(t *testing.T) {
	for _, c := range []struct {
		kind, class, typ, name string
		want                   bool
	}{
		{"state park", "boundary", "state_park", "Pine Ridge State Park", true},
		{"state park", "leisure", "nature_reserve", "Oak Hollow State Park", true},
		{"state park", "leisure", "park", "Elm Street Park", false}, // a neighborhood park is not a day out
		{"state park", "leisure", "park", "Clear Lake County Park", true},
		{"zoo", "tourism", "zoo", "Riverside Zoo", true},
		{"zoo", "tourism", "attraction", "Zoo Gift Shop", false},
		{"national park", "boundary", "national_park", "Redwood Valley National Park", true},
		{"national park", "boundary", "protected_area", "Big Woods Wildlife Area", false},
		{"historic site", "historic", "castle", "Old Castle", true},
		{"historic site", "amenity", "restaurant", "Historic Site Cafe", false},
		{"lake", "natural", "water", "Clear Lake", true},
		{"lake", "water", "lake", "Twin Lakes", true},
		{"lake", "landuse", "retail", "Maplewood Lakes", false}, // a shopping center named for a lake
		{"museum", "tourism", "museum", "County Museum", true},
		{"museum", "tourism", "museum", "Atomic Testing Museum", false}, // the name keeps weapons sites out
		{"waterfall", "waterway", "waterfall", "Hidden Falls", true},
		{"unknown kind", "tourism", "zoo", "Riverside Zoo", false},
	} {
		if got := Fits(c.kind, c.class, c.typ, c.name); got != c.want {
			t.Errorf("%s / %s %s %q: %v, want %v", c.kind, c.class, c.typ, c.name, got, c.want)
		}
	}
}
