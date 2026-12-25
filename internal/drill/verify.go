package drill

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/sandbox"
	"github.com/EnzoRetamiro/revault/internal/validation"
)

func (r *Report) stageError(stage string, err error) {
	switch {
	case errors.Is(err, context.Canceled):
		r.Fail(130, "cancelled", stage, "drill interrupted")
	case errors.Is(err, context.DeadlineExceeded):
		r.Fail(124, "timeout", stage, "stage deadline exceeded")
	case errors.Is(err, sandbox.ErrDependency):
		r.Fail(3, "dependency", stage, "check Docker and pull the pinned PostgreSQL image")
	case stage == "restore":
		r.Fail(4, "restore", stage, "pg_restore failed; check archive integrity, PostgreSQL version and required privileges")
	case stage == "validation":
		r.Fail(5, "validation", stage, "could not complete the read-only validation session")
	default:
		r.Fail(3, "environment", stage, "check container limits, image and Docker engine availability")
	}
}

func timed(ctx context.Context, limit time.Duration, fn func(context.Context) error) (*float64, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	start := time.Now()
	err := fn(ctx)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return measured(time.Since(start)), err
}

func (r *Report) close(s *sandbox.Instance) {
	if err := s.Close(); err != nil {
		r.Cleaned = "failed"
		r.Fail(6, "cleanup", "cleanup", "inspect Docker label "+sandbox.Label+"="+s.Token+" before removing the container")
	} else if r.Cleaned != "failed" {
		r.Cleaned = "ok"
	}
}

func Verify(ctx context.Context, c config.Config, scenario string, log *slog.Logger) (r Report) {
	start := time.Now()
	r = NewReport()
	r.Scenario = scenario
	defer func() { r.Timings.Total = ms(time.Since(start)) }()
	if err := c.Validate(); err != nil {
		r.Fail(2, "configuration", "input", "invalid recovery policy")
		return
	}
	r.RTO, r.RPO = c.Objectives.RTO.String(), c.Objectives.RPO.String()
	info, err := os.Stat(c.Backup.Path)
	if err != nil || !info.Mode().IsRegular() {
		r.Fail(2, "archive", "input", "backup.path must point to a readable regular file")
		return
	}
	f, err := os.Open(c.Backup.Path)
	if err != nil {
		r.Fail(2, "archive", "input", "cannot open archive for reading")
		return
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		r.Fail(2, "archive", "input", "expected a nonempty regular file")
		return
	}
	captured, source := c.Backup.CapturedAt, "captured_at"
	if captured.IsZero() {
		captured, source = info.ModTime(), "file_mtime"
	}
	if scenario == "stale" {
		source = "simulated"
	}
	age := r.Start.Sub(captured)
	if age < 0 {
		r.Fail(2, "archive", "input", "capture time lies in the future; check clocks")
		return
	}
	r.Backup = &Archive{info.Size(), captured.UTC(), source, ms(age)}
	r.objective("rpo", age, c.Objectives.RPO)

	s := sandbox.New()
	r.ID = s.Token
	log = log.With("drill_id", r.ID)
	defer func() {
		start := time.Now()
		r.close(s)
		r.Timings.Cleanup = measured(time.Since(start))
		log.Info("cleanup complete", "status", r.Cleaned)
	}()
	recovery := time.Now()
	log.Info("provisioning target")
	r.Timings.Provision, err = timed(ctx, c.Timeouts.Ready, func(ctx context.Context) error {
		return s.Start(ctx, false)
	})
	if err != nil {
		r.stageError("provision", err)
		return
	}
	log.Info("restoring archive", "bytes", info.Size())
	r.Timings.Restore, err = timed(ctx, c.Timeouts.Restore, func(ctx context.Context) error {
		if scenario == "interrupted" {
			return s.InterruptRestore(ctx, f)
		}
		return s.Restore(ctx, f)
	})
	if err != nil {
		r.stageError("restore", err)
		return
	}
	r.Restored = true

	log.Info("validating database")
	var checks []validation.Result
	r.Timings.Validation, err = timed(ctx, c.Timeouts.Validation, func(ctx context.Context) error {
		out, err := s.Validate(ctx, validation.Script(c))
		if err != nil {
			return err
		}
		checks, err = validation.Parse(c, out)
		return err
	})
	if err != nil {
		r.stageError("validation", err)
		return
	}
	elapsed := time.Since(recovery)
	r.Checks = checks
	r.Timings.Recovery = measured(elapsed)
	for _, check := range r.Checks {
		if check.Passed {
			r.Passed++
		} else {
			r.Failed++
		}
	}
	if r.Failed > 0 {
		r.Fail(1, "checks", "validation", "one or more database checks failed")
	}
	r.objective("rto", elapsed, c.Objectives.RTO)
	return
}
