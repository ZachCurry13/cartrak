package ford

import (
	"regexp"
	"sort"
	"strings"
)

// These helpers let other packages read a flattened reading (State.Extra) by metric name,
// ignoring case and underscores, the same way the parser does.

// Text returns a metric as text ("" when absent).
func Text(f map[string]any, names ...string) string { return strAt(f, names...) }

// LoadNormal says whether the 12 V load status is one the car reports in ordinary use: normal operation, or accessory mode, which
// only means the car is switched on without driving (sitting in it, or just after unplugging).
func LoadNormal(v string) bool {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "", "NORMAL", "NORMAL_OPERATION", "ACCESSORY_MODE":
		return true
	}
	return false
}

// Number returns a metric as a number (nil when absent or not numeric).
func Number(f map[string]any, names ...string) *float64 { return numAt(f, names...) }

// ListItems returns the items of a list metric such as doorStatus, each as its fields in lower case.
func ListItems(f map[string]any, metric string) []map[string]any { return listItems(f, metric) }

// Charge12V is the 12 V battery's percent, or nil when the car gave none that can be believed: some cars always say 0 beside a healthy
// voltage, and while the car charges that battery (13 V or more) the percent says nothing.
func Charge12V(f map[string]any, volts *float64) *float64 {
	c := Number(f, "batteryStateOfCharge")
	if c != nil && volts != nil && (*volts >= 13 || (*c == 0 && *volts >= 11.8)) {
		return nil
	}
	return c
}

// Updated is when Ford last updated one metric (its updateTime), or "". Different metrics
// update at different times: a parked car sends some of them only when it wakes up.
func Updated(f map[string]any, metric string) string { return strAt(f, metric+".updateTime") }

var indicatorKey = regexp.MustCompile(`(?i)(^|\.)indicators\.([^.]+)\.value$`)

// Indicators lists the warning lights that are on, by the name Ford gives them.
func Indicators(f map[string]any) []string {
	var on []string
	for k, v := range f {
		m := indicatorKey.FindStringSubmatch(k)
		if m == nil {
			continue
		}
		if b, ok := v.(bool); (ok && b) || strings.EqualFold(strAny(v), "ON") || strings.EqualFold(strAny(v), "TRUE") {
			on = append(on, m[2])
		}
	}
	sort.Strings(on)
	return on
}

func strAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
