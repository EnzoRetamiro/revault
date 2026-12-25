//go:build integration

package validation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/EnzoRetamiro/revault/internal/config"
	"github.com/EnzoRetamiro/revault/internal/sandbox"
)

func TestReadOnlySnapshot(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	db := sandbox.New()
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := db.Start(ctx, false); err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(ctx, `
CREATE SCHEMA shop;
CREATE TABLE shop."order" (buyer int);
CREATE TABLE shop.customer (id int PRIMARY KEY);
INSERT INTO shop."order" VALUES (1), (2), (NULL);
INSERT INTO shop.customer VALUES (1);
CREATE TABLE shop.exceptions (id int);
INSERT INTO shop.exceptions VALUES (1);
ALTER TABLE shop.exceptions ENABLE ROW LEVEL SECURITY;
CREATE VIEW shop.summary AS SELECT count(*) FROM shop."order";`); err != nil {
		t.Fatal(err)
	}

	// With the default row security setting this query appears to pass,
	// because the reader cannot see the exception. Fail closed instead.
	const noExceptions = "SELECT NOT EXISTS (SELECT FROM shop.exceptions)"
	visible, err := db.Validate(ctx, noExceptions+";")
	if err != nil || strings.TrimSpace(visible) != "t" {
		t.Fatalf("expected a row hidden by the default policy, got %q, %v", visible, err)
	}

	c := config.Defaults()
	c.Backup.Path = "unused.dump"
	c.Schemas = []string{"shop", "absent"}
	c.Tables = []config.Table{
		{Name: "shop.order", MinRows: 3},
		{Name: "shop.summary"},
		{Name: "shop.missing"},
		{Name: "shop.exceptions"},
	}
	c.Relations = policy().Relations
	c.Checks = []config.Check{
		{Name: "no_exceptions", SQL: noExceptions},
		{Name: "empty", SQL: "SELECT true WHERE false"},
		{Name: "unknown", SQL: "SELECT NULL::boolean"},
		{Name: "text", SQL: "SELECT 'true'::text"},
		{Name: "many_rows", SQL: "SELECT true UNION ALL SELECT true"},
		{Name: "many_columns", SQL: "SELECT true, true"},
		{Name: "syntax", SQL: "SELECT 'unterminated"},
		{Name: "write_mode", SQL: "SELECT set_config('transaction_read_only', 'off', true) IS NOT NULL"},
		{Name: "change_path", SQL: "SELECT set_config('search_path', 'pg_catalog', true) IS NOT NULL"},
		{Name: "snapshot", SQL: `SELECT current_setting('search_path') = 'pg_catalog, public'
    AND current_setting('transaction_isolation') = 'repeatable read'
    AND current_setting('transaction_read_only') = 'on'`},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := db.Validate(ctx, Script(c))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(c, out)
	if err != nil {
		t.Fatal(err)
	}
	want := []Result{
		{"database", true, "true"},
		{"schema shop", true, "true"},
		{"schema absent", false, "false"},
		{"table shop.order", true, "rows=3 minimum=3"},
		{"table shop.summary", false, "not an ordinary or partitioned table"},
		{"table shop.missing", false, "table missing or unreadable"},
		{"table shop.exceptions", false, "table missing or unreadable"},
		{"relation shop.order.buyer -> shop.customer.id", false, "orphans=1"},
		{"no_exceptions", false, "query failed"},
		{"empty", false, "false"},
		{"unknown", false, "false"},
		{"text", false, "query failed"},
		{"many_rows", false, "query failed"},
		{"many_columns", false, "query failed"},
		{"syntax", false, "query failed"},
		{"write_mode", false, "query failed"},
		{"change_path", true, "true"},
		{"snapshot", true, "true"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d checks, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("check %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
