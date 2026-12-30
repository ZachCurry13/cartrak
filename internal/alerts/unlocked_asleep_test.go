package alerts

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
)

// The car parks, the driver gets out (doors open, unlocked), closes it and walks away. The car reported its doors and locks once, as it
// was switched off, and does not send that they changed, while its battery and temperatures keep coming: that is not ten minutes open,
// so nothing is sent until the car reports its doors and locks again.
func TestTheReportOfGettingOutIsNotAFalseUnlockedOrLeftOpenAlert(t *testing.T) {
	e, r, _ := setup(t)
	f := false
	at := func(doors time.Time) func(*ford.State) {
		return func(s *ford.State) {
			s.Locked = &f
			s.Extra["telemetry.metrics.doorStatus[0].value"] = "AJAR"
			s.Extra["telemetry.metrics.doorStatus[0].vehicleDoor"] = "REAR_RIGHT"
			s.Extra["telemetry.metrics.doorStatus[0].updateTime"] = doors.UTC().Format(time.RFC3339)
			s.Extra["telemetry.metrics.doorLockStatus[0].value"] = "UNLOCKED"
			s.Extra["telemetry.metrics.doorLockStatus[0].vehicleDoor"] = "ALL_DOORS"
			s.Extra["telemetry.metrics.doorLockStatus[0].updateTime"] = doors.UTC().Format(time.RFC3339)
			s.Extra["telemetry.metrics.xevBatteryStateOfCharge.updateTime"] = s.TS.UTC().Format(time.RFC3339) // still talking
		}
	}
	for _, m := range []int{0, 5, 11, 16, 30} {
		e.Handle(reading(m, at(t0.Add(-time.Minute))))
	}
	if len(r.got) != 0 {
		t.Fatalf("only the battery reported since the driver got out: %s", r.kinds())
	}
	e.Handle(reading(40, at(t0.Add(38*time.Minute)))) // the doors and locks again, 38 minutes on, still unlocked and open: that is believed
	if r.kinds() != "unlocked,left_open" && r.kinds() != "left_open,unlocked" {
		t.Fatalf("a report made after the wait is real: %s", r.kinds())
	}
}

// Without report times for the doors and locks, the newest report of anything is the best there is.
func TestWithoutDoorReportTimesASilentCarIsStillNoFalseAlert(t *testing.T) {
	e, r, _ := setup(t)
	f := false
	said := func(when time.Time) func(*ford.State) {
		return func(s *ford.State) {
			s.Locked = &f
			s.Extra["telemetry.metrics.speed.updateTime"] = when.UTC().Format(time.RFC3339)
		}
	}
	for _, m := range []int{0, 11, 30} {
		e.Handle(reading(m, said(t0.Add(-time.Minute))))
	}
	if len(r.got) != 0 {
		t.Fatalf("the car has been silent: %s", r.kinds())
	}
	e.Handle(reading(40, said(t0.Add(40*time.Minute))))
	if r.kinds() != "unlocked" {
		t.Fatalf("it reports, and is still unlocked: %s", r.kinds())
	}
}
