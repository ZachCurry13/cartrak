package web

import (
	"io/fs"
	"strings"
	"testing"
)

// A page script starts with its imports or a comment. In 0.91.0 a statement pasted onto the first line made the trip page fail when it
// loaded, and the syntax check could not see it. This catches that kind of slip.
func TestEveryPageScriptStartsWithItsImportsOrAComment(t *testing.T) {
	okStarts := []string{"import ", "import{", "//", "/*", "export ", "'use strict'", "\"use strict\"", "const ", "let ", "function ", "async function ", "(function", "(async"}
	n := 0
	fs.WalkDir(Files, "static/js", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".js") {
			return nil
		}
		n++
		src := read(t, path)
		first := strings.TrimSpace(strings.SplitN(src, "\n", 2)[0])
		start := false
		for _, p := range okStarts {
			start = start || strings.HasPrefix(first, p)
		}
		if first != "" && !start {
			t.Errorf("%s starts with %q: a script starts with its imports or a comment", path, first[:min(len(first), 70)])
		}
		if strings.Contains(first, "}import ") {
			t.Errorf("%s has code run into its first import line", path)
		}
		return nil
	})
	if n < 100 {
		t.Fatalf("only %d scripts were looked at", n)
	}
}
