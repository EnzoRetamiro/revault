package drill

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/fixture"
	"github.com/EnzoRetamiro/revault/internal/sandbox"
)

// Generate writes an exclusive synthetic archive into a caller-owned directory.
// The source is always released before verification starts.
func Generate(ctx context.Context, dir, scenario string, orders int, log *slog.Logger) (c config.Config, r Report) {
	start := time.Now()
	defer func() { r.Timings.Total = ms(time.Since(start)) }()
	r = NewReport()
	r.Scenario, r.Orders = scenario, orders
	sql, err := fixture.SQL(orders, scenario)
	if err != nil {
		r.Fail(2, "configuration", "fixture", "invalid scenario or order count; see demo --help")
		return
	}
	c = fixture.Config(orders)
	c.Backup.Path = filepath.Join(dir, "shop.dump")
	source := sandbox.New()
	r.ID = source.Token
	log.Info("generating synthetic archive", "source_id", r.ID, "orders", orders, "scenario", scenario)
	defer func() {
		cleanup := time.Now()
		r.close(source)
		r.Timings.Cleanup = measured(time.Since(cleanup))
	}()
	_, err = timed(ctx, c.Timeouts.Ready, func(ctx context.Context) error { return source.Start(ctx, scenario == "unavailable") })
	if err != nil {
		r.stageError("source", err)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	if err = source.Seed(ctx, sql); err != nil {
		r.stageError("seed", err)
		return
	}
	file, err := os.OpenFile(c.Backup.Path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		r.Fail(2, "archive", "fixture", "cannot create new synthetic archive")
		return
	}
	c.Backup.CapturedAt = time.Now().UTC()
	err = source.Dump(ctx, file)
	// Only mutate the freshly generated file on its exclusive writer handle.
	if err == nil && scenario == "corrupt" {
		err = file.Truncate(32)
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		r.stageError("dump", err)
		if os.Remove(c.Backup.Path) != nil {
			r.Cleaned = "failed"
			r.Fail(6, "cleanup", "fixture", "could not remove incomplete synthetic archive")
		}
		return
	}
	switch scenario {
	case "stale":
		c.Backup.CapturedAt = c.Backup.CapturedAt.Add(-48 * time.Hour)
	case "slow":
		c.Objectives.RTO = time.Millisecond
	}
	return
}

func Demo(ctx context.Context, scenario string, orders int, log *slog.Logger) (r Report) {
	dir, err := os.MkdirTemp("", "revault-")
	if err != nil {
		r = NewReport()
		r.Fail(2, "archive", "fixture", "cannot create temporary directory")
		return
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			r.Cleaned = "failed"
			r.Fail(6, "cleanup", "fixture", "could not remove synthetic fixture directory")
		}
	}()
	c, r := Generate(ctx, dir, scenario, orders, log)
	if r.ExitCode != 0 {
		return r
	}
	r = Verify(ctx, c, scenario, log)
	r.Orders = orders
	return
}
