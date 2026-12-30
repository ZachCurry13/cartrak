package server

import "time"

// What a kWh in the battery cost: the figure behind the cost of a trip, a day, a kind of trip and a report. It is what was paid for the
// charging divided by the energy that reached the battery, so what is lost while charging, which was paid for too, is in it.

const priceDays = 120 // a price over fewer days would swing with a single charge on the road

// paidPerKwh is that price over the sessions that began in [from, to). nil when none of them has a cost.
func (s *Server) paidPerKwh(from, to int64) *float64 {
	ss, err := s.chargeSessions(0)
	if err != nil {
		return nil
	}
	var cost, kwh float64
	for _, c := range ss {
		if c.Open || c.StartTS < from || c.StartTS >= to || c.Cost == nil || c.AddedKwh == nil || *c.AddedKwh <= 0 {
			continue
		}
		cost += *c.Cost
		kwh += *c.AddedKwh
	}
	if kwh <= 0 {
		return nil
	}
	p := cost / kwh
	return &p
}

// kwhPrice is the price since from, or over the last 120 days when that is longer. With no priced charge in that time it is the home
// price and what slow charging loses. nil when there is no price at all.
func (s *Server) kwhPrice(from int64) *float64 {
	now := time.Now()
	if p := s.paidPerKwh(min(from, now.AddDate(0, 0, -priceDays).Unix()), now.Unix()+1); p != nil {
		return p
	}
	home := s.prices().Home
	if home == nil {
		return nil
	}
	p := *home
	if _, eff, err := s.chargeSessionsEff(0); err == nil && eff.Value > 0 {
		p /= eff.Value
	}
	return &p
}

// kwhPriceIn is the price of exactly these days (a report, a trip away), or the usual one when nothing was charged in them.
func (s *Server) kwhPriceIn(from, to int64) *float64 {
	if p := s.paidPerKwh(from, to); p != nil {
		return p
	}
	return s.kwhPrice(time.Now().Unix())
}
