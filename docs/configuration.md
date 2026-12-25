# Configuring a recovery drill

One YAML file registers a local PostgreSQL 17 custom archive (`pg_dump -Fc`)
and defines what a usable database must contain. Run
`revault verify --config revault.yaml` after reviewing the file.
Keep credentials and connection strings out of the configuration. The CLI
starts its own database and needs no access to the source system.

## Example

This policy assumes the synthetic shop schema. Adapt the row thresholds and
business rule to the archive under test.

```yaml
backup:
  path: ./orders.dump
  # captured_at: "2026-03-01T04:05:06Z"
timeouts:
  ready: 1m
  restore: 10m
  validation: 5m
objectives:
  rto: 5m
  rpo: 24h
schemas: [shop]
tables:
  - name: shop.customers
    min_rows: 1
  - name: shop.orders
    min_rows: 1
  - name: shop.payments
    min_rows: 1
relations:
  - child: shop.orders.customer_id
    parent: shop.customers.id
checks:
  - name: payments_match
    sql: |
      SELECT NOT EXISTS (
        SELECT FROM shop.orders o
        LEFT JOIN shop.payments p ON p.order_id = o.id
        WHERE p.amount_cents IS DISTINCT FROM o.total_cents
      )
```

The left join retains orders with missing payments. In the shop schema the
order total is non-null, so a missing payment also fails this check. A plain
inner join would hide that case. The minimum order count protects against an
empty table making `NOT EXISTS` pass trivially.

## Archive and timing

- `backup.path` is required. Relative paths resolve from the configuration
  file's directory. On Windows, use forward slashes or single-quoted paths
  such as `'C:\drills\orders.dump'`.
- Set `backup.captured_at` to the actual snapshot time in RFC 3339 with a
  timezone, preferably UTC. The commented value illustrates the format.
  If omitted, ReVault uses the file's modification time. A copy operation
  can change that time without making the data any fresher.
- Use positive Go durations with units, such as `250ms`, `90s`, `1h30m` or
  `24h`. Omitted fields inherit the defaults below.

| Key | Default | Meaning |
| --- | --- | --- |
| `timeouts.ready` | `1m` | Deadline for creating and preparing the disposable database |
| `timeouts.restore` | `10m` | Deadline for the restore operation |
| `timeouts.validation` | `5m` | Shared deadline for all validation queries |
| `objectives.rto` | `5m` | Target for provisioning through validation, excluding cleanup |
| `objectives.rpo` | `24h` | Maximum acceptable archive age at drill start |

Timeouts stop work. Objectives classify the result. A drill can complete
every query successfully and still miss an objective. Archive age alone
cannot establish actual data loss. The measured RTO interval covers only
the database exercise, excluding application startup and traffic cutover.

## Validation rules

The database access check runs even when all four lists are omitted.
Specify explicit checks before treating a pass as evidence of data quality.

| List | What passes |
| --- | --- |
| `schemas` | Each listed schema exists. |
| `tables` | Each `schema.table` is an ordinary or partitioned table with at least `min_rows` visible rows. The minimum defaults to zero. A view fails this check. |
| `relations` | Every non-null child key matches a parent key. Use `schema.table.column` for both endpoints. Add a separate check if nulls should fail. |
| `checks` | Each query returns one row with a single boolean value of `true`. |

Use unique entries in each list. Each identifier component must match
`[a-z_][a-z0-9_]{0,62}`. Check names must start with an ASCII letter or digit.
They can contain letters, digits, internal spaces, dots, underscores and
hyphens, up to 96 characters. The name `database` and the prefixes `schema `,
`table ` and `relation ` are reserved for built-in results.

Write one `SELECT` followed by whitespace, with no trailing semicolon.
ReVault rejects semicolons, backslashes, NUL bytes and SQL comment markers
anywhere in the query, even inside string literals. Qualify application
tables explicitly. The search path is `pg_catalog, public`.

The query filter checks shape only. PostgreSQL evaluates queries under a
separate reader login in a read-only repeatable-read transaction. False,
null and an empty result fail the predicate. Multiple rows, multiple columns
or a SQL error fail the check. Savepoints let later checks run after an
ordinary query error. The reader sets `row_security = off` so PostgreSQL
rejects reads subject to row-level security without granting a policy bypass.
Review both SQL and archive provenance before running
a drill, as a `SELECT` can still invoke functions or consume resources.

## File constraints

Use one YAML document of at most 1 MiB. Unknown fields, duplicate mapping
keys, nulls, aliases and merges are rejected. Omit unused lists or supply
`[]`. Use a nonnegative integer for `min_rows`.
