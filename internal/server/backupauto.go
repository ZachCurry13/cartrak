package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/diskfree"
)

const (
	autoBackupKey   = "auto_backups" // "on" or empty: off until an admin switches it on
	autoBackupEvery = 7 * 24 * time.Hour
	autoBackupKeep  = 4
	autoBackupStamp = "20060102-150405"
)

func (s *Server) autoBackupOn() bool { return s.core().GetKV(autoBackupKey) == "on" }

// autoBackupDir is beside this car's database. It is on the same disk, so it guards against a bad update or a damaged file, not
// against losing the disk: downloading a backup now and then is still needed for that.
func (s *Server) autoBackupDir() string { return filepath.Join(filepath.Dir(s.S.Path), "backups") }

type autoCopy struct {
	Name  string `json:"name"`
	At    int64  `json:"at"`
	Bytes int64  `json:"bytes"`
}

// autoCopies lists the kept copies, newest first.
func (s *Server) autoCopies() []autoCopy {
	out := []autoCopy{}
	files, _ := filepath.Glob(filepath.Join(s.autoBackupDir(), "cartrak-*.zip"))
	for _, f := range files {
		name := filepath.Base(f)
		t, err := time.Parse(autoBackupStamp, strings.TrimSuffix(strings.TrimPrefix(name, "cartrak-"), ".zip"))
		st, e := os.Stat(f)
		if err != nil || e != nil {
			continue
		}
		out = append(out, autoCopy{name, t.Unix(), st.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At > out[j].At })
	return out
}

// autoBackupRound makes a copy when switched on and the newest is over a week old, then keeps the newest few. It refuses when the
// disk is too full (the same rule as a download) and never removes a copy unless a newer one was made.
func (s *Server) autoBackupRound(now time.Time) error {
	if !s.autoBackupOn() {
		return nil
	}
	have := s.autoCopies()
	if len(have) > 0 && now.Sub(time.Unix(have[0].At, 0)) < autoBackupEvery {
		return nil
	}
	dir := s.autoBackupDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if free, _, known := diskfree.Space(dir); known && s.S.DBSize() > 0 && free < uint64(float64(s.S.DBSize())*2.6) {
		s.S.LogDecision("auto_backup", "weekly copy skipped: not enough free disk space")
		return fmt.Errorf("not enough free disk space")
	}
	tmp := filepath.Join(dir, fmt.Sprintf("making-%d.tmp", now.UnixNano()))
	defer os.Remove(tmp)
	backup := s.S.Backup
	if s.Core != nil {
		backup = s.S.BackupCar
	}
	if err := backup(tmp, false); err != nil {
		s.S.LogDecision("auto_backup", "weekly copy failed: "+err.Error())
		return err
	}
	final := filepath.Join(dir, "cartrak-"+now.UTC().Format(autoBackupStamp)+".zip")
	if err := zipBackup(tmp, tmp+".zip"); err != nil {
		_ = os.Remove(tmp + ".zip")
		s.S.LogDecision("auto_backup", "weekly copy failed: "+err.Error())
		return err
	}
	if err := os.Rename(tmp+".zip", final); err != nil {
		_ = os.Remove(tmp + ".zip")
		return err
	}
	_ = os.Chmod(final, 0o600) // it holds the Ford sign-in
	for _, old := range s.autoCopies()[min(autoBackupKeep, len(s.autoCopies())):] {
		_ = os.Remove(filepath.Join(dir, old.Name))
	}
	s.S.LogDecision("auto_backup", "weekly copy made")
	return nil
}

// BackupLoop checks once an hour whether a weekly copy is due.
func (s *Server) BackupLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
		_ = s.autoBackupRound(time.Now())
	}
}

// setAutoBackup: POST /api/backup/auto {"enabled": bool}. Admin only.
func (s *Server) setAutoBackup(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Enabled bool `json:"enabled"`
	}
	if decode(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	v := ""
	if b.Enabled {
		v = "on"
	}
	if saved(w, s.core().SetKV(autoBackupKey, v)) {
		ok(w, map[string]bool{"enabled": b.Enabled})
	}
}
