package server

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

const maxRestoreBytes = 200 << 30

// restoreInfo says what is waiting to be restored: an uploaded backup, and any .db files copied into the
// restore folder by hand (for backups too big to upload).
func (s *Server) restoreInfo(w http.ResponseWriter, r *http.Request) {
	dir := s.restoreDir()
	out := map[string]any{"folder": "restore", "files": []string{}}
	if info, err := store.InspectBackup(filepath.Join(dir, store.PendingName)); err == nil {
		out["pending"] = info
	}
	if entries, err := os.ReadDir(dir); err == nil {
		var names []string
		for _, e := range entries {
			if n := e.Name(); !e.IsDir() && (strings.HasSuffix(n, ".db") || strings.HasSuffix(n, ".zip")) && n != store.PendingName {
				names = append(names, n)
			}
		}
		if names != nil {
			out["files"] = names
		}
	}
	ok(w, out)
}

// restoreUpload receives a backup (the file as the request body), checks it, and keeps it waiting. Nothing is
// replaced yet. Admin only.
func (s *Server) restoreUpload(w http.ResponseWriter, r *http.Request) {
	dir := s.restoreDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(w, 500, "could not create the restore folder")
		return
	}
	tmp := filepath.Join(dir, "upload.tmp")
	f, err := os.Create(tmp)
	if err != nil {
		fail(w, 500, "could not save the upload")
		return
	}
	n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, maxRestoreBytes))
	f.Close()
	if err != nil || n == 0 {
		os.Remove(tmp)
		fail(w, 400, "the upload did not finish")
		return
	}
	s.stagePending(w, tmp)
}

// restoreUseFile checks a .db file the owner copied into the restore folder. Admin only.
func (s *Server) restoreUseFile(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	dir := s.restoreDir()
	if decode(r, &in) != nil || in.Name == "" || in.Name != filepath.Base(in.Name) || !(strings.HasSuffix(in.Name, ".db") || strings.HasSuffix(in.Name, ".zip")) || in.Name == store.PendingName {
		fail(w, 400, "choose a .db or .zip file from the restore folder")
		return
	}
	src := filepath.Join(dir, in.Name)
	tmp := filepath.Join(dir, "upload.tmp")
	if err := os.Rename(src, tmp); err != nil {
		fail(w, 404, "that file is not in the restore folder")
		return
	}
	s.stagePending(w, tmp)
}

func (s *Server) stagePending(w http.ResponseWriter, tmp string) {
	dir := filepath.Dir(tmp)
	if isZip(tmp) { // a zip backup: the database is taken out of it first
		unpacked := filepath.Join(dir, "unzip.tmp")
		err := unzipBackup(tmp, unpacked)
		os.Remove(tmp)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		tmp = unpacked
	}
	info, err := store.InspectBackup(tmp)
	if err != nil {
		os.Remove(tmp)
		fail(w, 400, err.Error())
		return
	}
	_ = os.Remove(filepath.Join(dir, store.ApplyFlag))
	if err := os.Rename(tmp, filepath.Join(dir, store.PendingName)); err != nil {
		fail(w, 500, "could not keep the backup")
		return
	}
	ok(w, info)
}

// restoreDiscard throws away the waiting backup. Admin only.
func (s *Server) restoreDiscard(w http.ResponseWriter, r *http.Request) {
	dir := s.restoreDir()
	_ = os.Remove(filepath.Join(dir, store.ApplyFlag))
	_ = os.Remove(filepath.Join(dir, store.PendingName))
	ok(w, "discarded")
}

// restoreApply confirms the restore and stops CarTrak. On the next start the backup is swapped in and the
// current data is kept beside it. It needs the owner to type RESTORE. Admin only.
func (s *Server) restoreApply(w http.ResponseWriter, r *http.Request) {
	if s.CarID != 0 && !siteAdmin(r) { // applying stops CarTrak for every car, so it is not for the owner of one of them
		fail(w, 403, "applying a restore stops CarTrak for everyone; ask an administrator of the whole installation to apply it")
		return
	}
	var in struct {
		Confirm string `json:"confirm"`
	}
	if decode(r, &in) != nil || in.Confirm != "RESTORE" {
		fail(w, 400, "type RESTORE to confirm")
		return
	}
	dir := s.restoreDir()
	if _, err := store.InspectBackup(filepath.Join(dir, store.PendingName)); err != nil {
		fail(w, 400, "there is no valid backup waiting: "+err.Error())
		return
	}
	if err := s.S.Checkpoint(); err != nil {
		fail(w, 500, "could not prepare the current data to be kept safe")
		return
	}
	if err := os.WriteFile(filepath.Join(dir, store.ApplyFlag), []byte("1"), 0o644); err != nil {
		fail(w, 500, "could not confirm the restore")
		return
	}
	ok(w, map[string]any{"restarting": true})
	if s.Exit != nil {
		go func() { time.Sleep(700 * time.Millisecond); s.Exit() }()
	}
}

// restoreDir is where this car's backup waits: the restore folder of the data folder for the first car, and a folder in
// the car's own folder for the others, so a backup can only replace the car it was uploaded for.
func (s *Server) restoreDir() string {
	if s.CarID <= 1 {
		return store.RestoreDir(s.DataDir)
	}
	return filepath.Join(s.DataDir, "cars", strconv.FormatInt(s.CarID, 10), "restore")
}
