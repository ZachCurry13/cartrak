package server

import (
	"math"
	"net/http/httptest"
	"strings"
	"testing"
)

// A trip where nothing stood out sent "factors": null, and the whole trip page stopped with an error. Lists that are empty are the case
// nobody tries, so no answer may carry a null for one, however deep it sits.
func TestAnEmptyListIsNeverSentAsNull(t *testing.T) {
	type inner struct {
		Rows []int    `json:"rows"`
		None *float64 `json:"none"`
	}
	w := httptest.NewRecorder()
	ok(w, map[string]any{"list": []string(nil), "deep": []inner{{}}})
	if got, want := strings.TrimSpace(w.Body.String()), `{"deep":[{"rows":[],"none":null}],"list":[]}`; got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	w = httptest.NewRecorder()
	ok(w, map[string]float64{"share": math.NaN()})
	if w.Code != 500 || !strings.Contains(w.Body.String(), "error") {
		t.Fatalf("an answer that cannot be written must say so: %d %q", w.Code, w.Body.String())
	}
}
