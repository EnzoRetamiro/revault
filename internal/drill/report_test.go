package drill

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/sandbox"
)

func TestObjectiveBoundaryAndPrecedence(t *testing.T) {
	r := NewReport()
	r.objective("rpo", time.Hour, time.Hour)
	if r.ExitCode != 0 {
		t.Fatal("equality should pass")
	}
	r.objective("rto", time.Second+time.Nanosecond, time.Second)
	if r.ExitCode != 1 || len(r.Violations) != 1 || r.Violations[0] != "rto" {
		t.Fatalf("objective: %+v", r)
	}
	r.stageError("restore", errors.New("sensitive statement"))
	if r.ExitCode != 4 {
		t.Fatal("restore failure should supersede objective")
	}
	r.Fail(6, "cleanup", "cleanup", "inspect label")
	if r.ExitCode != 6 || len(r.Failures) != 3 {
		t.Fatalf("cleanup: %+v", r)
	}
	var b bytes.Buffer
	r.Print(&b)
	if !bytes.Contains(b.Bytes(), []byte("exit 6")) || bytes.Contains(b.Bytes(), []byte("sensitive")) {
		t.Fatal(b.String())
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		stage string
		err   error
		code  int
	}{
		{"restore", context.Canceled, 130},
		{"validation", context.DeadlineExceeded, 124},
		{"source", sandbox.ErrDependency, 3},
		{"provision", errors.New("start"), 3},
		{"validation", errors.New("output"), 5},
	} {
		r := NewReport()
		r.stageError(tc.stage, tc.err)
		if r.ExitCode != tc.code || r.Failures[0].Stage != tc.stage {
			t.Fatal(r)
		}
	}
}

func TestRejectInvalidInputsBeforeDocker(t *testing.T) {
	dir := t.TempDir()
	c := config.Defaults()
	log := slog.New(slog.DiscardHandler)
	verify := func() {
		t.Helper()
		r := Verify(t.Context(), c, "", log)
		if r.ExitCode != 2 || r.ID != "" || r.Timings.Provision != nil || r.Cleaned != "not_required" {
			t.Fatal(r)
		}
	}
	verify()
	c.Backup.Path = dir
	verify()
	c.Backup.Path = filepath.Join(dir, "missing.dump")
	verify()
	if err := os.WriteFile(c.Backup.Path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	verify()
	if err := os.WriteFile(c.Backup.Path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	c.Backup.CapturedAt = time.Now().Add(time.Hour)
	verify()
}

func TestCancelledDrillKeepsAgeEvidence(t *testing.T) {
	c := config.Defaults()
	c.Backup.Path = filepath.Join(t.TempDir(), "copy.dump")
	if err := os.WriteFile(c.Backup.Path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, source := range []string{"file_mtime", "captured_at"} {
		if source == "captured_at" {
			c.Backup.CapturedAt = time.Now().Add(-48 * time.Hour)
		}
		r := Verify(ctx, c, "", slog.New(slog.DiscardHandler))
		if r.ExitCode != 130 || r.Backup == nil || r.Backup.AgeSource != source || r.Backup.Bytes != 1 || r.Timings.Restore != nil {
			t.Fatalf("%+v", r)
		}
		if source == "captured_at" && len(r.Violations) != 1 {
			t.Fatal("expected RPO violation")
		}
		b, err := json.Marshal(r)
		if err != nil || !bytes.Contains(b, []byte(`"recovery_ms":null`)) {
			t.Fatal(string(b), err)
		}
	}
}
