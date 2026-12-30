package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestABugAnswersWithAnErrorAndIsNotedForTheDebugReport(t *testing.T) {
	h := recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]int
		m["x"] = 1 // a nil map: the kind of bug that would drop the connection
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/push/prefs", nil))
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "debug report") {
		t.Fatalf("an error the app can show: %d %s", rec.Code, rec.Body.String())
	}
	got := RecentServerErrors()
	if len(got) == 0 || !strings.Contains(got[len(got)-1], "POST /api/push/prefs") || !strings.Contains(got[len(got)-1], "nil map") {
		t.Fatalf("noted: %v", got)
	}
}

func TestABugInABackgroundJobIsNotedAndTheJobGoesOn(t *testing.T) {
	restartAfter = time.Millisecond
	defer func() { restartAfter = time.Minute }()
	runs := 0
	KeepRunning(context.Background(), "readings", func(context.Context) {
		if runs++; runs == 1 {
			var x *serverError
			_ = x.What // a nil pointer: this used to stop the whole app
		}
	})
	got := RecentServerErrors()
	if runs != 2 || len(got) == 0 || !strings.Contains(got[len(got)-1], "background work: readings") {
		t.Fatalf("ran %d times, noted %v", runs, got)
	}
}
