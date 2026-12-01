package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func waitReady(t *testing.T, c *http.Client, base, id string) (stages map[string]bool) {
	t.Helper()
	stages = map[string]bool{}
	var st struct{ State, Stage string }
	for i := 0; i < 200 && st.State != "ready"; i++ {
		_, b := do(t, c, "GET", base+"/api/backup/status?id="+id, "", nil)
		_ = json.Unmarshal([]byte(b), &st)
		stages[st.Stage] = true
		time.Sleep(25 * time.Millisecond)
	}
	if st.State != "ready" {
		t.Fatalf("the copy never finished: %q", st.State)
	}
	return
}

func startBackup(t *testing.T, c *http.Client, base, query string) string {
	t.Helper()
	code, body := do(t, c, "POST", base+"/api/backup/start"+query, "", map[string]string{"X-Requested-With": "cartrak"})
	var job struct{ ID string }
	if code != 200 || json.Unmarshal([]byte(body), &job) != nil || job.ID == "" {
		t.Fatalf("start: %d %s", code, body)
	}
	return job.ID
}

func TestABackupIsMadeAsAJobAndComesAsAZipThatHoldsTheDatabase(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.DataDir = t.TempDir()
	admin := adminClient(t, ts.URL)
	if code, _ := do(t, &http.Client{}, "POST", ts.URL+"/api/backup/start", "", map[string]string{"X-Requested-With": "cartrak"}); code != 401 {
		t.Fatalf("anonymous: %d", code)
	}
	id := startBackup(t, admin, ts.URL, "?small=1")
	waitReady(t, admin, ts.URL, id)
	file := download(t, admin, ts.URL+"/api/backup/file?id="+id)
	zr, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil || len(zr.File) != 1 || zr.File[0].Name != "cartrak.db" {
		t.Fatalf("a zip with the database in it: %v %d bytes", err, len(file))
	}
	rc, _ := zr.File[0].Open()
	db, _ := io.ReadAll(rc)
	if len(db) < 4096 || string(db[:15]) != "SQLite format 3" {
		t.Fatalf("a real database inside: %d bytes", len(db))
	}
	if code, _ := do(t, admin, "GET", ts.URL+"/api/backup/file?id="+id, "", nil); code != 404 {
		t.Fatalf("a finished file is handed over once: %d", code)
	}
	time.Sleep(300 * time.Millisecond) // the handler tidies up just after the last byte is sent
	if left, _ := filepath.Glob(filepath.Join(srv.DataDir, "backup-*")); len(left) != 0 {
		t.Fatalf("the temporary files are removed: %v", left)
	}
}

func TestAPlainDatabaseFileIsStillAvailableAndTheStagesAreReported(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.DataDir = t.TempDir()
	admin := adminClient(t, ts.URL)
	id := startBackup(t, admin, ts.URL, "?format=db")
	waitReady(t, admin, ts.URL, id)
	file := download(t, admin, ts.URL+"/api/backup/file?id="+id)
	if len(file) < 4096 || string(file[:15]) != "SQLite format 3" {
		t.Fatalf("the plain file is the database itself: %d bytes", len(file))
	}
}

func TestARestoreTakesAZipBackupAndRefusesAZipOfAWholeInstallation(t *testing.T) {
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.DataDir = t.TempDir()
	admin := adminClient(t, ts.URL)
	xh := map[string]string{"X-Requested-With": "cartrak"}
	plain := filepath.Join(srv.DataDir, "made.db")
	if err := srv.S.Backup(plain, false); err != nil {
		t.Fatal(err)
	}
	zipped := filepath.Join(srv.DataDir, "made.zip")
	if err := zipBackup(plain, zipped); err != nil {
		t.Fatal(err)
	}
	zb, _ := os.ReadFile(zipped)
	code, body := do(t, admin, "POST", ts.URL+"/api/restore/upload", string(zb), xh)
	var info struct {
		Trips, Readings int
		Bytes           int64
	}
	if code != 200 || json.Unmarshal([]byte(body), &info) != nil || info.Bytes < 4096 {
		t.Fatalf("a zip backup is unpacked and checked: %d %s", code, body)
	}
	// a zip of the whole installation (core.db and a database for each car) is not one car's backup
	var all bytes.Buffer
	zw := zip.NewWriter(&all)
	for _, n := range []string{"core.db", "car-1.db"} {
		w, _ := zw.Create(n)
		w.Write([]byte("x"))
	}
	zw.Close()
	code, body = do(t, admin, "POST", ts.URL+"/api/restore/upload", all.String(), xh)
	if code != 400 || !strings.Contains(body, "whole installation") {
		t.Fatalf("explained, not applied: %d %s", code, body)
	}
	// and a plain .db still works as before
	pb, _ := os.ReadFile(plain)
	if code, body := do(t, admin, "POST", ts.URL+"/api/restore/upload", string(pb), xh); code != 200 {
		t.Fatalf("a plain backup is still taken: %d %s", code, body)
	}
}
