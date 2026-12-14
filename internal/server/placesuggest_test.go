package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestAnUnnamedPlaceTheCarKeepsStoppingAtIsSuggestedUntilItIsNamed(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	fp := func(v float64) *float64 { return &v }
	for i := 0; i < 3; i++ {
		start := time.Now().Add(-time.Duration(i+2) * 24 * time.Hour)
		end := start.Add(20 * time.Minute).Unix()
		tr := &store.Trip{StartTS: start.Unix(), StartLat: fp(44.0), StartLon: fp(-85.0), Category: "personal", CategorySource: "manual"}
		if err := srv.S.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		tr.EndTS, tr.EndLat, tr.EndLon, tr.DistanceKm, tr.Open = &end, fp(44.1), fp(-85.1), 5, false
		if err := srv.S.UpdateTrip(tr); err != nil {
			t.Fatal(err)
		}
	}
	get := func() []struct{ Visits int } {
		code, body := do(t, admin, "GET", ts.URL+"/api/place-suggestions", "", nil)
		var out []struct{ Visits int }
		if code != 200 || json.Unmarshal([]byte(body), &out) != nil {
			t.Fatalf("%d %s", code, body)
		}
		return out
	}
	if got := get(); len(got) != 1 || got[0].Visits != 3 {
		t.Fatalf("three stops at one spot: %+v", got)
	}
	if code, _ := do(t, admin, "POST", ts.URL+"/api/named-places", `{"name":"Gym","lat":44.1,"lon":-85.1}`, xh); code != 200 {
		t.Fatalf("naming it with one tap: %d", code)
	}
	if got := get(); len(got) != 0 {
		t.Fatalf("once named it is not suggested: %+v", got)
	}
}
