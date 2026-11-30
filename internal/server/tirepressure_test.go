package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestThePressureReportFindsTheBestPressureAmongThoseDrivenAt(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	fp := func(v float64) *float64 { return &v }
	base := time.Now().AddDate(0, 0, -40).Truncate(time.Hour)
	srv.S.AddTireSet(store.TireSet{Name: "Tires", Kind: "allseason", FromTS: base.AddDate(0, -1, 0).Unix()})
	psis := []float64{36.5, 42.5, 48.5}
	per := []float64{0.20, 0.18, 0.19}
	for d := 0; d < 18; d++ {
		start := base.Add(time.Duration(d) * 24 * time.Hour)
		k := d % 3
		end := start.Add(30 * time.Minute).Unix()
		kpa := psis[k] * 6.894757
		srv.S.DB.Exec(`INSERT INTO samples(ts,tire_fl,tire_fr,tire_rl,tire_rr,outside_c) VALUES(?,?,?,?,?,20)`, start.Unix()-120, kpa, kpa, kpa, kpa)
		tr := &store.Trip{StartTS: start.Unix(), StartKwh: fp(80), Category: "personal", CategorySource: "default"}
		if err := srv.S.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		tr.EndTS, tr.Open, tr.DistanceKm, tr.EndKwh = &end, false, 25, fp(80-25*per[k])
		srv.S.UpdateTrip(tr)
		srv.S.DB.Exec(`INSERT INTO trends(ts,outside_c) VALUES(?,?)`, start.Unix()+60, 20.0)
	}
	code, b := do(t, admin, "GET", ts.URL+"/api/tire-pressure/range", "", nil)
	var out struct {
		Result struct {
			Verdict string
			Best    int
			Bands   []struct{ FromPsi float64 }
		}
		Trips int
		Set   string
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || out.Trips != 18 || out.Set != "Tires" || out.Result.Verdict == "none" || out.Result.Best < 0 || out.Result.Bands[out.Result.Best].FromPsi != 42 {
		t.Fatalf("42 psi is best: %d %s", code, b)
	}
}
