package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

// snowTomorrow answers like the weather service: heavy snow all through tomorrow, nothing on any other day.
func snowTomorrow(t *testing.T, tomorrow string, snowCm string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := r.URL.Query().Get("start_date")
		var times, zero, snow, code, temp []string
		for h := 0; h < 24; h++ {
			sn, cd := "0", "1"
			if d == tomorrow {
				sn, cd = snowCm, "73"
			}
			times, zero, snow, code, temp = append(times, fmt.Sprintf(`"%sT%02d:00"`, d, h)), append(zero, "0"), append(snow, sn), append(code, cd), append(temp, "-4")
		}
		j := func(v []string) string { return "[" + strings.Join(v, ",") + "]" }
		w.Write([]byte(`{"hourly":{"time":` + j(times) + `,"wind_speed_10m":` + j(zero) + `,"wind_direction_10m":` + j(zero) + `,"wind_gusts_10m":` + j(zero) + `,"precipitation":` + j(snow) + `,"snowfall":` + j(snow) + `,"weather_code":` + j(code) + `,"shortwave_radiation":` + j(zero) + `,"temperature_2m":` + j(temp) + `}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestTheEveningBeforeHeavySnowYouAreToldOnceAndNotForLightSnow(t *testing.T) {
	_, srv := healthServer(t, fakeProv{}, false, false)
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f } // the tests are written in the default zone
	srv.Cfg.Set(settings.WeatherKey, "on")
	loc := srv.Cfg.Location()
	now := time.Now().In(loc)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)
	// the forecast service files its days by UTC date: the hours 6 am to 8 pm local fall on tomorrow's date in the test's time zone
	date := tomorrow.UTC().Format("2006-01-02")
	evening := func(h int) time.Time { return time.Date(now.Year(), now.Month(), now.Day(), h, 0, 0, 0, loc) }
	alerts := func() []store.AlertLogEntry { a, _ := srv.S.RecentAlerts(10); return a }

	heavy := snowTomorrow(t, date, "0.8")
	srv.Weather = &weather.Client{ForecastURL: heavy.URL, ArchiveURL: heavy.URL}
	srv.heavyWeatherOnce(context.Background(), evening(15))
	if len(alerts()) != 0 {
		t.Fatalf("not before 7 pm: %+v", alerts())
	}
	srv.heavyWeatherOnce(context.Background(), evening(19))
	got := alerts()
	if len(got) != 1 || got[0].Kind != "heavy_weather" || got[0].Title != "Heavy snow tomorrow" || !strings.Contains(got[0].Body, "staying home") {
		t.Fatalf("%+v", got)
	}
	srv.heavyWeatherOnce(context.Background(), evening(21))
	if len(alerts()) != 1 {
		t.Fatalf("once an evening: %+v", alerts())
	}

	srv.S.SetKV(kvHeavyFor, "")
	light := snowTomorrow(t, date, "0.05")
	srv.Weather = &weather.Client{ForecastURL: light.URL, ArchiveURL: light.URL}
	srv.heavyWeatherOnce(context.Background(), evening(20))
	if len(alerts()) != 1 {
		t.Fatalf("a dusting is not worth a warning: %+v", alerts())
	}
}
