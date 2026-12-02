package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/afdc"
	"github.com/ZachCurry13/cartrak/internal/alerts"
	"github.com/ZachCurry13/cartrak/internal/gasprice"
	"github.com/ZachCurry13/cartrak/internal/googleplaces"
	"github.com/ZachCurry13/cartrak/internal/routeest"
	"github.com/ZachCurry13/cartrak/internal/weather"
)

// listIntegrations: GET /api/integrations. Admin only.
func (s *Server) listIntegrations(w http.ResponseWriter, r *http.Request) {
	l := s.integrations()
	reasons := s.attentionReasons()
	ok(w, map[string]any{"items": l, "attention": len(reasons), "reasons": reasons})
}

// integrationAttention: GET /api/integrations/attention. Just the count, for the badge on the More menu.
func (s *Server) integrationAttention(w http.ResponseWriter, r *http.Request) {
	reasons := s.attentionReasons()
	ok(w, map[string]any{"attention": len(reasons), "reasons": reasons})
}

// testIntegration: POST /api/integrations/test {"id": "weather"}. Asks the service once, with a short wait, and keeps what happened.
func (s *Server) testIntegration(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	if decode(r, &in) != nil || s.Cfg == nil {
		fail(w, 400, "say which service")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	var err error
	switch in.ID {
	case "weather":
		c := s.Weather
		if c == nil {
			c = &weather.Client{}
		}
		_, err = c.Day(ctx, 45, -93, time.Now())
	case "road":
		_, _, err = s.routeClient().Drive(ctx, []routeest.Point{{45, -93}, {45.1, -93}})
	case "city":
		if g := s.geoClient(); g == nil {
			fail(w, 400, "City names is off, so there is nothing to test")
			return
		} else {
			_, err = g.City(ctx, 48.8584, 2.2945)
		}
	case "gas":
		if s.Cfg.EIAKey() == "" {
			fail(w, 400, "add the key first")
			return
		}
		_, err = gasprice.Fetch(ctx, nil, s.GasURL, s.Cfg.EIAKey(), gasprice.ForState("MN"), time.Now().AddDate(0, 0, -30))
	case "uptime":
		if s.Cfg.HeartbeatURL() == "" {
			fail(w, 400, "add the address first")
			return
		}
		err = alerts.PingURL(ctx, nil, s.Cfg.HeartbeatURL())
	case "places":
		if s.Cfg.GooglePlacesKey() == "" {
			fail(w, 400, "add the key first")
			return
		}
		err = googleplaces.Ping(ctx, nil, s.PlacesURL, s.Cfg.GooglePlacesKey())
	case "ea":
		if s.Cfg.AFDCKey() == "" {
			fail(w, 400, "add the key first")
			return
		}
		base := s.AFDCURL
		if base == "" {
			base = afdc.DefaultURL
		}
		err = afdc.Ping(ctx, nil, base, s.Cfg.AFDCKey())
	default:
		handled, e := s.testMore(ctx, in.ID)
		if !handled {
			fail(w, 400, "that service cannot be tested")
			return
		}
		err = e
	}
	res := testResult{TS: time.Now().Unix(), OK: err == nil, Msg: "It answered."}
	if err != nil {
		res.Msg = strings.ToUpper(err.Error()[:1]) + err.Error()[1:]
	}
	b, _ := json.Marshal(res)
	_ = s.S.SetKV(integTestKey+in.ID, string(b))
	ok(w, res)
}
