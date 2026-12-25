# Changelog

## Unreleased

- Added a daily GitHub Actions drill comparing two synthetic PostgreSQL
  restores and recording results in a rolling 30-entry history.
- Added local registration and verification of PostgreSQL 17 custom archives.
- Added disposable Linux containers, bounded stages, ownership checks and
  independent cleanup after cancellation.
- Added read-only schema, row, orphan and business-rule checks with explicit
  failure on row-security-filtered reads.
- Added text and JSON reports, stage logs and objective comparisons.
- Added a deterministic shop generator, eleven drill scenarios, benchmark
  scripts, unit tests and Docker-backed integration tests.

No production release or hosted CI result is asserted here.
