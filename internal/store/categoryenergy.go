package store

// CategoryEnergy is one finished trip's category, distance and the battery energy it used (kWh), for the cost by trip type.
// Trips with no energy readings are left out.
type CategoryEnergy struct {
	Category string
	Km, Kwh  float64
}

// CategoryEnergy returns the finished trips since `from` that have a start and an end energy reading and used some.
func (s *Store) CategoryEnergy(from int64) ([]CategoryEnergy, error) {
	rows, err := s.DB.Query(`SELECT category,distance_km,start_kwh-end_kwh FROM trips
		WHERE open=0 AND end_ts IS NOT NULL AND start_ts>=? AND distance_km>0 AND start_kwh IS NOT NULL AND end_kwh IS NOT NULL
		AND start_kwh>end_kwh`, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CategoryEnergy
	for rows.Next() {
		var c CategoryEnergy
		if err := rows.Scan(&c.Category, &c.Km, &c.Kwh); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
