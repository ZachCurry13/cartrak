package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestTheSummaryCarriesDrivingTimePerCategorySoSharesCanBeShown(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	lat, lon := 40.0, -75.0
	add := func(category string, km float64, minutes int, hoursAgo int) {
		start := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
		end := start.Add(time.Duration(minutes) * time.Minute).Unix()
		o1, o2 := 1000.0+float64(hoursAgo), 1000.0+float64(hoursAgo)+km
		tr := &store.Trip{StartTS: start.Unix(), EndTS: &end, StartLat: &lat, StartLon: &lon, EndLat: &lat, EndLon: &lon, StartOdo: &o1, EndOdo: &o2, DistanceKm: km, Category: category, TZ: "UTC"}
		if err := srv.S.AddManualTrip(tr); err != nil {
			t.Fatal(err)
		}
	}
	add("work", 30, 30, 5)
	add("work", 10, 10, 4)
	add("personal", 20, 60, 3)
	_, body := do(t, admin, "GET", ts.URL+"/api/summary", "", nil)
	var out map[string]struct {
		Trips      int
		DistanceKm float64
		Seconds    float64
	}
	if json.Unmarshal([]byte(body), &out) != nil {
		t.Fatalf("%s", body)
	}
	if w := out["work"]; w.Trips != 2 || w.DistanceKm != 40 || w.Seconds != 40*60 {
		t.Fatalf("work: %+v", w)
	}
	if p := out["personal"]; p.Trips != 1 || p.Seconds != 3600 {
		t.Fatalf("personal: %+v", p)
	}
}

func TestAllTimeCountsEveryTripAndNamesTheFirst(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	first := time.Now().Add(-2000 * time.Hour).Unix()
	for i := 0; i < 1001; i++ {
		if _, err := srv.S.DB.Exec(`INSERT INTO trips (start_ts, end_ts, distance_km, category, open) VALUES (?, ?, 1, 'work', 0)`, first+int64(i)*3600, first+int64(i)*3600+600); err != nil {
			t.Fatal(err)
		}
	}
	_, body := do(t, admin, "GET", ts.URL+"/api/summary", "", nil)
	var out map[string]struct{ Trips int }
	if json.Unmarshal([]byte(body), &out) != nil || out["work"].Trips != 1001 {
		t.Fatalf("all time should count all 1001 trips: %s", body)
	}
	_, body = do(t, admin, "GET", ts.URL+"/api/trips/first", "", nil)
	var f struct{ TS int64 }
	if json.Unmarshal([]byte(body), &f) != nil || f.TS != first {
		t.Fatalf("first trip: %s, want %d", body, first)
	}
}
