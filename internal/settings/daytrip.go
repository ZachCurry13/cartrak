package settings

import (
	"fmt"
	"strconv"
	"strings"
)

// DayTripLeaveKey is when a day trip usually sets out. The forecast for a trip is read for the hours it is on the road, so the time matters.
const DayTripLeaveKey = "CARTRAK_DAYTRIP_LEAVE"

const defaultDayTripLeave = "09:00"

func init() {
	var opts []Option
	for m := 5 * 60; m <= 16*60; m += 30 {
		v := fmt.Sprintf("%02d:%02d", m/60, m%60)
		label := fmt.Sprintf("%d:%02d am", m/60, m%60)
		if m >= 12*60 {
			label = fmt.Sprintf("%d:%02d pm", (m/60-1)%12+1, m%60)
		}
		if v == defaultDayTripLeave {
			v = "" // the usual choice is the empty one, like the other settings
			label += " (usual)"
		}
		opts = append(opts, Option{v, label})
	}
	Defs = append(Defs, Def{Key: DayTripLeaveKey, Label: "Usual leaving time for day trips", Options: opts,
		Help: "When you usually set out on a weekend or day trip, on the hour or half hour. Day trips and the Friday weekend heads-up read the forecast for the hours you would be out, so leaving at 8 or at 10 can give a different answer. Times are in your Default time zone setting."})
	validators[DayTripLeaveKey] = func(val string) error {
		if val == "" {
			return nil
		}
		if _, ok := ParseLeave(val); !ok {
			return fmt.Errorf("choose a time on the hour or half hour between 5:00 am and 4:00 pm")
		}
		return nil
	}
}

// ParseLeave reads "09:30" into minutes after midnight, for a time on the hour or half hour between 5:00 and 12:00.
func ParseLeave(v string) (int, bool) {
	h, m, found := strings.Cut(v, ":")
	hh, e1 := strconv.Atoi(h)
	mm, e2 := strconv.Atoi(m)
	if !found || e1 != nil || e2 != nil || (mm != 0 && mm != 30) || hh < 5 || hh > 16 || (hh == 16 && mm != 0) {
		return 0, false
	}
	return hh*60 + mm, true
}

// DayTripLeaveMin is the usual leaving time for a day trip, in minutes after midnight (9:00 unless chosen).
func (s *Settings) DayTripLeaveMin() int {
	if m, ok := ParseLeave(s.Value(DayTripLeaveKey)); ok {
		return m
	}
	m, _ := ParseLeave(defaultDayTripLeave)
	return m
}
