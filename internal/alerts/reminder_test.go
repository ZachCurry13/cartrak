package alerts

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/ford"
	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestThePlugInReminderComesOnceInTheEveningWhenItIsNeeded(t *testing.T) {
	e, r, _ := setup(t)
	now := t0.Add(8 * time.Hour) // 20:00
	e.Now = func() time.Time { return now }
	e.ReminderTime = func() string { return "21:00" }
	e.ReminderBelow = func() float64 { return 60 }
	e.Loc = func() *time.Location { return time.UTC }
	low := func(s *ford.State) { v := 45.0; s.SoCPct = &v }
	at := func(min int, mod func(*ford.State)) { e.Handle(reading(min, mod)); e.Tick() }

	at(480, low) // 20:00, before the reminder time
	if len(r.got) != 0 {
		t.Fatalf("too early: %s", r.kinds())
	}
	now = t0.Add(9*time.Hour + 5*time.Minute)
	at(545, low)
	if r.kinds() != "plug_reminder" || r.got[0].URL != "#/charging" {
		t.Fatalf("a low parked car that is not plugged in: %s", r.kinds())
	}
	now = now.Add(10 * time.Minute)
	at(555, low)
	if len(r.got) != 1 {
		t.Fatalf("only one a day: %s", r.kinds())
	}
}

func TestThePlugInReminderStaysQuietWhenThereIsNothingToSay(t *testing.T) {
	cases := map[string]func(*ford.State){
		"plenty of charge": func(s *ford.State) { v := 85.0; s.SoCPct = &v },
		"already plugged":  func(s *ford.State) { v := 45.0; s.SoCPct = &v; s.Plug, s.ChargeState = "CONNECTED", "CHARGING" },
		"plug unknown":     func(s *ford.State) { v := 45.0; s.SoCPct = &v; s.Plug = "" },
		"no battery level": func(s *ford.State) { s.SoCPct = nil },
	}
	for name, mod := range cases {
		e, r, _ := setup(t)
		now := t0.Add(9*time.Hour + 5*time.Minute)
		e.Now = func() time.Time { return now }
		e.ReminderTime = func() string { return "21:00" }
		e.ReminderBelow = func() float64 { return 60 }
		e.Handle(reading(545, mod))
		e.Tick()
		if len(r.got) != 0 {
			t.Errorf("%s: %s", name, r.kinds())
		}
	}
	// Off, outside the window, or a reading that is hours old.
	e, r, _ := setup(t)
	now := t0.Add(9*time.Hour + 5*time.Minute)
	e.Now = func() time.Time { return now }
	e.ReminderBelow = func() float64 { return 60 }
	e.ReminderTime = func() string { return "" }
	e.Handle(reading(545, func(s *ford.State) { v := 45.0; s.SoCPct = &v }))
	e.Tick()
	e.ReminderTime = func() string { return "21:00" }
	now = t0.Add(12 * time.Hour) // 00:00, well after the window
	e.Tick()
	now = t0.Add(9*time.Hour + 30*time.Minute)
	e.prev.TS = t0 // a stale reading
	e.Tick()
	if len(r.got) != 0 {
		t.Fatalf("off, late and stale: %s", r.kinds())
	}
}

func TestAChargeThatStopsLowerThanUsualIsFlaggedButAnOwnersLimitIsNot(t *testing.T) {
	stop := func(e *Engine, soc float64) {
		e.Handle(reading(0, func(s *ford.State) { s.Plug, s.ChargeState = "CONNECTED", "CHARGING" }))
		e.Handle(reading(30, func(s *ford.State) { v := soc; s.SoCPct = &v; s.Plug, s.ChargeState = "CONNECTED", "COMPLETE" }))
	}
	e, r, _ := setup(t)
	stop(e, 45)
	if r.kinds() != "charge_interrupted" || !strings.Contains(r.got[0].Body, "45%") {
		t.Fatalf("no earlier sessions to compare with: %s", r.kinds())
	}

	e2, r2, s2 := setup(t)
	for i := 0; i < 3; i++ { // the owner always charges to about 50
		c := &store.Charge{StartTS: int64(1000 + i)}
		if err := s2.CreateCharge(c); err != nil {
			t.Fatal(err)
		}
		end, soc := int64(2000+i), 50.0+float64(i)
		c.EndTS, c.EndSoC, c.Open = &end, &soc, false
		s2.UpdateCharge(c)
	}
	stop(e2, 51)
	if r2.kinds() != "charge_complete" {
		t.Fatalf("stopping where it usually stops is complete: %s", r2.kinds())
	}
	e3, r3, _ := setup(t)
	stop(e3, 85)
	if r3.kinds() != "charge_complete" {
		t.Fatalf("a high stop is complete: %s", r3.kinds())
	}
}

func TestAServiceReminderAlertsOnceWhenDueAndAgainAfterItIsDone(t *testing.T) {
	e, r, s := setup(t)
	every, last := 10000.0, 1000.0
	m := &store.Maintenance{Name: "Tire rotation", EveryKm: &every, LastOdoKm: &last, LastTS: t0.Unix()}
	if err := s.SaveMaintenance(m); err != nil {
		t.Fatal(err)
	}
	at := func(min int, odo float64) { e.Handle(reading(min, func(st *ford.State) { st.OdometerKm = &odo })) }
	at(0, 5000)
	at(5, 10500) // not due yet: due at 11000
	if len(r.got) != 0 {
		t.Fatalf("too early: %s", r.kinds())
	}
	at(10, 11050)
	at(15, 11100)
	if r.kinds() != "maintenance_due" || !strings.Contains(r.got[0].Title, "Tire rotation") {
		t.Fatalf("once, when due: %s", r.kinds())
	}
	od := 11100.0
	s.MarkMaintenanceDone(m.ID, &od)
	at(20, 15000)
	at(25, 21200) // due again at 21100
	if r.kinds() != "maintenance_due,maintenance_due" {
		t.Fatalf("done re-arms it: %s", r.kinds())
	}
}

func TestArrivingAndLeavingANamedPlaceAreAnnouncedOnceWithoutEdgeWobble(t *testing.T) {
	e, r, s := setup(t)
	home := &store.NamedPlace{Name: "Home", Lat: 40, Lon: -75, RadiusM: 150}
	if err := s.SaveNamedPlace(home); err != nil {
		t.Fatal(err)
	}
	at := func(min int, lat float64) {
		e.Handle(reading(min, func(st *ford.State) { la, lo := lat, -75.0; st.Lat, st.Lon = &la, &lo }))
	}
	at(0, 40.0001) // the first reading after a start is the baseline: already home, nothing to say
	if len(r.got) != 0 {
		t.Fatalf("baseline: %s", r.kinds())
	}
	at(5, 40.0020)  // 220 m: beyond 150 m but inside the leaving margin (187 m)? no, 222 m is outside it
	at(10, 40.0016) // 178 m: near the edge but still out
	at(15, 40.0015) // 167 m
	if r.kinds() != "leave_place" || r.got[0].Title != "Left Home" {
		t.Fatalf("left once: %s", r.kinds())
	}
	at(20, 40.0005) // back inside
	at(25, 40.0016) // 178 m: outside the place but inside the margin, so still home
	if r.kinds() != "leave_place,arrive_place" {
		t.Fatalf("arrived, and the wobble at the edge says nothing: %s", r.kinds())
	}
}

func TestTheWeeklySummaryComesOnceOnSundayEveningWithTheWeeksNumbers(t *testing.T) {
	e, r, s := setup(t)
	sunday := time.Date(2026, 10, 18, 19, 0, 0, 0, time.UTC) // a Sunday
	now := sunday.Add(-time.Hour)                            // 18:00? no: 18:00 is the hour, this is 18:00
	e.Now = func() time.Time { return now }
	e.Loc = func() *time.Location { return time.UTC }
	_ = s.SetKV(kvBackupTaken, strconv.FormatInt(sunday.Unix(), 10)) // a recent backup, so only the summary is under test
	mk := func(daysAgo int, km, from, to float64) {
		start := sunday.AddDate(0, 0, -daysAgo)
		tr := &store.Trip{StartTS: start.Unix(), StartKwh: &from}
		if err := s.CreateTrip(tr); err != nil {
			t.Fatal(err)
		}
		end := start.Add(time.Hour).Unix()
		tr.EndTS, tr.EndKwh, tr.DistanceKm, tr.Open = &end, &to, km, false
		s.UpdateTrip(tr)
	}
	mk(1, 100, 80, 60) // 100 km on 20 kWh
	mk(3, 60, 60, 50)  // 60 km on 10 kWh
	mk(20, 500, 80, 10)
	noEnergy := &store.Trip{StartTS: sunday.AddDate(0, 0, -2).Unix()} // 140 km the car gave no energy for: in the distance, not in the efficiency
	if err := s.CreateTrip(noEnergy); err != nil {
		t.Fatal(err)
	}
	noEnd := noEnergy.StartTS + 3600
	noEnergy.EndTS, noEnergy.DistanceKm, noEnergy.Open = &noEnd, 140, false
	s.UpdateTrip(noEnergy)
	charge := func(daysAgo int, soc, toSoc, kwh, toKwh float64) {
		c := &store.Charge{StartTS: sunday.AddDate(0, 0, -daysAgo).Unix(), StartSoC: &soc, StartKwh: &kwh, PeakKw: 9}
		if err := s.CreateCharge(c); err != nil {
			t.Fatal(err)
		}
		end := c.StartTS + 3600
		c.EndTS, c.EndSoC, c.EndKwh, c.Open = &end, &toSoc, &toKwh, false
		s.UpdateCharge(c)
	}
	charge(2, 50, 80, 45, 72)
	charge(4, 95, 95, 85, 86.8) // a cold night: the battery only warmed up, as the Charging page says too
	e.Tick()
	if r.kinds() != "weekly_summary" || !strings.Contains(r.got[0].Body, "186 mi in 3 trips") || !strings.Contains(r.got[0].Body, "1 charge added 27 kWh") || !strings.Contains(r.got[0].Body, "3.3 mi/kWh") {
		t.Fatalf("%s %+v", r.kinds(), r.got)
	}
	now = now.Add(30 * time.Minute)
	e.Tick()
	now = sunday.AddDate(0, 0, -1)
	e.Tick() // a Saturday
	if len(r.got) != 1 {
		t.Fatalf("once a week, and only on Sunday: %s", r.kinds())
	}
}

func TestAJoltOrAnAlarmOnAParkedCarIsAlertedAndLogged(t *testing.T) {
	e, r, s := setup(t)
	e.BumpLevel = func() float64 { return 1.0 }
	at := func(min int, x, y, z float64, alarm string, mod func(*ford.State)) {
		e.Handle(reading(min, func(st *ford.State) {
			st.Extra["telemetry.metrics.acceleration.value.x"] = x
			st.Extra["telemetry.metrics.acceleration.value.y"] = y
			st.Extra["telemetry.metrics.acceleration.value.z"] = z
			if alarm != "" {
				st.Extra["telemetry.metrics.alarmStatus.value"] = alarm
			}
			if mod != nil {
				mod(st)
			}
		}))
	}
	at(0, 0.1, 0.1, 0, "ARMED", nil)     // baseline
	at(2, -0.19, -0.08, 0, "ARMED", nil) // ordinary parked noise
	if len(r.got) != 0 {
		t.Fatalf("noise is not a bump: %s", r.kinds())
	}
	// A bump is a change from the reading before it, so what is below is the size of each jump.
	at(4, 0.4, 0.3, 0.0, "ARMED", nil) // jump of 0.7: logged as a candidate but under the level
	at(6, 1.4, 0.9, 0.3, "ARMED", nil) // jump of 1.2: a bump
	at(8, 2.4, 1.4, 0.3, "ARMED", nil) // another 1.1 right after: logged, one alert only
	if r.kinds() != "bump_parked" {
		t.Fatalf("one bump alert: %s", r.kinds())
	}
	at(30, 2.4, 1.4, 0.3, "TRIGGERED", nil) // no movement, but the alarm
	if r.kinds() != "bump_parked,alarm_sounding" {
		t.Fatalf("an alarm: %s", r.kinds())
	}
	ev, _ := s.RecentParkedEvents(10)
	if len(ev) != 4 { // 0.7 candidate, 1.2, 1.1 (logged, not alerted again), alarm
		t.Fatalf("the log keeps what was seen: %+v", ev)
	}
	st := s.ParkedWatchStats()
	if st.Checked < 5 || st.MaxSeen < 1.1 {
		t.Fatalf("totals: %+v", st)
	}
	// Driving jolts are normal and ignored, and level 0 switches it off.
	n := len(r.got)
	at(50, 5, 5, 5, "", func(s *ford.State) { sp := 60.0; s.SpeedKph = &sp; s.Ignition = "ON" })
	e.BumpLevel = func() float64 { return 0 }
	at(70, 5, 5, 5, "", nil)
	if len(r.got) != n {
		t.Fatalf("nothing while driving or switched off: %s", r.kinds())
	}
}

func TestALowDiskIsAlertedOnceEveryThreeDaysAndOnlyWhenLow(t *testing.T) {
	e, r, _ := setup(t)
	now := t0
	e.Now = func() time.Time { return now }
	const g = 1 << 30
	free, total := uint64(50*g), uint64(100*g)
	e.DiskSpace = func() (uint64, uint64, bool) { return free, total, true }
	e.Tick()
	if len(r.got) != 0 {
		t.Fatalf("plenty of room: %s", r.kinds())
	}
	free = 3 * g
	e.Tick()
	e.Tick()
	if r.kinds() != "low_disk" {
		t.Fatalf("low: once, not on every check: %s", r.kinds())
	}
	now = now.Add(80 * time.Hour)
	e.Tick()
	if r.kinds() != "low_disk,low_disk" {
		t.Fatalf("again after three days: %s", r.kinds())
	}
	e.DiskSpace = func() (uint64, uint64, bool) { return 0, 0, false } // not known on this system
	now = now.Add(100 * time.Hour)
	e.Tick()
	if len(r.got) != 2 {
		t.Fatalf("unknown is quiet: %s", r.kinds())
	}
}

func TestASteadyOffsetOnAParkedCarIsNeverABump(t *testing.T) {
	e, r, _ := setup(t)
	e.BumpLevel = func() float64 { return 1.0 }
	for i := 0; i < 30; i++ { // parked on a slope: a constant reading well above the level, hour after hour
		e.Handle(reading(i*10, func(st *ford.State) {
			st.Extra["telemetry.metrics.acceleration.value.x"] = 1.4
			st.Extra["telemetry.metrics.acceleration.value.y"] = -0.9
			st.Extra["telemetry.metrics.acceleration.value.z"] = 0.0
		}))
	}
	if len(r.got) != 0 {
		t.Fatalf("a steady offset is not a bump: %s", r.kinds())
	}
}

func TestLeavingTheCarUnlockedAlertsButSittingInItChargingDoesNot(t *testing.T) {
	e, r, _ := setup(t)
	unlocked := false
	sit := func(s *ford.State) {
		s.Locked = &unlocked
		s.Ignition = "ON"
		s.Plug = "CONNECTED"
		s.ChargeState = "IN_PROGRESS"
	}
	for i := 0; i < 8; i++ {
		e.Handle(reading(i*5, sit)) // 35 minutes in the car on a fast charger
	}
	if len(r.got) != 0 {
		t.Fatalf("ignition on means someone is in the car: %s", r.kinds())
	}
	left := func(s *ford.State) { s.Locked = &unlocked; s.Ignition = "OFF" }
	for i := 8; i < 13; i++ {
		e.Handle(reading(i*5, left))
	}
	if r.kinds() != "plug_out,unlocked" { // the unplug is its own alert
		t.Fatalf("left unlocked with the ignition off: %s", r.kinds())
	}
}

func TestABumpDoesNotAlertWhenTheOwnerIsWithTheCar(t *testing.T) {
	jolt := func(i int) func(*ford.State) {
		return func(st *ford.State) {
			x := float64(i) * 2 // every reading jumps by 2 m/s² from the one before
			st.Extra["telemetry.metrics.acceleration.value.x"] = x
			st.Extra["telemetry.metrics.acceleration.value.y"] = 0.0
			st.Extra["telemetry.metrics.acceleration.value.z"] = 0.0
			lat, lon := 44.0, -93.0
			st.Lat, st.Lon = &lat, &lon
		}
	}
	run := func(t *testing.T, prep func(e *Engine, s *store.Store), mod func(*ford.State)) string {
		e, r, s := setup(t)
		e.BumpLevel = func() float64 { return 1.0 }
		prep(e, s)
		e.Handle(reading(0, jolt(0)))
		e.Handle(reading(20, func(st *ford.State) { jolt(1)(st); mod(st) }))
		return r.kinds()
	}
	none := func(e *Engine, s *store.Store) {}
	locked := func(st *ford.State) { v := true; st.Locked = &v }
	if got := run(t, none, locked); got != "bump_parked" {
		t.Fatalf("a bump on a locked car with no phone nearby alerts: %q", got)
	}
	if got := run(t, none, func(st *ford.State) { v := false; st.Locked = &v }); got != "" {
		t.Fatalf("an unlocked car is being used: %q", got)
	}
	if got := run(t, none, func(st *ford.State) { locked(st); st.Ignition = "ON" }); got != "" {
		t.Fatalf("ignition on means someone is in it: %q", got)
	}
	near := func(lat, lon float64) func(e *Engine, s *store.Store) {
		return func(e *Engine, s *store.Store) {
			s.DB.Exec(`INSERT INTO track_points(device_id,ts,lat,lon) VALUES(1,?,?,?)`, e.now().Add(-5*time.Minute).Unix(), lat, lon)
		}
	}
	if got := run(t, near(44.0005, -93.0), locked); got != "" {
		t.Fatalf("the owner's phone is 55 m away: %q", got)
	}
	if got := run(t, near(44.05, -93.0), locked); got != "bump_parked" {
		t.Fatalf("a phone 5 km away is not with the car: %q", got)
	}
}

func TestAnOpenDoorOnAParkedCarIsAlertedOnceAfterTenMinutes(t *testing.T) {
	e, r, _ := setup(t)
	open := func(s *ford.State) {
		s.Extra["telemetry.metrics.doorStatus[0].value"] = "CLOSED"
		s.Extra["telemetry.metrics.doorStatus[0].vehicleDoor"] = "UNSPECIFIED_FRONT"
		s.Extra["telemetry.metrics.doorStatus[0].vehicleSide"] = "DRIVER"
		s.Extra["telemetry.metrics.doorStatus[1].value"] = "AJAR"
		s.Extra["telemetry.metrics.doorStatus[1].vehicleDoor"] = "REAR_RIGHT"
	}
	for i := 0; i < 6; i++ {
		e.Handle(reading(i*4, open))
	}
	if r.kinds() != "left_open" || !strings.Contains(r.got[0].Body, "rear right door") {
		t.Fatalf("once, naming the door: %s %v", r.kinds(), r.got)
	}
	closed := func(s *ford.State) { s.Extra["telemetry.metrics.doorStatus[0].value"] = "CLOSED" }
	e.Handle(reading(40, closed))
	for i := 0; i < 6; i++ {
		e.Handle(reading(44+i*4, open))
	}
	if len(r.got) != 2 {
		t.Fatalf("after it was closed it can warn again: %s", r.kinds())
	}
	n := len(r.got)
	for i := 0; i < 8; i++ { // ignition on: someone is in the car
		e.Handle(reading(80+i*4, func(s *ford.State) { open(s); s.Ignition = "ON" }))
	}
	if len(r.got) != n {
		t.Fatalf("nothing while the car is in use: %s", r.kinds())
	}
}

func TestASleepingCarsOldOpenDoorIsToldOnce(t *testing.T) {
	e, r, _ := setup(t)
	old := func(s *ford.State) { // the car went to sleep at 8 pm with the passenger door shown open, and repeats it
		s.Extra["telemetry.metrics.doorStatus[0].value"] = "AJAR"
		s.Extra["telemetry.metrics.doorStatus[0].vehicleDoor"] = "UNSPECIFIED_FRONT"
		s.Extra["telemetry.metrics.doorStatus[0].vehicleSide"] = "PASSENGER"
		s.Extra["telemetry.metrics.doorStatus[0].updateTime"] = "2026-10-21T01:00:00Z"
	}
	for night := 0; night < 6; night++ { // now and then Ford's answer comes without the doors at all
		for i := 0; i < 5; i++ {
			e.Handle(reading(night*60+i*4, old))
		}
		e.Handle(reading(night*60+30, func(*ford.State) {}))
	}
	if r.kinds() != "left_open" {
		t.Fatalf("one alert for one old report: %s", r.kinds())
	}
}

func TestAnUnlockedAlertFromAnOldReportSaysWhen(t *testing.T) {
	e, r, _ := setup(t)
	old := func(s *ford.State) {
		f := false
		s.Locked = &f
		s.Extra["telemetry.metrics.doorLockStatus[0].value"] = "UNLOCKED"
		s.Extra["telemetry.metrics.doorLockStatus[0].vehicleDoor"] = "ALL_DOORS"
		s.Extra["telemetry.metrics.doorLockStatus[0].updateTime"] = t0.Add(-48 * time.Hour).UTC().Format(time.RFC3339)
		s.Extra["telemetry.metrics.speed.updateTime"] = time.Now().UTC().Format(time.RFC3339) // the car itself is reporting; only the lock report is old
	}
	for i := 0; i < 5; i++ {
		e.Handle(reading(i*4, old))
	}
	if r.kinds() != "unlocked" || !strings.Contains(r.got[0].Body, "days ago") {
		t.Fatalf("says the report is old: %s %+v", r.kinds(), r.got)
	}
}

func TestParkingMovesAreNotBumps(t *testing.T) {
	e, r, _ := setup(t)
	e.BumpLevel = func() float64 { return 1.0 }
	at := func(sec int, ign string, speed, x, y float64) {
		e.Handle(reading(0, func(st *ford.State) {
			st.TS = t0.Add(time.Duration(sec) * time.Second)
			st.Ignition = ign
			st.SpeedKph = &speed
			st.Extra["telemetry.metrics.acceleration.value.x"] = x
			st.Extra["telemetry.metrics.acceleration.value.y"] = y
			st.Extra["telemetry.metrics.acceleration.value.z"] = 0.0
		}))
	}
	at(0, "OFF", 0, 0.0, -0.05)   // parked
	at(600, "ON", 17, 0.9, 0.7)   // the drive begins
	at(631, "ON", 8, 1.5, 0.2)    // slowing to park
	at(662, "OFF", 0, 0.0, -0.05) // parked: the first reading after the drive
	at(663, "OFF", 0, 1.8, 0.9)   // the first fresh accelerometer value after the drive: a jump, but only settling
	if len(r.got) != 0 {
		t.Fatalf("parking is not a bump: %s", r.kinds())
	}
	at(1300, "OFF", 0, 0.0, -0.05) // quiet again
	at(1900, "OFF", 0, 1.9, 1.0)   // a real jump, well after parking
	if r.kinds() != "bump_parked" {
		t.Fatalf("a bump after the car has settled still alerts: %s", r.kinds())
	}
}

// A drive that fits between two readings never shows the ignition on, but the odometer moved: the jolt of parking is not a bump.
func TestParkingAfterADriveBetweenTwoReadingsIsNotABump(t *testing.T) {
	e, r, _ := setup(t)
	e.BumpLevel = func() float64 { return 1.0 }
	at := func(sec int, odoKm, x, y float64) {
		e.Handle(reading(0, func(st *ford.State) {
			st.TS = t0.Add(time.Duration(sec) * time.Second)
			st.Ignition = "OFF"
			speed := 0.0
			st.SpeedKph, st.OdometerKm = &speed, &odoKm
			st.Extra["telemetry.metrics.acceleration.value.x"] = x
			st.Extra["telemetry.metrics.acceleration.value.y"] = y
			st.Extra["telemetry.metrics.acceleration.value.z"] = 0.0
		}))
	}
	at(0, 1000, 0.0, -0.05)   // parked
	at(600, 1007, 0.0, -0.05) // seven kilometers further on, never seen moving
	at(601, 1007, 1.8, 0.9)   // the first fresh accelerometer value after that drive
	if len(r.got) != 0 {
		t.Fatalf("parking after an unseen drive is not a bump: %s", r.kinds())
	}
	at(1300, 1007, 0.0, -0.05)
	at(1900, 1007, 1.9, 1.0) // a real jump, well after parking
	if r.kinds() != "bump_parked" {
		t.Fatalf("a bump after the car has settled still alerts: %s", r.kinds())
	}
}

func TestLeavingAPlaceIsAnnouncedFromTheOdometerWhenTheCarRepeatsItsOldPosition(t *testing.T) {
	e, r, s := setup(t)
	if err := s.SaveNamedPlace(&store.NamedPlace{Name: "Charger", Lat: 40, Lon: -75, RadiusM: 150}); err != nil {
		t.Fatal(err)
	}
	at := func(min int, odoKm float64) {
		e.Handle(reading(min, func(st *ford.State) { la, lo := 40.0001, -75.0; st.Lat, st.Lon, st.OdometerKm = &la, &lo, &odoKm }))
	}
	at(0, 1000)  // baseline: at the charger
	at(5, 1000)  // still there
	at(10, 1030) // 30 km later the car still repeats the charger's position
	at(15, 1060)
	if r.kinds() != "leave_place" || r.got[0].Title != "Left Charger" {
		t.Fatalf("left once, without waiting for a new position, and no arrival from the old one: %s", r.kinds())
	}
}

func TestTheSameOldUnlockedReportIsNotAnnouncedAgainAfterARestart(t *testing.T) {
	e, r, s := setup(t)
	old := func(s *ford.State) {
		f := false
		s.Locked = &f
		s.Extra["telemetry.metrics.doorLockStatus[0].value"] = "UNLOCKED"
		s.Extra["telemetry.metrics.doorLockStatus[0].vehicleDoor"] = "ALL_DOORS"
		s.Extra["telemetry.metrics.doorLockStatus[0].updateTime"] = t0.Add(-48 * time.Hour).UTC().Format(time.RFC3339)
		s.Extra["telemetry.metrics.speed.updateTime"] = time.Now().UTC().Format(time.RFC3339) // the car itself is reporting; only the lock report is old
	}
	for i := 0; i < 5; i++ {
		e.Handle(reading(i*4, old))
	}
	if r.kinds() != "unlocked" {
		t.Fatalf("announced once: %s", r.kinds())
	}
	// every update restarts CarTrak: a new engine, the same database, the same sleeping car repeating its old report
	r2 := &rec{}
	e2 := &Engine{S: s, N: r2}
	for i := 0; i < 5; i++ {
		e2.Handle(reading(300+i*4, old))
	}
	if len(r2.got) != 0 {
		t.Fatalf("the same report is not announced again: %s", r2.kinds())
	}
	// a fresh report of an unlocked car, after it was locked in between, is news
	tr := true
	e2.Handle(reading(330, func(s *ford.State) { s.Locked = &tr }))
	for i := 0; i < 5; i++ {
		e2.Handle(reading(340+i*4, old))
	}
	if r2.kinds() != "unlocked" {
		t.Fatalf("locked in between, so the next one is announced: %s", r2.kinds())
	}
}
