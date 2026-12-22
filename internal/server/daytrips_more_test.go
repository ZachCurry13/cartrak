package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/towns"
)

func TestWhatElseIsNearListsOtherKindsOfPlaceAndSmallTownsFromWhatIsKept(t *testing.T) {
	ts, srv, admin, asked := dayTripSetup(t)
	srv.S.ReplaceTowns([]towns.Town{{ID: 1, Name: "Maple Falls", State: "ST", Lat: 45.6, Lon: -93.2, Pop: 9000}})
	get := func() (out struct {
		Places []struct{ Name, Kind string }
		Towns  []struct{ Name string }
		Asked  int
	}) {
		code, b := do(t, admin, "GET", ts.URL+"/api/day-trips/nearby?lat=45.55&lon=-93.2&skip=zoo", "", nil)
		if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
			t.Fatalf("%d %s", code, b)
		}
		return
	}
	o := get()
	kinds := map[string]bool{}
	for _, p := range o.Places {
		kinds[p.Kind] = true
	}
	if !kinds["lake"] || kinds["zoo"] || len(o.Towns) != 1 || o.Towns[0].Name != "Maple Falls, ST" || o.Asked == 0 {
		t.Fatalf("a lake, not the zoo that was skipped, and the town: %+v", o)
	}
	first := atomic.LoadInt32(asked)
	if again := get(); again.Asked != 0 || atomic.LoadInt32(asked) != first {
		t.Fatalf("the second look comes from the database: %+v", again)
	}
	if code, _ := do(t, admin, "GET", ts.URL+"/api/day-trips/nearby?lat=x&lon=1", "", nil); code != 400 {
		t.Fatal("a bad point is refused")
	}
}

func TestHoursAndClosuresComeFromGoogleOnTheOwnersKeyAndAreKeptForADay(t *testing.T) {
	ts, srv, admin, _ := dayTripSetup(t)
	var asked int32
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&asked, 1)
		if r.Header.Get("X-Goog-Api-Key") != "k" || !strings.Contains(r.Header.Get("X-Goog-FieldMask"), "businessStatus") {
			http.Error(w, "no", 403)
			return
		}
		w.Write([]byte(`{"places":[{"displayName":{"text":"Main Street Antiques"},"formattedAddress":"1 Main St","businessStatus":"CLOSED_TEMPORARILY",
		 "regularOpeningHours":{"weekdayDescriptions":["Monday: Closed","Tuesday: 9:00 AM – 5:00 PM","Wednesday: 9:00 AM – 5:00 PM","Thursday: 9:00 AM – 5:00 PM","Friday: 9:00 AM – 5:00 PM","Saturday: 10:00 AM – 4:00 PM","Sunday: Closed"]},
		 "currentOpeningHours":{"openNow":false},"googleMapsUri":"https://maps.example/x"}]}`))
	}))
	defer google.Close()
	srv.PlacesURL = google.URL
	loc := srv.Cfg.Location()
	day := time.Now().In(loc)
	for day.Weekday() != time.Saturday {
		day = day.AddDate(0, 0, 1)
	}
	url := ts.URL + "/api/day-trips/open?name=Main%20Street%20Antiques&lat=45.5&lon=-93.2&date=" + day.Format("2006-01-02")
	if code, b := do(t, admin, "GET", url, "", nil); code != 400 || !strings.Contains(b, "Google Places key") {
		t.Fatalf("no key yet: %d %s", code, b)
	}
	srv.Cfg.Set(settings.GooglePlacesKeyKey, "k")
	code, b := do(t, admin, "GET", url, "", nil)
	var out struct {
		Found         bool
		Status, Hours string
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || !out.Found || out.Status != "CLOSED_TEMPORARILY" || out.Hours != "Saturday: 10:00 AM – 4:00 PM" {
		t.Fatalf("Saturday's line and the closure: %d %s", code, b)
	}
	sunday := strings.Replace(url, day.Format("2006-01-02"), day.AddDate(0, 0, 1).Format("2006-01-02"), 1)
	if _, b := do(t, admin, "GET", sunday, "", nil); !strings.Contains(b, "Sunday: Closed") {
		t.Fatalf("another day, another line: %s", b)
	}
	if atomic.LoadInt32(&asked) != 1 {
		t.Fatalf("one billed lookup, then the kept answer: %d", asked)
	}
}

func TestNationalParkAlertsComeFromTheParkServiceWithAFreeKey(t *testing.T) {
	ts, srv, admin, _ := dayTripSetup(t)
	var asked int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&asked, 1)
		if r.Header.Get("X-Api-Key") != "nk" {
			http.Error(w, "no", 403)
			return
		}
		switch r.URL.Path {
		case "/parks":
			w.Write([]byte(`{"data":[{"fullName":"Redwood Valley National Park","parkCode":"redv","url":"https://nps.example/redv"}]}`))
		case "/alerts":
			if r.URL.Query().Get("parkCode") != "redv" {
				t.Errorf("alerts for the park found: %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"data":[{"title":"Road closed","category":"Park Closure","description":"The north road is closed for the season.","url":"https://nps.example/a"}]}`))
		}
	}))
	defer fake.Close()
	srv.NPSURL = fake.URL
	url := ts.URL + "/api/day-trips/park?name=Redwood%20Valley%20National%20Park"
	if code, b := do(t, admin, "GET", url, "", nil); code != 400 || !strings.Contains(b, "National Park Service key") {
		t.Fatalf("no key yet: %d %s", code, b)
	}
	srv.Cfg.Set(settings.NPSKeyKey, "old key")
	attention := func() string { _, b := do(t, admin, "GET", ts.URL+"/api/integrations/attention", "", nil); return b }
	if code, b := do(t, admin, "GET", url, "", nil); code != upstreamFailed || !strings.Contains(attention(), "National parks") {
		t.Fatalf("a key the Park Service refuses must show on Integrations: %d %s, %s", code, b, attention())
	}
	srv.Cfg.Set(settings.NPSKeyKey, "nk")
	if _, b := do(t, admin, "POST", ts.URL+"/api/integrations/test", `{"id":"nps"}`, xh); !strings.Contains(b, `"ok":true`) || strings.Contains(attention(), "National parks") {
		t.Fatalf("Test connection with the right key: %s, %s", b, attention())
	}
	code, b := do(t, admin, "GET", url, "", nil)
	var out struct {
		Found  bool
		Alerts []struct{ Title, Category string }
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || !out.Found || len(out.Alerts) != 1 || out.Alerts[0].Category != "Park Closure" {
		t.Fatalf("%d %s", code, b)
	}
	before := atomic.LoadInt32(&asked)
	do(t, admin, "GET", url, "", nil)
	if atomic.LoadInt32(&asked) != before {
		t.Fatal("kept for a few hours")
	}
}
