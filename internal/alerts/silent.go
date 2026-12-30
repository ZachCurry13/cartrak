package alerts

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/push"
)

const (
	kvSilentAlert = "alert_silent_at"
	silentAfter   = 24 * time.Hour // a parked car sleeps for hours; a day with nothing new is something else
)

// carSilent sends one alert when the car's own newest report is more than a day old, and again after each further week of that silence.
// A weak 12 V battery is the usual reason a connected car stops reporting; it can also be a car parked without cell signal.
func (e *Engine) carSilent(st *ford.State) {
	last := ford.LastReported(st.Extra)
	if last == 0 || st.TS.Sub(time.Unix(last, 0)) < silentAfter { // against the reading's own time: that is when CarTrak asked
		return
	}
	silence := strconv.FormatInt(last, 10)
	at, told, _ := strings.Cut(e.S.GetKV(kvSilentAlert), "|")
	if n, err := strconv.ParseInt(at, 10, 64); err == nil {
		if since := e.now().Sub(time.Unix(n, 0)); since < 24*time.Hour || (told == silence && since < 7*24*time.Hour) {
			return
		}
	}
	_ = e.S.SetKV(kvSilentAlert, strconv.FormatInt(e.now().Unix(), 10)+"|"+silence)
	when := e.reportedWhen(time.Unix(last, 0).UTC().Format(time.RFC3339))
	e.send(push.Alert{Kind: push.CarSilent, Title: "Car stopped reporting", Body: fmt.Sprintf("The car last reported %s. A parked car sleeps, but this long can mean a weak 12 V battery or no cell signal.", when), URL: "#/health"})
}
