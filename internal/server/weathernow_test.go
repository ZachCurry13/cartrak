package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/routeest"
	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

// fakeWeather answers like the weather service: wet for the three hours from now (rain, code 63) on today and dry on every other day,
// falling from 4 C to well under freezing six hours from now.
func fakeWeather(t *testing.T) *httptest.Server {
	t.Helper()
	nowH := time.Now().UTC().Truncate(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := r.URL.Query().Get("start_date")
		var times, wind, dir, gust, rain, snow, code, sun, temp, pop []string
		for h := 0; h < 24; h++ {
			at, _ := time.Parse("2006-01-02T15:04", fmt.Sprintf("%sT%02d:00", d, h))
			wet := !at.Before(nowH) && at.Before(nowH.Add(3*time.Hour))
			rn, cd, pp, tc := "0", "1", "10", "4"
			if wet {
				rn, cd, pp = "3", "63", "90"
			}
			if at.After(nowH.Add(5*time.Hour)) && at.Before(nowH.Add(14*time.Hour)) {
				tc = "-9"
			}
			times, wind, dir, gust = append(times, `"`+at.Format("2006-01-02T15:04")+`"`), append(wind, "10"), append(dir, "90"), append(gust, "20")
			rain, snow, code, sun, temp, pop = append(rain, rn), append(snow, "0"), append(code, cd), append(sun, "0"), append(temp, tc), append(pop, pp)
		}
		j := func(v []string) string { return "[" + strings.Join(v, ",") + "]" }
		w.Write([]byte(`{"hourly":{"time":` + j(times) + `,"wind_speed_10m":` + j(wind) + `,"wind_direction_10m":` + j(dir) + `,"wind_gusts_10m":` + j(gust) + `,"precipitation":` + j(rain) + `,"snowfall":` + j(snow) + `,"weather_code":` + j(code) + `,"shortwave_radiation":` + j(sun) + `,"temperature_2m":` + j(temp) + `,"precipitation_probability":` + j(pop) + `}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestHomeWeatherShowsTheNextHoursAndAColdNightComing(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	wx := fakeWeather(t)
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	if code, b := do(t, admin, "GET", ts.URL+"/api/weather/now", "", nil); code != 200 || !strings.Contains(b, `"on":false`) {
		t.Fatalf("off until the weather lookup is on: %d %s", code, b)
	}
	srv.Cfg.Set(settings.WeatherKey, "on")
	code, b := do(t, admin, "GET", ts.URL+"/api/weather/now", "", nil)
	var out struct {
		On    bool
		Hours []struct {
			Label  string
			PopPct *float64
			TempC  *float64
		}
		Cold *struct{ LowC, TirePsi float64 }
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || !out.On || len(out.Hours) < 10 {
		t.Fatalf("%d %s", code, b)
	}
	if out.Hours[0].Label != "Rain" || out.Hours[0].PopPct == nil || *out.Hours[0].PopPct != 90 || out.Hours[0].TempC == nil {
		t.Fatalf("raining now with a 90 percent chance, got %+v", out.Hours[0])
	}
	if out.Cold == nil || out.Cold.LowC != -9 || out.Cold.TirePsi < 2.3 || out.Cold.TirePsi > 2.4 {
		t.Fatalf("a drop of 13 C is about 2.3 psi, got %+v", out.Cold)
	}
}

func TestTheForecastIsKeptAndARequestThatWasGivenUpIsNot(t *testing.T) {
	_, srv := healthServer(t, fakeProv{}, false, false)
	asked, real := 0, fakeWeather(t)
	wx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		real.Config.Handler.ServeHTTP(w, r)
	}))
	defer wx.Close()
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	for range 3 { // Home asks every half minute
		if _, found := srv.newForecast(context.Background()).look(45, -93, time.Now().Unix()); !found {
			t.Fatal("no forecast")
		}
	}
	if asked != 1 {
		t.Fatalf("asked %d times", asked)
	}
	warnings := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"features":[]}`)) }))
	defer warnings.Close()
	srv.NWSURL = warnings.URL
	left, leave := context.WithCancel(context.Background())
	leave()
	if _, err := srv.alertsAt(left, 45, -93); err == nil {
		t.Fatal("the page was left before there was an answer")
	}
	if _, err := srv.alertsAt(context.Background(), 45, -93); err != nil {
		t.Fatalf("the next page asks for itself: %v", err)
	}
}

func TestARouteSaysWhenLeavingLaterAvoidsTheRain(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	seedUsualDriving(t, srv)
	osrm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":"Ok","routes":[{"distance":100000,"duration":3600}]}`))
	}))
	defer osrm.Close()
	wx := fakeWeather(t)
	srv.RouteEst = &routeest.Client{BaseURL: osrm.URL}
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	srv.Cfg.Set(settings.RouteKey, "on")
	srv.Cfg.Set(settings.WeatherKey, "on")
	body := `{"stops":[{"name":"Home","lat":45.0,"lon":-93.2},{"name":"Client","lat":45.0,"lon":-91.0}],"startPct":80,"reservePct":20,"targetPct":90,"chargeKw":100}`
	code, b := do(t, admin, "POST", ts.URL+"/api/route-plan", body, xh)
	var out struct {
		LeaveHint *struct {
			ShiftMin int
			SavesPct float64
		}
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || out.LeaveHint == nil || out.LeaveHint.ShiftMin <= 0 || out.LeaveHint.SavesPct < 2 {
		t.Fatalf("the rain lasts three hours: leave later: %d %s", code, b)
	}
	dry := `{"stops":[{"name":"Home","lat":45.0,"lon":-93.2},{"name":"Client","lat":45.0,"lon":-91.0}],"departTs":` + fmt.Sprint(time.Now().Add(6*time.Hour).Unix()) + `,"startPct":80,"reservePct":20,"targetPct":90,"chargeKw":100}`
	code, b = do(t, admin, "POST", ts.URL+"/api/route-plan", dry, xh)
	out.LeaveHint = nil
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || out.LeaveHint != nil {
		t.Fatalf("already dry: no hint: %d %s", code, b)
	}
}
