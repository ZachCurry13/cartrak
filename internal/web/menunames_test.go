package web

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// "Set it under More, Settings" only helps when More has a row of that name. Pages were renamed and moved over time and the texts that
// point to them were not: this reads every text in the app and the docs and wants the name to be in the full list on the More page.
func TestEveryTextThatPointsIntoMoreNamesARowThatIsThere(t *testing.T) {
	names := map[string]bool{}
	for _, m := range regexp.MustCompile(`item\([^,]+, '([^']+)'`).FindAllStringSubmatch(read(t, "static/js/pages/settings.js"), -1) {
		names[m[1]] = true
	}
	if len(names) < 25 {
		t.Fatalf("only %d rows found on the More page: did its code change?", len(names))
	}
	delete(names, "Data") // it would let "More, Data updates" through, which is a card on Integrations
	said := regexp.MustCompile(`\bMore\*{0,2}(?:,| →| ->| >) \*{0,2}([A-Z][^.,;:)"'*→>]*)`)
	for file, text := range everyText(t) {
		if regexp.MustCompile(`CHANGELOG|HANDOFF|STATUS|ideas`).MatchString(file) { // history, and lists of what was
			continue
		}
		for i, line := range strings.Split(text, "\n") {
			for _, m := range said.FindAllStringSubmatch(line, -1) {
				got, found := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[1]), "-")), false
				for n := range names {
					found = found || strings.HasPrefix(got, n) || strings.HasPrefix(n, got) // "Places to see it", or "About" for "About and updates"
				}
				if !found {
					t.Errorf("%s:%d says More, %s: More has no such row", file, i+1, got)
				}
			}
		}
	}
}

// The app's rule is American spelling. It was put right once and crept back in, on the screen and in the guides.
func TestTheAppAndTheDocsUseAmericanSpelling(t *testing.T) {
	british := regexp.MustCompile(`\b(?:[Uu]n|[Rr]e)?(?:[Cc]olour|[Ff]avour|[Bb]ehaviour|[Hh]onour|[Nn]eighbour|[Cc]entre|[Kk]ilometre|[Ll]itre|[Gg]rey|cancell(?:ed|ing)|[Ll]abell|[Tt]ravell|(?:[Rr]ecogn|[Oo]rgan|[Ss]ummar|[Oo]ptim|[Cc]ustom|[Nn]ormal|[Pp]rior|[Ss]erial)is(?:e|es|ed|ing)\b)\w*`)
	for file, text := range everyText(t) {
		for i, line := range strings.Split(text, "\n") {
			if w := british.FindString(line); w != "" {
				t.Errorf("%s:%d: %q", file, i+1, w)
			}
		}
	}
}

// everyText is what the app and its documents say, by file: the scripts, the Go code (messages and alerts) and the guides.
func everyText(t *testing.T) map[string]string {
	out := map[string]string{}
	_ = fs.WalkDir(Files, "static/js", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out[p] = read(t, p)
		}
		return err
	})
	var files []string
	for _, glob := range []string{"../../*.md", "../../docs/*.md", "../*/*.go"} {
		fs, _ := filepath.Glob(glob)
		files = append(files, fs...)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = string(b)
	}
	return out
}
