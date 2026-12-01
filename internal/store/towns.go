package store

import (
	"math"

	"github.com/ZachCurry13/cartrak/internal/towns"
)

const townDDL = `CREATE TABLE IF NOT EXISTS towns (id INTEGER PRIMARY KEY, name TEXT NOT NULL, state TEXT NOT NULL, lat REAL NOT NULL, lon REAL NOT NULL, pop INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS towns_lat ON towns(lat)`

func (s *Store) townInit() error {
	_, err := s.DB.Exec(townDDL)
	return err
}

// ReplaceTowns keeps this list of towns in place of the one before it.
func (s *Store) ReplaceTowns(list []towns.Town) error {
	if err := s.townInit(); err != nil {
		return err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM towns`); err != nil {
		return err
	}
	st, err := tx.Prepare(`INSERT INTO towns(id,name,state,lat,lon,pop) VALUES(?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer st.Close()
	for _, t := range list {
		if _, err := st.Exec(t.ID, t.Name, t.State, t.Lat, t.Lon, t.Pop); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// TownCount is how many towns are kept.
func (s *Store) TownCount() int {
	if s.townInit() != nil {
		return 0
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM towns`).Scan(&n)
	return n
}

// TownsNear is the towns within radiusKm of a point with a population from minPop to maxPop, the biggest first.
func (s *Store) TownsNear(lat, lon, radiusKm float64, minPop, maxPop, limit int) []towns.Town {
	if s.townInit() != nil {
		return nil
	}
	dLat := radiusKm / 111
	dLon := radiusKm / (111 * math.Max(0.2, math.Cos(lat*math.Pi/180)))
	rows, err := s.DB.Query(`SELECT id,name,state,lat,lon,pop FROM towns WHERE lat BETWEEN ? AND ? AND lon BETWEEN ? AND ? AND pop BETWEEN ? AND ? ORDER BY pop DESC`,
		lat-dLat, lat+dLat, lon-dLon, lon+dLon, minPop, maxPop)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []towns.Town
	for rows.Next() {
		var t towns.Town
		if rows.Scan(&t.ID, &t.Name, &t.State, &t.Lat, &t.Lon, &t.Pop) != nil {
			continue
		}
		if distKm(lat, lon, t.Lat, t.Lon) <= radiusKm {
			out = append(out, t)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

func distKm(lat1, lon1, lat2, lon2 float64) float64 {
	r := math.Pi / 180
	a := math.Sin((lat2-lat1)*r/2)*math.Sin((lat2-lat1)*r/2) + math.Cos(lat1*r)*math.Cos(lat2*r)*math.Sin((lon2-lon1)*r/2)*math.Sin((lon2-lon1)*r/2)
	return 6371 * 2 * math.Asin(math.Sqrt(a))
}
