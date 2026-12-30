package store

import (
	"fmt"
	"log"
)

// fillLateEnergy corrects the battery level and energy at the start of the trips that were noticed late. Their miles were counted from
// the reading before the one that first showed the car driving, but their energy from that one, so what the first miles used was missing
// and their miles per kWh looked too good. It runs once for each database; distances and times stay as they are.
func (s *Store) fillLateEnergy() {
	const flag = "trip_late_energy_v1"
	if s.GetKV(flag) != "" {
		return
	}
	n, err := s.FillLateEnergy()
	if err != nil {
		log.Printf("database: the energy of trips that were noticed late was not corrected: %v", err)
		return
	}
	if n > 0 {
		s.LogDecision("trip_energy", fmt.Sprintf("noticed late, now with the battery level of the reading their miles are counted from: %d trips", n))
	}
	_ = s.SetKV(flag, "1")
}

// FillLateEnergy is that correction without the once-only flag. It returns how many trips it changed.
func (s *Store) FillLateEnergy() (int, error) {
	rows, err := s.DB.Query(`SELECT id,start_ts,start_odo,start_soc,start_kwh,distance_src FROM trips WHERE open=0 AND start_odo IS NOT NULL
		AND (start_soc IS NOT NULL OR start_kwh IS NOT NULL)`)
	if err != nil {
		return 0, err
	}
	var ts []Trip
	for rows.Next() {
		var t Trip
		if err := rows.Scan(&t.ID, &t.StartTS, &t.StartOdo, &t.StartSoC, &t.StartKwh, &t.DistanceSrc); err != nil {
			rows.Close()
			return 0, err
		}
		ts = append(ts, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n := 0
	for _, t := range ts {
		var seenTS, beforeTS int64
		var seenOdo, beforeOdo float64
		var soc, kwh *float64
		// Both are answered from the small index (see slimindex.go).
		if tx.QueryRow(`SELECT ts,odometer_km FROM samples WHERE ts>=? AND odometer_km IS NOT NULL ORDER BY ts LIMIT 1`, t.StartTS).Scan(&seenTS, &seenOdo) != nil ||
			tx.QueryRow(`SELECT ts,odometer_km,soc_pct,energy_kwh FROM samples WHERE ts<? AND odometer_km IS NOT NULL ORDER BY ts DESC LIMIT 1`, t.StartTS).Scan(&beforeTS, &beforeOdo, &soc, &kwh) != nil {
			continue
		}
		counted := *t.StartOdo <= beforeOdo+0.5 || t.DistanceSrc != "" // a distance the owner corrected holds the first miles too
		if seenOdo-beforeOdo < 0.5 || seenTS-beforeTS > 3600 || !counted {
			continue
		}
		if !fuller(soc, t.StartSoC) && !fuller(kwh, t.StartKwh) {
			continue
		}
		if fuller(soc, t.StartSoC) {
			t.StartSoC = soc
		}
		if fuller(kwh, t.StartKwh) {
			t.StartKwh = kwh
		}
		if _, err := tx.Exec(`UPDATE trips SET start_soc=?,start_kwh=? WHERE id=?`, t.StartSoC, t.StartKwh, t.ID); err != nil {
			return 0, err
		}
		n++
	}
	return n, tx.Commit()
}

func fuller(a, b *float64) bool { return a != nil && b != nil && *a > *b }
