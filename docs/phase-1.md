# Phase 1 acceptance plan

A single Go process runs one drill at a time. It streams a local PostgreSQL 17
custom archive through Docker into a disposable database. A separate login
evaluates a declared recovery contract. The process owns the container and
releases it before returning a report. There is no production connection option.

## Milestones

1. Define a strict YAML contract. Reject unknown keys, invalid identifiers,
   ambiguous durations and invalid business queries before creating a target.
2. Run an isolated PostgreSQL target, restore a custom dump, report stage
   durations, and prove that failures and cancellation release owned resources.
3. Generate deterministic synthetic data and exercise the real CLI against
   PostgreSQL. Reconcile order totals independently of restored constraints.
4. Record machine and software details alongside measured runs. Document
   operational boundaries, failure diagnosis and design choices.

## Exit criteria

- The happy path passes every configured check, with no objective violations.
- Corruption fails restoration. Missing tables, missing items, incorrect totals,
  inconsistent payments and orphan references fail after a successful restore.
- Stale and over-budget drills distinguish objective violations from bad data.
- Loss of a dependency and interruption yield distinct machine-readable failures.
- A registered archive is unchanged by verification. No target is reachable
  through a published port. Cleanup touches only resources from the current run.
- Run formatting, vet, unit tests, race detection and real container tests.
  Record observed results separately from intended CI behavior.
- Keep the dashboard, external storage and scheduling out of this phase.
