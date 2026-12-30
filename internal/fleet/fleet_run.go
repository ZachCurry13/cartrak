package fleet

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ZachCurry13/cartrak/internal/push"
	"github.com/ZachCurry13/cartrak/internal/server"
)

// start runs one car's background work until ctx ends.
func (f *Fleet) start(ctx context.Context, r *Runtime) {
	ctx, r.cancel = context.WithCancel(ctx)
	go server.KeepRunning(ctx, "car readings", r.P.Run)
	go r.Srv.CleanupLoop(ctx)
	go server.KeepRunning(ctx, "gas prices", r.Srv.GasPricesRun)
	go server.KeepRunning(ctx, "route estimates", r.Srv.RouteEstimateLoop)
	go server.KeepRunning(ctx, "backups", r.Srv.BackupLoop)
	go server.KeepRunning(ctx, "efficiency reasons", r.Srv.ReasonsWarmup)
	go server.KeepRunning(ctx, "weather history", r.Srv.WeatherBackfill)
	go server.KeepRunning(ctx, "alerts", r.Eng.Run)
	upTo := r.S.LatestSampleID() // readings after this are seen live for remote starts
	// copy the charted values of older readings into the small trends table, gently, then find old remote starts
	go server.KeepRunning(ctx, "older readings", func(ctx context.Context) {
		if err := r.S.BackfillTrends(ctx, 50, 500*time.Millisecond); err != nil && ctx.Err() == nil {
			log.Printf("trend backfill: %v", err)
		}
		if err := r.S.BackfillRemoteStarts(ctx, upTo, 50, 500*time.Millisecond); err != nil && ctx.Err() == nil {
			log.Printf("remote start backfill: %v", err)
		}
	})
}

// Run builds and starts every car, then the shared services, and returns once they are running.
func (f *Fleet) Run(ctx context.Context) error {
	f.ctx = ctx
	list, err := f.Core.ListCars()
	if err != nil {
		return err
	}
	for i, c := range list {
		r, err := f.build(c, i == 0)
		if err != nil {
			return err
		}
		f.mu.Lock()
		f.cars[c.ID] = r
		f.mu.Unlock()
	}
	front := f.Front()
	if front == nil {
		return fmt.Errorf("no car to follow")
	}
	front.Srv.ApplyTunnel()
	before := f.Core.CountUsers()
	front.Srv.SeedAdmin(f.Cfg.AdminUser, f.Cfg.AdminPass, f.Cfg.ResetAdmin)
	if before == 0 {
		f.GrantFirstCar()
	}
	f.mu.RLock()
	for _, r := range f.cars {
		f.start(ctx, r)
	}
	f.mu.RUnlock()
	go server.KeepRunning(ctx, "update check", func(ctx context.Context) { f.Upd.Run(ctx, front.Srv.UpdateCheckEnabled) })
	f.Conn.Enabled = front.Srv.UpdateCheckEnabled
	f.Conn.OnAvailable = func(ctx context.Context, version string) {
		if front.Srv.Push != nil {
			front.Srv.Push.Notify(ctx, push.Alert{Kind: push.ConnectorUpdate, Title: "Cloudflare connector update",
				Body: "Version " + version + " is available. Open Remote access to update it: it takes a few seconds, and remote access drops briefly.", URL: "#/remote/connector"})
		}
	}
	go server.KeepRunning(ctx, "connector check", f.Conn.Run)
	go server.KeepRunning(ctx, "birthdays", f.birthdayLoop)
	return nil
}
