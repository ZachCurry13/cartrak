// Package towns reads the list of small towns CarTrak keeps, from GeoNames (geonames.org, CC BY 4.0). A town's name, state, position and
// population hardly change, so the list is downloaded once, kept in the database and refreshed rarely. Only towns in the United States
// are kept: the rest of CarTrak's road-trip tools are for there too.
package towns

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultURL is GeoNames' list of every place with at least 500 people.
const DefaultURL = "https://download.geonames.org/export/dump/cities500.zip"

// Town is one place.
type Town struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	State string  `json:"state"` // the two-letter code, "OH"
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Pop   int     `json:"pop"`
}

// Parse reads GeoNames' tab-separated list (id, name, ascii name, other names, latitude, longitude, feature class, feature code, country,
// other countries, state, ...population in the fifteenth column) and keeps the populated places of the United States.
func Parse(r io.Reader) ([]Town, error) {
	var out []Town
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) < 15 || f[8] != "US" || f[6] != "P" {
			continue
		}
		id, e1 := strconv.ParseInt(f[0], 10, 64)
		lat, e2 := strconv.ParseFloat(f[4], 64)
		lon, e3 := strconv.ParseFloat(f[5], 64)
		pop, e4 := strconv.Atoi(f[14])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || f[1] == "" || f[10] == "" {
			continue
		}
		out = append(out, Town{ID: id, Name: f[1], State: f[10], Lat: lat, Lon: lon, Pop: pop})
	}
	return out, sc.Err()
}

// ParseZip reads the list out of the zip GeoNames serves: one text file in it.
func ParseZip(b []byte) ([]Town, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".txt") || strings.Contains(f.Name, "readme") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return Parse(rc)
	}
	return nil, fmt.Errorf("no list in the download")
}

// Fetch downloads the list.
func Fetch(ctx context.Context, hc *http.Client, url, userAgent string) ([]Town, error) {
	if url == "" {
		url = DefaultURL
	}
	if hc == nil {
		hc = &http.Client{Timeout: 80 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("the town list answered HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	t, err := ParseZip(b)
	if err == nil && len(t) == 0 {
		err = fmt.Errorf("the town list had no towns in it")
	}
	return t, err
}
