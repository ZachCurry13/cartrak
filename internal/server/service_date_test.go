package server

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestTheDateOfServiceCanBeSetWhenLoggingAndChangedAfterwards(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	week := time.Now().AddDate(0, 0, -7).Unix()
	code, b := do(t, admin, "POST", ts.URL+"/api/service", fmt.Sprintf(`{"items":["New tires"],"start":%d}`, week), xh)
	var v store.ServiceVisit
	if code != 200 || json.Unmarshal([]byte(b), &v) != nil || v.Start != week || v.OdoKm != nil {
		t.Fatalf("logged a week back: %d %s", code, b)
	}
	earlier := week - 5*86400
	if code, b = do(t, admin, "PATCH", fmt.Sprintf("%s/api/service/%d", ts.URL, v.ID), fmt.Sprintf(`{"status":"logged","items":["New tires"],"start":%d}`, earlier), xh); code != 200 {
		t.Fatalf("change the date: %d %s", code, b)
	}
	got, _ := srv.S.GetVisit(v.ID)
	if got.Start != earlier || got.End != earlier {
		t.Fatalf("date not changed: %+v", got)
	}
}

func TestServiceDatesAreChecked_AndRemindersOnlyMoveForward(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	every := 12000.0
	_ = srv.S.SaveMaintenance(&store.Maintenance{Name: "Tire rotation", EveryKm: &every})
	now := time.Now().Unix()
	if code, _ := do(t, admin, "POST", ts.URL+"/api/service", fmt.Sprintf(`{"items":["Brakes"],"start":%d}`, now+10*86400), xh); code != 400 {
		t.Fatalf("a date in the future is refused: %d", code)
	}
	recent, old := now-2*86400, now-400*86400
	if code, _ := do(t, admin, "POST", ts.URL+"/api/service", fmt.Sprintf(`{"items":["New tires"],"start":%d}`, recent), xh); code != 200 {
		t.Fatal("log new tires")
	}
	ms, _ := srv.S.ListMaintenance()
	if ms[0].LastTS != recent {
		t.Fatalf("new tires restart the rotation count: %+v", ms[0])
	}
	if code, _ := do(t, admin, "POST", ts.URL+"/api/service", fmt.Sprintf(`{"items":["Tire rotation"],"start":%d}`, old), xh); code != 200 {
		t.Fatal("log an old rotation")
	}
	if ms, _ = srv.S.ListMaintenance(); ms[0].LastTS != recent {
		t.Fatalf("an older visit must not move the reminder back: %+v", ms[0])
	}
	var v store.ServiceVisit
	_, b := do(t, admin, "POST", ts.URL+"/api/service", fmt.Sprintf(`{"items":["Wipers"],"start":%d}`, now-7*365*86400), xh)
	_ = json.Unmarshal([]byte(b), &v)
	if code, _ := do(t, admin, "PATCH", fmt.Sprintf("%s/api/service/%d", ts.URL, v.ID), `{"status":"logged","items":["Wipers"],"placeName":"Corner garage"}`, xh); code != 200 {
		t.Fatal("rename the place")
	}
	if got, _ := srv.S.GetVisit(v.ID); got.PlaceName != "Corner garage" {
		t.Fatalf("place: %+v", got)
	}
	_, b = do(t, admin, "GET", ts.URL+"/api/service", "", nil)
	var out struct{ Visits []store.ServiceVisit }
	if json.Unmarshal([]byte(b), &out) != nil || len(out.Visits) != 3 {
		t.Fatalf("the history reaches back more than five years: %s", b)
	}
}
