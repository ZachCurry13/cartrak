package server

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestNewTiresAreComparedWithTheSetTheyReplacedAtTheSameTemperature(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	fp := func(v float64) *float64 { return &v }
	get := func() (out struct {
		Current, Previous *store.TireSet
		SameKind          bool
		DaysOn            int
		Result            struct {
			Verdict string
			Pct     float64
		}
	}) {
		code, b := do(t, admin, "GET", ts.URL+"/api/tire-sets/replacement", "", nil)
		if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
			t.Fatalf("%d %s", code, b)
		}
		return
	}
	base := time.Now().AddDate(0, 0, -20).Truncate(time.Hour)
	srv.S.AddTireSet(store.TireSet{Name: "Old", Kind: "allseason", FromTS: base.AddDate(0, 0, -60).Unix()})
	if o := get(); o.Previous != nil || o.Current == nil {
		t.Fatalf("one set only: nothing to compare with: %+v", o)
	}
	srv.S.AddTireSet(store.TireSet{Name: "New tires", Kind: "allseason", FromTS: base.Add(10 * 24 * time.Hour).Unix()})
	for d := 0; d < 20; d++ {
		start := base.Add(time.Duration(d) * 24 * time.Hour)
		per := 0.18
		if d >= 10 {
			per = 0.18 * 0.95 // the new tires: 5% less energy
		}
		end := start.Add(30 * time.Minute).Unix()
		tr := &store.Trip{StartTS: start.Unix(), StartKwh: fp(80), Category: "personal", CategorySource: "default"}
		if err := srv.S.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		tr.EndTS, tr.Open, tr.DistanceKm, tr.EndKwh = &end, false, 25, fp(80-25*per)
		srv.S.UpdateTrip(tr)
		srv.S.DB.Exec(`INSERT INTO trends(ts,outside_c) VALUES(?,?)`, start.Unix()+60, 4.0)
	}
	o := get()
	if o.Current.Name != "New tires" || o.Previous.Name != "Old" || !o.SameKind || o.DaysOn < 9 || o.Result.Verdict != "fair" || o.Result.Pct > -4.9 || o.Result.Pct < -5.1 {
		t.Fatalf("five percent less than the old set: %+v", o)
	}
}

func TestWheelsDifferOnlyWhenBothAreWrittenDown(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"19 in winter rims", "20 in stock rims", true},
		{"19 in Winter  rims", "19 IN winter rims", false},
		{"", "20 in stock rims", false},
		{"", "", false},
	} {
		if got := wheelsDiffer(c.a, c.b); got != c.want {
			t.Errorf("wheelsDiffer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestATireSetKeepsItsWheelsAndAllWeatherIsAKind(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	body := `{"name":"Winter rims","kind":"allweather","fromTs":` + strconv.FormatInt(time.Now().AddDate(0, 0, -3).Unix(), 10) + `,"wheels":"  19 in, 245/45R19 "}`
	if code, b := do(t, admin, "POST", ts.URL+"/api/tire-sets", body, xh); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	sets, err := srv.S.TireSets()
	if err != nil || len(sets) != 1 || sets[0].Kind != "allweather" || sets[0].Wheels != "19 in, 245/45R19" {
		t.Fatalf("%+v %v", sets, err)
	}
}
