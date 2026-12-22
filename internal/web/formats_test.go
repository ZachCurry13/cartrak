package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// A price is written by format.js (money, rate), so every page puts the minus, the thousands and the decimals the same way. In 0.98.1
// a dozen pages had their own, and one showed "-$4" where another showed "−$4.00".
func TestNoPageWritesItsOwnPrice(t *testing.T) {
	own := regexp.MustCompile(`\$\{(?:\w+\.)?(?:cur|currency)\}\$\{`)
	n := 0
	fs.WalkDir(Files, "static/js", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".js") {
			return nil
		}
		n++
		if path == "static/js/format.js" || path == "static/js/lifetimecard.js" { // lifetimecard rounds on purpose: "since new" figures are estimates
			return nil
		}
		if own.MatchString(read(t, path)) {
			t.Errorf("%s writes a price by hand: use money() or rate() from format.js", path)
		}
		return nil
	})
	if n < 100 {
		t.Fatalf("only %d scripts were looked at", n)
	}
}
