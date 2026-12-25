//go:build integration

package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/EnzoRetamiro/revault/internal/drill"
)

// TestRestorePair checks that changing an order and its payment together
// changes exactly one result, even though both archives restore successfully.
func TestRestorePair(t *testing.T) {
	bin := buildCLI(t)
	restore := func(scenario string, exit int) drill.Report {
		t.Helper()
		r := invoke(t, bin, exit, "demo", "--scenario", scenario, "--orders", "1000")
		if r.Scenario != scenario || r.Orders != 1000 || !r.Restored || r.Timings.Recovery == nil ||
			len(r.Checks) != 16 || len(r.Violations) != 0 {
			t.Fatalf("unexpected restore for %s: %+v", scenario, r)
		}
		return r
	}
	original := restore("healthy", 0)
	altered := restore("wrong-totals", 1)
	if original.Passed != 16 || original.Failed != 0 || len(original.Failures) != 0 ||
		altered.Passed != 15 || altered.Failed != 1 || len(altered.Failures) != 1 || altered.Failures[0].Category != "checks" {
		t.Fatalf("unexpected results: %+v / %+v", original, altered)
	}

	// Match by name so a different execution order cannot hide a missing check.
	names := make(map[string]bool)
	for _, check := range original.Checks {
		if !check.Passed || names[check.Name] {
			t.Fatalf("unexpected baseline check: %+v", check)
		}
		names[check.Name] = true
	}
	if !names["payments_match"] || !names["order_totals_match"] {
		t.Fatal("baseline is missing a reconciliation check")
	}
	for _, check := range altered.Checks {
		if !names[check.Name] || check.Passed != (check.Name != "order_totals_match") {
			t.Fatalf("unexpected result after adding a cent: %+v", check)
		}
		delete(names, check.Name)
	}

	var summary strings.Builder
	summary.WriteString("## PostgreSQL restore drill\n\nBoth backups restored all 1,000 synthetic orders. ")
	summary.WriteString("Adding one cent to an order and its payment kept them in agreement. ")
	summary.WriteString("Only `order_totals_match` caught the difference when it added up the items.\n\n")
	summary.WriteString("| Backup | Checks passed | Recovery | Cleanup | CLI exit |\n| --- | ---: | ---: | --- | ---: |\n")
	for _, r := range []drill.Report{original, altered} {
		fmt.Fprintf(&summary, "| %s | %d / %d | %.2f s | %s | %d |\n",
			r.Scenario, r.Passed, len(r.Checks), *r.Timings.Recovery/1000, r.Cleaned, r.ExitCode)
	}
	summary.WriteString("\nExit 1 is expected for the altered backup. Recovery covers database provisioning, restore and validation on this runner.\n")
	t.Log("\n" + summary.String())
	if path := os.Getenv("REVAULT_SUMMARY"); path != "" {
		if err := os.WriteFile(path, []byte(summary.String()), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if path := os.Getenv("REVAULT_OUTPUT"); path != "" {
		times := fmt.Sprintf("healthy=%.2f\naltered=%.2f\n", *original.Timings.Recovery/1000, *altered.Timings.Recovery/1000)
		if err := os.WriteFile(path, []byte(times), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
