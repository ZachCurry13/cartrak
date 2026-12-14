// Package fleet runs every car CarTrak follows: one database, poller, trip detector, alert engine and server per car,
// all sharing one core database of people, sign-ins, notification devices and installation-wide settings.
package fleet

import (
	"strings"

	"github.com/ZachCurry13/cartrak/internal/store"
)

// globalKeys belong to the whole installation: the notification identity, the update check, the connector, the
// remote-access settings. They always live in the core database.
var globalKeys = []string{"vapid_private", "vapid_public", "update_check", "auto_data_updates", "auto_route_estimates", "auto_backups", "onboarding_dismissed",
	"connector_bin", "connector_prev", "connector_failed",
	"setting:CARTRAK_TUNNEL_TOKEN", "setting:CARTRAK_PUBLIC_ADDRESS", "setting:CARTRAK_REMOTE_ENABLED"}

// inheritedKeys are settings every car starts with the same value for (Ford's app, the map and lookup services, the time
// zone, the currency). A car can set its own; until it does it uses the installation's.
var inheritedKeys = []string{"setting:FORD_CLIENT_ID", "setting:FORD_CLIENT_SECRET", "setting:FORD_REDIRECT_URL", "setting:FORD_AUTH_URL",
	"setting:CARTRAK_TZ", "setting:CARTRAK_GEOCODE_ENABLED", "setting:CARTRAK_GEOCODE_URL", "setting:CARTRAK_MAP_ENABLED",
	"setting:CARTRAK_MAP_TILE_URL", "setting:CARTRAK_MAP_ATTRIBUTION", "setting:CARTRAK_ROUTE_LOOKUP", "setting:CARTRAK_ROUTE_URL",
	"setting:CARTRAK_WEATHER_LOOKUP", "setting:CARTRAK_CURRENCY", "setting:CARTRAK_EIA_KEY", "setting:CARTRAK_GAS_ADJUST",
	"setting:CARTRAK_AFDC_KEY", "setting:CARTRAK_HEARTBEAT_URL", "setting:CARTRAK_GOOGLE_PLACES_KEY"}

// serviceKeys are keys for outside services that every car shares. Whichever car they are entered under, the installation gets
// them when it has none, so the other cars use them too (a charger-list key entered on the second car was not found on the first).
var serviceKeys = []string{"setting:CARTRAK_EIA_KEY", "setting:CARTRAK_AFDC_KEY", "setting:CARTRAK_HEARTBEAT_URL", "setting:CARTRAK_GOOGLE_PLACES_KEY",
	"setting:CARTRAK_GEOCODE_ENABLED", "setting:CARTRAK_GEOCODE_URL", "setting:CARTRAK_MAP_ENABLED", "setting:CARTRAK_MAP_TILE_URL",
	"setting:CARTRAK_MAP_ATTRIBUTION", "setting:CARTRAK_ROUTE_LOOKUP", "setting:CARTRAK_ROUTE_URL", "setting:CARTRAK_WEATHER_LOOKUP"}

// GlobalKeys is what ImportIdentity copies from the first car's database: the global keys and the inherited defaults.
func GlobalKeys() []string { return append(append([]string{}, globalKeys...), inheritedKeys...) }

// ShareInherited copies the first car's inherited settings to the installation when the installation has none yet. A setting that
// became inherited in a later version (the EIA key) was saved on the first car alone, so the other cars would never see it.
func ShareInherited(car, core *store.Store) {
	for _, k := range inheritedKeys {
		if core.GetKV(k) == "" {
			if v := car.GetKV(k); v != "" {
				_ = core.SetKV(k, v)
			}
		}
	}
}

// ShareServiceKeys gives the installation the service keys other cars hold when it has none: keys entered on a car other than the
// first before they were shared. It runs for every car when it starts.
func ShareServiceKeys(car, core *store.Store) {
	for _, k := range serviceKeys {
		if core.GetKV(k) == "" {
			if v := car.GetKV(k); v != "" {
				_ = core.SetKV(k, v)
			}
		}
	}
}

func in(list []string, k string) bool {
	for _, x := range list {
		if x == k {
			return true
		}
	}
	return false
}

// CarKV is the key-value store one car's settings and state use. Most keys are the car's own. Global keys are the
// installation's, in the core database. Inherited keys read the car's own value first and the installation's after
// it; the first car also writes them to the installation, so they are the starting point for the cars added later.
type CarKV struct {
	Car     *store.Store
	Core    *store.Store
	Primary bool
}

func (k *CarKV) GetKV(key string) string {
	switch {
	case in(globalKeys, key) || strings.HasPrefix(key, "global:"):
		return k.Core.GetKV(key)
	case in(inheritedKeys, key):
		if v := k.Car.GetKV(key); v != "" {
			return v
		}
		return k.Core.GetKV(key)
	}
	return k.Car.GetKV(key)
}

func (k *CarKV) SetKV(key, val string) error {
	switch {
	case in(globalKeys, key) || strings.HasPrefix(key, "global:"):
		return k.Core.SetKV(key, val)
	case in(inheritedKeys, key):
		if k.Primary || (in(serviceKeys, key) && k.Core.GetKV(key) == "") {
			if err := k.Core.SetKV(key, val); err != nil {
				return err
			}
		}
		return k.Car.SetKV(key, val)
	}
	return k.Car.SetKV(key, val)
}
