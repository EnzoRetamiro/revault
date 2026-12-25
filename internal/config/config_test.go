package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func loadText(t *testing.T, data string) (Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "drill.yaml")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

func TestLoad(t *testing.T) {
	c, err := loadText(t, `
backup:
  path: ../orders.dump
  captured_at: '2026-03-01T04:05:06+01:00'
timeouts: {restore: 1h30m}
objectives: {rpo: 15m}
schemas: [shop]
tables:
  - name: shop.orders
    min_rows: 10
relations:
  - child: shop.orders.customer_id
    parent: shop.customers.id
checks:
  - name: positive totals
    sql: |
      select NOT EXISTS (
        SELECT FROM shop.orders WHERE total_cents < 0
      )
`)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Backup.CapturedAt.Equal(time.Date(2026, 3, 1, 3, 5, 6, 0, time.UTC)) {
		t.Fatalf("capture time lost timezone: %v", c.Backup.CapturedAt)
	}
	if c.Timeouts != (Timeouts{time.Minute, 90 * time.Minute, 5 * time.Minute}) ||
		c.Objectives != (Objectives{5 * time.Minute, 15 * time.Minute}) {
		t.Fatalf("unexpected defaults or overrides: %+v", c)
	}
	if len(c.Schemas) != 1 || len(c.Tables) != 1 || c.Tables[0].MinRows != 10 ||
		len(c.Relations) != 1 || len(c.Checks) != 1 {
		t.Fatalf("missing checks: %+v", c)
	}
}

func TestWriteExclusiveAndRelativeToFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "revault.yaml")
	c := Defaults()
	c.Backup.Path = "orders.dump"
	if err := Write(path, c); err != nil {
		t.Fatal(err)
	}
	modified := c
	modified.Backup.Path = "other.dump"
	if err := Write(path, modified); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second Write: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	c.Backup.Path = filepath.Join(dir, "orders.dump")
	if !reflect.DeepEqual(got, c) {
		t.Fatalf("got %+v, want %+v", got, c)
	}
}

func TestRejectInvalidYAML(t *testing.T) {
	for name, data := range map[string]string{
		"empty":            "",
		"oversized":        "#" + strings.Repeat("x", maxBytes),
		"unknown root":     "backup: {path: a}\ncheck: []",
		"unknown nested":   "backup: {path: a, password: x}",
		"duplicate key":    "backup: {path: a, path: b}",
		"null check":       "backup: {path: a}\nchecks: [null]",
		"alias":            "backup: {path: &p foo}\nschemas: [*p]",
		"two documents":    "backup: {path: a}\n---\nbackup: {path: b}",
		"empty path":       "backup: {path: '  '}",
		"date only":        "backup: {path: a, captured_at: 2026-03-01}",
		"timestamp zero":   "backup: {path: a, captured_at: '0001-01-01T00:00:00Z'}",
		"timeout units":    "backup: {path: a}\ntimeouts: {restore: 60}",
		"zero timeout":     "backup: {path: a}\ntimeouts: {ready: 0s}",
		"negative timeout": "backup: {path: a}\ntimeouts: {validation: -1s}",
		"zero RTO":         "backup: {path: a}\nobjectives: {rto: 0s}",
		"negative RPO":     "backup: {path: a}\nobjectives: {rpo: -1h}",
		"fractional rows":  "backup: {path: a}\ntables: [{name: app.t, min_rows: 1.5}]",
		"negative rows":    "backup: {path: a}\ntables: [{name: app.t, min_rows: -1}]",
		"duplicate table":  "backup: {path: a}\ntables: [{name: app.t}, {name: app.t}]",
		"duplicate schema": "backup: {path: a}\nschemas: [shop, shop]",
		"long identifier":  "backup: {path: a}\nschemas: [" + strings.Repeat("x", 64) + "]",
		"unqualified":      "backup: {path: a}\ntables: [{name: orders}]",
		"bad identifier":   "backup: {path: a}\ntables: [{name: 'app.t; SELECT true'}]",
		"bad relation":     "backup: {path: a}\nrelations: [{parent: a.t.i, child: b.i}]",
		"duplicate name":   "backup: {path: a}\nchecks: [{name: one, sql: SELECT true}, {name: one, sql: SELECT false}]",
		"reserved name":    "backup: {path: a}\nchecks: [{name: database, sql: SELECT true}]",
		"reserved prefix":  "backup: {path: a}\nchecks: [{name: table app.t, sql: SELECT true}]",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadText(t, data); err == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
}

func TestRejectUnsafeQueryShapes(t *testing.T) {
	c := Defaults()
	c.Backup.Path = "orders.dump"
	for _, q := range []string{
		"", "DELETE FROM app.t", "SELECTED true", "SELECT true; SELECT false",
		"SELECT true;", "SELECT true --", "SELECT /* comment */ true",
		"SELECT true\n\\g", "SELECT true\x00",
	} {
		c.Checks = []Check{{Name: "one", SQL: q}}
		if err := c.Validate(); err == nil {
			t.Errorf("accepted %q", q)
		}
	}
}
