package server

import (
	"bytes"
	"testing"
	"time"

	"github.com/ZachCurry13/cartrak/internal/charging"
	"github.com/ZachCurry13/cartrak/internal/store"
	"github.com/ZachCurry13/cartrak/internal/xlsx"
)

func TestAChargingLogIsReadBackAndMatched(t *testing.T) {
	at := time.Date(2026, 3, 7, 15, 30, 0, 0, time.UTC)
	session := func(id int64, start time.Time, soc float64) charging.Session {
		end, kwh := start.Unix()+1800, 40.0
		return charging.Session{Charge: &store.Charge{ID: id, StartTS: start.Unix(), EndTS: &end, StartSoC: &soc}, AddedKwh: &kwh}
	}
	ss := []charging.Session{session(2, at.Add(3*time.Hour), 30), session(1, at, 10)}
	// A hand-made sheet: day numbers, parts of a day, percentages as fractions, a zone, a totals line, extra columns.
	rows := [][]xlsx.Cell{{xlsx.S("A title")}}
	text := func(v ...string) (r []xlsx.Cell) {
		for _, s := range v {
			r = append(r, xlsx.S(s))
		}
		return r
	}
	rows = append(rows, text("Date", "Day", "Arrival time", "Time zone", "Arrived (%)", "Rate ($/kWh)", "Price paid ($)"),
		text("46088", "Sat", "0.40625", "CT", "0.11", "", "$24.50"), // 9:45 AM Central is 15:45 UTC
		text("3/7/2026", "Sat", "1:40 PM", "ET", "30%", "0.5", ""),
		text("2026-03-09", "Mon", "08:00", "CT", "50", "", "5"),
		text("", "", "", "", "", "", "29.50"))
	var b bytes.Buffer
	if err := (&xlsx.Workbook{Sheets: []*xlsx.Sheet{{Name: "x", Rows: rows}}}).Write(&b); err != nil {
		t.Fatal(err)
	}
	cells, err := xlsx.Read(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseChargeLog(cells, time.UTC)
	if err != nil || len(parsed) != 3 {
		t.Fatal(err, len(parsed))
	}
	got := matchChargeLog(parsed, ss, false)
	if got[0].id != 1 || got[0].Status != "new" || *got[0].Price != 24.5 {
		t.Fatalf("%+v", got[0])
	}
	if got[1].id != 2 || !got[1].Estimated || *got[1].Price != 20 {
		t.Fatalf("%+v", got[1])
	}
	if got[2].Status != "nomatch" {
		t.Fatalf("%+v", got[2])
	}
	old := 9.0
	ss[1].Cost, ss[1].CostActual = &old, true
	if x := matchChargeLog(parsed, ss, false)[0]; x.Status != "kept" {
		t.Fatalf("%+v", x)
	}
	if x := matchChargeLog(parsed, ss, true)[0]; x.Status != "replace" {
		t.Fatalf("%+v", x)
	}
	if _, err := xlsx.Read([]byte("not a workbook")); err == nil {
		t.Fatal("read junk")
	}
}
