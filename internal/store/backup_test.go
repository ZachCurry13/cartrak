package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A backup of one car must not carry anyone's password or sign-in, even in the pages of the file that deleting left free: the copy is
// made once, and secure_delete (not a second rewrite) is what keeps the deleted text out.
func TestACarsBackupCarriesNoPasswordsOrSessionsEvenInFreePages(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const hash, token = "HASH-MARKER-0123456789abcdef", "TOKEN-MARKER-0123456789abcdef"
	if _, err := s.DB.Exec(`INSERT INTO users(name,hash,role) VALUES('someone',?,'admin')`, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO sessions(token,user_id,expires) VALUES(?,1,9999999999)`, token); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, backup := range map[string]func(string, bool) error{"car": s.BackupCar, "single": s.Backup} {
		dest := filepath.Join(dir, name+".db")
		if err := backup(dest, false); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(dest)
		if bytes.Contains(b, []byte(token)) {
			t.Errorf("%s: a sign-in token is in the file", name)
		}
		if name == "car" && bytes.Contains(b, []byte(hash)) {
			t.Errorf("car: a password hash is in the file")
		}
		if name == "single" && !bytes.Contains(b, []byte(hash)) {
			t.Errorf("single: the people are kept in a one-car backup")
		}
	}
}
