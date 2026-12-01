package server

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ZachCurry13/cartrak/internal/web"
)

// Every alert opens a page that exists: a tap on a notification must never land on a blank screen. The link's first part is a route in
// js/routes.js ("#/trip/12" is the trip page, "#/remote/connector" is Remote access at its update card).
func TestEveryAlertLinkOpensARealPage(t *testing.T) {
	routes, err := fs.ReadFile(web.Files, "static/js/routes.js")
	if err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(`URL: *"#/([a-zA-Z]*)`)
	seen := 0
	filepath.Walk("..", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, _ := os.ReadFile(path)
		for _, m := range link.FindAllStringSubmatch(string(b), -1) {
			seen++
			route := m[1]
			if route != "" && !strings.Contains(string(routes), "\n  "+route+":") && !strings.Contains(string(routes), "\n  '"+route+"':") {
				t.Errorf("%s: an alert opens #/%s, which is not a page", path, route)
			}
		}
		return nil
	})
	if seen < 30 {
		t.Fatalf("only %d alert links were looked at", seen)
	}
}
