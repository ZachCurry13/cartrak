package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/towns"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

type tripIdea struct {
	Name, Kind string
	RoadKm     float64
}

// dayTripSetup is a server with Home, a forecast that is wet at Home and dry north of it, and a place service that answers with a zoo for
// "zoo", a lake for "lake" and nothing else; asked counts the questions it gets.
func dayTripSetup(t *testing.T) (*httptest.Server, *Server, *http.Client, *int32) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f } // the tests are written in the default zone
	wx := rainAtHome(t)
	var asked int32
	places := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&asked, 1)
		switch r.URL.Query().Get("q") {
		case "zoo":
			w.Write([]byte(`[{"lat":"46.2","lon":"-93.0","name":"Riverside Zoo","display_name":"Riverside Zoo","category":"tourism","type":"zoo"}]`))
		case "lakes": // the lookup is asked for "lakes": "lake" returns nothing
			w.Write([]byte(`[{"lat":"46.3","lon":"-93.0","name":"Clear Lake","display_name":"Clear Lake","category":"natural","type":"water"}]`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	t.Cleanup(places.Close)
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	srv.GeoGap = time.Millisecond
	srv.Cfg.Set(settings.GeocodeURLKey, places.URL)
	srv.Cfg.Set(settings.WeatherKey, "on")
	if err := srv.S.SaveNamedPlace(&store.NamedPlace{Name: "Home", Lat: 45.0, Lon: -93.2, RadiusM: 150}); err != nil {
		t.Fatal(err)
	}
	return ts, srv, admin, &asked
}

func search(t *testing.T, ts *httptest.Server, c *http.Client, extra string) (ideas []tripIdea, roads string, notes []string) {
	t.Helper()
	url := ts.URL + "/api/day-trips?hours=1&date=" + time.Now().AddDate(0, 0, 1).Format("2006-01-02") + extra
	code, b := do(t, c, "GET", url, "", nil)
	var out struct {
		Ideas []tripIdea
		Roads string
		Notes []string
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
		t.Fatalf("%d %s", code, b)
	}
	return out.Ideas, out.Roads, out.Notes
}

func TestAPlaceAnswerIsKeptForSixMonthsAndAskedAgainAfterThat(t *testing.T) {
	ts, srv, admin, asked := dayTripSetup(t)
	ideas, _, _ := search(t, ts, admin, "&interests=zoo")
	first := atomic.LoadInt32(asked)
	if len(ideas) != 1 {
		t.Fatalf("every point finds the same zoo: it is suggested once: %+v", ideas)
	}
	if len(ideas) == 0 || first == 0 || ideas[0].Name != "Riverside Zoo" || ideas[0].Kind != "zoo" {
		t.Fatalf("a zoo, found by asking: %+v asked %d", ideas, first)
	}
	search(t, ts, admin, "&interests=zoo")
	if got := atomic.LoadInt32(asked); got != first {
		t.Fatalf("the second search comes from the database: asked %d then %d", first, got)
	}
	if n, _ := srv.S.PoiCount(); n == 0 {
		t.Fatal("answers are kept")
	}
	srv.S.DB.Exec(`UPDATE poi_cache SET ts=?`, time.Now().Add(-store.PoiKeep-time.Hour).Unix()) // older than six months
	search(t, ts, admin, "&interests=zoo")
	if got := atomic.LoadInt32(asked); got <= first {
		t.Fatalf("old answers are asked for again: %d", got)
	}
}

func TestOnlyPlacesOfTheKindWantedAreSuggested(t *testing.T) {
	ts, _, admin, _ := dayTripSetup(t)
	if ideas, _, _ := search(t, ts, admin, "&interests=zoo"); len(ideas) == 0 || ideas[0].Kind != "zoo" {
		t.Fatalf("a zoo: %+v", ideas)
	}
	if ideas, _, _ := search(t, ts, admin, "&interests=museum"); len(ideas) != 0 {
		t.Fatalf("there is no museum near any of them: %+v", ideas)
	}
	ideas, _, _ := search(t, ts, admin, "&interests=bogus") // not on the list: the usual park, beach or lake
	if len(ideas) == 0 || ideas[0].Kind != "lake" {
		t.Fatalf("%+v", ideas)
	}
}

func TestBackRoadsAreSlowerSoAnHourReachesLessFar(t *testing.T) {
	ts, _, admin, _ := dayTripSetup(t)
	back, roads, _ := search(t, ts, admin, "&roads=back")
	hwy, _, _ := search(t, ts, admin, "&roads=highway")
	if roads != "back" || len(back) == 0 || len(hwy) == 0 || back[0].RoadKm != 60 || hwy[0].RoadKm != 95 {
		t.Fatalf("an hour is 60 km on back roads and 95 on highways: %+v %+v %q", back, hwy, roads)
	}
	if !strings.Contains(strings.Join([]string{roads}, ""), "back") {
		t.Fatal("echoed")
	}
}

func TestSmallTownsComeFromTheKeptListAndAskTheDownloadWhenThereIsNone(t *testing.T) {
	ts, srv, admin, asked := dayTripSetup(t)
	ideas, _, notes := search(t, ts, admin, "&interests=small%20town")
	if len(notes) == 0 || !strings.Contains(notes[0], "small-town list") || len(ideas) != 0 {
		t.Fatalf("no list yet: say how to get it, and do not hand back parks instead: %v %+v", notes, ideas)
	}
	if _, _, withZoo := searchResult(t, ts, admin, "&interests=small%20town,zoo"); withZoo.Needs != "towns" || len(withZoo.Ideas) == 0 || withZoo.Ideas[0].Kind != "zoo" {
		t.Fatalf("asked for towns and zoos: the zoos, and still told about the list: %+v", withZoo)
	}
	if err := srv.S.ReplaceTowns([]towns.Town{
		{ID: 1, Name: "Maple Falls", State: "ST", Lat: 45.55, Lon: -93.2, Pop: 9000},
		{ID: 2, Name: "Big City", State: "ST", Lat: 45.55, Lon: -93.3, Pop: 90000},  // too big to be a small town
		{ID: 3, Name: "Tiny Corner", State: "ST", Lat: 45.56, Lon: -93.2, Pop: 400}, // too small
	}); err != nil {
		t.Fatal(err)
	}
	before := atomic.LoadInt32(asked)
	ideas, _, notes = search(t, ts, admin, "&interests=small%20town")
	if len(notes) != 0 || len(ideas) == 0 || ideas[0].Name != "Maple Falls, ST" || ideas[0].Kind != "small town" {
		t.Fatalf("%v %+v", notes, ideas)
	}
	if atomic.LoadInt32(asked) != before {
		t.Fatal("towns come from the database: the place service is not asked")
	}
}

func TestTheSmallTownListIsDownloadedFromTheDataUpdatesPage(t *testing.T) {
	ts, srv, admin, _ := dayTripSetup(t)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("cities500.txt")
	f.Write([]byte(strings.Join([]string{"1", "Maple Falls", "Maple Falls", "", "45.55", "-93.2", "P", "PPL", "US", "", "ST", "", "", "", "9000", "", "", "x", "2020-01-01"}, "\t")))
	zw.Close()
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(buf.Bytes()) }))
	defer fake.Close()
	srv.TownsURL = fake.URL
	if code, b := do(t, admin, "POST", ts.URL+"/api/data-updates/towns/update", "", xh); code != 200 || !strings.Contains(b, `"Small towns"`) {
		t.Fatalf("%d %s", code, b)
	}
	if srv.S.TownCount() != 1 {
		t.Fatalf("one town kept: %d", srv.S.TownCount())
	}
}

func TestTripsStartWhereTheCarIsAndTodayLeavesFromNow(t *testing.T) {
	ts, srv, admin, _ := dayTripSetup(t)
	get := func(extra string) (out struct {
		Leave string
		Home  struct{ Name string }
		Ideas []struct{ Lat float64 }
	}) {
		code, b := do(t, admin, "GET", ts.URL+"/api/day-trips?hours=1"+extra, "", nil)
		if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
			t.Fatalf("%d %s", code, b)
		}
		return
	}
	tomorrow := "&date=" + time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if o := get(tomorrow); o.Home.Name != "Home" || len(o.Ideas) == 0 {
		t.Fatalf("the car is at Home (45.0 N): %+v", o)
	}
	// on a vacation: the car is far north of Home, and the places are measured from there, whatever Home is
	srv.S.DB.Exec(`UPDATE samples SET lat=?, lon=?`, 45.9, -93.2)
	car := get(tomorrow)
	north := 0.0
	for _, x := range car.Ideas {
		north = max(north, x.Lat)
	}
	if car.Home.Name != "Here" || north < 46.2 {
		t.Fatalf("an hour from a car at 45.9 N reaches past 46.2 N: %+v", car)
	}
	today := time.Now().In(srv.Cfg.Location())
	got := get("&date=" + today.Format("2006-01-02") + "&leave=05:00")
	if hh, _ := time.Parse("15:04", got.Leave); today.Hour() >= 5 && (hh.Hour()*60+hh.Minute() < today.Hour()*60+today.Minute()) {
		t.Fatalf("5 am today has gone: leaves from the next half hour, not %s", got.Leave)
	}
}

func TestTheTimesAreThoseOfWhereTheCarIs(t *testing.T) {
	_, srv, _, _ := dayTripSetup(t)
	srv.ZoneAt = nil // the real lookup
	srv.Cfg.Set("CARTRAK_TZ", "America/New_York")
	srv.S.DB.Exec(`UPDATE samples SET lat=?, lon=?`, 21.3, -157.9) // a vacation in Hawaii
	if got := srv.carLoc().String(); got != "Pacific/Honolulu" {
		t.Fatalf("on a vacation the times are those of there: %s", got)
	}
	srv.S.DB.Exec(`UPDATE samples SET lat=?, lon=?`, 39.7, -105.0)
	if got := srv.carLoc().String(); got != "America/Denver" {
		t.Fatalf("parked in the middle of the country: %s", got)
	}
	srv.S.DB.Exec(`DELETE FROM samples`)
	if got := srv.carLoc().String(); got != "America/New_York" {
		t.Fatalf("no position known: the default time zone setting: %s", got)
	}
}

func TestAnAnswerKeptBeforeResultsWereCheckedIsNotTrusted(t *testing.T) {
	ts, srv, admin, asked := dayTripSetup(t)
	// what an older version kept for a zoo near the one-hour point north: a power plant (no version suffix on the key)
	srv.S.PutPOI(cellKey(46.2, -93.0), "zoo", `[{"name":"Some Nuclear Plant","kind":"zoo","lat":46.2,"lon":-93.0}]`, time.Now())
	ideas, _, _ := search(t, ts, admin, "&interests=zoo")
	if len(ideas) == 0 || ideas[0].Name != "Riverside Zoo" || atomic.LoadInt32(asked) == 0 {
		t.Fatalf("asked again, and the old answer is not used: %+v asked %d", ideas, atomic.LoadInt32(asked))
	}
}

type searchOut struct {
	Needs string
	Ideas []tripIdea
}

// searchResult is search with the whole answer, for what is in it beside the places.
func searchResult(t *testing.T, ts *httptest.Server, c *http.Client, extra string) ([]tripIdea, []string, searchOut) {
	t.Helper()
	code, b := do(t, c, "GET", ts.URL+"/api/day-trips?hours=1&date="+time.Now().AddDate(0, 0, 1).Format("2006-01-02")+extra, "", nil)
	var out struct {
		Needs string
		Ideas []tripIdea
		Notes []string
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
		t.Fatalf("%d %s", code, b)
	}
	return out.Ideas, out.Notes, searchOut{Needs: out.Needs, Ideas: out.Ideas}
}
