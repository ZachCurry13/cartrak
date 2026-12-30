package trips

import (
	"fmt"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// Detector opens and closes trips and charge sessions from successive readings.
type Detector struct {
	S    *store.Store
	TZ   *time.Location
	TZFn func() *time.Location // optional: read the zone live (admin panel); wins over TZ
	Work func() WorkDay        // optional: the "first outing of a work day is work" rule, read live; nil leaves it off
	// OdoFactor is the owner's correction for odometer distances (see settings.OdometerFactor), read live; nil or 0 leaves distances as the car says.
	OdoFactor func() float64

	last     mark     // the previous reading this detector saw
	counted  mark     // the last reading whose miles are all accounted for: the car was parked, or a trip held them
	lastOdo  *float64 // the odometer at the previous reading, to tell a car that has moved from one that only woke up
	sawSpeed bool     // this feed has sent a speed before, so a reading without one is a gap, not a feed that has none
	onAt     int64    // when the ignition went on, 0 while it is off

	endlessTrip    int64 // a trip just closed with no end position, waiting for the car to report one, and when it closed
	endlessAt      int64
	lastDisconnect int64   // the last time a reading showed the cable unplugged
	lastKw         float64 // the charging power the previous reading reported, and whether it was charging
	lastCharging   bool
	autoKwh        map[int64]float64 // the charger kWh this detector filled in itself, by session
}

// Driving reports whether a reading looks like the car is in use. A car that is taking charge and not moving is
// parked, even if the ignition was left on: otherwise a road trip with the car left on at a fast charger becomes one
// long "trip" whose energy use nets out the charge it took.
func Driving(st *ford.State) bool {
	if st.Charging() && !(st.SpeedKph != nil && *st.SpeedKph > 3) {
		return false
	}
	return st.Driving()
}

func charging(st *ford.State) bool { return st.Charging() }

// Process applies one reading. Call it once per poll, oldest first.
func (d *Detector) Process(st *ford.State) error {
	if st.Blank() { // an empty answer (or an old stored one) says nothing about the car: it must not end a drive
		return nil
	}
	if st.Plug != "" && !st.PlugConnected() {
		d.lastDisconnect = st.TS.Unix()
	}
	if err := d.settleEnd(st); err != nil {
		return err
	}
	held, err := d.trip(st)
	if err != nil {
		return err // this reading is not remembered, so the next one is compared with the one before it and no miles are lost
	}
	err = d.charge(st)
	d.remember(st, held || !Driving(st))
	return err
}

// trip begins, continues or ends the trip in progress. held says a trip holds the miles up to this reading.
func (d *Detector) trip(st *ford.State) (held bool, err error) {
	open, err := d.S.OpenTrip()
	if err == nil && open == nil {
		open, err = d.begin(st)
	}
	if err != nil || open == nil {
		return false, err
	}
	now := st.TS.Unix()
	open.EndLat, open.EndLon, open.EndOdo, open.EndSoC = pick(st.Lat, open.EndLat), pick(st.Lon, open.EndLon),
		pickOdo(st.OdometerKm, open.EndOdo), pick(st.SoCPct, open.EndSoC)
	open.EndKwh = pick(st.EnergyKwh, open.EndKwh)
	if st.SpeedKph != nil && *st.SpeedKph > open.MaxSpeedKph {
		open.MaxSpeedKph = *st.SpeedKph
	}
	open.EndTS = &now
	open.DistanceKm = d.distance(open)
	if !Driving(st) {
		open.Open = false
		if (open.DistanceKm < 0.3 && now-open.StartTS < 120) || (open.DistanceKm < 0.2 && open.MaxSpeedKph < 8) {
			d.S.LogDecision("trip_discarded", fmt.Sprintf("trip %d thrown away as a blip: %.2f mi (%.2f km) in %d s, top speed %.0f mph (%.0f km/h)", open.ID, open.DistanceKm/1.609344, open.DistanceKm, now-open.StartTS, open.MaxSpeedKph/1.609344, open.MaxSpeedKph))
			return true, d.S.DeleteTrip(open.ID) // an ignition blip, or sitting in the car with it on: not a trip
		}
	}
	if !open.Open && staleEnd(open) {
		open.EndLat, open.EndLon = nil, nil
		d.endlessTrip, d.endlessAt = open.ID, now
	}
	if err := d.S.UpdateTrip(open); err != nil {
		return false, err
	}
	d.endOuting(open)
	return true, nil
}

// moving says a trip should begin: the car is actually going somewhere. Sitting in the car with the ignition or
// accessories on (speed zero) is not a trip. When a feed gives no speed at all, ignition on has to be enough.
func moving(st *ford.State) bool {
	if st.SpeedKph == nil {
		// A remote start turns the ignition on with nobody driving; the car says so with a countdown until it shuts off.
		if t := ford.Number(st.Extra, "remoteStartCountdownTimer"); t != nil && *t > 0 {
			return false
		}
		return true
	}
	return *st.SpeedKph > 3
}

func pick(n, old *float64) *float64 {
	if n != nil {
		return n
	}
	return old
}

// odoFactor is the correction to apply to a distance read from the odometer.
func (d *Detector) odoFactor() float64 {
	if d.OdoFactor == nil {
		return 1
	}
	if f := d.OdoFactor(); f > 0 {
		return f
	}
	return 1
}

// distance prefers the odometer; otherwise it sums GPS hops between samples.
func (d *Detector) distance(t *store.Trip) float64 {
	if t.StartOdo != nil && t.EndOdo != nil && *t.EndOdo >= *t.StartOdo {
		return (*t.EndOdo - *t.StartOdo) * d.odoFactor()
	}
	if t.EndTS == nil {
		return 0
	}
	ss, err := d.S.TrackBetween(t.StartTS, *t.EndTS)
	if err != nil {
		return 0
	}
	var m float64
	var pl, po *float64
	for _, s := range ss {
		if s.Lat == nil || s.Lon == nil {
			continue
		}
		if pl != nil {
			m += Haversine(*pl, *po, *s.Lat, *s.Lon)
		}
		pl, po = s.Lat, s.Lon
	}
	return m / 1000
}
