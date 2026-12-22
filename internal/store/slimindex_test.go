package store

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// plan is how SQLite would answer a query.
func plan(t *testing.T, s *Store, q string) string {
	t.Helper()
	rows, err := s.DB.Query("EXPLAIN QUERY PLAN " + strings.ReplaceAll(q, "?", "1"))
	if err != nil {
		t.Fatalf("%v: %s", err, q)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a, b, c int
		var d string
		if err := rows.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		out = append(out, d)
	}
	return strings.Join(out, "; ")
}

// A list of readings that does not need the raw fields must never read the big rows: one that did went through the whole database. This
// looks at every query in this package that lists readings by time, so a new one cannot bring that back unseen.
func TestListsOfReadingsNeverReadTheBigRows(t *testing.T) {
	s := openTemp(t)
	files, _ := filepath.Glob("*.go")
	list := regexp.MustCompile("(?s)`(SELECT [^`]*? FROM samples\\s+WHERE ts\\s*(?:BETWEEN|>=|<)[^`]*)`")
	seen := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range list.FindAllStringSubmatch(string(b), -1) {
			if strings.Contains(m[1], "extra") { // asks for the raw fields themselves
				continue
			}
			seen++
			if p := plan(t, s, m[1]); !strings.Contains(p, "COVERING INDEX") {
				t.Errorf("%s: this reads the big rows (add the column to the small index, or read it from trends): %s\n%s", f, p, m[1])
			}
		}
	}
	if seen < 10 {
		t.Fatalf("only %d queries found: does this test still read them right?", seen)
	}
}

func TestTripTemperaturesGoTripByTrip(t *testing.T) {
	s := openTemp(t)
	if p := plan(t, s, tripTempsSQL); strings.Contains(p, "SCAN r") || !strings.Contains(p, "trends_ts") {
		t.Fatalf("every reading is compared with every trip: %s", p)
	}
}
