package server

// leaveHint says that leaving a little earlier or later would meet less rain, snow and wind over the whole day.
type leaveHint struct {
	ShiftMin int     `json:"shiftMin"` // minutes earlier (negative) or later
	SavesPct float64 `json:"savesPct"` // how many percentage points less energy the day uses
}

const minLeaveGain = 2.0 // percentage points: less than this is not worth moving the day for

// leaveHint tries leaving up to three hours earlier and four later, with every leg kept as long as it is, and reports the best time
// when it saves enough. A stop with a set time cannot move, so a day with one gets no hint.
func (s *Server) leaveHint(fc *forecast, stops []stopPoint, ats []int64, kms, mins []float64, now int64) *leaveHint {
	if fc == nil || len(ats) == 0 || len(stops) < len(ats)+1 {
		return nil
	}
	for _, p := range stops {
		if p.AtTS > 0 {
			return nil
		}
	}
	cost := func(shift int64) (float64, bool) {
		var extra, km float64
		for i := range ats {
			lw, f := s.weatherForLeg(fc, stops[i], stops[i+1], ats[i]+shift, kms[i], mins[i])
			if !lw.Known {
				return 0, false
			}
			extra += (f - 1) * kms[i]
			km += kms[i]
		}
		if km <= 0 {
			return 0, false
		}
		return extra / km * 100, true
	}
	base, found := cost(0)
	if !found {
		return nil
	}
	var best *leaveHint
	bestCost := base
	for _, hrs := range []int64{-3, -2, -1, 1, 2, 3, 4} {
		if ats[0]+hrs*3600 < now-300 {
			continue // not in the past
		}
		if c, ok := cost(hrs * 3600); ok && c < bestCost-0.01 {
			bestCost, best = c, &leaveHint{ShiftMin: int(hrs * 60), SavesPct: base - c}
		}
	}
	if best == nil || best.SavesPct < minLeaveGain {
		return nil
	}
	return best
}
