package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestACellIsHalfADegreeSoNoExactPositionIsEverSent(t *testing.T) {
	lat, lon, key := Cell(44.9778, -93.2650)
	if lat != 45.0 || lon != -93.5 || key != "45.0,-93.5" {
		t.Fatalf("%v %v %q", lat, lon, key)
	}
}

func TestDayAsksForOneDayOfWindForACellAndParsesTheHours(t *testing.T) {
	var got string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.RawQuery
		w.Write([]byte(`{"hourly":{"time":["2026-10-18T00:00","2026-10-18T01:00"],"wind_speed_10m":[12.5,20],"wind_direction_10m":[270,280],"wind_gusts_10m":[25,40]}}`))
	}))
	defer ts.Close()
	c := &Client{ForecastURL: ts.URL, ArchiveURL: ts.URL}
	hours, err := c.Day(context.Background(), 45.0, -93.5, time.Date(2026, 10, 18, 5, 0, 0, 0, time.UTC).AddDate(0, 0, 0))
	if err != nil || len(hours) != 2 || hours[1].SpeedKm != 20 || hours[1].DirDeg != 280 || hours[1].GustKm != 40 {
		t.Fatalf("%v %+v", err, hours)
	}
	for _, want := range []string{"latitude=45.0", "longitude=-93.5", "wind_speed_10m", "start_date=2026-10-18", "end_date=2026-10-18"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the request must carry %q: %s", want, got)
		}
	}
	if strings.Contains(got, "44.97") {
		t.Fatalf("only the cell, never the position: %s", got)
	}
}

func TestAFailingServiceIsAnError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 500) }))
	defer ts.Close()
	if _, err := (&Client{ForecastURL: ts.URL}).Day(context.Background(), 45, -93, time.Now()); err == nil {
		t.Fatal("a 500 is an error")
	}
}

func TestAServiceThatRefusesTheExtrasIsAskedAgainWithoutThem(t *testing.T) {
	var asked []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query().Get("hourly"))
		if strings.Contains(r.URL.Query().Get("hourly"), "snow_depth") {
			http.Error(w, "unknown variable", 400)
			return
		}
		w.Write([]byte(`{"hourly":{"time":["2026-10-18T00:00"],"wind_speed_10m":[12.5],"wind_direction_10m":[270]}}`))
	}))
	defer ts.Close()
	hours, err := (&Client{ForecastURL: ts.URL, ArchiveURL: ts.URL}).Day(context.Background(), 45, -93, time.Now())
	if err != nil || len(hours) != 1 || len(asked) != 2 || strings.Contains(asked[1], "snow_depth") {
		t.Fatalf("%v %+v %v", err, hours, asked)
	}
}

func TestSnowOnTheGroundInTheFreezeMakesTheRoadLikelySnowCovered(t *testing.T) {
	c := func(v float64) *float64 { return &v }
	hour := func(depthCm float64, temp float64) Hour {
		return Hour{Wx: true, Depth: depthCm, TempC: c(temp)}
	}
	pts := []Pt{{TS: 0, Lat: 45, Lon: -93, Speed: 60}, {TS: 120, Lat: 45, Lon: -93, Speed: 60}, {TS: 240, Lat: 45, Lon: -93, Speed: 60}}
	run := func(h Hour) Conditions {
		got, ok := Summarize(pts, func(lat, lon float64, ts int64) (Hour, bool) { return h, true })
		if !ok {
			t.Fatal("no answer")
		}
		return got
	}
	if got := run(hour(8, -4)); !got.Covered || got.Dry || got.Label != "Snow-covered roads" || got.BasePct != coverPct {
		t.Fatalf("8 cm and freezing: %+v", got)
	}
	if got := run(hour(8, 6)); got.Covered || !got.Dry {
		t.Fatalf("snow lying but a mild day: the roads are clear: %+v", got)
	}
	if got := run(hour(0.5, -4)); got.Covered {
		t.Fatalf("a trace is not enough: %+v", got)
	}
}
