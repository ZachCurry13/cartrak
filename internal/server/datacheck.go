package server

import (
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/datacheck"
)

const dataCheckDays = 90

// dataCheck lists things in the last 90 days of recorded data that look wrong: gaps in the odometer, an odometer
// that went backwards, overlapping or impossible trips. It only reads.
func (s *Server) dataCheck(w http.ResponseWriter, r *http.Request) {
	f, readings, trips, err := datacheck.Scan(s.S, time.Now(), dataCheckDays, metricReq(r))
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	ok(w, map[string]any{"days": dataCheckDays, "findings": f, "readings": readings, "trips": trips})
}
