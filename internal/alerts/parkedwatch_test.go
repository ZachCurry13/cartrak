package alerts

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// motionAt is a reading whose motion values the car measured at a given minute: it repeats them until it measures again.
func motionAt(measured int, x, y float64, mod func(*ford.State)) func(*ford.State) {
	return func(st *ford.State) {
		st.Extra["telemetry.metrics.acceleration.value.x"] = x
		st.Extra["telemetry.metrics.acceleration.value.y"] = y
		st.Extra["telemetry.metrics.acceleration.updateTime"] = t0.Add(time.Duration(measured) * time.Minute).UTC().Format(time.RFC3339)
		if mod != nil {
			mod(st)
		}
	}
}

// After a drive the car's answer repeats a value measured on the road, for hours: the first one measured at rest differs from it, and
// that is not a bump. Two values measured at rest that differ are.
func TestOnlyValuesMeasuredAtRestAreCompared(t *testing.T) {
	e, r, s := setup(t)
	e.BumpLevel = func() float64 { return 1.0 }
	on := func(st *ford.State) { v := 50.0; st.Ignition, st.SpeedKph = "ON", &v }
	e.Handle(reading(0, motionAt(0, 0.9, 1.1, on)))
	e.Handle(reading(1, motionAt(0, 0.9, 1.1, nil)))
	e.Handle(reading(11, motionAt(0, 0.9, 1.1, nil)))
	e.Handle(reading(90, motionAt(89, -0.4, 0, nil)))
	if len(r.got) != 0 {
		t.Fatalf("the first value at rest is not a jump: %s", r.kinds())
	}
	e.Handle(reading(100, motionAt(89, -0.4, 0, nil)))
	e.Handle(reading(200, motionAt(199, 0.9, 0.8, nil)))
	if r.kinds() != "bump_parked" {
		t.Fatalf("a jump between two values at rest: %s", r.kinds())
	}

	// a restart between the drive and the first value at rest: the end of the drive is in the records
	from, to := t0.Add(290*time.Minute).Unix(), t0.Add(300*time.Minute).Unix()
	tr := &store.Trip{StartTS: from, Category: "personal", CategorySource: "default"}
	if err := s.CreateTrip(tr); err != nil {
		t.Fatal(err)
	}
	tr.EndTS, tr.Open = &to, false
	if err := s.UpdateTrip(tr); err != nil {
		t.Fatal(err)
	}
	r2 := &rec{}
	e2 := &Engine{S: s, N: r2, BumpLevel: e.BumpLevel}
	e2.Handle(reading(310, motionAt(299, 0.9, 1.1, nil)))
	e2.Handle(reading(400, motionAt(399, -0.4, 0, nil)))
	if len(r2.got) != 0 {
		t.Fatalf("also after a restart: %s", r2.kinds())
	}
}

func TestPluggingInIsNotABump(t *testing.T) {
	e, r, _ := setup(t)
	e.BumpLevel = func() float64 { return 1.0 }
	e.Handle(reading(0, motionAt(0, 0, 0, nil)))
	e.Handle(reading(20, motionAt(19, 1.2, 0.9, func(st *ford.State) { st.Plug = "CONNECTED" })))
	if r.kinds() != "plug_in" {
		t.Fatalf("someone is beside the car: %s", r.kinds())
	}
}
