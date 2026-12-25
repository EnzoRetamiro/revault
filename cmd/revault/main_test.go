package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/drill"
)

func TestInitAndVerifyMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "policy.yaml")
	var out, diagnostics bytes.Buffer
	call := func(args ...string) int {
		out.Reset()
		diagnostics.Reset()
		return run(t.Context(), args, &out, &diagnostics)
	}
	if call("init", "--config", path, "--backup", "source.dump", "--captured-at", "2025-01-01T00:00:00Z") != 0 {
		t.Fatal(diagnostics.String())
	}
	if call("init", "--config", path) == 0 {
		t.Fatal("overwritten configuration")
	}
	c, err := config.Load(path)
	if err != nil || c.Backup.Path != filepath.Join(dir, "source.dump") || c.Backup.CapturedAt.Year() != 2025 {
		t.Fatal(err, c)
	}
	if call("verify", "--config", path, "--format", "json", "--verbose") != 2 {
		t.Fatal("expected input error")
	}
	var r drill.Report
	if json.Unmarshal(out.Bytes(), &r) != nil || r.ExitCode != 2 || !json.Valid(diagnostics.Bytes()) {
		t.Fatal(out.String(), diagnostics.String())
	}
}
func TestCLIUsage(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{nil, 0}, {[]string{"version"}, 0}, {[]string{"demo", "--help"}, 0},
		{[]string{"unknown"}, 2}, {[]string{"demo", "--scenario", "typo"}, 2},
		{[]string{"demo", "--orders", "0"}, 2}, {[]string{"verify", "--format", "html"}, 2},
		{[]string{"verify", "--config", filepath.Join(t.TempDir(), "missing")}, 2},
		{[]string{"init", "--captured-at", "yesterday"}, 2}, {[]string{"generate", "--orders", "-1"}, 2},
	} {
		var out, err bytes.Buffer
		if code := run(t.Context(), tc.args, &out, &err); code != tc.code || out.Len()+err.Len() == 0 {
			t.Fatalf("%v: %d %s %s", tc.args, code, out.String(), err.String())
		}
	}
}
