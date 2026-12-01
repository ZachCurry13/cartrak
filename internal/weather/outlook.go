package weather

// Outlook is what the weather adds up to over a stretch of hours: the rain and snow that falls, the heaviest hour and when it is.
type Outlook struct {
	RainMm, PeakRainMm float64
	SnowCm, PeakSnowCm float64
	Thunder            bool
	FreezingRain       bool
	PeakTS             int64 // the heaviest hour of rain or snow
}

// Heavy weather: enough that a person who drives a lot is better off knowing the evening before.
const (
	HeavyRainTotalMm = 15.0
	HeavyRainPeakMm  = 7.5
	HeavySnowTotalCm = 5.0
	HeavySnowPeakCm  = 1.5
)

// Look adds up the hours.
func Look(hours []Hour) Outlook {
	var o Outlook
	var peak float64
	for _, h := range hours {
		o.RainMm += h.RainMm
		o.SnowCm += h.SnowCm
		o.Thunder = o.Thunder || h.Code >= 95
		o.FreezingRain = o.FreezingRain || h.Code == 66 || h.Code == 67 || h.Code == 56 || h.Code == 57
		if h.RainMm > o.PeakRainMm {
			o.PeakRainMm = h.RainMm
		}
		if h.SnowCm > o.PeakSnowCm {
			o.PeakSnowCm = h.SnowCm
		}
		if w := h.RainMm + h.SnowCm*3; w > peak { // a centimeter of snow is a heavier hour on the road than a millimeter of rain
			peak, o.PeakTS = w, h.TS
		}
	}
	return o
}

// Heavy names the worst of it, or "" when none is heavy: "snow", "ice" (freezing rain), "thunder" or "rain".
func (o Outlook) Heavy() string {
	switch {
	case o.FreezingRain:
		return "ice"
	case o.SnowCm >= HeavySnowTotalCm || o.PeakSnowCm >= HeavySnowPeakCm:
		return "snow"
	case o.Thunder:
		return "thunder"
	case (o.RainMm >= HeavyRainTotalMm || o.PeakRainMm >= HeavyRainPeakMm) && o.SnowCm < 1:
		return "rain"
	}
	return ""
}
