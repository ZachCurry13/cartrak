package server

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// The trip page, the Day view, the Trips totals and Cost by kind of trip once priced the same energy in two ways, one of them without
// the energy lost while charging.
func TestEveryPageGivesADriveTheSameCost(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	f := func(x float64) *float64 { return &x }
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-6 {
			t.Fatalf("%s: got %v, want %v", name, got, want)
		}
	}
	srv.Cfg.Set(settings.PriceHomeKey, "0.18")
	// 45 kWh reached the battery and the charger counted 50: 9.00 paid, so 0.20 for each kWh a drive uses
	at := time.Now().Add(-72 * time.Hour)
	c := &store.Charge{StartTS: at.Unix(), StartKwh: f(20), StartSoC: f(25)}
	if err := srv.S.CreateCharge(c); err != nil {
		t.Fatal(err)
	}
	end := at.Add(6 * time.Hour).Unix()
	c.EndTS, c.EndKwh, c.EndSoC, c.PeakKw, c.Open = &end, f(65), f(80), 9, false
	if err := srv.S.UpdateCharge(c); err != nil {
		t.Fatal(err)
	}
	if err := srv.S.SetChargerKwh(c.ID, f(50)); err != nil {
		t.Fatal(err)
	}
	day := time.Now().Add(-48 * time.Hour).Truncate(24 * time.Hour).Add(10 * time.Hour)
	work := finishedTrip(t, srv, day, 100, func(tr *store.Trip) { tr.StartKwh, tr.EndKwh = f(60), f(40) })
	finishedTrip(t, srv, day.Add(2*time.Hour), 50, func(tr *store.Trip) { tr.Category, tr.StartKwh, tr.EndKwh = "personal", f(40), f(35) })
	finishedTrip(t, srv, day.Add(4*time.Hour), 30, func(tr *store.Trip) {}) // no energy known: not counted as driven for nothing

	var one struct{ Trip struct{ EstCost float64 } }
	_, body := do(t, admin, "GET", fmt.Sprintf("%s/api/trips/%d?samples=0", ts.URL, work.ID), "", nil)
	if err := json.Unmarshal([]byte(body), &one); err != nil {
		t.Fatal(err)
	}
	near("trip", one.Trip.EstCost, 4)

	var sum map[string]struct {
		Cost, CostKm, DistanceKm float64
		Currency                 string
	}
	_, body = do(t, admin, "GET", ts.URL+"/api/summary?category=work", "", nil)
	if err := json.Unmarshal([]byte(body), &sum); err != nil {
		t.Fatal(err)
	}
	near("work", sum["work"].Cost, 4)
	near("work distance with a cost", sum["work"].CostKm, 100)
	near("work distance", sum["work"].DistanceKm, 130)
	near("personal", sum["personal"].Cost, 1)
	if sum["work"].Currency != "$" {
		t.Fatalf("the currency: %q", sum["work"].Currency)
	}

	var kinds struct {
		KwhPrice float64
		Rows     []struct {
			Category  string
			CostPerKm float64
		}
	}
	_, body = do(t, admin, "GET", ts.URL+"/api/cost-by-type", "", nil)
	if err := json.Unmarshal([]byte(body), &kinds); err != nil || len(kinds.Rows) != 2 {
		t.Fatalf("%v %s", err, body)
	}
	near("kWh", kinds.KwhPrice, 0.2)
	near("work by kind", kinds.Rows[0].CostPerKm, 0.04)

	var dv struct{ Summary struct{ CostPerKm float64 } }
	_, body = do(t, admin, "GET", ts.URL+"/api/day?date="+day.Format("2006-01-02"), "", nil)
	if err := json.Unmarshal([]byte(body), &dv); err != nil {
		t.Fatal(err)
	}
	near("day", dv.Summary.CostPerKm, 5.0/150)
}

func TestWithoutAPricedChargeTheHomePriceCarriesTheLossOfSlowCharging(t *testing.T) {
	_, srv := healthServer(t, fakeProv{}, false, false)
	if srv.kwhPrice(time.Now().Unix()) != nil {
		t.Fatal("no price is set")
	}
	srv.Cfg.Set(settings.PriceHomeKey, "0.18")
	srv.Cfg.Set(settings.ChargeEffKey, "80")
	srv.sessKept.drop() // kept from the first question, before the settings
	if p := srv.kwhPriceIn(1, 2); p == nil || math.Abs(*p-0.225) > 1e-9 {
		t.Fatalf("0.18 at the wall is 0.225 in the battery: %v", p)
	}
}
