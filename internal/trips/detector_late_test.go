package trips

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// battery is a reading with the energy left as well, and a speed.
func battery(t0 time.Time, min float64, ign string, odo, kph, soc, kwh float64) *ford.State {
	st := reading(t0.Add(time.Duration(min*float64(time.Minute))), ign, odo, soc)
	st.SpeedKph, st.EnergyKwh = &kph, &kwh
	return st
}

func oneTrip(t *testing.T, d *Detector, s *store.Store, steps ...*ford.State) *store.Trip {
	t.Helper()
	for _, st := range steps {
		if err := d.Process(st); err != nil {
			t.Fatal(err)
		}
	}
	ts, _ := s.ListTrips(store.TripFilter{})
	if len(ts) != 1 {
		t.Fatalf("one drive, got %d trips", len(ts))
	}
	return ts[0]
}

// The miles of a drive that is noticed on the move are counted from the reading before it, so its energy has to be as well. It was
// not, which made the miles per kWh of such drives look far too good.
func TestADriveNoticedLateUsesTheEnergyOfTheReadingItsMilesAreCountedFrom(t *testing.T) {
	r := newReplayer(t)
	at := t0Late
	lat, lon := 45.5, -84.7
	parked := battery(at, 0, "OFF", 1000, 0, 80, 60)
	parked.Lat, parked.Lon = &lat, &lon
	road, side := 45.6, -84.6
	seen := battery(at, 10, "ON", 1004, 60, 78, 58.5)
	seen.Lat, seen.Lon = &road, &side
	tr := oneTrip(t, r.d, r.s, parked, seen, battery(at, 20, "ON", 1014, 60, 74, 55.5), battery(at, 25, "OFF", 1018, 0, 72, 54))
	if *tr.StartKwh != 60 || *tr.StartSoC != 80 || tr.DistanceKm != 18 {
		t.Fatalf("18 km from 60 kWh and 80%%: %v km, %v kWh, %v%%", tr.DistanceKm, *tr.StartKwh, *tr.StartSoC)
	}
	if *tr.StartLat != lat || *tr.StartLon != lon {
		t.Fatalf("it began where it was parked, not where it was first seen: %v %v", *tr.StartLat, *tr.StartLon)
	}
	if want := at.Add(4 * time.Minute).Unix(); tr.StartTS != want { // 4 km at 40 km/h are 6 minutes before it was seen
		t.Fatalf("the start is worked out from the distance: %v", time.Unix(tr.StartTS, 0).UTC())
	}
}

func TestEnergyThatCameInWhileParkedIsNotCountedAsUsed(t *testing.T) {
	r := newReplayer(t)
	at := t0Late
	tr := oneTrip(t, r.d, r.s, battery(at, 0, "OFF", 1000, 0, 90, 70), battery(at, 10, "ON", 1001, 40, 92, 71.5), battery(at, 20, "OFF", 1010, 0, 88, 68))
	if *tr.StartKwh != 71.5 || *tr.StartSoC != 92 {
		t.Fatalf("the battery was fuller when it left than at the reading before: %v kWh %v%%", *tr.StartKwh, *tr.StartSoC)
	}
}

// Standing with the ignition on is not part of the drive that follows, and neither is what it used.
func TestADriveAfterStandingWithTheIgnitionOnStartsWhenTheCarMoves(t *testing.T) {
	r := newReplayer(t)
	at := t0Late
	tr := oneTrip(t, r.d, r.s, battery(at, 0, "OFF", 1000, 0, 80, 60), battery(at, 10, "ON", 1000, 0, 79, 59), battery(at, 30, "ON", 1000, 0, 77, 57),
		battery(at, 30.5, "ON", 1000, 25, 77, 56.9), battery(at, 40, "OFF", 1008, 0, 74, 55))
	if tr.StartTS != at.Add(30*time.Minute+30*time.Second).Unix() || *tr.StartKwh != 56.9 || tr.DistanceKm != 8 {
		t.Fatalf("it starts when the car moves: %v, %v kWh, %v km", time.Unix(tr.StartTS, 0).UTC(), *tr.StartKwh, tr.DistanceKm)
	}
}

func TestADriveThatBeganWhileCarTrakRestartedIsCountedFromTheLastReading(t *testing.T) {
	r := newReplayer(t)
	at := t0Late
	r.d.Resume(battery(at, 0, "OFF", 1000, 0, 80, 60)) // read back from the database at the start
	tr := oneTrip(t, r.d, r.s, battery(at, 6, "ON", 1005, 70, 77, 58), battery(at, 16, "OFF", 1015, 0, 74, 55))
	if tr.DistanceKm != 15 || *tr.StartKwh != 60 {
		t.Fatalf("the first 5 km belong to it: %v km from %v kWh", tr.DistanceKm, *tr.StartKwh)
	}
}

func TestTheEndOfADriveWaitsForAPositionThatIsNew(t *testing.T) {
	r := newReplayer(t)
	r.feed(`
0 OFF 1000 @45.5,-84.7
1 ON 1000 80 @45.5,-84.7
20 OFF 1019 @45.5,-84.7
30 OFF 1019 @45.5,-84.7
40 OFF 1019 @45.9,-84.1`)
	if got := r.trips(); got[0].EndLat == nil || *got[0].EndLat != 45.9 {
		t.Fatalf("the car repeated its old position once more before it said where it was: %+v", got[0].EndLat)
	}
}

var t0Late = time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
