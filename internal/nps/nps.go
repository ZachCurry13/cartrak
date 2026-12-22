// Package nps asks the National Park Service (developer.nps.gov, free with a key) about the alerts and closures at a national park.
package nps

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultURL is the NPS data API.
const DefaultURL = "https://developer.nps.gov/api/v1"

// Park is a national park or site.
type Park struct {
	Name string `json:"name"`
	Code string `json:"code"`
	URL  string `json:"url,omitempty"`
}

// Alert is one notice: a closure, a danger, a caution or information.
type Alert struct {
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	URL         string `json:"url,omitempty"`
}

func get(ctx context.Context, hc *http.Client, base, key, path string, q url.Values, into any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(base, "/")+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", key)
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("the National Park Service answered HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(into)
}

// Alerts finds the park called name and its current alerts. A nil park means there is no such national park.
func Alerts(ctx context.Context, hc *http.Client, base, key, name string) (*Park, []Alert, error) {
	name = strings.TrimSpace(name)
	if key == "" || len(name) < 3 || len(name) > 120 {
		return nil, nil, fmt.Errorf("a key and a park name are needed")
	}
	if base == "" {
		base = DefaultURL
	}
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	var parks struct {
		Data []struct{ FullName, ParkCode, URL string } `json:"data"`
	}
	if err := get(ctx, hc, base, key, "/parks", url.Values{"q": {name}, "limit": {"3"}}, &parks); err != nil {
		return nil, nil, err
	}
	if len(parks.Data) == 0 {
		return nil, nil, nil
	}
	p := &Park{Name: parks.Data[0].FullName, Code: parks.Data[0].ParkCode, URL: parks.Data[0].URL}
	var al struct {
		Data []Alert `json:"data"`
	}
	if err := get(ctx, hc, base, key, "/alerts", url.Values{"parkCode": {p.Code}, "limit": {"20"}}, &al); err != nil {
		return p, nil, err
	}
	for i := range al.Data {
		if len(al.Data[i].Description) > 400 {
			al.Data[i].Description = strings.ToValidUTF8(al.Data[i].Description[:400], "") + "…"
		}
	}
	return p, al.Data, nil
}
