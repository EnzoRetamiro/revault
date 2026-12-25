//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/drill"
	"github.com/EnzoRetamiro/revault/internal/sandbox"
	"github.com/EnzoRetamiro/revault/internal/validation"
)

func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "revault")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	return bin
}

func invoke(t *testing.T, bin string, code int, args ...string) drill.Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append(args, "--format", "json")...)
	out, err := cmd.Output()
	var r drill.Report
	if ctx.Err() != nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code || json.Unmarshal(out, &r) != nil || r.ExitCode != code {
		t.Fatalf("expected exit %d: %v %s", code, err, out)
	}
	if r.ID == "" || r.Cleaned != "ok" {
		t.Fatalf("missing ID or cleanup: %+v", r)
	}
	assertReleased(t, r.ID)
	return r
}

func assertReleased(t *testing.T, id string) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "docker", "ps", "-aq", "--filter", "label="+sandbox.Label+"="+id).Output()
	if err != nil || len(bytes.TrimSpace(out)) != 0 {
		t.Fatalf("cleanup %s: %v %s", id, err, out)
	}
}

func TestScenarios(t *testing.T) {
	bin := buildCLI(t)
	cases := []struct {
		scenario                         string
		code                             int
		restored                         bool
		category, failedCheck, violation string
	}{
		{"healthy", 0, true, "", "", ""},
		{"corrupt", 4, false, "restore", "", ""},
		{"missing-table", 1, true, "checks", "table shop.inventory", ""},
		{"missing-items", 1, true, "checks", "orders_have_items", ""},
		{"wrong-totals", 1, true, "checks", "order_totals_match", ""},
		{"payment-mismatch", 1, true, "checks", "payments_match", ""},
		{"orphan", 1, true, "checks", "relation shop.orders.customer_id -> shop.customers.id", ""},
		{"stale", 1, true, "objective", "", "rpo"},
		{"slow", 1, true, "objective", "", "rto"},
		{"interrupted", 130, false, "cancelled", "", ""},
		{"unavailable", 3, false, "dependency", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.scenario, func(t *testing.T) {
			r := invoke(t, bin, tc.code, "demo", "--scenario", tc.scenario, "--orders", "31")
			if r.Scenario != tc.scenario || r.Restored != tc.restored || r.Orders != 31 {
				t.Fatalf("scenario: %+v", r)
			}
			if tc.category != "" && (len(r.Failures) != 1 || r.Failures[0].Category != tc.category) {
				t.Fatalf("failures: %+v", r.Failures)
			}
			if tc.violation != "" && !slices.Equal(r.Violations, []string{tc.violation}) {
				t.Errorf("violations: %v", r.Violations)
			}
			if tc.restored {
				m := r.Timings
				if r.Backup == nil || r.Backup.Bytes <= 0 || m.Recovery == nil || m.Restore == nil || m.Provision == nil || m.Validation == nil || m.Cleanup == nil || *m.Recovery < *m.Restore+*m.Validation || m.Total < *m.Recovery+*m.Cleanup {
					t.Errorf("timing: %+v", m)
				}
				if len(r.Checks) != 16 || r.Passed+r.Failed != 16 || (r.Failed == 0) != (tc.failedCheck == "") {
					t.Errorf("checks: %+v", r.Checks)
				}
				if tc.failedCheck != "" && !slices.ContainsFunc(r.Checks, func(c validation.Result) bool { return !c.Passed && c.Name == tc.failedCheck }) {
					t.Errorf("wanted failure %s: %+v", tc.failedCheck, r.Checks)
				}
				if tc.scenario == "wrong-totals" && r.Failed != 1 {
					t.Errorf("expected exactly one business failure")
				}
			} else if r.Timings.Recovery != nil || r.Timings.Validation != nil || len(r.Checks) != 0 {
				t.Error("unexpected validation")
			}
		})
	}
}

func TestRegisteredArchive(t *testing.T) {
	bin := buildCLI(t)
	dir := filepath.Join(t.TempDir(), "fixtures")
	if out, err := exec.CommandContext(t.Context(), bin, "generate", "--orders", "1", "--dir", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	path := filepath.Join(dir, "revault.yaml")
	c, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(c.Backup.Path)
	if err != nil {
		t.Fatal(err)
	}
	if r := invoke(t, bin, 0, "verify", "--config", path); r.Passed != 16 {
		t.Fatalf("verify: %+v", r)
	}
	c.Timeouts.Validation = 100 * time.Millisecond
	c.Checks = append(c.Checks, config.Check{Name: "slow_query", SQL: "SELECT true FROM pg_sleep(20)"})
	policy := filepath.Join(dir, "deadline.yaml")
	if err = config.Write(policy, c); err != nil {
		t.Fatal(err)
	}
	r := invoke(t, bin, 124, "verify", "--config", policy)
	if !r.Restored || r.Timings.Recovery != nil || len(r.Failures) != 1 || r.Failures[0].Stage != "validation" {
		t.Fatalf("deadline: %+v", r)
	}
	after, err := os.ReadFile(c.Backup.Path)
	if err != nil || !bytes.Equal(before, after) {
		t.Error("archive changed")
	}
}
