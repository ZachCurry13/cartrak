package alerts

import (
	"strings"
	"testing"
	"time"
)

func TestASlowlyLeakingTireIsToldOnceInTwoWeeks(t *testing.T) {
	e, r, s := setup(t)
	now := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	e.Now = func() time.Time { return now }
	for i := 0; i < 8; i++ {
		ts := now.AddDate(0, 0, -(8 - i)).Unix()
		if _, err := s.DB.Exec(`INSERT INTO samples(ts,tire_fl,tire_fr,tire_rl,tire_rr) VALUES(?,?,?,?,?)`, ts, 290-3*i, 290, 290, 290); err != nil {
			t.Fatal(err)
		}
	}
	e.checkTrends()
	if r.kinds() != "tire_leak" || !strings.Contains(r.got[0].Body, "Front left") {
		t.Fatalf("the leaking tire is named: %v %v", r.kinds(), r.got)
	}
	now = now.Add(24 * time.Hour)
	e.checkTrends()
	if len(r.got) != 1 {
		t.Fatalf("not again the next day: %v", r.kinds())
	}
}

func TestASinkingButNotYetLow12VBatteryIsToldAndASteadyOneIsNot(t *testing.T) {
	e, r, s := setup(t)
	now := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	e.Now = func() time.Time { return now }
	put := func(volts func(i int) float64) {
		for i := 0; i < 14; i++ {
			if _, err := s.DB.Exec(`INSERT INTO trends(ts,battery12v) VALUES(?,?)`, now.AddDate(0, 0, -(14-i)).Unix(), volts(i)); err != nil {
				t.Fatal(err)
			}
		}
	}
	put(func(i int) float64 { return 12.6 })
	e.checkTrends()
	if len(r.got) != 0 {
		t.Fatalf("steady: %v", r.kinds())
	}
	if _, err := s.DB.Exec(`DELETE FROM trends`); err != nil {
		t.Fatal(err)
	}
	now = now.Add(24 * time.Hour)
	put(func(i int) float64 { return 12.9 - 0.05*float64(i) })
	e.checkTrends()
	if r.kinds() != "battery_12v_sag" {
		t.Fatalf("sinking: %v", r.kinds())
	}
}
