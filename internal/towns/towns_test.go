package towns

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// line builds one GeoNames row: id, name, ascii, others, lat, lon, class, code, country, cc2, state, a2, a3, a4, population, ...
func line(id, name string, lat, lon, class, country, state, pop string) string {
	return strings.Join([]string{id, name, name, "", lat, lon, class, "PPL", country, "", state, "", "", "", pop, "", "", "America/Chicago", "2020-01-01"}, "\t")
}

func sample() string {
	return strings.Join([]string{
		line("1", "Alexandria", "45.88524", "-95.37755", "P", "US", "MN", "14000"),
		line("2", "Fergus Falls", "46.28302", "-96.07707", "P", "US", "MN", "13500"),
		line("3", "Springfield", "39.8", "-89.6", "P", "US", "IL", "114000"),
		line("4", "Banff", "51.17", "-115.57", "P", "CA", "AB", "7000"),
		line("5", "Mount Rainier", "46.85", "-121.76", "T", "US", "WA", "0"),
		line("6", "Nameless", "45", "-93", "P", "US", "", "800"),
	}, "\n")
}

func TestOnlyPopulatedPlacesInTheUnitedStatesAreKept(t *testing.T) {
	got, err := Parse(strings.NewReader(sample()))
	if err != nil || len(got) != 3 {
		t.Fatalf("%v %+v", err, got)
	}
	if got[0].Name != "Alexandria" || got[0].State != "MN" || got[0].Pop != 14000 || got[0].Lat != 45.88524 {
		t.Fatalf("%+v", got[0])
	}
}

func TestTheListComesOutOfTheZipItIsServedIn(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("cities500.txt")
	f.Write([]byte(sample()))
	zw.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(buf.Bytes()) }))
	defer srv.Close()
	got, err := Fetch(context.Background(), nil, srv.URL, "test")
	if err != nil || len(got) != 3 {
		t.Fatalf("%v %+v", err, got)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 503) }))
	defer bad.Close()
	if _, err := Fetch(context.Background(), nil, bad.URL, "test"); err == nil {
		t.Fatal("a refusal is an error")
	}
}
