package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/tirecompare"
)

// newTiresDays is how long a set counts as "new": efficiency a little different from before may be the tires.
const newTiresDays = 60

// wheelsDiffer says whether two sets are on different wheels or sizes. A set with none written down is not guessed at.
func wheelsDiffer(a, b string) bool {
	a, b = strings.ToLower(strings.Join(strings.Fields(a), " ")), strings.ToLower(strings.Join(strings.Fields(b), " "))
	return a != "" && b != "" && a != b
}

// tireSetReplacement compares the tires on the car now with the set they replaced, at the same outside temperature and speed (the
// same method as the winter comparison, so the season is not blamed on the tires). GET /api/tire-sets/replacement
func (s *Server) tireSetReplacement(w http.ResponseWriter, r *http.Request) {
	sets, err := s.S.TireSets()
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	now := time.Now().Unix()
	cur := store.TireAt(sets, now)
	var prev *store.TireSet
	if cur != nil {
		for i := range sets {
			if sets[i].FromTS < cur.FromTS && (prev == nil || sets[i].FromTS > prev.FromTS) {
				prev = &sets[i]
			}
		}
	}
	out := map[string]any{"current": cur, "previous": prev}
	if cur == nil || prev == nil {
		ok(w, out)
		return
	}
	trips, err := s.tireTrips(sets)
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	var pair []tirecompare.Trip
	for _, t := range trips {
		if t.SetID == cur.ID || t.SetID == prev.ID {
			t.Winter = t.SetID == cur.ID // here the "winter" side is the new set
			pair = append(pair, t)
		}
	}
	out["result"] = tirecompare.Compare(pair)
	out["sameKind"] = cur.Kind == prev.Kind
	out["wheelsDiffer"] = wheelsDiffer(cur.Wheels, prev.Wheels)
	out["daysOn"] = int((now - cur.FromTS) / 86400)
	ok(w, out)
}
