package server

import (
	"context"
	"net/http"
	"time"
)

// dataUpdatesView: GET /api/data-updates. Admin only.
func (s *Server) dataUpdatesView(w http.ResponseWriter, r *http.Request) {
	s.dueCheck()
	st := s.loadDataState()
	items := []map[string]any{}
	for _, d := range s.datasets() {
		var at int64
		if t := d.at(); !t.IsZero() && t.Unix() > 0 {
			at = t.Unix()
		}
		note, avail := st.Avail[d.ID]
		items = append(items, map[string]any{"id": d.ID, "name": d.Name, "source": d.Source, "count": d.count(), "updatedAt": at, "available": avail, "note": note})
	}
	app := map[string]any{"current": s.Version, "enabled": false}
	if s.Upd != nil {
		info := s.Upd.Info()
		app = map[string]any{"current": s.Version, "enabled": s.core().GetKV("update_check") != "off", "available": info.Available, "latest": info.Latest, "url": info.URL}
	}
	ok(w, map[string]any{"items": items, "app": app, "checkedAt": st.CheckedAt, "auto": s.autoDataOn()})
}

// dataUpdatesCheck: POST /api/data-updates/check. Looks now instead of waiting for the daily check.
func (s *Server) dataUpdatesCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	if s.Upd != nil && s.core().GetKV("update_check") != "off" {
		_ = s.Upd.Check(ctx)
	}
	s.autoUpdateDatasets(ctx, s.checkDatasets(ctx)) // does nothing unless switched on
	s.dataUpdatesView(w, r)
}

// dataUpdatesRun: POST /api/data-updates/{id}/update. Fetches that list now.
func (s *Server) dataUpdatesRun(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	for _, d := range s.datasets() {
		if d.ID != r.PathValue("id") {
			continue
		}
		if err := d.update(ctx); err != nil {
			fail(w, upstreamFailed, d.Name+" could not be updated: "+err.Error())
			return
		}
		st := s.loadDataState()
		delete(st.Avail, d.ID)
		s.saveDataState(st)
		s.dataUpdatesView(w, r)
		return
	}
	fail(w, 404, "no such list")
}
