package tirepressure

import "testing"

// trips at 10 C city speed: efficiency is best near 42 psi, worse at 36 and at 48
func trip(psi, perKm float64) Trip {
	return Trip{Km: 20, Kwh: 20 * perKm, TempC: 10, AvgKph: 40, Kpa: psi * kpaPerPsi, HasT: true}
}

func TestTheBestPressureBandIsTheOneThatUsesLeastEnergyAtTheSameTemperature(t *testing.T) {
	var ts []Trip
	for i := 0; i < 5; i++ {
		ts = append(ts, trip(36.5, 0.20), trip(42.5, 0.18), trip(48.5, 0.19))
	}
	r := Analyze(ts)
	if r.Verdict == "none" || r.Best < 0 || r.Bands[r.Best].FromPsi != 42 || r.Bands[r.Best].RelPct >= 0 {
		t.Fatalf("42 psi is the best band: %+v", r)
	}
	if r.MinPsi < 36 || r.MaxPsi > 49 {
		t.Fatalf("range driven: %v %v", r.MinPsi, r.MaxPsi)
	}
}

func TestWithOnePressureOrTooLittleDrivingThereIsNoAnswer(t *testing.T) {
	var ts []Trip
	for i := 0; i < 8; i++ {
		ts = append(ts, trip(40.5, 0.18))
	}
	if r := Analyze(ts); r.Verdict != "none" || r.Best != -1 {
		t.Fatalf("one pressure only: %+v", r)
	}
	if r := Analyze(nil); r.Verdict != "none" || r.Bands == nil {
		t.Fatalf("nothing: %+v", r)
	}
}

func TestTheColdIsNotBlamedOnThePressure(t *testing.T) {
	// 40 psi was used in summer, 34 psi in winter: winter trips use more energy, but each is set against its own temperature
	var ts []Trip
	for i := 0; i < 5; i++ {
		s := trip(34.5, 0.26)
		s.TempC = -5
		ts = append(ts, s, trip(40.5, 0.18))
		ts = append(ts, Trip{Km: 20, Kwh: 20 * 0.26, TempC: -5, AvgKph: 40, Kpa: 40.5 * kpaPerPsi, HasT: true},
			Trip{Km: 20, Kwh: 20 * 0.18, TempC: 10, AvgKph: 40, Kpa: 34.5 * kpaPerPsi, HasT: true})
	}
	r := Analyze(ts)
	for _, b := range r.Bands {
		if b.RelPct > 1 || b.RelPct < -1 {
			t.Fatalf("pressure makes no difference here, the weather does: %+v", r.Bands)
		}
	}
}

func TestWetRoadsAreLeftOut(t *testing.T) {
	w := trip(40.5, 0.3)
	w.Wet = true
	if r := Analyze([]Trip{w}); r.Excluded != 1 {
		t.Fatalf("%+v", r)
	}
}
