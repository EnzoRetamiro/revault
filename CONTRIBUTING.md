# Contributing

Start with [the acceptance plan](docs/phase-1.md), the [architecture](docs/architecture.md)
and [security assumptions](SECURITY.md). Keep bug reports reproducible with
synthetic data. Never attach real archives, passwords or application SQL.

1. Describe the recovery property being changed and a case that currently fails.
2. Add a regression test at the narrowest useful layer. Use a real PostgreSQL
   test for database semantics, process status, interruption or cleanup.
3. Run `make setup build`, `make fmt lint test`, `make race` and
   `make integration-test`. [Windows equivalents](docs/testing.md) are available.
4. Update examples and the changelog for user-visible changes. Explain changes
   to report fields, timing boundaries, privileges or supported formats.
5. In a pull request, record the environment, commands run and any untested
   cases. Attach sanitized reports for benchmark claims.

When updating PostgreSQL, review the image digest, operating-system user ID,
data path, client compatibility and limits. Run the entire scenario matrix
before accepting an image change. Keep documentation and code in English.
