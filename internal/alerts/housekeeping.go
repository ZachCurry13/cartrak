package alerts

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/datacheck"
	"github.com/ZachCurry13/cartrak/internal/push"
)

const (
	kvReviewAt    = "alert_review_at"
	kvCheckDay    = "alert_datacheck_day"
	kvCheckSeen   = "alert_datacheck_seen"
	reviewEvery   = 7 * 24 * time.Hour
	reviewDays    = 30
	dataCheckDays = 90
)

// housekeeping does the two chores people forget, each only for devices that chose its alert: a weekly nudge while trips wait for
// their category to be confirmed, and a daily data check that speaks up when it finds something new that looks wrong.
func (e *Engine) housekeeping() {
	now := e.now()
	if at, err := strconv.ParseInt(e.S.GetKV(kvReviewAt), 10, 64); err != nil || now.Sub(time.Unix(at, 0)) >= reviewEvery {
		if n := e.S.CountUnreviewed(now.AddDate(0, 0, -reviewDays).Unix()); n > 0 {
			_ = e.S.SetKV(kvReviewAt, strconv.FormatInt(now.Unix(), 10))
			e.send(push.Alert{Kind: push.ReviewReminder, Title: "Trips to review", Body: fmt.Sprintf("%d trip%s from the last %d days still %s the category CarTrak guessed. Tap to confirm or change.", n, plural(n), reviewDays, haveOrHas(n)), URL: "#/review"})
		}
	}
	today := strconv.FormatInt(now.Unix()/86400, 10)
	if e.S.GetKV(kvCheckDay) == today {
		return
	}
	_ = e.S.SetKV(kvCheckDay, today)
	found, _, _, err := datacheck.Scan(e.S, now, dataCheckDays, false)
	if err != nil {
		return
	}
	var keys []string
	for _, f := range found {
		if f.Level == "warn" {
			keys = append(keys, fmt.Sprintf("%s:%d:%d", f.Kind, f.TS, f.TripID))
		}
	}
	sort.Strings(keys)
	seen := map[string]bool{}
	for _, k := range strings.Split(e.S.GetKV(kvCheckSeen), ",") {
		seen[k] = true
	}
	fresh := 0
	for _, k := range keys {
		if !seen[k] {
			fresh++
		}
	}
	_ = e.S.SetKV(kvCheckSeen, strings.Join(keys, ","))
	if fresh > 0 {
		e.send(push.Alert{Kind: push.DataCheck, Title: "Data check found something", Body: fmt.Sprintf("%d new thing%s in the last %d days look%s wrong, such as an odometer that went back or trips that overlap. Nothing was changed.", fresh, plural(fresh), dataCheckDays, map[bool]string{true: "", false: "s"}[fresh > 1]), URL: "#/datacheck"})
	}
}

func haveOrHas(n int) string {
	if n == 1 {
		return "has"
	}
	return "have"
}
