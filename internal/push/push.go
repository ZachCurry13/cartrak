// Package push sends Web Push notifications to the phones and computers that asked for them.
// A message is encrypted for one device and handed to that device's push service (Google, Apple
// or Mozilla); only the device can read it. Messages carry short text, never a location.
package push

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/ZachCurry13/cartrak/internal/store"
)

// The alerts a device can ask for.
const (
	ChargeComplete    = "charge_complete"
	PlugIn            = "plug_in"
	PlugOut           = "plug_out"
	LowTire           = "low_tire"
	Low12V            = "low_12v"
	Unlocked          = "unlocked"
	TripStart         = "trip_start"
	TripEnd           = "trip_end"
	FordTrouble       = "ford_trouble"
	PlugReminder      = "plug_reminder"
	MaintenanceDue    = "maintenance_due"
	ArrivePlace       = "arrive_place"
	WeeklySummary     = "weekly_summary"
	BumpWhileParked   = "bump_parked"
	AlarmSounding     = "alarm_sounding"
	LowDisk           = "low_disk"
	LeavePlace        = "leave_place"
	ChargeInterrupted = "charge_interrupted"
	LowBattery        = "low_battery"
	ChargeBudget      = "charge_budget"
	BackupReminder    = "backup_reminder"
	LeftOpen          = "left_open"
	CarFault          = "car_fault"
	CarSilent         = "car_silent"
	ServerBack        = "server_back"
	TireSwap          = "tire_swap"
	ChargeSlow        = "charge_slow"
	Achievement       = "achievement"
	MonthlyRecap      = "monthly_recap"
	ServiceVisit      = "service_visit"
	FillUp            = "fill_up"
	LowFuel           = "low_fuel"
	TireLeak          = "tire_leak"
	Battery12VSag     = "battery_12v_sag"
	ReviewReminder    = "review_reminder"
	DataCheck         = "data_check"
)

type Kind struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Help  string `json:"help"`
}

// Kinds is the list the Notifications page offers, in display order.
var Kinds = []Kind{
	{ChargeComplete, "Charging complete", "The battery reached its target or charging stopped. Not sent when the level did not rise: a parked car draws power now and then to keep itself warm."},
	{PlugIn, "Plugged in", "The charging cable was connected."},
	{PlugOut, "Unplugged", "The charging cable was removed."},
	{LowFuel, "Low fuel", "The tank fell to 15% or less. Once, until it has been filled."},
	{FillUp, "Filled up", "The fuel gauge jumped up, so CarTrak kept a fill-up for you to complete with the gallons and the price per gallon."},
	{LowBattery, "Low battery", "The battery fell to the car's Battery reserve (Charging, Charging settings; 20% unless chosen) while the car was not charging."},
	{ChargeBudget, "Charging budget", "This month's charging cost passed the budget an admin set under More, Settings. At most once a month."},
	{LeftOpen, "Left open", "The parked car says a door, the tailgate, the hood or a window is still open more than ten minutes after it was parked. Most cars report their doors once, as you get out, so one left open can go unnoticed."},
	{ReviewReminder, "Trips to review", "Once a week while trips from the last 30 days still have the category CarTrak guessed, so you can confirm them."},
	{DataCheck, "Data check", "The nightly check of the last 90 days found something new that looks wrong (an odometer that went back, trips that overlap or run for over a day). It only tells you: nothing is changed or fixed by itself."},
	{BackupReminder, "Backup reminder", "No backup has been downloaded in the last month. At most once a month, and only after CarTrak has been recording for two weeks."},
	{LowTire, "Low tire pressure", "The car reports a tire as low."},
	{CarFault, "Car-reported problem", "The car's own checks report something other than normal: the main battery, the tire pressure system or the 12 V load. At most once a day for each."},
	{ChargeSlow, "Slow fast charge", "A fast charge that just ended was much slower than your usual, so another charger may be better. Only charges that stopped by about 85% count, since every charger slows near full. Needs a few earlier fast sessions."},
	{TireSwap, "Tire swap reminder", "When the daily high has stayed under 45°F for three days (autumn) or over 50°F for five (spring), once a year each, if you keep your tire sets under More, Tires."},
	{ServerBack, "CarTrak back online", "CarTrak was offline for more than five minutes (the server, its power or its network was down) and is running again, with how long it was gone. It cannot warn you while it is down: for that, add an uptime monitor in More, Integrations."},
	{CarSilent, "Car stopped reporting", "The car has not sent anything new for more than a day, which can mean a weak 12 V battery or no cell signal. Once each time it goes quiet, then once a week."},
	{Low12V, "Low 12 V battery", "The small battery is low enough to risk the car not waking. Once for each report of the car, and at most once a day."},
	{TireLeak, "Slow tire leak", "One tire keeps losing pressure day after day while the others hold steady, after allowing for the weather. At most once every two weeks for each tire."},
	{Battery12VSag, "12 V battery weakening", "The 12 V battery has been sinking for weeks but is not low yet. At most once every two weeks."},
	{Unlocked, "Car left unlocked", "The car says it is still unlocked more than 10 minutes after it was parked. Most cars report their locks once, as you get out, so a car left unlocked can go unnoticed. CarTrak can only read the car, not lock it."},
	{TripStart, "Trip started", "A trip began."},
	{TripEnd, "Trip ended", "A trip finished, with its distance."},
	{ChargeInterrupted, "Charging stopped early", "Charging stopped while still plugged in at a lower level than your sessions usually end at, which can mean a loose cable or a charger fault."},
	{BumpWhileParked, "Bump while parked", "A parked car's motion sensors jumped by more than the bump level (More, Settings). The car reports only now and then, so a short knock can be missed."},
	{LowDisk, "Low disk space", "The disk CarTrak stores its data on is getting full. At most one alert every three days."},
	{AlarmSounding, "Car alarm", "The car reports that its alarm or panic alarm is going off."},
	{ServiceVisit, "Service visit", "After the car stayed at a dealership, tire shop or repair shop you marked under Places: was it serviced? Log what was done and what it cost."},
	{Achievement, "Achievement earned", "You earned a new badge in Insights, such as a 1,000-mile month or the 150 kW club."},
	{MonthlyRecap, "Your month, wrapped", "On the first of the month, when last month's Wrapped is ready to look at."},
	{WeeklySummary, "Weekly summary", "A short summary of the week on Sunday evening: distance, trips, charging and efficiency."},
	{ArrivePlace, "Arrived at a named place", "The car arrived at a place you named under More, Places, such as Home or the office."},
	{LeavePlace, "Left a named place", "The car left a place you named under More, Places."},
	{MaintenanceDue, "Service due", "A service reminder you set up under More, Maintenance has come due by distance or by time."},
	{PlugReminder, "Plug in tonight?", "One reminder in the evening if the car is parked, not plugged in and the battery is low. An admin sets the time and level."},
	{FordTrouble, "Ford connection trouble", "No reading from the car for several hours."},
}

func ValidKind(id string) bool {
	for _, k := range Kinds {
		if k.ID == id {
			return true
		}
	}
	return false
}

// Alert is one notification. URL is the page to open when it is tapped.
type Alert struct {
	Kind  string
	Title string
	Body  string
	URL   string
}

// KV stores the VAPID keys (the server's identity with the push services).
type KV interface {
	GetKV(k string) string
	SetKV(k, v string) error
}

// Subs is the part of the store the sender needs.
type Subs interface {
	ListPushSubs(userID int64) ([]*store.PushSub, error)
	MarkPush(id int64, errText string) error
	DeletePushSubID(id int64) error
}

type Service struct {
	KV       KV
	Subs     Subs
	HTTP     *http.Client
	Location func() *time.Location // for quiet hours
	AllowAny bool                  // tests only: accept any push address
	// Log, when set, is told about every alert: how many devices wanted it, were in quiet hours, and accepted it.
	Log func(a Alert, devices, wanted, quiet, sent int)
	// Visible, when set, says whether a person may be told about this car (several cars share one list of devices).
	Visible func(userID int64) bool
	// CarName, when set and not empty, is put before the title so people with several cars know which one it is about.
	CarName func() string
	// Prefs, when set, is each person's birthday and whether they want holiday touches on friendly alerts.
	Prefs func(userID int64) store.UserPrefs
}

const (
	kvPrivate = "vapid_private"
	kvPublic  = "vapid_public"
	subject   = "https://github.com/ZachCurry13/cartrak"
)

// PublicKey is the server's public VAPID key, made on first use. The private half never leaves the server.
func (s *Service) PublicKey() (string, error) {
	_, pub, err := s.keys()
	return pub, err
}

func (s *Service) keys() (priv, pub string, err error) {
	if priv, pub = s.KV.GetKV(kvPrivate), s.KV.GetKV(kvPublic); priv != "" && pub != "" {
		return priv, pub, nil
	}
	if priv, pub, err = webpush.GenerateVAPIDKeys(); err != nil {
		return "", "", err
	}
	if err = s.KV.SetKV(kvPrivate, priv); err == nil {
		err = s.KV.SetKV(kvPublic, pub)
	}
	return priv, pub, err
}

// allowedHosts are the push services' domains. A subscription's address is chosen by the browser,
// but a signed-in person could send any address, so only these are ever contacted.
var allowedHosts = []string{"googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}

// AllowedEndpoint says whether CarTrak will deliver to this push address.
func AllowedEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	for _, a := range allowedHosts {
		if h == a || strings.HasSuffix(h, "."+a) {
			return true
		}
	}
	return false
}
