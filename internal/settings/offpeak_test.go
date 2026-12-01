package settings

import "testing"

func TestParseWindow(t *testing.T) {
	if f, to, ok := ParseWindow("22:00-06:30"); !ok || f != 22*60 || to != 6*60+30 {
		t.Fatalf("%d %d %v", f, to, ok)
	}
	for _, bad := range []string{"", "22:00", "22-06", "25:00-06:00", "22:00-22:00", "22:0-06:00", "a-b"} {
		if _, _, ok := ParseWindow(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestTheWindLookupIsOffUnlessSwitchedOn(t *testing.T) {
	if err := validators[WeatherKey]("on"); err != nil {
		t.Fatal(err)
	}
	if err := validators[WeatherKey](""); err != nil {
		t.Fatal(err)
	}
	if validators[WeatherKey]("maybe") == nil {
		t.Fatal("only off or on")
	}
}

func TestTheUsualLeavingTimeIsOnTheHourOrHalfHour(t *testing.T) {
	for _, ok := range []string{"", "05:00", "08:30", "12:00", "13:30", "16:00"} {
		if err := validators[DayTripLeaveKey](ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"09:02", "9", "04:30", "16:30", "17:00", "nine"} {
		if validators[DayTripLeaveKey](bad) == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestTheWeekendDaysAndThePauseAreChecked(t *testing.T) {
	for _, ok := range []string{"", "sat", "sun"} {
		if err := validators[WeekendDaysKey](ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	if validators[WeekendDaysKey]("fri") == nil {
		t.Error("only the weekend")
	}
	if err := validators[AlertsPauseUntilKey]("2026-12-24"); err != nil || validators[AlertsPauseUntilKey]("Christmas") == nil || validators[AlertsPauseUntilKey]("") != nil {
		t.Error("a date, or nothing")
	}
}
