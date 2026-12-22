package fleet

import (
	"os"
	"path/filepath"
	"testing"
)

func TestACopyLeftBehindIsRemovedAtTheStartAndNothingElse(t *testing.T) {
	dir := t.TempDir()
	gone := []string{"backup-1.tmp", "backup-1.tmp.zip", "site-core-1.tmp", "backups/making-1.tmp", "cars/2/backups/making-1.tmp.zip"}
	stay := []string{"cartrak.db", "cartrak.db.before-restore-1", "backups/cartrak-20261201-010203.zip", "restore/backup-1.db", "backup-mine.db"}
	for _, f := range append(append([]string{}, gone...), stay...) {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	removeLeftovers(dir)
	for _, f := range gone {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s was left on the disk", f)
		}
	}
	for _, f := range stay {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s must stay: %v", f, err)
		}
	}
}
