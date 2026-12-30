package alerts

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/ZachCurry13/cartrak/internal/push"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// trip announces a trip that has just begun or ended, from the trip detector's records.
func (e *Engine) trip(first bool, now time.Time) {
	open, _ := e.S.OpenTrip()
	var id int64
	// A trip is announced once it has actually gone somewhere. One that is only sitting with the ignition on, or that is
	// about to be thrown away as a blip, would otherwise send a "started" now and an "ended" later for nothing.
	if open != nil && (open.DistanceKm >= 0.3 || open.MaxSpeedKph >= 8) {
		id = open.ID
	} else if open != nil {
		id = e.openTrip // not announced yet: keep what is already announced
	}
	if !first && id != e.openTrip {
		if id != 0 && e.openTrip == 0 {
			e.send(push.Alert{Kind: push.TripStart, Title: "Trip started", Body: "CarTrak is recording a trip.", URL: "#/trip/" + strconv.FormatInt(id, 10)})
		}
		if e.openTrip != 0 {
			if t, err := e.S.GetTrip(e.openTrip); err == nil && !t.Open {
				e.tripEnded(t)
			}
			if id != 0 {
				e.send(push.Alert{Kind: push.TripStart, Title: "Trip started", Body: "CarTrak is recording a trip.", URL: "#/trip/" + strconv.FormatInt(id, 10)})
			}
		}
	}
	// Some cars (hybrids, mostly) tell of a drive only when it is over. It never went anywhere while it was open, or was recorded in
	// one go, so its end is the first there is to announce.
	if l, err := e.S.ListTrips(store.TripFilter{Limit: 1}); err == nil && len(l) > 0 && !l[0].Open && l[0].ID > e.toldTrip {
		t := l[0]
		if !first && id == 0 && e.openTrip == 0 && t.DistanceKm >= 0.3 && t.EndTS != nil && now.Sub(time.Unix(*t.EndTS, 0)) < 30*time.Minute {
			e.tripEnded(t)
		}
		e.toldTrip = t.ID
	}
	e.openTrip = id
}

func (e *Engine) tripEnded(t *store.Trip) {
	e.send(push.Alert{Kind: push.TripEnd, Title: "Trip ended", Body: e.distance(t.DistanceKm, 1) + ".", URL: "#/trip/" + strconv.FormatInt(t.ID, 10)})
}

// Tick runs every few minutes: it notices when Ford has gone quiet for hours.
func (e *Engine) Tick() {
	e.chores()
	if e.Link == nil {
		return
	}
	linked, lastOK := e.Link()
	e.mu.Lock()
	defer e.mu.Unlock()
	if !linked || lastOK == 0 {
		return
	}
	silent := e.now().Sub(time.Unix(lastOK, 0))
	switch {
	case silent > noReadingsFor && !e.silentSent:
		e.silentSent = true
		e.send(push.Alert{Kind: push.FordTrouble, Title: "No readings from the car",
			Body: fmt.Sprintf("The last reading was %d hours ago. Open Status to see why.", int(silent.Hours())), URL: "#/status"})
	case silent < time.Hour:
		e.silentSent = false
	}
}

// chores are the checks that go by the clock and not by a reading. The lock is let go also when one of them hits a bug, because the
// readings wait for it.
func (e *Engine) chores() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.plugReminder()
	e.weeklyDigest()
	e.diskCheck()
	e.budget()
	e.backupCheck()
	if e.prev != nil {
		e.maintenance(e.prev.OdometerKm)
	}
}

// Run says at the start whether CarTrak was offline, then every minute notes that it is running (and pings the uptime monitor when one
// is set), and every ten minutes checks for a silent connection, until ctx ends.
func (e *Engine) Run(ctx context.Context) {
	e.upCheck()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
			e.beat()
			if n%10 == 0 {
				e.Tick()
			}
		}
	}
}
