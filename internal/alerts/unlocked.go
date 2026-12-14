package alerts

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/push"
)

// carAsleep says whether the car has said nothing at all since this spell began plus the alert delay. A car parks, the driver gets
// out (doors open, unlocked), walks away and it locks, but it sleeps before reporting that: ten minutes of silence is not ten
// minutes open. A car that is awake reports lock and door changes, so a report that late still showing the state is believed.
// The hold is logged once per spell; with no report time to judge by, nothing is held.
func (e *Engine) carAsleep(st *ford.State, from time.Time, what string, held *bool) bool {
	last := ford.LastReported(st.Extra)
	if last == 0 || !time.Unix(last, 0).Before(from.Add(unlockedAfter)) {
		*held = false
		return false
	}
	if !*held {
		*held = true
		e.S.LogDecision("alert_held", fmt.Sprintf("%s alert not sent: the car has not reported since %s, so it may have been locked or closed since", what, e.reportedWhen(time.Unix(last, 0).UTC().Format(time.RFC3339))))
	}
	return true
}

func (e *Engine) unlocked(st *ford.State) {
	if (st.Locked != nil && *st.Locked) || st.Driving() {
		if e.S.GetKV(kvUnlocked) != "" {
			_ = e.S.SetKV(kvUnlocked, "") // locked again, or driven: the next time it is left unlocked is news
		}
	}
	if st.Locked == nil || *st.Locked || st.Driving() { // ignition on means someone is in the car, even while it charges
		e.unlockedFrom, e.unlockedSent, e.unlockedHeld = time.Time{}, false, false
		return
	}
	if e.unlockedFrom.IsZero() {
		e.unlockedFrom = st.TS
	}
	if !e.unlockedSent && st.TS.Sub(e.unlockedFrom) >= unlockedAfter {
		if e.carAsleep(st, e.unlockedFrom, "unlocked", &e.unlockedHeld) {
			return
		}
		e.unlockedSent = true
		stamp := lockStamp(st.Extra)
		// One parked spell is announced once, kept across restarts: a sleeping car repeats its last report for days, now and then
		// with a newer report time, and every update restarts CarTrak, which would otherwise announce it again each time. It is
		// news again once the car has been locked or driven.
		if e.S.GetKV(kvUnlocked) != "" {
			return
		}
		_ = e.S.SetKV(kvUnlocked, stamp+"|"+strconv.FormatInt(e.now().Unix(), 10))
		body := "Parked and unlocked for over 10 minutes."
		if stamp != "" {
			if t, err := time.Parse(time.RFC3339, stamp); err == nil && st.TS.Sub(t) > 30*time.Minute { // a sleeping car repeats its last report
				body = fmt.Sprintf("The car says it is unlocked. It last reported this %s, so it may have been locked since.", e.reportedWhen(stamp))
			}
		}
		e.send(push.Alert{Kind: push.Unlocked, Title: "Car left unlocked", Body: body, URL: "#/live"})
	}
}
