package server

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/ZachCurry13/cartrak/internal/alerts"
	"github.com/ZachCurry13/cartrak/internal/gasprice"
	"github.com/ZachCurry13/cartrak/internal/settings"
)

// integration is one outside service CarTrak can use: what it is for, what it sends, whether it is on, and which settings belong
// to it (the page edits them on the card).
type integration struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Purpose  string      `json:"purpose"`
	Sends    string      `json:"sends"`
	State    string      `json:"state"` // on, off, needs (set up first) or info (managed on its own page)
	Note     string      `json:"note,omitempty"`
	Keys     []string    `json:"keys,omitempty"`
	Link     string      `json:"link,omitempty"`
	LinkText string      `json:"linkText,omitempty"`
	Testable bool        `json:"testable"`
	Last     *testResult `json:"lastTest,omitempty"`
}

type testResult struct {
	TS  int64  `json:"ts"`
	OK  bool   `json:"ok"`
	Msg string `json:"msg"`
}

const integTestKey = "integ_test:"

func (s *Server) lastTest(id string) *testResult {
	var t testResult
	if json.Unmarshal([]byte(s.S.GetKV(integTestKey+id)), &t) == nil && t.TS > 0 {
		return &t
	}
	return nil
}

// saveTest keeps what happened when a service was asked: its Test button, or a real use of it.
func (s *Server) saveTest(id string, err error) testResult {
	res := testResult{TS: time.Now().Unix(), OK: err == nil, Msg: "It answered."}
	if err != nil && err.Error() != "" {
		res.Msg = strings.ToUpper(err.Error()[:1]) + err.Error()[1:]
	}
	b, _ := json.Marshal(res)
	_ = s.S.SetKV(integTestKey+id, string(b))
	return res
}

// noteUse keeps how a real question to a service went, so one that stops working shows on More and Integrations without anyone pressing
// Test. While it keeps working nothing is written, and a page closed before the answer came says nothing about the service.
func (s *Server) noteUse(id string, err error) {
	last := s.lastTest(id)
	if errors.Is(err, context.Canceled) || (err == nil && (last == nil || last.OK)) {
		return
	}
	s.saveTest(id, err)
}

func agoText(ts int64) string {
	d := time.Since(time.Unix(ts, 0))
	switch {
	case d < time.Hour:
		return "less than an hour ago"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + " hours ago"
	}
	return strconv.Itoa(int(d.Hours()/24)) + " days ago"
}

// integrations lists every outside service with its state.
func (s *Server) integrations() []integration {
	c := s.Cfg
	if c == nil {
		return []integration{}
	}
	sites, at, _ := s.knownList(superKey, superAtKey)
	eaOn := c.AFDCKey() != ""
	chargeNote := "Downloaded the first time you plan a long trip, then about weekly."
	if sites > 0 {
		chargeNote = strconv.Itoa(sites) + " sites kept, fetched " + agoText(at.Unix()) + "."
	}
	eaNote := "Needs the free key (developer.nlr.gov/signup)."
	if eaOn {
		eaNote = "Key saved."
		if n, a, _ := s.knownList(eaKey, eaAtKey); n > 0 {
			eaNote = strconv.Itoa(n) + " chargers kept, fetched " + agoText(a.Unix()) + "."
		}
	}
	gasNote := "No key: your own gas price is used."
	if c.EIAKey() != "" {
		gasNote = "Key saved."
		if st := s.gasLiveStatus(); st.OK > 0 {
			gasNote = "Prices last fetched " + agoText(st.OK) + "."
		} else if st.Err != "" {
			gasNote = "The last fetch failed: " + st.Err
		}
	}
	list := []integration{
		{ID: "ford", Name: "Ford (the car)", Purpose: "Where the car's readings, trips and charging come from.", Sends: "Your Ford sign-in only, to Ford. Nothing else leaves.",
			State: map[bool]string{true: "on", false: "needs"}[c.Configured()], Link: "#/ford", LinkText: "Open the Ford connection", Note: map[bool]string{true: "", false: "Not set up yet."}[c.Configured()]},
		{ID: "remote", Name: "Remote access (Cloudflare)", Purpose: "Reaching CarTrak from your phone away from home, and the address links use.", Sends: "Nothing about your trips; it only carries the connection.",
			State: onOff(c.Value(keyAddress) != ""), Link: "#/remote", LinkText: "Open Remote access"},
		{ID: "phone", Name: "Phone GPS", Purpose: "Recording the exact route of a drive from your phone.", Sends: "Your phone's position to this server only.", State: "info", Link: "#/phone", LinkText: "Open Phone tracking"},
		{ID: "maps", Name: "Maps (OpenStreetMap)", Purpose: "The map tiles under your routes.", Sends: "Which map squares to draw, from this server, so the service sees the server and not you.",
			State: onOff(c.MapEnabled()), Keys: []string{settings.MapEnabledKey, settings.MapTileURLKey, settings.MapAttributionKey}},
		{ID: "city", Name: "City names (OpenStreetMap)", Purpose: "Naming where trips start and end, and the address search.", Sends: "A rounded position for a city name; an address only when you search for one.",
			State: onOff(c.GeocodeEnabled()), Keys: []string{settings.GeocodeEnabledKey, settings.GeocodeURLKey}, Testable: true},
		{ID: "road", Name: "Road estimates (routing service)", Purpose: "Real road distance and time for estimated trips and the route planner.", Sends: "The start and end points of a trip being estimated or planned.",
			State: onOff(c.RouteLookup()), Keys: []string{settings.RouteKey, settings.RouteURLKey}, Testable: true},
		{ID: "weather", Name: "Weather (Open-Meteo)", Purpose: "Wind, rain and temperature for trips and the planner.", Sends: "A position and a day, with no account or name.",
			State: onOff(c.WeatherLookup()), Keys: []string{settings.WeatherKey}, Testable: true},
		{ID: "gas", Name: "Gas prices (EIA)", Purpose: "Comparing each charge with the weekly gas price where it happened.", Sends: "The state a charge was in, with your key.",
			State: onOff(c.EIAKey() != ""), Note: gasNote, Keys: []string{settings.EIAKeyKey, settings.GasAdjustKey}, Testable: c.EIAKey() != ""},
		{ID: "super", Name: "Superchargers (supercharge.info)", Purpose: "Which Tesla sites other cars can use, for long trips and for naming charges.", Sends: "Nothing: only the public list is downloaded.",
			State: onOff(sites > 0), Note: chargeNote},
		{ID: "ea", Name: "Electrify America (NLR charger list)", Purpose: "Adds Electrify America chargers to long trips.", Sends: "Your key, to download the public list.",
			State: onOff(eaOn), Note: eaNote, Keys: []string{settings.AFDCKeyKey}, Testable: eaOn},
		{ID: "places", Name: "Google Places (companies and free chargers)", Purpose: "Finding companies and addresses in the planner and under Places the way Google does, and how many plugs are free at a charger right now.", Sends: "What you type in a place search and Home's rough area, or a charger's position when you tap Check now, with your key.",
			State: onOff(c.GooglePlacesKey() != ""), Note: "Without it the map's own search is used, which does not list many small businesses.", Keys: []string{settings.GooglePlacesKeyKey}, Testable: c.GooglePlacesKey() != ""},
		s.calendarCard(),
		{ID: "nws", Name: "Weather warnings (National Weather Service)", Purpose: "Warnings such as winter storms, ice, floods and high wind where the car is, on planned routes and at tomorrow's appointments.", Sends: "A rounded area (about 10 km), with no account or name.",
			State: onOff(c.WeatherAlerts()), Note: "US only.", Keys: []string{settings.WeatherAlertsKey}, Testable: true},
		{ID: "nps", Name: "National parks (National Park Service)", Purpose: "The closures and alerts at a national park among the day trips, when you tap Park alerts.", Sends: "The park's name, with your key.",
			State: onOff(c.NPSKey() != ""), Note: "US only. The key is free.", Keys: []string{settings.NPSKeyKey}, Testable: c.NPSKey() != ""},
		{ID: "uptime", Name: "Uptime monitor", Purpose: "Telling you when CarTrak itself is down, and when it is back. It cannot announce its own outage, so it asks an outside monitor every five minutes; the monitor alerts you when that stops.", Sends: "Only a request to the address you give, every five minutes.",
			State: onOff(c.HeartbeatURL() != ""), Note: "Without it, CarTrak still tells you when it is back after being offline for over five minutes.", Keys: []string{settings.HeartbeatURLKey}, Testable: c.HeartbeatURL() != ""},
		{ID: "push", Name: "Push alerts", Purpose: "Alerts on this phone when something happens.", Sends: "The alert text, through your phone's own push service.", State: "info", Link: "#/notifications", LinkText: "Open Notifications"},
	}
	for i := range list {
		list[i].Last = s.lastTest(list[i].ID)
		if list[i].ID == "uptime" && list[i].State == "on" { // the pings CarTrak makes by itself are its own test
			var h alerts.HeartbeatResult
			if json.Unmarshal([]byte(s.S.GetKV("heartbeat_last")), &h) == nil && h.TS > 0 {
				list[i].Last = &testResult{TS: h.TS, OK: h.OK, Msg: h.Msg}
			}
		}
	}
	return list
}

// knownList is how many sites a kept charger list holds and when it was fetched.
func (s *Server) knownList(key, atKey string) (int, time.Time, bool) {
	var l []json.RawMessage
	if b := s.S.GetKV(key); b == "" || json.Unmarshal([]byte(b), &l) != nil {
		return 0, time.Time{}, false
	}
	n, _ := strconv.ParseInt(s.S.GetKV(atKey), 10, 64)
	return len(l), time.Unix(n, 0), true
}

func (s *Server) gasLiveStatus() gasprice.Status {
	if s.gasLive.svc == nil {
		return gasprice.Status{}
	}
	return s.gasLive.svc.Status()
}

// attentionReasons says in words what the red dot on More is for: a service that needs setting up or did not answer last time, a downloaded
// list with something newer, or a newer CarTrak.
func (s *Server) attentionReasons() []string {
	out := []string{}
	for _, x := range s.integrations() {
		switch {
		case x.State == "needs":
			out = append(out, x.Name+" needs setting up")
		case x.Last != nil && !x.Last.OK && x.State == "on":
			out = append(out, x.Name+" did not work last time")
		}
	}
	s.dueCheck()
	avail := s.loadDataState().Avail
	for _, d := range s.datasets() {
		if _, ok := avail[d.ID]; ok {
			out = append(out, d.Name+" has an update")
		}
	}
	if s.Upd != nil && s.core().GetKV("update_check") != "off" && s.Upd.Info().Available {
		out = append(out, "A newer CarTrak is available")
	}
	return out
}
