package costtype

import "testing"

func TestKindsAreSeparatedPricedAndLeftOutWhenTooShort(t *testing.T) {
	ts := []Trip{{"work", 40, 10}, {"work", 40, 10}, {"personal", 100, 40}, {"errand", 5, 1}, {"work", 10, 0}}
	got := Build(ts, 0.20, map[string]string{"work": "Work"})
	if len(got) != 2 || got[0].Category != "personal" || got[1].Label != "Work" {
		t.Fatalf("%+v", got)
	}
	w := got[1]
	if w.Trips != 2 || w.Cost != 4 || w.CostPerKm != 0.05 || w.KmPerKwh != 4 {
		t.Fatalf("%+v", w)
	}
}
