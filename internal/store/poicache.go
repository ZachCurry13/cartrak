package store

import "time"

// Places of one kind found near a map cell (a "zoo" near 45.2,-93.0), kept so the place service is not asked about the same corner of the
// map again for months. A cell with nothing found is kept too: the answer is "none here", and that is just as worth remembering.
const poiDDL = `CREATE TABLE IF NOT EXISTS poi_cache (cell TEXT NOT NULL, kind TEXT NOT NULL, ts INTEGER NOT NULL, body TEXT NOT NULL, PRIMARY KEY (cell, kind))`

// PoiKeep is how long an answer is trusted before the place service is asked again.
const PoiKeep = 180 * 24 * time.Hour

// GetPOI is the kept answer for a cell and kind, when there is one that is not older than PoiKeep.
func (s *Store) GetPOI(cell, kind string, now time.Time) (string, bool) {
	if _, err := s.DB.Exec(poiDDL); err != nil {
		return "", false
	}
	var body string
	var ts int64
	if s.DB.QueryRow(`SELECT body,ts FROM poi_cache WHERE cell=? AND kind=?`, cell, kind).Scan(&body, &ts) != nil {
		return "", false
	}
	return body, now.Sub(time.Unix(ts, 0)) < PoiKeep
}

// PutPOI keeps an answer.
func (s *Store) PutPOI(cell, kind, body string, now time.Time) error {
	if _, err := s.DB.Exec(poiDDL); err != nil {
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO poi_cache(cell,kind,ts,body) VALUES(?,?,?,?) ON CONFLICT(cell,kind) DO UPDATE SET ts=excluded.ts, body=excluded.body`, cell, kind, now.Unix(), body)
	return err
}

// PoiCount is how many answers are kept, and when the oldest was made (zero when there are none).
func (s *Store) PoiCount() (int, time.Time) {
	if _, err := s.DB.Exec(poiDDL); err != nil {
		return 0, time.Time{}
	}
	var n int
	var oldest *int64
	_ = s.DB.QueryRow(`SELECT COUNT(*), MIN(ts) FROM poi_cache`).Scan(&n, &oldest)
	if oldest == nil {
		return n, time.Time{}
	}
	return n, time.Unix(*oldest, 0)
}
