package store

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"
)

// Every reading's row carries about 50 KB of raw fields, and energy_kwh is stored after them, so asking for it alone meant reading all of
// them: one request went through the whole database (2 GB and more), and every other page waited. This index holds the small numbers
// apart from the raw fields. A query that names only these columns is answered from it and never touches the big rows; a test checks that.
const slimIndexDDL = `CREATE INDEX IF NOT EXISTS samples_slim ON samples(ts,odometer_km,soc_pct,lat,lon,speed_kph,ignition,charge_state,plug,
	charge_kw,outside_c,battery12v_v,tire_fl,tire_fr,tire_rl,tire_rr,locked,energy_kwh)`

// addSlimIndex makes the index once. On a large database that reads all of it one last time, before the app starts answering. If it fails
// (a full disk), the app still starts: pages are only slower.
func addSlimIndex(db *sql.DB) {
	var have, readings int
	_ = db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='samples_slim'`).Scan(&have)
	if have > 0 {
		return
	}
	_ = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM samples)`).Scan(&readings)
	if readings > 0 {
		log.Print("database: preparing it so pages load faster. This is done once and can take a few minutes on a large database")
	}
	start := time.Now()
	if _, err := db.Exec(slimIndexDDL); err != nil {
		log.Printf("database: that did not work, so pages stay slower: %v", err)
	} else if readings > 0 {
		log.Printf("database: ready after %s", time.Since(start).Round(time.Second))
	}
}

// SmallBetween is SamplesBetween with only the battery level, speed, ignition, charging power and 12 V battery, read from the small index.
func (s *Store) SmallBetween(from, to int64) ([]*Sample, error) {
	rows, err := s.DB.Query(`SELECT ts,soc_pct,speed_kph,ignition,charge_kw,battery12v_v FROM samples WHERE ts BETWEEN ? AND ? ORDER BY ts`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Sample
	for rows.Next() {
		x := &Sample{Extra: json.RawMessage("{}")}
		var ign sql.NullString
		if err := rows.Scan(&x.TS, &x.SoCPct, &x.SpeedKph, &ign, &x.ChargeKw, &x.Battery12V); err != nil {
			return nil, err
		}
		x.Ignition = ign.String
		out = append(out, x)
	}
	return out, rows.Err()
}
