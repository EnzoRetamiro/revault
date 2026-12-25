// Package validation runs a validated policy in one read-only psql session.
package validation

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/EnzoRetamiro/revault/internal/config"
)

type Result struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

type kind int

const (
	predicate kind = iota
	rows
	orphans
)

type probe struct {
	name, sql string
	kind      kind
	minimum   int64
}

func literal(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func qualified(s string) string {
	parts := strings.Split(s, ".")
	for i, part := range parts {
		parts[i] = `"` + strings.ReplaceAll(part, `"`, `""`) + `"`
	}
	return strings.Join(parts, ".")
}

func splitColumn(s string) (table, column string) {
	schema, rest, _ := strings.Cut(s, ".")
	table, column, _ = strings.Cut(rest, ".")
	return qualified(schema + "." + table), qualified(column)
}

func plan(c config.Config) []probe {
	checks := []probe{{name: "database", sql: "SELECT current_setting('transaction_read_only') = 'on'"}}
	for _, s := range c.Schemas {
		checks = append(checks, probe{
			name: "schema " + s,
			sql:  "SELECT EXISTS (SELECT FROM pg_namespace WHERE nspname = " + literal(s) + ")",
		})
	}
	for _, t := range c.Tables {
		table := qualified(t.Name)
		// A view with the right number of rows does not satisfy a table check.
		checks = append(checks, probe{
			name: "table " + t.Name, kind: rows, minimum: t.MinRows,
			sql: fmt.Sprintf(`SELECT CASE WHEN EXISTS (
    SELECT FROM pg_class WHERE oid = %s::regclass AND relkind IN ('r', 'p')
) THEN (SELECT count(*) FROM %s) ELSE -1 END`, literal(table), table),
		})
	}
	for _, r := range c.Relations {
		child, fk := splitColumn(r.Child)
		parent, key := splitColumn(r.Parent)
		checks = append(checks, probe{
			name: "relation " + r.Child + " -> " + r.Parent, kind: orphans,
			sql: fmt.Sprintf(`SELECT count(*) FROM %s c
WHERE c.%s IS NOT NULL AND NOT EXISTS (
    SELECT FROM %s p WHERE p.%s = c.%s
)`, child, fk, parent, key, fk),
		})
	}
	for _, ch := range c.Checks {
		// A scalar subquery rejects multiple rows or columns, and returns
		// NULL for an empty result. Only a single true boolean can pass.
		checks = append(checks, probe{name: ch.Name, sql: "SELECT (" + ch.SQL + ") IS TRUE"})
	}
	return checks
}

// Script expects a validated configuration and psql -X -qAt -v ON_ERROR_STOP=1.
// Each check shares one snapshot. Rolling back to the savepoint both recovers
// from query errors and undoes transaction-local settings changed by a check.
func Script(c config.Config) string {
	var b strings.Builder
	b.WriteString(`BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL search_path = pg_catalog, public;
SET LOCAL standard_conforming_strings = on;
SET LOCAL row_security = off;
SAVEPOINT probe;
`)
	for _, p := range plan(c) {
		// Pass the query as data so psql never interprets user text as
		// client commands or variables. Ignore errors only for this probe.
		fmt.Fprintf(&b, `\set ON_ERROR_STOP off
SELECT %s \gexec
\if :ERROR
\echo error
\endif
\set ON_ERROR_STOP on
ROLLBACK TO probe;
`, literal(p.sql))
	}
	b.WriteString("ROLLBACK;\n")
	return b.String()
}

// Parse rejects incomplete, extra or malformed results without including raw
// database output in the report. Only booleans and counts cross this boundary.
func Parse(c config.Config, output string) ([]Result, error) {
	checks := plan(c)
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(output, "\r\n", "\n"), "\n"), "\n")
	if len(lines) != len(checks) {
		return nil, errors.New("unexpected number of validation results")
	}
	results := make([]Result, len(checks))
	for i, p := range checks {
		r, err := p.result(lines[i])
		if err != nil {
			return nil, fmt.Errorf("check %q: %w", p.name, err)
		}
		results[i] = r
	}
	return results, nil
}

func (p probe) result(value string) (Result, error) {
	r := Result{Name: p.name}
	switch {
	case value == "error":
		r.Detail = "query failed"
		if p.kind == rows {
			r.Detail = "table missing or unreadable"
		}
	case p.kind == predicate:
		if value != "t" && value != "f" {
			return Result{}, errors.New("expected a boolean")
		}
		r.Passed = value == "t"
		r.Detail = strconv.FormatBool(r.Passed)
	case p.kind == rows && value == "-1":
		r.Detail = "not an ordinary or partitioned table"
	default:
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 0 {
			return Result{}, errors.New("expected a nonnegative count")
		}
		if p.kind == rows {
			r.Passed = n >= p.minimum
			r.Detail = fmt.Sprintf("rows=%d minimum=%d", n, p.minimum)
		} else {
			r.Passed = n == 0
			r.Detail = fmt.Sprintf("orphans=%d", n)
		}
	}
	return r, nil
}
