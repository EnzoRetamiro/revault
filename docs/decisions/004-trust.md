# 004 · Separate bootstrap, restore and validation privileges

**Accepted.** Archived database objects may contain executable code.
Using one administrative login for every stage would amplify mistakes.
The fixed bootstrap creates a non-superuser loader and a separate reader.
Configured queries run in a read-only transaction. Checks that would
silently see a row-security-filtered subset fail.

Shape checks limit input to a small SELECT convention. They cannot prove
that a function is harmless. A full SQL parser would still need to account
for functions, extensions and malicious archives. Operational trust in the
source, host and Docker daemon remains necessary.

The reader can inspect all ordinary data in the isolated cluster. A
per-table grant model could narrow that scope, but would need careful
handling of late-created objects and dependencies. See [SECURITY](../../SECURITY.md).
