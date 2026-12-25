# ReVault

[![Daily restore drill](https://github.com/EnzoRetamiro/revault/actions/workflows/daily-restore.yml/badge.svg)](https://github.com/EnzoRetamiro/revault/actions/workflows/daily-restore.yml)

**A PostgreSQL backup can restore cleanly and still contain the wrong order total.**

ReVault is a Go CLI for running recovery drills against local PostgreSQL 17
custom archives. It provisions an isolated database, restores the archive,
runs a read-only validation policy and returns a report and a CI exit code.
It takes no production connection string.

## A one-cent failure

Both synthetic backups below contain 1,000 orders. In the second one, a
single order total and its corresponding payment are one cent too high.
The two records agree. Recomputing the total from the order lines catches
the discrepancy.

| Recorded result | [Healthy archive](docs/evidence/healthy.json) | [Incorrect total](docs/evidence/wrong-totals.json) |
| --- | ---: | ---: |
| Restore succeeded | Yes | Yes |
| Schema, table counts and relationships | Pass | Pass |
| Payments match stored totals | Pass | Pass |
| Line items match stored totals | Pass | **Fail** |
| Checks passed | 16 / 16 | 15 / 16 |
| CLI exit | 0 | 1 |

The [fixture](internal/fixture/fixture.go) contains both the mutation and
the reconciliation query. The [daily drill](https://github.com/EnzoRetamiro/revault/actions/workflows/daily-restore.yml)
recreates both backups and checks that only this result changes. The
[restore history](docs/restore-history.md) links each day's measurements
to the tested revision and run summary.

## Run both drills

Use Go 1.26, Git and a local Docker Engine running Linux containers. Allow
at least two CPUs and enough free memory for a container capped at 4 GiB.
Setup downloads a pinned PostgreSQL image. No host PostgreSQL installation,
cloud account or database credentials are required.

**Linux with GNU Make**

```sh
make setup build
bin/revault demo
bin/revault demo --scenario wrong-totals --format json
```

**Windows PowerShell with Docker Desktop**

```powershell
.\scripts\setup.ps1
.\bin\revault.exe demo
.\bin\revault.exe demo --scenario wrong-totals --format json
$LASTEXITCODE
```

The second command that runs a drill should exit **1**. Find
`"restore_succeeded": true` and the failed `order_totals_match` check in
the report. Run `demo --help` for the other scenarios. Add `--verbose`
for JSON stage logs on stderr. The report stays on stdout.

## Inspect or change the policy

Create a persistent synthetic archive and a matching YAML policy in a
new directory, then run verification independently of generation.

```sh
bin/revault generate --dir shop --orders 10000
bin/revault verify --config shop/revault.yaml
```

Increase the minimum row count for `shop.orders` to 10001 in the generated
YAML. Verify the same file again. The row check should fail and the dump
should remain unchanged.

For an existing, reviewed local `pg_dump -Fc` archive, use
`bin/revault init --backup backup.dump`. This creates a new `revault.yaml`
with an accessibility check. Specify the snapshot time and add the expected
schemas, tables, relations and business rules before relying on a pass.
See the [configuration reference](docs/configuration.md).

## Execution and measurement

```mermaid
flowchart LR
    A["Local archive + YAML"] --> B["Provision a private target"]
    B --> C["Restore as loader"]
    C --> D["Validate as reader"]
    D --> E["Release target"]
    C -->|failure| E
    B -->|failure| E
    E --> F["Report + exit code"]
```

ReVault complements repository and file-integrity tools such as
[pgBackRest](https://pgbackrest.org/command.html#command-verify) and
[pg_verifybackup](https://www.postgresql.org/docs/17/app-pgverifybackup.html).
Those tools address different backup formats. ReVault exercises a logical
restore and checks what the recovered database can answer.

Three local drills with **one million synthetic orders** each passed all
16 checks. Median time from provisioning through validation was **16.50 s**
on a two-CPU container using memory-backed storage. See [measurements,
hardware and raw reports](docs/benchmarks.md) before comparing results.

The RTO comparison covers the database drill through validation. Archive
age is a proxy for RPO. Neither establishes application recovery time or
actual data loss. [Timing boundaries and exit codes](docs/recovery-model.md)
are part of the report contract.

## Scope and trust

This is an experimental local engine. The supported path uses PostgreSQL 17
custom archives without privileged dependencies. Ownership, original grants,
tablespace layout, WAL replay and application startup are outside the drill.
Restoring a dump executes code. Use reviewed synthetic inputs on a trusted
local Docker host. Read the [security model](SECURITY.md) before importing
any archive.

| For reviewers | For operators |
| --- | --- |
| [Architecture](docs/architecture.md) · [Decision records](docs/decisions/) | [Eleven scenarios](docs/testing.md) · [Troubleshooting](docs/troubleshooting.md) |
| [Contributing](CONTRIBUTING.md) · [Acceptance plan](docs/phase-1.md) | [Failed drill](docs/runbooks/failed-drill.md) · [Cleanup](docs/runbooks/cleanup.md) |
| [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) | [MIT license](LICENSE) |
