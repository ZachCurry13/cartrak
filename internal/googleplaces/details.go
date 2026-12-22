package googleplaces

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PlaceInfo is what Google knows about whether a place is open: its status, its hours for each day (Monday first) and whether it is open now.
type PlaceInfo struct {
	Name     string   `json:"name"`
	Address  string   `json:"address"`
	Status   string   `json:"status"`            // OPERATIONAL, CLOSED_TEMPORARILY or CLOSED_PERMANENTLY
	Weekday  []string `json:"weekday,omitempty"` // "Monday: 9:00 AM – 5:00 PM", seven of them
	OpenNow  *bool    `json:"openNow,omitempty"`
	Website  string   `json:"website,omitempty"`
	MapsLink string   `json:"mapsLink,omitempty"`
}

// Details finds the place called name near a point and says whether it is open. nil with no error means Google has no such place.
// One billed lookup, made only when the owner asks.
func Details(ctx context.Context, hc *http.Client, base, key, name string, lat, lon float64) (*PlaceInfo, error) {
	name = strings.TrimSpace(name)
	if key == "" || len(name) < 2 || len(name) > 200 {
		return nil, fmt.Errorf("a key and a name are needed")
	}
	if base == "" {
		base = DefaultURL
	}
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	body, _ := json.Marshal(map[string]any{"textQuery": name, "pageSize": 1, "locationBias": map[string]any{"circle": map[string]any{
		"center": map[string]float64{"latitude": lat, "longitude": lon}, "radius": 5000.0}}})
	req, err := http.NewRequestWithContext(ctx, "POST", base, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", key)
	req.Header.Set("X-Goog-FieldMask", "places.displayName,places.formattedAddress,places.businessStatus,places.regularOpeningHours.weekdayDescriptions,places.currentOpeningHours.openNow,places.websiteUri,places.googleMapsUri")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, unreached(err)
	}
	defer resp.Body.Close()
	var out struct {
		Places []struct {
			DisplayName struct {
				Text string `json:"text"`
			} `json:"displayName"`
			FormattedAddress string `json:"formattedAddress"`
			BusinessStatus   string `json:"businessStatus"`
			Regular          struct {
				Weekday []string `json:"weekdayDescriptions"`
			} `json:"regularOpeningHours"`
			Current struct {
				OpenNow *bool `json:"openNow"`
			} `json:"currentOpeningHours"`
			Website string `json:"websiteUri"`
			Maps    string `json:"googleMapsUri"`
		} `json:"places"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out)
	if resp.StatusCode != 200 {
		msg := out.Error.Message
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("Google answered: %s", msg)
	}
	if len(out.Places) == 0 {
		return nil, nil
	}
	p := out.Places[0]
	return &PlaceInfo{Name: p.DisplayName.Text, Address: p.FormattedAddress, Status: p.BusinessStatus, Weekday: p.Regular.Weekday, OpenNow: p.Current.OpenNow, Website: p.Website, MapsLink: p.Maps}, nil
}
