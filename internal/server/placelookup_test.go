package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/settings"
)

// lookupServers starts CarTrak with a stand-in for Google (refusing with a reason while down is true, else knowing "Acme Widgets") and one
// for OpenStreetMap (which knows "Acme Widgets" and "Somewhere", and nothing under a name with a comma, like the real one).
func lookupServers(t *testing.T) (ask func(method, path, body string) (int, string), srv *Server, down *bool, googleAsked *int) {
	down, googleAsked = new(bool), new(int)
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*googleAsked++
		var in struct{ TextQuery string }
		json.NewDecoder(r.Body).Decode(&in)
		switch {
		case *down:
			w.WriteHeader(403)
			w.Write([]byte(`{"error":{"message":"API key expired. Please renew the API key."}}`))
		case strings.HasPrefix(in.TextQuery, "Acme"):
			w.Write([]byte(`{"places":[{"displayName":{"text":"Acme Widgets"},"formattedAddress":"1 Main St, Townsville, MN","location":{"latitude":44.95,"longitude":-93.25}}]}`))
		default:
			w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(google.Close)
	osm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("q"); q == "Acme Widgets" || q == "Somewhere" {
			w.Write([]byte(`[{"lat":"44.9","lon":"-93.2","display_name":"` + q + `, Townsville","name":"` + q + `"}]`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	t.Cleanup(osm.Close)
	ts, srv := healthServer(t, fakeProv{}, false, false)
	srv.GeoGap = time.Millisecond
	srv.PlacesURL = google.URL
	srv.Cfg.Set(settings.GeocodeURLKey, osm.URL)
	admin := adminClient(t, ts.URL)
	return func(method, path, body string) (int, string) { return do(t, admin, method, ts.URL+path, body, xh) }, srv, down, googleAsked
}

func TestWhenGoogleStopsWorkingTheSearchSaysSoAndMoreShowsIt(t *testing.T) {
	ask, srv, down, _ := lookupServers(t)
	srv.Cfg.Set(settings.GooglePlacesKeyKey, "secret-key")
	find := func(q string) (int, string) {
		return ask("GET", "/api/named-places/search?q="+url.QueryEscape(q), "")
	}
	dot := func() bool {
		_, b := ask("GET", "/api/integrations/attention", "")
		return strings.Contains(b, "Google Places")
	}

	*down = true
	code, body := find("Small Shop")
	if code < 400 || !strings.Contains(body, "Google Places is not working") || !strings.Contains(body, "API key expired") || strings.Contains(body, "secret-key") {
		t.Fatalf("a refused key must not look like 'not found': %d %s", code, body)
	}
	if !dot() {
		t.Fatal("More should show that Google Places stopped working")
	}
	if code, body = find("Somewhere"); code != 200 || !strings.Contains(body, "Townsville") {
		t.Fatalf("the map's own search still answers: %d %s", code, body)
	}
	*down = false
	if code, body = find("Acme Widgets"); code != 200 || !strings.Contains(body, "1 Main St") || dot() {
		t.Fatalf("working again: %d %s, still flagged %v", code, body, dot())
	}
	srv.Cfg.Set(settings.GeocodeEnabledKey, "off")
	if code, body = find("Small Shop"); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Fatalf("nothing found is an empty list, which the page can read: %d %q", code, body)
	}
}

func TestWithoutAGoogleKeyACompanyIsFoundWithoutIncAndNotFoundSaysWhatWouldHelp(t *testing.T) {
	ask, _, _, googleAsked := lookupServers(t)
	if code, body := ask("GET", "/api/named-places/search?q="+url.QueryEscape("Acme Widgets, Inc."), ""); code != 200 || !strings.Contains(body, "Acme Widgets") {
		t.Fatalf("the map does not know the Inc.: %d %s", code, body)
	}
	if code, body := ask("GET", "/api/named-places/search?q=Small+Shop", ""); code != 404 || !strings.Contains(body, "Google Places key") {
		t.Fatalf("not found, with what would help: %d %s", code, body)
	}
	if *googleAsked != 0 {
		t.Fatal("Google was asked without a key")
	}
}

func TestAListDoesNotWaitForAServiceThatFailedOnItsFirstLine(t *testing.T) {
	ask, srv, down, googleAsked := lookupServers(t)
	srv.Cfg.Set(settings.GooglePlacesKeyKey, "secret-key")
	*down = true
	b, _ := json.Marshal(map[string]string{"text": "Small Shop-1111\nAcme Widgets, Inc.-2222\nOther Shop-3333"})
	code, body := ask("POST", "/api/company-list/resolve", string(b))
	var r struct {
		Rows []struct{ Status, Error string }
	}
	if code != 200 || json.Unmarshal([]byte(body), &r) != nil || len(r.Rows) != 3 {
		t.Fatalf("%d %s", code, body)
	}
	if *googleAsked != 1 {
		t.Fatalf("Google failed on the first line and was asked %d times", *googleAsked)
	}
	if !strings.Contains(r.Rows[0].Error, "API key expired") || r.Rows[1].Status != "found" || r.Rows[1].Error != "" || !strings.Contains(r.Rows[2].Error, "API key expired") {
		t.Fatalf("%+v", r.Rows)
	}
}

// The app reads 502 as "CarTrak is restarting" and hides the real reason, so nothing that answers the app may use it (map pictures may).
func TestAFailedServiceIsNeverReportedAsARestart(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	bad := regexp.MustCompile(`(?m)^.*(\b502, "|StatusBadGateway).*$`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "tiles.go" {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, l := range bad.FindAllString(string(b), -1) {
			t.Errorf("%s: use upstreamFailed: %s", f, strings.TrimSpace(l))
		}
	}
}
