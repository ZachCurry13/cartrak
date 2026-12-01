package store

// The road a trip was driven on, when it was not an ordinary paved one: "snow" (snow or ice on the road) or "rough" (gravel or dirt).
// Kept in a table of its own, so a trip without a tag has no row.
const roadDDL = `CREATE TABLE IF NOT EXISTS road_tags (trip_id INTEGER PRIMARY KEY, tag TEXT NOT NULL)`

// RoadTags are the tags a trip can have.
var RoadTags = []string{"snow", "rough"}

// ValidRoadTag says whether tag is one of RoadTags, or empty (no tag).
func ValidRoadTag(tag string) bool {
	if tag == "" {
		return true
	}
	for _, t := range RoadTags {
		if t == tag {
			return true
		}
	}
	return false
}

// RoadTag is a trip's tag, or "".
func (s *Store) RoadTag(tripID int64) string {
	if _, err := s.DB.Exec(roadDDL); err != nil {
		return ""
	}
	var tag string
	_ = s.DB.QueryRow(`SELECT tag FROM road_tags WHERE trip_id=?`, tripID).Scan(&tag)
	return tag
}

// SetRoadTag tags a trip, or clears the tag with "".
func (s *Store) SetRoadTag(tripID int64, tag string) error {
	if _, err := s.DB.Exec(roadDDL); err != nil {
		return err
	}
	if tag == "" {
		_, err := s.DB.Exec(`DELETE FROM road_tags WHERE trip_id=?`, tripID)
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO road_tags(trip_id,tag) VALUES(?,?) ON CONFLICT(trip_id) DO UPDATE SET tag=excluded.tag`, tripID, tag)
	return err
}

// AllRoadTags is every tagged trip's tag by trip id.
func (s *Store) AllRoadTags() map[int64]string {
	out := map[int64]string{}
	if _, err := s.DB.Exec(roadDDL); err != nil {
		return out
	}
	rows, err := s.DB.Query(`SELECT trip_id,tag FROM road_tags`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var tag string
		if rows.Scan(&id, &tag) == nil {
			out[id] = tag
		}
	}
	return out
}
