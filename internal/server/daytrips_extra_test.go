package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

func TestAOneChargeTripNamesAChargerNearTheFarEndAsAPlanB(t *testing.T) {
	ts, srv, admin, _ := dayTripSetup(t)
	srv.S.SetKV(superKey, `[{"n":"Pine Lake Supercharger","la":46.25,"lo":-93.0,"kw":250,"st":8,"nacs":true}]`)
	srv.S.SetKV(superAtKey, "planb-test-"+time.Now().Format(time.RFC3339Nano))
	code, b := do(t, admin, "GET", ts.URL+"/api/day-trips?hours=1&interests=zoo&date="+time.Now().AddDate(0, 0, 1).Format("2006-01-02"), "", nil)
	var out struct {
		Ideas []struct {
			Name, BackupCharger string
			BackupChargerKm     float64
		}
	}
	if code != 200 || json.Unmarshal([]byte(b), &out) != nil || len(out.Ideas) == 0 || out.Ideas[0].BackupCharger != "Pine Lake Supercharger" || out.Ideas[0].BackupChargerKm <= 0 || out.Ideas[0].BackupChargerKm > 10 {
		t.Fatalf("%d %s", code, b)
	}
}

func TestWhatADayUsedIsSetAgainstWhatWasEstimatedForIt(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f }
	loc := srv.Cfg.Location()
	yesterday := time.Now().In(loc).AddDate(0, 0, -1)
	date := yesterday.Format("2006-01-02")
	fp := func(v float64) *float64 { return &v }
	noon := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 12, 0, 0, 0, loc)
	for i, soc := range [][2]float64{{80, 60}, {60, 50}} { // 30 points used in all
		start := noon.Add(time.Duration(i) * 3 * time.Hour)
		end := start.Add(time.Hour).Unix()
		tr := &store.Trip{StartTS: start.Unix(), StartSoC: fp(soc[0]), Category: "personal", CategorySource: "default"}
		if err := srv.S.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		tr.EndTS, tr.Open, tr.DistanceKm, tr.EndSoC = &end, false, 40, fp(soc[1])
		srv.S.UpdateTrip(tr)
	}
	body := `{"date":"` + date + `","name":"Pine Lake State Park","roundTripPct":34,"chargeTo":49}`
	if code, b := do(t, admin, "POST", ts.URL+"/api/day-trips/planned", body, xh); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	tomorrow := `{"date":"` + time.Now().In(loc).AddDate(0, 0, 1).Format("2006-01-02") + `","name":"Not yet","roundTripPct":30,"chargeTo":45}`
	do(t, admin, "POST", ts.URL+"/api/day-trips/planned", tomorrow, xh)
	if code, _ := do(t, admin, "POST", ts.URL+"/api/day-trips/planned", `{"date":"soon","name":"x","roundTripPct":30}`, xh); code != 400 {
		t.Fatal("a bad date is refused")
	}
	code, b := do(t, admin, "GET", ts.URL+"/api/day-trips/results", "", nil)
	var rows []struct {
		Date, Name string
		EstPct     float64
		ActualPct  *float64
		Trips      int
	}
	if code != 200 || json.Unmarshal([]byte(b), &rows) != nil || len(rows) != 1 || rows[0].Name != "Pine Lake State Park" || rows[0].EstPct != 34 || rows[0].ActualPct == nil || *rows[0].ActualPct != 30 || rows[0].Trips != 2 {
		t.Fatalf("only the day that is over, 34 estimated and 30 used: %d %s", code, b)
	}
}

func TestTheWeatherHeadsUpsCanBePausedAndNameTomorrowsAppointments(t *testing.T) {
	// a calendar with one appointment tomorrow, and heavy snow tomorrow
	var tomorrowDay time.Time
	ts, srv := calendarServer(t, func() string { return icsFor(tomorrowDay, "Visit Acme Widgets", "") })
	_ = ts
	seedUsualDriving(t, srv)
	srv.ZoneAt = func(_, _ float64, f *time.Location) *time.Location { return f }
	srv.Cfg.Set("CARTRAK_TZ", "UTC")
	srv.Cfg.Set(settings.WeatherKey, "on")
	loc := srv.Cfg.Location()
	now := time.Now().In(loc)
	tomorrowDay = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)
	wx := snowTomorrow(t, tomorrowDay.Format("2006-01-02"), "0.8")
	srv.Weather = &weather.Client{ForecastURL: wx.URL, ArchiveURL: wx.URL}
	evening := time.Date(now.Year(), now.Month(), now.Day(), 20, 0, 0, 0, loc)
	alerts := func() []store.AlertLogEntry { a, _ := srv.S.RecentAlerts(10); return a }

	srv.Cfg.Set(settings.AlertsPauseUntilKey, now.Format("2006-01-02")) // paused through today
	srv.heavyWeatherOnce(context.Background(), evening)
	if len(alerts()) != 0 {
		t.Fatalf("paused: %+v", alerts())
	}
	srv.Cfg.Set(settings.AlertsPauseUntilKey, now.AddDate(0, 0, -1).Format("2006-01-02")) // the pause is over
	srv.heavyWeatherOnce(context.Background(), evening)
	got := alerts()
	if len(got) != 1 || !strings.Contains(got[0].Body, "You have an appointment tomorrow, at 10:00 am.") {
		t.Fatalf("the warning says what it puts at risk: %+v", got)
	}
}
