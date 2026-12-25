# 005 · Measure the database drill separately from data freshness

**Accepted.** Restoring bytes into a running database is one part of recovery.
The RTO comparison includes provisioning, restore and validation. Cleanup
affects total runtime and the exit status. It is outside this recovery
interval. Failed validation can finish within budget and still reject a copy.

Backup age compares a wall-clock timestamp with the RPO policy. A file's
modification time is weak evidence, so the report labels its source.
Actual loss requires an independent transaction reference. A future design
could compare a trusted upstream watermark with one read from the restored
database. No such inference is made here.

Keeping timeouts independent of objectives lets an operator measure an
over-budget drill. See the [timing contract](../recovery-model.md).
