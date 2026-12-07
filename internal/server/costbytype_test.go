package server

import (
	"encoding/json"
	"testing"
)

func TestCostByTypeAnswersWithAnEmptyListNotNull(t *testing.T) {
	ts, _ := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	code, b := do(t, admin, "GET", ts.URL+"/api/cost-by-type", "", nil)
	var d struct{ Rows []map[string]any }
	if code != 200 || json.Unmarshal([]byte(b), &d) != nil || d.Rows == nil {
		t.Fatalf("%d %s", code, b)
	}
}
