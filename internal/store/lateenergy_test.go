package store

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
)

func TestOldTripsThatWereNoticedLateGetTheEnergyOfTheReadingTheirMilesAreCountedFrom(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	f := func(v float64) *float64 { return &v }
	read := func(ts int64, odo, soc, kwh float64) {
		if _, err := s.SaveState("t", &ford.State{TS: time.Unix(ts, 0), OdometerKm: &odo, SoCPct: &soc, EnergyKwh: &kwh, Raw: []byte(`{}`)}); err != nil {
			t.Fatal(err)
		}
	}
	trip := func(start int64, odo, soc, kwh float64, src string) int64 {
		tr := &Trip{StartTS: start, StartOdo: &odo, StartSoC: &soc, StartKwh: &kwh, Category: "personal", CategorySource: "default"}
		if err := s.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		end := start + 900
		tr.EndTS, tr.EndOdo, tr.EndSoC, tr.EndKwh, tr.DistanceKm, tr.Open = &end, f(odo+20), f(soc-5), f(kwh-4), 20, false
		if err := s.UpdateTrip(tr); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DB.Exec(`UPDATE trips SET distance_src=? WHERE id=?`, src, tr.ID); err != nil {
			t.Fatal(err)
		}
		return tr.ID
	}
	// noticed 4 km after it began; the miles count from the reading before, the energy did not
	read(10000, 1000, 80, 60)
	read(10600, 1004, 78, 58)
	late := trip(10600, 1000, 78, 58, "")
	// noticed as it began
	read(20000, 1020, 70, 50)
	read(20600, 1020, 70, 49.8)
	onTime := trip(20600, 1020, 70, 49.8, "")
	// the first 12 km were lost, and the owner corrected the distance by the road
	read(30000, 1040, 60, 45)
	read(30600, 1052, 56, 42)
	corrected := trip(30600, 1052, 56, 42, "road")
	// the first miles were lost and nobody corrected them: the energy fits the miles it has
	read(40000, 1072, 50, 38)
	read(40600, 1084, 46, 35)
	short := trip(40600, 1084, 46, 35, "")
	// the battery was charged after the reading before
	read(50000, 1104, 40, 30)
	read(50600, 1106, 45, 33)
	charged := trip(50600, 1104, 45, 33, "")

	n, err := s.FillLateEnergy()
	if err != nil || n != 2 {
		t.Fatalf("two trips to correct: %d %v", n, err)
	}
	for id, want := range map[int64][2]float64{late: {80, 60}, onTime: {70, 49.8}, corrected: {60, 45}, short: {46, 35}, charged: {45, 33}} {
		got, err := s.GetTrip(id)
		if err != nil || *got.StartSoC != want[0] || *got.StartKwh != want[1] {
			t.Fatalf("trip %d: want %v, got %v %v (%v)", id, want, *got.StartSoC, *got.StartKwh, err)
		}
		if got.DistanceKm != 20 {
			t.Fatalf("a distance never changes by itself: %+v", got)
		}
	}
	ts, err := s.EnergyTrips(0)
	if err != nil || len(ts) != 5 || ts[2].ID != corrected || ts[2].DistanceSrc != "road" { // the best and worst drives leave such a trip out
		t.Fatalf("a corrected distance is known as one: %+v %v", ts, err)
	}
	if n, _ := s.FillLateEnergy(); n != 0 {
		t.Fatalf("a second run has nothing to do: %d", n)
	}
}
