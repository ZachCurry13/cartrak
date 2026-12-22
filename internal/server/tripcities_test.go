package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/geocode"
	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestTripsListCarriesTheCityTheyStartedAndEndedIn(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	f := func(x float64) *float64 { return &x }
	tr := finishedTrip(t, srv, time.Now().Add(-48*time.Hour), 12, func(tr *store.Trip) {
		tr.StartLat, tr.StartLon, tr.EndLat, tr.EndLon = f(42.88), f(-78.87), f(43.1), f(-79.05)
	})
	_ = srv.S.SetPlace(geocode.Key(42.88, -78.87), "Buffalo")
	_ = srv.S.SetPlace(geocode.Key(43.1, -79.05), "Niagara Falls")

	_, body := do(t, admin, "GET", ts.URL+"/api/trips", "", nil)
	var list []struct {
		ID        int64  `json:"id"`
		StartCity string `json:"startCity"`
		EndCity   string `json:"endCity"`
	}
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	for _, x := range list {
		if x.ID == tr.ID {
			if x.StartCity != "Buffalo" || x.EndCity != "Niagara Falls" {
				t.Fatalf("cities: %+v", x)
			}
			return
		}
	}
	t.Fatal("trip missing from the list")
}

// While new places are named in the background, or the lookup service is slow, no page may wait for it: opening Trips once took as long as
// the service did, because every page shared one lock with the lookup under way.
func TestNoPageWaitsForAPlaceLookupUnderWay(t *testing.T) {
	asked, release := make(chan bool, 9), make(chan bool)
	stuck := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked <- true
		<-release
	}))
	defer stuck.Close()
	defer close(release)
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.CityLookups = true
	srv.Cfg.Set(settings.GeocodeURLKey, stuck.URL)
	admin := adminClient(t, ts.URL)
	f := func(x float64) *float64 { return &x }
	finishedTrip(t, srv, time.Now().Add(-3*time.Hour), 12, func(tr *store.Trip) {
		tr.StartLat, tr.StartLon, tr.EndLat, tr.EndLon = f(44.76), f(-85.60), f(44.85), f(-85.50)
	})
	do(t, admin, "GET", ts.URL+"/api/trips", "", nil) // the first look at the list asks for the names in the background
	select {
	case <-asked:
	case <-time.After(5 * time.Second):
		t.Fatal("the lookup never began")
	}
	for _, p := range []string{"/api/trips", "/api/charges", "/api/day", "/api/history", "/api/stops?from=2026-01-01&to=2026-01-02"} {
		done := make(chan bool, 1)
		go func() { do(t, admin, "GET", ts.URL+p, "", nil); done <- true }()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatalf("%s waits for the place lookup", p)
		}
	}
}
