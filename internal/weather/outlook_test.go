package weather

import "testing"

func TestHeavyWeatherIsNamedByItsWorstPart(t *testing.T) {
	hours := func(f func(i int) Hour) []Hour {
		var hs []Hour
		for i := 0; i < 14; i++ {
			h := f(i)
			h.TS = int64(1000 + i*3600)
			hs = append(hs, h)
		}
		return hs
	}
	cases := []struct {
		name string
		f    func(i int) Hour
		want string
	}{
		{"a dry day", func(i int) Hour { return Hour{} }, ""},
		{"light rain all day", func(i int) Hour { return Hour{RainMm: 0.4, Code: 61} }, ""},
		{"a steady downpour", func(i int) Hour { return Hour{RainMm: 2, Code: 63} }, "rain"},
		{"one very heavy hour", func(i int) Hour {
			if i == 5 {
				return Hour{RainMm: 9, Code: 65}
			}
			return Hour{}
		}, "rain"},
		{"snow adding up", func(i int) Hour { return Hour{SnowCm: 0.6, RainMm: 0.5, Code: 73} }, "snow"},
		{"a thunderstorm", func(i int) Hour {
			if i == 3 {
				return Hour{Code: 95}
			}
			return Hour{}
		}, "thunder"},
		{"freezing rain beats snow", func(i int) Hour { return Hour{SnowCm: 2, Code: 66} }, "ice"},
	}
	for _, c := range cases {
		if got := Look(hours(c.f)).Heavy(); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	o := Look(hours(func(i int) Hour {
		if i == 7 {
			return Hour{RainMm: 12}
		}
		return Hour{RainMm: 1}
	}))
	if o.PeakTS != int64(1000+7*3600) || o.PeakRainMm != 12 {
		t.Fatalf("the heaviest hour: %+v", o)
	}
}
