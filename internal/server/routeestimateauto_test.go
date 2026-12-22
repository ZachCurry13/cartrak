package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/routeest"
	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestOldTripRoadsAreEstimatedInTheBackgroundOnlyWhenSwitchedOn(t *testing.T) {
	var calls int32
	osrm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Write([]byte(`{"code":"Ok","routes":[{"distance":31000,"geometry":{"coordinates":[[-85.60,44.76],[-85.55,44.80],[-85.50,44.85]]}}]}`))
	}))
	defer osrm.Close()
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.RouteEst = &routeest.Client{BaseURL: osrm.URL}
	admin := adminClient(t, ts.URL)
	_ = srv.Cfg.KV.SetKV("setting:CARTRAK_ROUTE_LOOKUP", "on")
	fp := func(v float64) *float64 { return &v }
	t0 := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	end := t0.Add(20 * time.Minute).Unix()
	tr := &store.Trip{StartTS: t0.Unix(), StartLat: fp(44.76), StartLon: fp(-85.60), Category: "personal", CategorySource: "default"}
	if err := srv.S.CreateTrip(tr); err != nil {
		t.Fatal(err)
	}
	tr.EndTS, tr.EndLat, tr.EndLon, tr.DistanceKm, tr.Open = &end, fp(44.85), fp(-85.50), 30, false
	if err := srv.S.UpdateTrip(tr); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if srv.estimateRound(ctx, 0) != 0 || atomic.LoadInt32(&calls) != 0 {
		t.Fatal("switched off by default: nothing is asked of the routing service")
	}
	if c, _ := do(t, admin, "POST", ts.URL+"/api/trips/estimate-routes/auto", `{"enabled":true}`, xh); c != 200 {
		t.Fatalf("the admin can switch it on: %d", c)
	}
	if n := srv.estimateRound(ctx, 0); n != 1 || atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("one waiting trip is estimated: %d tried, %d calls", n, calls)
	}
	if pts, _ := srv.S.RouteEstimate(tr.ID); len(pts) < 2 {
		t.Fatal("the road is kept")
	}
	if n := srv.estimateRound(ctx, 0); n != 0 {
		t.Fatalf("nothing is left to do: %d", n)
	}
	// Trips whose road just failed wait an hour; the older ones behind them get their turn meanwhile.
	srv.routeFail = map[int64]routeFailure{}
	for i := 1; i <= autoRoutesBatch+1; i++ {
		s0, e0 := t0.AddDate(0, 0, -i).Unix(), end-int64(i)*86400
		x := &store.Trip{StartTS: s0, StartLat: fp(44.76), StartLon: fp(-85.60), Category: "personal", CategorySource: "default"}
		if err := srv.S.CreateTrip(x); err != nil {
			t.Fatal(err)
		}
		x.EndTS, x.EndLat, x.EndLon, x.DistanceKm, x.Open = &e0, fp(44.85), fp(-85.50), 30, false
		srv.S.UpdateTrip(x)
		if i <= autoRoutesBatch {
			srv.routeFail[x.ID] = routeFailure{At: time.Now()}
		}
	}
	if n := srv.estimateRound(ctx, 0); n != 1 || atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("the trip behind the failed ones is estimated: %d tried, %d calls", n, calls)
	}
}
