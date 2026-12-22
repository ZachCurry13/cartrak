package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
)

// A long history must never be cut short without saying so. Here are 1,300 trips and 1,300 charges, one every two hours; the oldest trip is
// the only one without a label, and the oldest charge the only one at a fast charger (short top-ups at home fill the rest of the list).
func TestALongHistoryIsNotCutShort(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.Cfg.Set(settings.GeocodeEnabledKey, "off")
	admin := adminClient(t, ts.URL)
	const n = 1300
	now := time.Now().Unix()
	rows := fmt.Sprintf(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<%d) `, n)
	for _, q := range []string{
		`INSERT INTO trips(start_ts,end_ts,distance_km,open,category,category_source) ` + rows + `SELECT ?1-i*7200,?1-i*7200+600,10,0,'work',CASE WHEN i=1300 THEN 'default' ELSE 'rule' END FROM n`,
		`INSERT INTO charges(start_ts,end_ts,start_soc,end_soc,peak_kw,open,start_kwh,end_kwh) ` + rows + `SELECT ?1-i*7200+1200,?1-i*7200+3000,50,60,CASE WHEN i=1300 THEN 150 ELSE 9.6 END,0,45,54 FROM n`,
	} {
		if _, err := srv.S.DB.Exec(q, now); err != nil {
			t.Fatal(err)
		}
	}
	get := func(path string) string {
		c, body := do(t, admin, "GET", ts.URL+path, "", nil)
		if c != 200 {
			t.Fatalf("%s: %d %s", path, c, body)
		}
		return body
	}
	type row struct{ ID, StartTS int64 }
	list := func(path string) (out []row) {
		if err := json.Unmarshal([]byte(get(path)), &out); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return out
	}

	for _, f := range []string{"trips", "charging"} {
		if got := strings.Count(strings.TrimSpace(get("/api/export/"+f+".csv")), "\n"); got != n {
			t.Errorf("the %s spreadsheet has %d of %d rows", f, got, n)
		}
	}
	from, to := time.Unix(now, 0).AddDate(-1, 0, 0).Format("2006-01-02"), time.Unix(now, 0).AddDate(0, 0, 1).Format("2006-01-02")
	var m struct{ Report struct{ Rows []any } } // one row a day
	json.Unmarshal([]byte(get("/api/mileage?category=all&from="+from+"&to="+to)), &m)
	if len(m.Report.Rows) < n/12 {
		t.Errorf("the mileage log has %d of %d days", len(m.Report.Rows), n/12)
	}

	for _, what := range []string{"trips", "charges"} { // the pages' lists: the newest 200, then the 200 before those
		first := list("/api/" + what)
		if len(first) != 200 {
			t.Fatalf("%s: %d", what, len(first))
		}
		oldest := first[199].StartTS
		if next := list(fmt.Sprintf("/api/%s?to=%d", what, oldest)); len(next) != 200 || next[0].StartTS != oldest-7200 {
			t.Errorf("%s: the next page must go on where the first ended: %d rows", what, len(next))
		}
	}
	if got := len(list("/api/trips?limit=5000")); got != 1000 {
		t.Errorf("asking for too many gives the most there can be, not a few: %d", got)
	}
	if got := list("/api/trips?unlabeled=1"); len(got) != 1 || got[0].StartTS != now-n*7200 {
		t.Errorf("the oldest trip still needs a label: %+v", got)
	}
	if got := list("/api/charges?fast=1"); len(got) != 1 {
		t.Errorf("the fast charge is found however old it is: %d", len(got))
	}
	if body := get("/api/charging/fast-average"); !strings.Contains(body, `"sessions":1`) {
		t.Errorf("the planner still knows how fast the car charges: %s", body)
	}

	if err := srv.D.Reclassify(); err != nil {
		t.Fatal(err)
	}
	var left int
	srv.S.DB.QueryRow(`SELECT COUNT(*) FROM trips WHERE category_source='rule'`).Scan(&left)
	if left != 0 {
		t.Errorf("a changed rule must reach every trip: %d kept the old label", left)
	}
}
