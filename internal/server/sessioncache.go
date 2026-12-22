package server

import (
	"sync"
	"time"

	"github.com/ZachCurry13/cartrak/internal/charging"
)

// Home asks a dozen things at once, and half of them (the savings, the day, the charge summary, the records) each read and price every
// charging session. The database answers one question at a time, so those repeats queue behind each other and the page waits for all of
// them. The priced sessions are kept for a few seconds and shared, and thrown away when a charge, a place or a setting is saved.
const sessionsKeep = 20 * time.Second

type sessionsCache struct {
	mu   sync.Mutex
	at   time.Time // zero: nothing is kept
	ss   []charging.Session
	info effInfo
}

// newest is the first limit sessions of a list that is newest first; 0 is all of them.
func newest(ss []charging.Session, limit int) []charging.Session {
	if limit > 0 && len(ss) > limit {
		return ss[:limit]
	}
	return ss
}

func (c *sessionsCache) get(limit int) ([]charging.Session, effInfo, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.at.IsZero() || time.Since(c.at) > sessionsKeep {
		return nil, effInfo{}, false
	}
	return append([]charging.Session(nil), newest(c.ss, limit)...), c.info, true // a copy: a caller may reorder it
}

func (c *sessionsCache) put(ss []charging.Session, info effInfo) {
	c.mu.Lock()
	c.at, c.ss, c.info = time.Now(), append([]charging.Session(nil), ss...), info
	c.mu.Unlock()
}

func (c *sessionsCache) drop() {
	c.mu.Lock()
	c.at, c.ss = time.Time{}, nil
	c.mu.Unlock()
}
