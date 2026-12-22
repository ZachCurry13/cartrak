package server

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/charging"
	"github.com/ZachCurry13/cartrak/internal/store"
)

func TestThePricedSessionsAreSharedBrieflyAndOnlyAsCopies(t *testing.T) {
	var c sessionsCache
	if _, _, ok := c.get(100); ok {
		t.Fatal("nothing is kept at first")
	}
	c.put([]charging.Session{{Charge: &store.Charge{ID: 1}}, {Charge: &store.Charge{ID: 2}}}, effInfo{Samples: 3})
	got, info, ok := c.get(100)
	if !ok || len(got) != 2 || info.Samples != 3 {
		t.Fatalf("a fresh answer is shared: %v %+v %v", got, info, ok)
	}
	got[0] = got[1] // a caller reorders its copy
	if again, _, _ := c.get(100); again[0].ID != 1 {
		t.Fatalf("the kept answer is not changed by a caller: %+v", again)
	}
	if one, info, ok := c.get(1); !ok || len(one) != 1 || one[0].ID != 1 || info.Samples != 3 {
		t.Fatalf("a shorter list is the newest ones, priced the same: %+v", one)
	}
	if all, _, _ := c.get(0); len(all) != 2 {
		t.Fatalf("0 is every session: %d", len(all))
	}
	c.mu.Lock()
	c.at = time.Now().Add(-2 * sessionsKeep)
	c.mu.Unlock()
	if _, _, ok := c.get(100); ok {
		t.Fatal("an old answer is not shared")
	}
	c.put(nil, effInfo{})
	c.drop()
	if _, _, ok := c.get(100); ok {
		t.Fatal("a dropped answer is not shared")
	}
}
