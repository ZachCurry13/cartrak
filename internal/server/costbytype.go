package server

import (
	"net/http"
	"time"

	"github.com/ZachCurry13/cartrak/internal/costtype"
)

// costByType: GET /api/cost-by-type. What driving cost per distance for each kind of trip over the last 90 days, from the energy
// each trip used and what a kWh has cost lately.
func (s *Server) costByType(w http.ResponseWriter, r *http.Request) {
	from := time.Now().AddDate(0, 0, -90)
	rows, err := s.S.CategoryEnergy(from.Unix())
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	labels := map[string]string{}
	if cs, err := s.S.ListCategories(); err == nil {
		for _, c := range cs {
			labels[c.Key] = c.Label
		}
	}
	ts := make([]costtype.Trip, len(rows))
	for i, x := range rows {
		ts[i] = costtype.Trip{Category: x.Category, Km: x.Km, Kwh: x.Kwh}
	}
	price := 0.0 // not known: the page leaves the card out
	if p := s.kwhPrice(from.Unix()); p != nil {
		price = *p
	}
	ok(w, map[string]any{"rows": costtype.Build(ts, price, labels), "kwhPrice": price, "days": 90, "currency": s.currency()})
}
