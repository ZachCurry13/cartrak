package trips

import (
	"fmt"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// A parked car is asked about every ten minutes, so a drive is often noticed when it is well under way, or only once it is over.
// Some cars also send speed 0 and an odometer that stands still for a whole drive, and the new odometer only with the ignition
// off. Such a drive is counted from the reading before it: its miles, its battery level and its energy all come from that one
// reading, so they belong together.

const (
	lateKmh     = 40.0  // the average speed assumed to place the start of a drive that was noticed late
	fastestKmh  = 200.0 // an odometer that went up faster than this is a wrong reading, not a drive
	oneDriveSec = 3600  // after a longer silence the car may have been driven more than once
)

// mark is what the readings up to one moment said: the highest odometer, the battery level and the energy in it, and the last position.
type mark struct {
	ts                      int64
	odo, soc, kwh, lat, lon *float64
}

// drivable says a car can come that far in that time.
func drivable(km float64, sec int64) bool { return sec > 0 && km/(float64(sec)/3600) <= fastestKmh }

// since is the reading a drive shown by st is counted from, and how far the car has come since then: the reading before st, or,
// when it cannot have come that far in that time, the last one whose miles are all accounted for. 0 km when there is no such drive.
func (d *Detector) since(st *ford.State) (mark, float64) {
	for _, m := range []mark{d.last, d.counted} {
		if m.odo == nil || st.OdometerKm == nil {
			continue
		}
		if km := *st.OdometerKm - *m.odo; km > 0 && drivable(km, st.TS.Unix()-m.ts) {
			return m, km
		}
	}
	return d.last, 0
}

// begin records the trip for a drive that this reading shows, or returns nil. A drive shows as a speed, or as an odometer that
// went up at least a kilometer with no reading that showed the car moving.
func (d *Detector) begin(st *ford.State) (*store.Trip, error) {
	now := st.TS.Unix()
	seen := Driving(st) && moving(st) && d.leftTheSpot(st)
	from, km := d.since(st)
	if seen && km > 10 && now-from.ts > oneDriveSec {
		km = 0 // the mileage check lists these miles, so they can be added as the trips they were
	}
	if !seen && km < 1 {
		return nil, nil
	}
	t := &store.Trip{StartTS: now, StartLat: st.Lat, StartLon: st.Lon, StartOdo: st.OdometerKm, StartSoC: st.SoCPct, StartKwh: st.EnergyKwh}
	if km > 0 {
		t.StartTS, t.StartOdo = d.beganAt(now, km, from.ts), from.odo
		t.StartSoC, t.StartKwh = most(from.soc, st.SoCPct), most(from.kwh, st.EnergyKwh)
	}
	if km > 0 || st.Lat == nil || st.Lon == nil { // it began where the car was parked, not where it was first seen
		if t.StartLat, t.StartLon = from.lat, from.lon; from.lat == nil {
			t.StartLat, t.StartLon = d.S.LastPositionBefore(now)
		}
	}
	loc := d.zone(t.StartLat, t.StartLon)
	t.TZ = loc.String()
	t.Category, t.RuleID, t.CategorySource = d.classify(t.StartTS, t.StartLat, t.StartLon, loc)
	if !seen {
		d.S.LogDecision("trip_late", fmt.Sprintf("the odometer went %.1f km in %d min and no reading showed the car moving: a drive was recorded from it", km, (now-from.ts)/60))
	}
	if err := d.S.CreateTrip(t); err != nil {
		return nil, err
	}
	t.EndLat, t.EndLon, t.EndOdo, t.EndSoC, t.EndKwh = t.StartLat, t.StartLon, t.StartOdo, t.StartSoC, t.StartKwh // as it was just stored
	return t, nil
}

// beganAt places the start of a drive that had gone km when it was noticed: as late as that distance allows, but never before the
// reading it is counted from. A car whose ignition was already on drove no earlier than that, when the time since then is enough.
func (d *Detector) beganAt(now int64, km float64, from int64) int64 {
	start := max(from, now-int64(km/lateKmh*3600))
	if d.onAt > start && drivable(km, now-d.onAt) {
		return d.onAt
	}
	return start
}

// most is the larger of two readings of the battery: what went in between them (a charge that went on, warming up on the cable) was
// not used by the drive.
func most(a, b *float64) *float64 {
	if a == nil || b != nil && *b > *a {
		return b
	}
	return a
}

// remember keeps what the next reading is compared with. counted says every mile up to this reading is accounted for: the car is
// parked, or a trip holds them.
func (d *Detector) remember(st *ford.State, counted bool) {
	d.lastOdo = pick(st.OdometerKm, d.lastOdo)
	m := mark{ts: st.TS.Unix(), odo: most(d.last.odo, st.OdometerKm), soc: st.SoCPct, kwh: st.EnergyKwh, lat: d.last.lat, lon: d.last.lon}
	if st.Lat != nil && st.Lon != nil {
		m.lat, m.lon = st.Lat, st.Lon
	}
	d.last = m
	if counted || d.counted.odo == nil {
		d.counted = m
	}
	d.lastKw, d.lastCharging = 0, charging(st)
	if st.ChargeKw != nil {
		d.lastKw = *st.ChargeKw
	}
	if st.SpeedKph != nil {
		d.sawSpeed = true
	}
	switch {
	case !Driving(st):
		d.onAt = 0
	case d.onAt == 0:
		d.onAt = m.ts
	}
}

// Resume tells a detector that has just started what the car last reported, so a drive that began while CarTrak was restarting is
// counted from there, like any other.
func (d *Detector) Resume(st *ford.State) {
	if !st.Blank() {
		d.remember(st, true)
	}
}
