# 002 · Start with PostgreSQL 17 custom archives

**Accepted.** One format and one tested toolchain make failures attributable
to a specific recovery procedure. A custom archive works with pg_restore
and can be streamed without passing a user-supplied SQL script to psql.

The same pinned PostgreSQL 17 image generates and restores the synthetic
fixture. The loader skips original ownership, grants and tablespaces. This
supports portable data checks while leaving production authorization and
storage placement unverified.

Physical backups and WAL replay answer different recovery questions.
Supporting them requires a timeline, a target time, compatible storage and
an independent reference for the recovered state. Cross-version restores,
other engines and plain SQL need their own acceptance tests first.
