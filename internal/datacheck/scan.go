package datacheck

import (
	"time"

	"github.com/ZachCurry13/cartrak/internal/store"
)

// Source is the part of the store a scan reads.
type Source interface {
	OdoBetween(from, to int64) ([]store.OdoPoint, error)
	CheckTrips(from int64) ([]*store.Trip, error)
}

// Scan runs every check over the last `days` days of recorded data. It only reads.
func Scan(src Source, now time.Time, days int, metric bool) (findings []Finding, readings, trips int, err error) {
	from := now.AddDate(0, 0, -days).Unix()
	pts, err := src.OdoBetween(from, now.Unix()+1)
	if err != nil {
		return nil, 0, 0, err
	}
	ts, err := src.CheckTrips(from)
	if err != nil {
		return nil, 0, 0, err
	}
	odo := make([]Odo, 0, len(pts))
	for _, p := range pts {
		odo = append(odo, Odo{TS: p.TS, Km: p.Km})
	}
	tr := make([]Trip, 0, len(ts))
	for _, t := range ts {
		x := Trip{ID: t.ID, StartTS: t.StartTS, DistanceKm: t.DistanceKm, Open: t.Open}
		if t.EndTS != nil {
			x.EndTS = *t.EndTS
		}
		tr = append(tr, x)
	}
	f := Check(odo, tr, metric)
	if f == nil {
		f = []Finding{}
	}
	return f, len(odo), len(tr), nil
}
