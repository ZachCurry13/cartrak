package server

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/charging"
)

// logRow is one charge of an uploaded log.
type logRow struct {
	line         int
	at           time.Time
	pct          *float64 // battery on arrival
	rate, price  *float64
	id           int64
	place, issue string
}

// logResult is what an upload would do with one row.
type logResult struct {
	Line      int      `json:"line"`
	TS        int64    `json:"ts"`
	TZ        string   `json:"tz"`
	Place     string   `json:"place"`
	Price     *float64 `json:"price"`
	Old       *float64 `json:"old"`
	Estimated bool     `json:"estimated"` // the price is the rate times the energy
	Status    string   `json:"status"`    // new, replace, same, kept, noprice, nomatch or bad
	Issue     string   `json:"issue,omitempty"`
	id        int64
}

// US zones as people write them. Anything else is read in the default time zone.
var logZones = map[string]string{"ET": "America/New_York", "EST": "America/New_York", "EDT": "America/New_York",
	"CT": "America/Chicago", "CST": "America/Chicago", "CDT": "America/Chicago", "MT": "America/Denver", "MST": "America/Denver",
	"MDT": "America/Denver", "PT": "America/Los_Angeles", "PST": "America/Los_Angeles", "PDT": "America/Los_Angeles",
	"AKST": "America/Anchorage", "AKDT": "America/Anchorage", "HST": "Pacific/Honolulu"}

// logNumber reads "$1,234.50", "9%" or "0.09".
func logNumber(v string) (*float64, bool) {
	v = strings.NewReplacer("$", "", "%", "", ",", "", " ", "").Replace(v)
	if v == "" || v == "-" {
		return nil, true
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return nil, false
	}
	return &n, true
}

// logTime reads a date ("2026-12-26", "12/26/2026" or a spreadsheet's day number) with a time ("9:20 AM", "14:00" or a part of a day).
func logTime(date, clock string, loc *time.Location) (time.Time, bool) {
	var d time.Time
	if n, err := strconv.ParseFloat(date, 64); err == nil && n > 30000 && n < 80000 {
		d = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(n))
	} else {
		ok := false
		for _, f := range []string{"2006-01-02", "1/2/2006", "1/2/06"} {
			if t, err := time.Parse(f, date); err == nil {
				d, ok = t, true
				break
			}
		}
		if !ok {
			return d, false
		}
	}
	mins := -1
	if n, err := strconv.ParseFloat(clock, 64); err == nil && n >= 0 {
		mins = int(math.Round((n - math.Floor(n)) * 24 * 60))
	} else {
		for _, f := range []string{"3:04 PM", "3:04PM", "15:04", "15:04:05"} {
			if t, err := time.Parse(f, strings.ToUpper(clock)); err == nil {
				mins = t.Hour()*60 + t.Minute()
				break
			}
		}
	}
	if mins < 0 {
		return d, false
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, mins, 0, 0, loc), true
}

// parseChargeLog finds the headings and reads the rows under them. Columns are found by name, so their order and any extra ones do not matter.
func parseChargeLog(cells [][]string, def *time.Location) ([]logRow, error) {
	want := []string{"date", "arrival time", "time zone", "charging location", "arrived", "rate", "price paid", "cartrak id"}
	col, first := map[string]int{}, -1
	for i, r := range cells {
		found := map[string]int{}
		for c, v := range r {
			v = strings.ToLower(v)
			for _, name := range want {
				if _, ok := found[name]; !ok && (v == name || strings.HasPrefix(v, name+" (")) {
					found[name] = c
				}
			}
		}
		_, d := found["date"]
		_, t := found["arrival time"]
		_, p := found["price paid"]
		if d && t && p {
			col, first = found, i+1
			break
		}
	}
	if first < 0 {
		return nil, errors.New("no headings found: the sheet needs Date, Arrival time and Price paid ($) columns, as in the template")
	}
	var out []logRow
	for i := first; i < len(cells); i++ {
		get := func(name string) string {
			if c, ok := col[name]; ok && c < len(cells[i]) {
				return cells[i][c]
			}
			return ""
		}
		if get("date") == "" { // blank lines and a totals line
			continue
		}
		row := logRow{line: i + 1, place: get("charging location")}
		loc := def
		if name := logZones[strings.ToUpper(get("time zone"))]; name != "" {
			if l, err := time.LoadLocation(name); err == nil {
				loc = l
			}
		}
		at, okT := logTime(get("date"), get("arrival time"), loc)
		pct, okA := logNumber(get("arrived"))
		rate, okR := logNumber(get("rate"))
		price, okP := logNumber(get("price paid"))
		if pct != nil && *pct <= 1 && !strings.Contains(get("arrived"), "%") { // a spreadsheet stores 9% as 0.09
			v := *pct * 100
			pct = &v
		}
		switch {
		case !okT:
			row.issue = "the date or arrival time could not be read"
		case !okA || !okR || !okP:
			row.issue = "a number could not be read"
		case price != nil && *price > 2000 || rate != nil && *rate > 5:
			row.issue = "the price or rate is too high to be right"
		}
		row.at, row.pct, row.rate, row.price = at, pct, rate, price
		if id, err := strconv.ParseFloat(get("cartrak id"), 64); err == nil && id > 0 && id < 1e15 {
			row.id = int64(id)
		}
		out = append(out, row)
	}
	return out, nil
}

// matchChargeLog finds each row's session: by the template's ID, or by the closest arrival time within two hours and a battery level
// within 8 points. A session is used once.
func matchChargeLog(rows []logRow, ss []charging.Session, replace bool) []logResult {
	used := map[int64]bool{}
	match := make([]*charging.Session, len(rows))
	for i, r := range rows { // IDs first, so that a guess cannot take another row's session
		for j := range ss {
			c := &ss[j]
			// an ID is believed only near the row's own day: another car, or a rebuilt history, numbers differently
			if r.issue == "" && r.id != 0 && c.ID == r.id && logged(*c) && !used[c.ID] && math.Abs(float64(c.StartTS-r.at.Unix())) < 36*3600 {
				match[i], used[c.ID] = c, true
			}
		}
	}
	for i, r := range rows {
		if match[i] != nil || r.issue != "" {
			continue
		}
		best := 2*3600 + 1.0
		for j := range ss {
			c := &ss[j]
			d := math.Abs(float64(c.StartTS - r.at.Unix()))
			if !logged(*c) || used[c.ID] || d >= best || r.pct != nil && c.StartSoC != nil && math.Abs(*c.StartSoC-*r.pct) > 8 {
				continue
			}
			match[i], best = c, d
		}
		if match[i] != nil {
			used[match[i].ID] = true
		}
	}
	out := make([]logResult, len(rows))
	for i, r := range rows {
		x := logResult{Line: r.line, Place: r.place, Price: r.price, TZ: r.at.Location().String()}
		if !r.at.IsZero() {
			x.TS = r.at.Unix()
		}
		c := match[i]
		switch {
		case r.issue != "":
			x.Status, x.Issue = "bad", r.issue
		case c == nil:
			x.Status = "nomatch"
		default:
			x.id, x.TS = c.ID, c.StartTS
			if x.Price == nil && r.rate != nil {
				kwh := c.WallKwh
				if kwh == nil {
					kwh = c.AddedKwh
				}
				if kwh != nil {
					v := math.Round(*r.rate**kwh*100) / 100
					x.Price, x.Estimated = &v, true
				}
			}
			if c.CostActual {
				x.Old = c.Cost
			}
			switch {
			case x.Price == nil:
				x.Status = "noprice"
			case x.Old == nil:
				x.Status = "new"
			case math.Abs(*x.Old-*x.Price) < 0.005:
				x.Status = "same"
			case replace:
				x.Status = "replace"
			default:
				x.Status = "kept"
			}
		}
		out[i] = x
	}
	return out
}
