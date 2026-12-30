package alerts

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/push"
)

// oldReport says whether the doors or locks were last reported before this spell plus the alert delay was over. The car sends them
// together, once, as it is switched off: the driver is just getting out, so they show a door open and the car unlocked. That it was
// closed and locked a minute later is not sent. The battery and the temperatures keep coming for ten minutes more, so something newer
// from the car proves nothing about its doors; a door or lock report that late, still showing the state, does.
// stamp is when the thing itself was reported; without it the newest report of anything counts, and with no time at all nothing is held.
// The hold is logged once per spell.
func (e *Engine) oldReport(st *ford.State, stamp string, from time.Time, what string, held *bool) bool {
	last := ford.LastReported(st.Extra)
	if t, err := time.Parse(time.RFC3339, stamp); err == nil {
		last = t.Unix()
	}
	if last == 0 || !time.Unix(last, 0).Before(from.Add(unlockedAfter)) {
		*held = false
		return false
	}
	if !*held {
		*held = true
		e.S.LogDecision("alert_held", fmt.Sprintf("%s alert not sent: the car last reported this %s, as it was parked, so it may have been locked or closed since", what, e.reportedWhen(time.Unix(last, 0).UTC().Format(time.RFC3339))))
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
		stamp := ford.ListReported(st.Extra, "doorLockStatus")
		if e.oldReport(st, stamp, e.unlockedFrom, "unlocked", &e.unlockedHeld) {
			return
		}
		e.unlockedSent = true
		// One parked spell is announced once, kept across restarts: a sleeping car repeats its last report for days, now and then
		// with a newer report time, and every update restarts CarTrak, which would otherwise announce it again each time. It is
		// news again once the car has been locked or driven.
		if e.S.GetKV(kvUnlocked) != "" {
			return
		}
		_ = e.S.SetKV(kvUnlocked, stamp+"|"+strconv.FormatInt(e.now().Unix(), 10))
		body := "Parked and unlocked for over 10 minutes."
		if at := e.reportedWhen(stamp); at != "" {
			body = fmt.Sprintf("The parked car says it is still unlocked. It reported this %s.", at)
		}
		e.send(push.Alert{Kind: push.Unlocked, Title: "Car left unlocked", Body: body, URL: "#/live"})
	}
}
