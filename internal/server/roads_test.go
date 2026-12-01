package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/routeest"
	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestARoughRoadCostIsLearnedFromTheTripsTaggedAsRough(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	fp := func(v float64) *float64 { return &v }
	base := time.Now().AddDate(0, 0, -14).Truncate(time.Hour)
	var ids []int64
	for d := 0; d < 12; d++ {
		start := base.Add(time.Duration(d) * 24 * time.Hour)
		per := 0.17
		if d >= 8 {
			per = 0.17 * 1.25 // the last four were on a rough road: 25% more energy
		}
		end := start.Add(30 * time.Minute).Unix()
		tr := &store.Trip{StartTS: start.Unix(), StartKwh: fp(80), Category: "personal", CategorySource: "default"}
		if err := srv.S.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		tr.EndTS, tr.Open, tr.DistanceKm, tr.EndKwh = &end, false, 25, fp(80-25*per)
		srv.S.UpdateTrip(tr)
		ids = append(ids, tr.ID)
	}
	get := func(id int64) (out struct {
		Tag   string
		Rough struct {
			Trips     int
			Learned   bool
			EffectPct *float64
		}
	}) {
		code, b := do(t, admin, "GET", ts.URL+"/api/trips/"+strconv.FormatInt(id, 10)+"/surface", "", nil)
		if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
			t.Fatalf("%d %s", code, b)
		}
		return
	}
	if o := get(ids[0]); o.Tag != "" || o.Rough.Learned {
		t.Fatalf("nothing tagged yet: %+v", o)
	}
	if code, b := do(t, admin, "PUT", ts.URL+"/api/trips/"+strconv.FormatInt(ids[0], 10)+"/surface", `{"tag":"mud"}`, xh); code != 400 {
		t.Fatalf("an unknown tag is refused: %d %s", code, b)
	}
	for _, id := range ids[8:] {
		if code, b := do(t, admin, "PUT", ts.URL+"/api/trips/"+strconv.FormatInt(id, 10)+"/surface", `{"tag":"rough"}`, xh); code != 200 {
			t.Fatalf("%d %s", code, b)
		}
	}
	o := get(ids[8])
	if o.Tag != "rough" || !o.Rough.Learned || o.Rough.Trips != 4 || o.Rough.EffectPct == nil || *o.Rough.EffectPct < 24 || *o.Rough.EffectPct > 26 {
		t.Fatalf("25%% more energy on the tagged trips: %+v", o)
	}
}

func TestAPlaceWithARoughRoadAddsItsCostToTheLegThatReachesIt(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	osrm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":"Ok","routes":[{"distance":100000,"duration":3600}]}`)) // 100 km
	}))
	defer osrm.Close()
	srv.RouteEst = &routeest.Client{BaseURL: osrm.URL}
	srv.Cfg.Set(settings.RouteKey, "on")
	if err := srv.S.SaveNamedPlace(&store.NamedPlace{Name: "Cabin", Lat: 45.0, Lon: -91.0, RadiusM: 150, RoughKm: 5}); err != nil {
		t.Fatal(err)
	}
	body := `{"stops":[{"name":"Home","lat":45.0,"lon":-93.2},{"name":"Cabin","lat":45.0,"lon":-91.0}],"startPct":80,"reservePct":20,"targetPct":90,"chargeKw":100}`
	code, b := do(t, admin, "POST", ts.URL+"/api/route-plan", body, xh)
	var out struct {
		Legs []struct{ Weather struct{ RoughPct float64 } }
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || len(out.Legs) != 1 || out.Legs[0].Weather.RoughPct < 1.49 || out.Legs[0].Weather.RoughPct > 1.51 {
		t.Fatalf("5 km of 100 at the usual 30%%: 1.5%% more: %d %s", code, b)
	}
}
