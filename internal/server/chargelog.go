package server

import (
	"io"
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/charging"
	"github.com/ZachCurry13/cartrak/internal/places"
	"github.com/ZachCurry13/cartrak/internal/xlsx"
)

const maxLogBytes = 1 << 20

// chargeLogTemplate: GET /api/charges/log.xlsx?from=2026-12-26&to=2026-12-29. The charging sessions of those days, ready for the
// prices to be typed in and the file uploaded again.
func (s *Server) chargeLogTemplate(w http.ResponseWriter, r *http.Request) {
	loc := s.defaultLoc()
	day := func(key string, fallback time.Time) (time.Time, bool) {
		v := r.URL.Query().Get(key)
		if v == "" {
			return fallback, true
		}
		t, err := time.ParseInLocation("2006-01-02", v, loc)
		return t, err == nil
	}
	now := time.Now().In(loc)
	from, ok1 := day("from", now.AddDate(0, 0, -30))
	to, ok2 := day("to", now)
	if !ok1 || !ok2 {
		fail(w, 400, "the dates must look like 2026-12-26")
		return
	}
	ss, err := s.chargeSessions(0)
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="cartrak-charging-log.xlsx"`)
	_ = s.chargeLogBook(ss, from, to.AddDate(0, 0, 1)).Write(w)
}

// logged says whether a session belongs in the log: a finished charge, not a remote start or a warm-up that cost nothing.
func logged(c charging.Session) bool {
	return !c.Open && c.EndTS != nil && !c.Remote && (!c.Warmup || c.CostActual)
}

func (s *Server) chargeLogBook(ss []charging.Session, from, to time.Time) *xlsx.Workbook {
	sheet := &xlsx.Sheet{Name: "Charging log", Widths: []float64{11, 12, 9, 40, 10, 8, 12, 11, 11, 30, 11}}
	sheet.Rows = append(sheet.Rows, []xlsx.Cell{xlsx.S("Type the price paid in the yellow columns, then upload this file in CarTrak. A rate is used only where the price is blank. Keep the CarTrak ID column.")})
	var head []xlsx.Cell
	for i, h := range []string{"Date", "Arrival time", "Time zone", "Charging location", "Arrived (%)", "Left (%)", "Highest rate (kW)", "Rate ($/kWh)", "Price paid ($)", "Notes (not imported)", "CarTrak ID"} {
		c := xlsx.B(h)
		c.Fill = i == 7 || i == 8
		head = append(head, c)
	}
	sheet.Rows = append(sheet.Rows, head)
	named, _ := s.S.ListNamedPlaces()
	chargers := s.knownChargers()
	cities := s.cityNamer()
	defer cities.lookupLater()
	for i := len(ss) - 1; i >= 0; i-- { // ss is newest first; a log reads forwards
		c := ss[i]
		if !logged(c) || c.StartTS < from.Unix() || c.StartTS >= to.Unix() {
			continue
		}
		t := time.Unix(c.StartTS, 0).In(s.defaultLoc())
		if l, err := time.LoadLocation(c.TZ); err == nil && c.TZ != "" {
			t = t.In(l)
		}
		place := c.Place
		if c.Where == "home" {
			place = "Home"
		}
		if place == "" {
			place = places.Name(c.Lat, c.Lon, named)
		}
		if place == "" {
			place = chargerName(chargers, c.Lat, c.Lon)
		}
		if place == "" {
			place = cities.name(c.Lat, c.Lon)
		}
		num := func(v *float64) xlsx.Cell {
			if v == nil {
				return xlsx.S("")
			}
			return xlsx.N(float64(int(*v*10+0.5)) / 10)
		}
		rate, price := xlsx.S(""), xlsx.S("")
		if c.CostActual && c.Cost != nil {
			price = xlsx.N(*c.Cost)
		}
		rate.Fill, price.Fill = true, true
		sheet.Rows = append(sheet.Rows, []xlsx.Cell{xlsx.S(t.Format("2006-01-02")), xlsx.S(t.Format("3:04 PM")), xlsx.S(t.Format("MST")), xlsx.S(place),
			num(c.StartSoC), num(c.EndSoC), num(&c.PeakKw), rate, price, xlsx.S(""), xlsx.N(float64(c.ID))})
	}
	return &xlsx.Workbook{Sheets: []*xlsx.Sheet{sheet}}
}

// chargeLogUpload: POST /api/charges/log with the .xlsx file as the body. It only shows what would change; ?apply=1 saves the prices,
// and ?replace=1 also changes a price that was entered before.
func (s *Server) chargeLogUpload(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLogBytes))
	if err != nil {
		fail(w, 400, "that file is too large, or the upload did not finish")
		return
	}
	cells, err := xlsx.Read(data)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	rows, err := parseChargeLog(cells, s.defaultLoc())
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	ss, err := s.chargeSessions(0)
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	replace := r.URL.Query().Get("replace") == "1"
	out := matchChargeLog(rows, ss, replace)
	applied := 0
	if r.URL.Query().Get("apply") == "1" {
		for _, x := range out {
			if x.Status != "new" && x.Status != "replace" {
				continue
			}
			if !saved(w, s.S.SetChargeCost(x.id, x.Price)) {
				return
			}
			applied++
		}
	}
	ok(w, map[string]any{"rows": out, "applied": applied, "currency": s.currency()})
}
