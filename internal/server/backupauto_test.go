package server

import (
	"testing"
	"time"
)

func TestAWeeklyCopyIsMadeOnlyWhenSwitchedOnKeepsTheNewestFourAndIsNotRepeatedEarly(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	admin := adminClient(t, ts.URL)
	now := time.Now()
	if err := srv.autoBackupRound(now); err != nil || len(srv.autoCopies()) != 0 {
		t.Fatalf("switched off by default: %v, %d copies", err, len(srv.autoCopies()))
	}
	if c, _ := do(t, admin, "POST", ts.URL+"/api/backup/auto", `{"enabled":true}`, xh); c != 200 {
		t.Fatalf("the admin can switch it on: %d", c)
	}
	if err := srv.autoBackupRound(now); err != nil || len(srv.autoCopies()) != 1 {
		t.Fatalf("the first copy: %v, %d copies", err, len(srv.autoCopies()))
	}
	if err := srv.autoBackupRound(now.Add(3 * 24 * time.Hour)); err != nil || len(srv.autoCopies()) != 1 {
		t.Fatalf("under a week later nothing new is made: %v, %d copies", err, len(srv.autoCopies()))
	}
	for w := 1; w <= 5; w++ {
		if err := srv.autoBackupRound(now.Add(time.Duration(w) * 8 * 24 * time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	got := srv.autoCopies()
	if len(got) != autoBackupKeep || got[0].At < now.Add(40*24*time.Hour).Unix()-1 {
		t.Fatalf("the newest four are kept: %+v", got)
	}
	if _, body := do(t, admin, "GET", ts.URL+"/api/backup/info", "", nil); len(body) == 0 {
		t.Fatal("the Backup page lists them")
	}
}
