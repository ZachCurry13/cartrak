package alerts

import (
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

func addTrip(t *testing.T, s *store.Store, start time.Time, hours float64, source string) {
	t.Helper()
	tr := &store.Trip{StartTS: start.Unix(), Category: "personal", CategorySource: source}
	if err := s.CreateTrip(tr); err != nil {
		t.Fatal(err)
	}
	end := start.Add(time.Duration(hours * float64(time.Hour))).Unix()
	tr.EndTS, tr.DistanceKm, tr.Open = &end, 5, false
	if err := s.UpdateTrip(tr); err != nil {
		t.Fatal(err)
	}
}

func TestTripsWaitingForReviewAreMentionedOnceAWeek(t *testing.T) {
	e, r, s := setup(t)
	now := t0
	e.Now = func() time.Time { return now }
	e.Handle(reading(0, nil))
	if len(r.got) != 0 {
		t.Fatalf("nothing waits: %s", r.kinds())
	}
	addTrip(t, s, t0.Add(-48*time.Hour), 0.5, "default")
	e.Handle(reading(1, nil))
	if r.kinds() != "review_reminder" {
		t.Fatalf("one trip waits: %s", r.kinds())
	}
	e.Handle(reading(2, nil))
	if len(r.got) != 1 {
		t.Fatalf("not again the same day: %s", r.kinds())
	}
	now = t0.Add(8 * 24 * time.Hour)
	e.Handle(reading(3, nil))
	if len(r.got) != 2 {
		t.Fatalf("a week later it is mentioned again while the trip still waits: %s", r.kinds())
	}
}

func TestTheNightlyDataCheckSpeaksUpOnlyAboutNewProblems(t *testing.T) {
	e, r, s := setup(t)
	now := t0
	e.Now = func() time.Time { return now }
	addTrip(t, s, t0.Add(-72*time.Hour), 2, "manual")
	addTrip(t, s, t0.Add(-71*time.Hour), 2, "manual") // starts before the first one ended
	e.Handle(reading(0, nil))
	if r.kinds() != "data_check" {
		t.Fatalf("overlapping trips are a new problem: %s", r.kinds())
	}
	now = t0.Add(25 * time.Hour)
	e.Handle(reading(1, nil))
	if len(r.got) != 1 {
		t.Fatalf("the same problem is not announced again: %s", r.kinds())
	}
	addTrip(t, s, t0.Add(-70*time.Hour), 2, "manual")
	now = t0.Add(50 * time.Hour)
	e.Handle(reading(2, nil))
	if len(r.got) != 2 {
		t.Fatalf("a new overlap is: %s", r.kinds())
	}
}
