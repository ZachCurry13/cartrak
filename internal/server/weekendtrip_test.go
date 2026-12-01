package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

func TestOnAFridayAWetWeekendAtHomeGetsABetterDayAndWhatToChargeTo(t *testing.T) {
	_, srv := healthServer(t, fakeProv{}, false, false)
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f } // the tests are written in the default zone
	wx := rainAtHome(t)
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	srv.Cfg.Set(settings.WeatherKey, "on")
	srv.Cfg.Set(settings.GeocodeEnabledKey, "off")
	if err := srv.S.SaveNamedPlace(&store.NamedPlace{Name: "Home", Lat: 45.0, Lon: -93.2, RadiusM: 150}); err != nil {
		t.Fatal(err)
	}
	loc := srv.Cfg.Location()
	friday := time.Now().In(loc)
	for friday.Weekday() != time.Friday {
		friday = friday.AddDate(0, 0, 1)
	}
	at := func(hour int) time.Time {
		return time.Date(friday.Year(), friday.Month(), friday.Day(), hour, 0, 0, 0, loc)
	}
	alerts := func() []store.AlertLogEntry { a, _ := srv.S.RecentAlerts(10); return a }

	srv.weekendTripOnce(context.Background(), at(10)) // too early on a Friday
	if len(alerts()) != 0 {
		t.Fatalf("not before the afternoon: %+v", alerts())
	}
	srv.weekendTripOnce(context.Background(), at(16))
	got := alerts()
	if len(got) != 1 || got[0].Kind != "weekend_trip" || !strings.Contains(got[0].Body, "charge to") || !strings.Contains(got[0].Body, "tonight") {
		t.Fatalf("%+v", got)
	}
	srv.weekendTripOnce(context.Background(), at(17))
	if len(alerts()) != 1 {
		t.Fatalf("once a Friday: %+v", alerts())
	}
	srv.weekendTripOnce(context.Background(), at(16).AddDate(0, 0, 1)) // a Saturday
	if len(alerts()) != 1 {
		t.Fatalf("only on Fridays: %+v", alerts())
	}
}
