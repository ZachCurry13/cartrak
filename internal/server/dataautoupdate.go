package server

import (
	"context"
	"net/http"
	"time"
)

const autoDataKey = "auto_data_updates" // "on" or empty: off until an admin switches it on

func (s *Server) autoDataOn() bool { return s.core().GetKV(autoDataKey) == "on" }

// plausibleList says whether a freshly downloaded list may replace the one in use: not empty, and not much smaller (a half-sent
// or broken download must never replace good data).
func plausibleList(fresh, old int) bool { return fresh > 0 && fresh*10 >= old*7 }

// autoUpdateDatasets, after the daily check and only when switched on, updates the lists that were downloaded before and have
// something newer. A list that is refused (too small, unreachable) stays as it was and the reason goes in the decisions log.
func (s *Server) autoUpdateDatasets(ctx context.Context, st dataState) dataState {
	if !s.autoDataOn() {
		return st
	}
	for _, d := range s.datasets() {
		if _, avail := st.Avail[d.ID]; !avail || d.at().Unix() <= 0 {
			continue
		}
		if err := d.update(ctx); err != nil {
			s.S.LogDecision("data_auto_update", d.Name+" not updated by itself, kept as it was: "+err.Error())
			continue
		}
		delete(st.Avail, d.ID)
		s.S.LogDecision("data_auto_update", d.Name+" updated by itself")
	}
	s.saveDataState(st)
	return st
}

// setAutoData: POST /api/data-updates/auto {"enabled": bool}. Admin only.
func (s *Server) setAutoData(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Enabled bool `json:"enabled"`
	}
	if decode(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	v := ""
	if b.Enabled {
		v = "on"
	}
	if !saved(w, s.core().SetKV(autoDataKey, v)) {
		return
	}
	if b.Enabled { // an update already waiting is fetched now, not at tomorrow's check
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		s.autoUpdateDatasets(ctx, s.loadDataState())
	}
	ok(w, map[string]bool{"enabled": b.Enabled})
}

const autoUpdateTime = 3 * time.Minute
