package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func superSites(n int) string {
	one := `{"name":"S","status":"OPEN","gps":{"latitude":45,"longitude":-93},"powerKilowatt":250,"otherEVs":true,"plugs":{"nacs":4}}`
	return "[" + strings.TrimSuffix(strings.Repeat(one+",", n), ",") + "]"
}

func TestListsUpdateThemselvesOnlyWhenSwitchedOnAndNeverToABrokenList(t *testing.T) {
	version, sites := `"v1"`, superSites(10)
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", version)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(sites))
		}
	}))
	defer svc.Close()
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.SuperURL = svc.URL
	admin := adminClient(t, ts.URL)
	count := func() int { n, _, _ := srv.knownList(superKey, superAtKey); return n }
	ctx := context.Background()
	if c, _ := do(t, admin, "POST", ts.URL+"/api/data-updates/super/update", "", xh); c != 200 || count() != 10 {
		t.Fatalf("the first download is by hand: %d, %d entries", c, count())
	}
	version, sites = `"v2"`, superSites(12)
	srv.autoUpdateDatasets(ctx, srv.checkDatasets(ctx))
	if count() != 10 {
		t.Fatalf("switched off by default: nothing changes by itself, got %d", count())
	}
	if c, _ := do(t, admin, "POST", ts.URL+"/api/data-updates/auto", `{"enabled":true}`, xh); c != 200 || !srv.autoDataOn() {
		t.Fatalf("the admin can switch it on: %d", c)
	}
	if count() != 12 {
		t.Fatalf("switching on fetches the update already waiting, got %d", count())
	}
	version, sites = `"v2b"`, superSites(13)
	if c, _ := do(t, admin, "POST", ts.URL+"/api/data-updates/check", "", xh); c != 200 || count() != 13 {
		t.Fatalf("Check now updates too when switched on: %d, %d entries", c, count())
	}
	version, sites = `"v3"`, superSites(2) // a broken download: far fewer entries
	srv.autoUpdateDatasets(ctx, srv.checkDatasets(ctx))
	if count() != 13 {
		t.Fatalf("a list that looks wrong must not replace a good one, got %d", count())
	}
	version, sites = `"v4"`, "[]"
	if c, _ := do(t, admin, "POST", ts.URL+"/api/data-updates/super/update", "", xh); c == 200 || count() != 13 {
		t.Fatalf("an empty list is refused by hand too: %d, %d entries", c, count())
	}
}
