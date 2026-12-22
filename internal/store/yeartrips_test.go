package store

import "testing"

// The yearly summary and the efficiency page name the zone of the trips they show, so the queries behind them have to bring it along.
func TestListsOfTripsForSummariesCarryTheirTimeZone(t *testing.T) {
	s := openTemp(t)
	if _, err := s.DB.Exec(`INSERT INTO trips(start_ts,end_ts,distance_km,category,open,tz) VALUES (1700000000,1700000600,12,'work',0,'Asia/Tokyo')`); err != nil {
		t.Fatal(err)
	}
	year, err := s.YearTrips(1699999999, 1700001000)
	if err != nil || len(year) != 1 {
		t.Fatalf("year: %v, %v", year, err)
	}
	energy, err := s.EnergyTrips(1699999999)
	if err != nil || len(energy) != 1 {
		t.Fatalf("energy: %v, %v", energy, err)
	}
	if year[0].TZ != "Asia/Tokyo" || energy[0].TZ != "Asia/Tokyo" {
		t.Fatalf("zones = %q and %q", year[0].TZ, energy[0].TZ)
	}
}
