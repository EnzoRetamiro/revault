package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/drill"
	"github.com/EnzoRetamiro/revault/internal/fixture"
	"github.com/EnzoRetamiro/revault/internal/sandbox"
)

const usage = `ReVault | PostgreSQL recovery drills

  revault demo [--scenario healthy] [--orders 1000]
  revault generate --dir shop [--orders 1000]
  revault init [--config revault.yaml] [--backup backup.dump] [--captured-at RFC3339]
  revault verify [--config revault.yaml]
  revault version

Use demo or verify with --format json for CI and --verbose for JSON logs on stderr.
Use --help after a command to see its options.`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" || args[0] == "-h" {
		fmt.Fprintln(out, usage)
		return 0
	}
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(errOut)
	var path, backup, captured, scenario, dir, format string
	var orders int
	var verbose bool
	if cmd == "init" || cmd == "verify" {
		f.StringVar(&path, "config", "revault.yaml", "YAML configuration path")
	}
	if cmd == "demo" || cmd == "generate" {
		f.IntVar(&orders, "orders", 1000, "synthetic orders (1..1000000)")
	}
	if cmd == "demo" || cmd == "verify" {
		f.StringVar(&format, "format", "text", "report format (text, json)")
		f.BoolVar(&verbose, "verbose", false, "write JSON stage logs to stderr")
	}
	switch cmd {
	case "version", "verify":
	case "generate":
		f.StringVar(&dir, "dir", "shop", "new directory for shop.dump and revault.yaml")
	case "init":
		f.StringVar(&backup, "backup", "backup.dump", "archive path relative to the YAML file, or absolute")
		f.StringVar(&captured, "captured-at", "", "snapshot timestamp in RFC3339 with UTC offset")
	case "demo":
		f.StringVar(&scenario, "scenario", "healthy", "healthy, corrupt, missing-table, missing-items, wrong-totals, payment-mismatch, orphan, stale, slow, interrupted, unavailable")
	default:
		fmt.Fprintln(errOut, usage)
		return 2
	}
	if err := f.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 || ((cmd == "verify" || cmd == "demo") && format != "json" && format != "text") {
		fmt.Fprintln(errOut, "unexpected argument or invalid output format")
		return 2
	}
	log := slog.New(slog.DiscardHandler)
	if verbose {
		log = slog.New(slog.NewJSONHandler(errOut, nil))
	}
	var r drill.Report
	switch cmd {
	case "version":
		fmt.Fprintf(out, "revault 0.1.0-dev %s %s/%s\nimage %s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, sandbox.Image)
		return 0
	case "init":
		c := config.Defaults()
		c.Backup.Path = backup
		if captured != "" {
			t, err := time.Parse(time.RFC3339, captured)
			if err != nil || t.IsZero() {
				fmt.Fprintln(errOut, "expected an RFC3339 capture time")
				return 2
			}
			c.Backup.CapturedAt = t
		}
		if err := config.Write(path, c); err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		fmt.Fprintln(out, "Created", path, "with an accessibility check. Add data checks before relying on this policy.")
		return 0
	case "generate":
		if orders < 1 || orders > fixture.MaxOrders {
			fmt.Fprintln(errOut, "orders must be between 1 and 1000000")
			return 2
		}
		if err := os.Mkdir(dir, 0700); err != nil {
			fmt.Fprintln(errOut, "choose a new, writable directory")
			return 2
		}
		c, result := drill.Generate(ctx, dir, "healthy", orders, log)
		if result.ExitCode != 0 {
			// Remove only the new directory, and only if it is still empty.
			_ = os.Remove(dir)
			result.Print(errOut)
			return result.ExitCode
		}
		c.Backup.Path = filepath.Base(c.Backup.Path)
		target := filepath.Join(dir, "revault.yaml")
		if err := config.Write(target, c); err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		fmt.Fprintln(out, "Created synthetic shop.dump and", target)
		return 0
	case "demo":
		r = drill.Demo(ctx, scenario, orders, log)
	case "verify":
		c, err := config.Load(path)
		if err != nil {
			r = drill.NewReport()
			r.Fail(2, "configuration", "input", "cannot load policy; check YAML, paths and required fields in docs/configuration.md")
		} else {
			r = drill.Verify(ctx, c, "", log)
		}
	}
	log.Info("drill finished", "drill_id", r.ID, "exit_code", r.ExitCode, "passed", r.Passed, "failed", r.Failed)
	if format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			fmt.Fprintln(errOut, "could not write report")
			return 5
		}
	} else {
		r.Print(out)
	}
	return r.ExitCode
}
