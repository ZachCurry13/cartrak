package daytrip

import (
	"math"
	"testing"
)

func TestCandidatesAreAnHourTwoHoursAndThreeHoursAwayInEightDirections(t *testing.T) {
	c := Candidates(45, -93, 180, RoadsMixed)
	if len(c) != 24 {
		t.Fatalf("%d", len(c))
	}
	if short := Candidates(45, -93, 120, RoadsMixed); len(short) != 16 {
		t.Fatalf("up to two hours: %d", len(short))
	}
	for _, x := range c {
		la, lo := Dest(45, -93, x.Bearing, x.StraightKm)
		if math.Abs(la-x.Lat) > 1e-9 || math.Abs(lo-x.Lon) > 1e-9 {
			t.Fatalf("%+v", x)
		}
	}
	north := Candidates(45, -93, 60, RoadsMixed)[0]
	if north.Bearing != 0 || north.Lat < 45.5 || math.Abs(north.Lon+93) > 0.01 || north.RoadKm != 80 {
		t.Fatalf("an hour north: %+v", north)
	}
}

func TestACompassNameForEachDirection(t *testing.T) {
	for deg, want := range map[float64]string{0: "north", 45: "northeast", 180: "south", 315: "northwest", 359: "north"} {
		if got := Compass(deg); got != want {
			t.Errorf("%v: %s, want %s", deg, got, want)
		}
	}
}

func TestASunnyMildDayScoresHighAndAColdWetOneLow(t *testing.T) {
	sunny := Score(Day{TempC: 23, PopPct: 5, SunWm2: 700, WindKph: 10})
	wet := Score(Day{TempC: 8, RainMm: 2, PopPct: 90, WindKph: 30})
	if sunny < 90 || wet > 30 || sunny <= wet {
		t.Fatalf("sunny %v wet %v", sunny, wet)
	}
	if got := Score(Day{TempC: 22, PopPct: -1}); got < 70 {
		t.Fatalf("no rain chance known is not held against a place: %v", got)
	}
}

func TestTheChargeToFigureIsTheRoundTripPlusTheBuffer(t *testing.T) {
	if to, one := ChargeTo(62.2, 15); to != 78 || !one {
		t.Fatalf("%v %v", to, one)
	}
	if to, one := ChargeTo(90, 15); to != 100 || one {
		t.Fatalf("over a full battery: %v %v", to, one)
	}
}

func TestBackRoadsReachLessFarInAnHourThanHighways(t *testing.T) {
	back, hwy := Candidates(45, -93, 60, RoadsBack)[0], Candidates(45, -93, 60, RoadsHighway)[0]
	if back.RoadKm != 60 || hwy.RoadKm != 95 || back.StraightKm >= hwy.StraightKm {
		t.Fatalf("back %+v highway %+v", back, hwy)
	}
	if RoadsNamed("nonsense") != RoadsMixed || RoadsNamed("back") != RoadsBack {
		t.Fatal("names")
	}
}

func TestOnlyDryEnoughDaysAreSuggestedAndCloudyIsFine(t *testing.T) {
	cloudy := Day{TempC: 18, PopPct: 10, SunWm2: 40, WindKph: 10}
	for name, d := range map[string]Day{
		"cloudy":    cloudy,
		"cool":      {TempC: 8, PopPct: 5, SunWm2: 300, WindKph: 10},
		"no chance": {TempC: 20, PopPct: -1, SunWm2: 500},
	} {
		if !Fine(d) {
			t.Errorf("%s should be fine: score %v", name, Score(d))
		}
	}
	for name, d := range map[string]Day{
		"raining":   {TempC: 20, RainMm: 1, PopPct: 30, SunWm2: 100},
		"likely":    {TempC: 20, PopPct: 70, SunWm2: 200},
		"snowing":   {TempC: 0, SnowCm: 0.5, PopPct: 20},
		"very cold": {TempC: -15, PopPct: 0, SunWm2: 100},
		"scorching": {TempC: 42, PopPct: 0, SunWm2: 800},
	} {
		if Fine(d) {
			t.Errorf("%s should be left out: score %v", name, Score(d))
		}
	}
	if Score(Day{TempC: 22, PopPct: 5, SunWm2: 700}) <= Score(cloudy) {
		t.Fatal("sunnier days come first")
	}
}

func TestTheRoadHomeIsMeasuredFromWhereThePlaceIs(t *testing.T) {
	c := Candidates(45, -93, 60, RoadsMixed)[0]
	if got := RoadKmBetween(c.Lat, c.Lon, 45, -93, RoadsMixed); got < c.RoadKm-0.01 || got > c.RoadKm+0.01 {
		t.Fatalf("back to where it was measured from: %v, want %v", got, c.RoadKm)
	}
}
