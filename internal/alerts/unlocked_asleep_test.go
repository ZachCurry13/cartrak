package alerts

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
)

// The car parks, the driver gets out (doors open, unlocked) and walks away; it locks but sleeps before reporting that. Ten minutes
// of silence after that last report is not ten minutes open, so nothing is sent until the car says something again.
func TestASleepingCarsLastReportIsNotAFalseUnlockedOrLeftOpenAlert(t *testing.T) {
	e, r, _ := setup(t)
	f := false
	gotOut := func(s *ford.State) {
		s.Locked = &f
		s.Extra["telemetry.metrics.doorStatus[0].value"] = "AJAR"
		s.Extra["telemetry.metrics.doorStatus[0].vehicleDoor"] = "REAR_RIGHT"
		s.Extra["telemetry.metrics.speed.updateTime"] = t0.Add(-time.Minute).UTC().Format(time.RFC3339) // the last thing the car said
	}
	for _, m := range []int{0, 5, 11, 16, 30} {
		e.Handle(reading(m, gotOut))
	}
	if len(r.got) != 0 {
		t.Fatalf("the car has been silent: %s", r.kinds())
	}
	awake := func(s *ford.State) {
		gotOut(s)
		s.Extra["telemetry.metrics.speed.updateTime"] = s.TS.UTC().Format(time.RFC3339)
	}
	e.Handle(reading(40, awake)) // it wakes, 40 minutes on, and still says unlocked and open: that is believed
	if r.kinds() != "unlocked,left_open" && r.kinds() != "left_open,unlocked" {
		t.Fatalf("a report made after the wait is real: %s", r.kinds())
	}
}
