package settings

import (
	"fmt"
	"strings"
	"time"
)

// What the owner can say about the weekend and heavy-weather heads-ups: which weekend days to look at, and a pause for a date.
const (
	WeekendDaysKey      = "CARTRAK_WEEKEND_DAYS"
	AlertsPauseUntilKey = "CARTRAK_WEATHER_ALERTS_PAUSE"
)

func init() {
	Defs = append(Defs,
		Def{Key: WeekendDaysKey, Label: "Weekend heads-up looks at", Options: []Option{{"", "Saturday and Sunday"}, {"sat", "Saturday only"}, {"sun", "Sunday only"}},
			Help: "The Friday afternoon alert about a better weekend a drive away (More, Notifications) looks at these days."},
		Def{Key: AlertsPauseUntilKey, Label: "Pause weather and weekend heads-ups until", Placeholder: "2026-12-24",
			Help: "A date, year-month-day. Until the end of that day the Heavy rain or snow tomorrow and Better weekend alerts are not sent (a vacation, a quiet week). Empty: not paused."})
	validators[WeekendDaysKey] = func(val string) error {
		if val != "" && val != "sat" && val != "sun" {
			return fmt.Errorf("choose Saturday and Sunday, Saturday only or Sunday only")
		}
		return nil
	}
	validators[AlertsPauseUntilKey] = func(val string) error {
		if val == "" {
			return nil
		}
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(val)); err != nil {
			return fmt.Errorf("write the date as year-month-day, like 2026-12-24")
		}
		return nil
	}
}

// WeekendDayOffsets are the days after a Friday that the weekend heads-up looks at: 1 is Saturday, 2 is Sunday.
func (s *Settings) WeekendDayOffsets() []int {
	switch s.Value(WeekendDaysKey) {
	case "sat":
		return []int{1}
	case "sun":
		return []int{2}
	}
	return []int{1, 2}
}

// AlertsPaused says whether the weather and weekend heads-ups are paused on a day (through the end of the date chosen).
func (s *Settings) AlertsPaused(day time.Time) bool {
	until, err := time.Parse("2006-01-02", strings.TrimSpace(s.Value(AlertsPauseUntilKey)))
	return err == nil && day.Format("2006-01-02") <= until.Format("2006-01-02")
}
