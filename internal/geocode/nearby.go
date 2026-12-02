package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Nearby finds named places of one kind (a "state park", a "beach", a "lake") inside a box about 80 km wide around a point. The box is
// sent rounded to a tenth of a degree (about 10 km) and never an exact position; what is sent is the kind of place and the box.
func (c *Client) Nearby(ctx context.Context, kind string, lat, lon float64) ([]Match, error) {
	kind = strings.TrimSpace(kind)
	if kind == "" || len(kind) > 40 {
		return nil, fmt.Errorf("say what kind of place")
	}
	clat, clon := math.Round(lat*10)/10, math.Round(lon*10)/10
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.pace(ctx); err != nil {
		return nil, err
	}
	const half = 0.4
	q := url.Values{"format": {"jsonv2"}, "limit": {"12"}, "addressdetails": {"1"}, "accept-language": {"en"}, "q": {queryFor(kind)}, "bounded": {"1"},
		"viewbox": {fmt.Sprintf("%.1f,%.1f,%.1f,%.1f", clon-half, clat+half, clon+half, clat-half)}}
	req, err := http.NewRequestWithContext(ctx, "GET", c.base()+"/search?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("the place lookup answered HTTP %d", resp.StatusCode)
	}
	var raw []struct {
		Lat, Lon    string
		DisplayName string `json:"display_name"`
		Name        string `json:"name"`
		Category    string `json:"category"`
		Type        string `json:"type"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&raw); err != nil {
		return nil, err
	}
	out := []Match{}
	for _, r := range raw {
		la, e1 := strconv.ParseFloat(r.Lat, 64)
		lo, e2 := strconv.ParseFloat(r.Lon, 64)
		name := strings.TrimSpace(r.Name)
		if e1 != nil || e2 != nil || name == "" || !Fits(kind, r.Category, r.Type, name) {
			continue // a place without a name is no place to suggest, nor is one that is not the kind asked for
		}
		d := haversineKm(clat, clon, la, lo)
		out = append(out, Match{Label: r.DisplayName, Name: name, Address: name, Kind: kind, Lat: la, Lon: lo, DistKm: &d})
	}
	return out, nil
}
