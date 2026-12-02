package store

import "time"

// ReportLink is the one link that opens the reports as text, made on demand, expiring and revocable.
type ReportLink struct {
	Token    string `json:"token,omitempty"` // kept so the link can be shown again; only the owner reads it
	Created  int64  `json:"created"`
	Expires  int64  `json:"expires"`
	LastUsed int64  `json:"lastUsed"`
	Opens    int    `json:"opens"`
}

// NewReportLink replaces any earlier link with one for the given token hash.
func (s *Store) NewReportLink(token, hash string, expires int64) error {
	if err := s.bugInit(); err != nil {
		return err
	}
	if _, err := s.DB.Exec(`DELETE FROM report_links`); err != nil {
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO report_links(token_hash,token,created,expires) VALUES(?,?,?,?)`, hash, token, time.Now().Unix(), expires)
	return err
}

// RevokeReportLink forgets the link.
func (s *Store) RevokeReportLink() error {
	if err := s.bugInit(); err != nil {
		return err
	}
	_, err := s.DB.Exec(`DELETE FROM report_links`)
	return err
}

// ReportLinkOK says whether the hash is the current link and it has not expired, and counts the opening.
func (s *Store) ReportLinkOK(hash string, now int64) bool {
	if s.bugInit() != nil {
		return false
	}
	res, err := s.DB.Exec(`UPDATE report_links SET last_used=?, opens=opens+1 WHERE token_hash=? AND (expires=0 OR expires>?)`, now, hash, now)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// CurrentReportLink describes the link now in use, or nil.
func (s *Store) CurrentReportLink() *ReportLink {
	if s.bugInit() != nil {
		return nil
	}
	var l ReportLink
	if err := s.DB.QueryRow(`SELECT token,created,expires,last_used,opens FROM report_links LIMIT 1`).Scan(&l.Token, &l.Created, &l.Expires, &l.LastUsed, &l.Opens); err != nil {
		return nil
	}
	return &l
}

// HasReportLink says whether the hash is this car's current report link, without counting an opening, so the server can find
// which car a link belongs to.
func (s *Store) HasReportLink(hash string) bool {
	if s.bugInit() != nil {
		return false
	}
	var n int
	_ = s.DB.QueryRow(`SELECT count(*) FROM report_links WHERE token_hash=?`, hash).Scan(&n)
	return n > 0
}
