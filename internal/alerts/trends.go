package alerts

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/push"
	"github.com/ZachCurry13/cartrak/internal/tirewatch"
)

// Slow trouble: a tire that keeps losing pressure, and a 12 V battery that sinks a little more each week. Neither is an emergency
// today, which is why the one-off low alerts miss them; both are looked at once a day and told at most once every two weeks.

const (
	kvTrendDay   = "alert_trend_day"
	kvLeakAt     = "alert_leak_" // plus the tire's number
	kvSagAt      = "alert_12v_sag"
	trendRepeat  = 14 * 24 * time.Hour
	sagDropV     = 0.3 // volts lost over the weeks looked at
	sagDays      = 21
	sagMinDays   = 10
	sagMinPerDay = 0.01 // volts a day
)

// checkTrends runs both slow checks at most once a day.
func (e *Engine) checkTrends() {
	today := strconv.FormatInt(e.now().Unix()/86400, 10)
	if e.S.GetKV(kvTrendDay) == today {
		return
	}
	_ = e.S.SetKV(kvTrendDay, today)
	e.slowLeaks()
	e.batterySag()
}

func (e *Engine) due(key string) bool {
	at, err := strconv.ParseInt(e.S.GetKV(key), 10, 64)
	return err != nil || e.now().Sub(time.Unix(at, 0)) >= trendRepeat
}

func (e *Engine) slowLeaks() {
	rows, err := e.S.TirePoints(e.now().AddDate(0, 0, -30).Unix())
	if err != nil || len(rows) == 0 {
		return
	}
	pts := make([]tirewatch.Point, 0, len(rows))
	for _, x := range rows {
		pts = append(pts, tirewatch.Point{TS: x.TS, P: x.P, OutsideC: x.OutsideC})
	}
	rep := tirewatch.Build(pts, nil, nil)
	for i, t := range rep.Tires {
		key := kvLeakAt + strconv.Itoa(i)
		if !t.Leak || t.PerDay == nil || !e.due(key) {
			continue
		}
		_ = e.S.SetKV(key, strconv.FormatInt(e.now().Unix(), 10))
		e.send(push.Alert{Kind: push.TireLeak, Title: "A tire may have a slow leak",
			Body: fmt.Sprintf("%s has lost about %.1f psi a day over %d days, after allowing for the weather while the others held steady. Check it with a gauge and look for a nail.", t.Name, -*t.PerDay*0.145, rep.Days), URL: "#/health"})
	}
}

func (e *Engine) batterySag() {
	if !e.due(kvSagAt) {
		return
	}
	days, err := e.S.DailyMedian("battery12v", e.now().AddDate(0, 0, -sagDays).Unix())
	if err != nil || len(days) < sagMinDays {
		return
	}
	var mx, my float64
	for _, d := range days {
		mx += float64(d.TS) / 86400
		my += d.Avg
	}
	n := float64(len(days))
	mx, my = mx/n, my/n
	var num, den float64
	for _, d := range days {
		x := float64(d.TS)/86400 - mx
		num += x * (d.Avg - my)
		den += x * x
	}
	last := days[len(days)-1].Avg
	if den == 0 || last < lowVoltage { // below the low line the low alert speaks
		return
	}
	slope := num / den
	span := float64(days[len(days)-1].TS-days[0].TS) / 86400
	if -slope < sagMinPerDay || -slope*span < sagDropV {
		return
	}
	_ = e.S.SetKV(kvSagAt, strconv.FormatInt(e.now().Unix(), 10))
	e.send(push.Alert{Kind: push.Battery12VSag, Title: "12 V battery is slowly weakening",
		Body: strings.TrimSpace(fmt.Sprintf("The 12 V battery has lost about %.1f V over %d days and is at %.1f V now. It is not low yet, but a battery test is worth doing before it strands the car.", -slope*span, int(span), last)), URL: "#/health"})
}
