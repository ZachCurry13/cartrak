package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

// rainAtHome answers like the weather service: wet and cold in the cell Home is in (45.0 N and south of it), mild, dry and sunny north of that.
func rainAtHome(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lat, _ := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
		wet := lat <= 45.0
		d := r.URL.Query().Get("start_date")
		var times, wind, dir, gust, rain, snow, code, sun, temp, pop []string
		for h := 0; h < 24; h++ {
			rn, cd, tc, sn, pp := "0", "1", "23", "700", "5"
			if wet {
				rn, cd, tc, sn, pp = "3", "63", "9", "0", "90"
			}
			times = append(times, fmt.Sprintf(`"%sT%02d:00"`, d, h))
			wind, dir, gust, rain, snow = append(wind, "10"), append(dir, "90"), append(gust, "20"), append(rain, rn), append(snow, "0")
			code, sun, temp, pop = append(code, cd), append(sun, sn), append(temp, tc), append(pop, pp)
		}
		j := func(v []string) string { return "[" + strings.Join(v, ",") + "]" }
		w.Write([]byte(`{"hourly":{"time":` + j(times) + `,"wind_speed_10m":` + j(wind) + `,"wind_direction_10m":` + j(dir) + `,"wind_gusts_10m":` + j(gust) + `,"precipitation":` + j(rain) + `,"snowfall":` + j(snow) + `,"weather_code":` + j(code) + `,"shortwave_radiation":` + j(sun) + `,"temperature_2m":` + j(temp) + `,"precipitation_probability":` + j(pop) + `}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDayTripsSuggestDryPlacesWithTheChargeTheRoundTripNeeds(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f } // the tests are written in the default zone
	wx := rainAtHome(t)
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	places := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"lat":"46.2","lon":"-93.0","name":"Pine Lake State Park","display_name":"Pine Lake State Park","category":"leisure","type":"park"}]`))
	}))
	defer places.Close()
	srv.GeoGap = time.Millisecond
	srv.Cfg.Set(settings.GeocodeURLKey, places.URL)
	srv.Cfg.Set(settings.WeatherKey, "on")
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	url := ts.URL + "/api/day-trips?date=" + tomorrow
	if code, b := do(t, admin, "GET", url, "", nil); code != 200 || !strings.Contains(b, `"name":"Here"`) {
		t.Fatalf("no Home place yet, but the car's position is enough: %d %s", code, b)
	}
	if err := srv.S.SaveNamedPlace(&store.NamedPlace{Name: "Home", Lat: 45.0, Lon: -93.2, RadiusM: 150}); err != nil {
		t.Fatal(err)
	}
	code, b := do(t, admin, "GET", url+"&buffer=15", "", nil)
	var out struct {
		Home  struct{ Score float64 }
		Ideas []struct {
			Name, Toward        string
			Score, RoundTripPct float64
			ChargeTo            float64
			OneCharge           bool
			Lat, Lon            float64
			Day                 struct{ PopPct float64 }
		}
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || len(out.Ideas) == 0 {
		t.Fatalf("%d %s", code, b)
	}
	if out.Home.Score > 50 {
		t.Fatalf("a wet cold day at Home scores low: %+v", out.Home)
	}
	perDir := map[string]int{}
	for i, x := range out.Ideas {
		perDir[x.Toward]++
		if !x.OneCharge || x.ChargeTo > 100 || x.ChargeTo < x.RoundTripPct+15 || x.Score < 80 || x.Lat <= 45.0 {
			t.Fatalf("idea %d is dry and fits one charge with the 15%% buffer: %+v", i, x)
		}
		if x.Day.PopPct != 5 {
			t.Fatalf("the forecast says a 5%% chance of rain: %+v", x.Day)
		}
		if x.Name != "Pine Lake State Park" {
			t.Fatalf("named from the place service: %+v", x)
		}
	}
	for dir, n := range perDir {
		if n > 2 {
			t.Fatalf("no more than two toward %s", dir)
		}
	}
	if code, b := do(t, admin, "GET", ts.URL+"/api/day-trips?date=2001-01-01", "", nil); code != 400 {
		t.Fatalf("a day in the past: %d %s", code, b)
	}
}

func TestALongerTripNeedsAChargerNearTheFarEnd(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f } // the tests are written in the default zone
	wx := rainAtHome(t)
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	srv.Cfg.Set(settings.WeatherKey, "on")
	srv.Cfg.Set(settings.GeocodeEnabledKey, "off") // names fall back to a direction and a time
	if err := srv.S.SaveNamedPlace(&store.NamedPlace{Name: "Home", Lat: 45.0, Lon: -93.2, RadiusM: 150}); err != nil {
		t.Fatal(err)
	}
	none := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if code, b := do(t, admin, "GET", ts.URL+"/api/day-trips?mode=long&date="+none, "", nil); code != 200 || !strings.Contains(b, `"ideas":[]`) {
		t.Fatalf("nothing found is an empty list, never null: %d %s", code, b)
	}
	// three hours north is about 46.66 N: a charger there makes that trip a longer one that works
	srv.S.SetKV(superKey, `[{"n":"Far North Supercharger","la":46.66,"lo":-93.2,"kw":250,"st":8,"nacs":true}]`)
	srv.S.SetKV(superAtKey, "daytrip-test-"+time.Now().Format(time.RFC3339Nano))
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	code, b := do(t, admin, "GET", ts.URL+"/api/day-trips?mode=long&date="+tomorrow, "", nil)
	var out struct {
		Ideas []struct {
			Name, ChargeAt string
			OneCharge      bool
			ChargeMin      float64
			DriveMin       float64
		}
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || len(out.Ideas) != 1 {
		t.Fatalf("one trip has a charger at its far end: %d %s", code, b)
	}
	x := out.Ideas[0]
	if x.OneCharge || x.ChargeAt != "Far North Supercharger" || x.DriveMin != 180 || x.ChargeMin <= 0 || !strings.Contains(x.Name, "north") {
		t.Fatalf("%+v", x)
	}
}

func TestTheLeavingTimeDecidesWhichHoursOfForecastAreRead(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f } // the tests are written in the default zone
	// north of Home it rains between 8 and 11 am (UTC, the test's time zone) and is dry the rest of the day
	wx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := r.URL.Query().Get("start_date")
		var times, zero, rain, code, temp []string
		for h := 0; h < 24; h++ {
			rn, cd := "0", "1"
			if h >= 8 && h <= 11 {
				rn, cd = "3", "63"
			}
			times, zero, rain, code, temp = append(times, fmt.Sprintf(`"%sT%02d:00"`, d, h)), append(zero, "0"), append(rain, rn), append(code, cd), append(temp, "22")
		}
		j := func(v []string) string { return "[" + strings.Join(v, ",") + "]" }
		w.Write([]byte(`{"hourly":{"time":` + j(times) + `,"wind_speed_10m":` + j(zero) + `,"wind_direction_10m":` + j(zero) + `,"wind_gusts_10m":` + j(zero) + `,"precipitation":` + j(rain) + `,"snowfall":` + j(zero) + `,"weather_code":` + j(code) + `,"shortwave_radiation":` + j(zero) + `,"temperature_2m":` + j(temp) + `}}`))
	}))
	defer wx.Close()
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	srv.Cfg.Set(settings.WeatherKey, "on")
	srv.Cfg.Set(settings.GeocodeEnabledKey, "off")
	if err := srv.S.SaveNamedPlace(&store.NamedPlace{Name: "Home", Lat: 45.0, Lon: -93.2, RadiusM: 150}); err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	search := func(leave string) (ideas int, note, got string) {
		code, b := do(t, admin, "GET", ts.URL+"/api/day-trips?hours=1&date="+tomorrow+"&leave="+leave, "", nil)
		var out struct {
			Leave string
			Ideas []struct{ Score float64 }
			Notes []string
		}
		if code != 200 || json.Unmarshal([]byte(b), &out) != nil {
			t.Fatalf("%s: %d %s", leave, code, b)
		}
		if len(out.Notes) > 0 {
			note = out.Notes[0]
		}
		return len(out.Ideas), note, out.Leave
	}
	early, note, e := search("06:00") // out there from 7 to 11: in the rain, so nothing is suggested
	late, _, l := search("12:00")     // out there from 13 to 17: dry
	if e != "06:00" || l != "12:00" || early != 0 || !strings.Contains(note, "wet") || late == 0 {
		t.Fatalf("leaving at noon misses the rain: early %d (%s, %q), late %d (%s)", early, e, note, late, l)
	}
	if code, b := do(t, admin, "GET", ts.URL+"/api/day-trips/options", "", nil); code != 200 || !strings.Contains(b, `"leave":"09:00"`) {
		t.Fatalf("the usual time is nine: %d %s", code, b)
	}
	srv.Cfg.Set(settings.DayTripLeaveKey, "08:30")
	if code, b := do(t, admin, "GET", ts.URL+"/api/day-trips/options", "", nil); code != 200 || !strings.Contains(b, `"leave":"08:30"`) {
		t.Fatalf("a chosen time: %d %s", code, b)
	}
}

func TestTodayCanBeChosenUntilMidnightWhereTheCarIs(t *testing.T) {
	west := time.FixedZone("west", -7*3600)
	day := func(d int) time.Time { return time.Date(2026, 6, d, 0, 0, 0, 0, west) }
	evening := time.Date(2026, 6, 13, 21, 0, 0, 0, west) // already tomorrow in UTC, and that refused today
	for d, want := range map[int]bool{12: false, 13: true, 14: true, 23: true, 24: false} {
		if withinTen(day(d), evening) != want {
			t.Errorf("June %d on the evening of June 13: want %v", d, want)
		}
	}
}
