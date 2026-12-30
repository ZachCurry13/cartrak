package store

// EnergyTrips returns the finished trips since `from` with just the fields the efficiency insights and the weather need (where
// each started and its time zone included), newest first, without the usual row limit.
func (s *Store) EnergyTrips(from int64) ([]*Trip, error) {
	rows, err := s.DB.Query(`SELECT id,start_ts,end_ts,distance_km,start_soc,end_soc,start_kwh,end_kwh,start_lat,start_lon,tz,distance_src FROM trips
		WHERE open=0 AND end_ts IS NOT NULL AND start_ts>=? ORDER BY start_ts DESC`, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Trip
	for rows.Next() {
		var t Trip
		if err := rows.Scan(&t.ID, &t.StartTS, &t.EndTS, &t.DistanceKm, &t.StartSoC, &t.EndSoC, &t.StartKwh, &t.EndKwh, &t.StartLat, &t.StartLon, &t.TZ, &t.DistanceSrc); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}

// CROSS JOIN makes SQLite go trip by trip and look up each one's readings. Left to choose, it went reading by reading and compared each
// with every trip: two seconds for a year of driving, and longer every month.
const tripTempsSQL = `SELECT t.id,AVG(r.outside_c) FROM trips t CROSS JOIN trends r ON r.ts BETWEEN t.start_ts AND t.end_ts
	WHERE t.open=0 AND t.start_ts>=? AND r.outside_c IS NOT NULL GROUP BY t.id`

// TripTemps is the average outside temperature (Celsius) during each trip since `from`, from the small trends
// table. Trips with no temperature readings are left out.
func (s *Store) TripTemps(from int64) (map[int64]float64, error) {
	rows, err := s.DB.Query(tripTempsSQL, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]float64{}
	for rows.Next() {
		var id int64
		var avg float64
		if err := rows.Scan(&id, &avg); err != nil {
			return nil, err
		}
		out[id] = avg
	}
	return out, rows.Err()
}

// SocReadings is the battery level over time since from, from the small trends table, oldest first.
func (s *Store) SocReadings(from int64) ([][2]float64, error) {
	rows, err := s.DB.Query(`SELECT ts,soc FROM trends WHERE ts>=? AND soc IS NOT NULL ORDER BY ts`, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]float64
	for rows.Next() {
		var ts int64
		var soc float64
		if err := rows.Scan(&ts, &soc); err != nil {
			return nil, err
		}
		out = append(out, [2]float64{float64(ts), soc})
	}
	return out, rows.Err()
}
