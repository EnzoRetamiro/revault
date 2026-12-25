# Troubleshooting

Capture `revault version`, `docker version`, the drill ID, the process exit
code and the redacted report. Add `--verbose` to separate execution stages
on stderr. Database errors are deliberately summarized to avoid leaking
row data. Debug only with a reviewed synthetic reproduction.

| Symptom | First action |
| --- | --- |
| Cannot load policy | Check file location, case-sensitive keys, a single YAML document, positive durations and qualified identifiers. Compare with [configuration](configuration.md). |
| Missing file or future date | Resolve the path from the YAML directory. Compare UTC clocks and verify the snapshot timestamp. |
| Dependency failure | Start Docker, inspect `docker context inspect`, select a local Linux engine and rerun setup. The CLI never pulls an image during a drill. |
| Provisioning fails | Check Docker memory, CPU and tmpfs support. The target needs a 4 GiB memory limit and a two-CPU quota. Confirm the default demo works first. |
| Restore fails | Verify the source used PostgreSQL 17 custom format. Check integrity, unsupported extensions, privilege requirements and uncompressed size. Do not escalate the loader to superuser. |
| Table missing or unreadable | Verify schema, table type, loader output and row security. An ordinary or partitioned table is required. |
| Query failed | Test the SELECT against a separate synthetic copy. Check return type, cardinality, visible schemas and row security. |
| Timeout | Identify the stage. Compare with a smaller healthy dataset. Increase a deadline only after identifying the bottleneck. |
| Checks pass but exit is 1 | Examine `violations` and the timestamp source. A missed objective is independent of database checks. |
| Exit 6 or no final report | Use the [cleanup runbook](runbooks/cleanup.md). |

A successful `pg_restore` alongside a failing business check is a useful
finding. Follow the [triage runbook](runbooks/failed-drill.md).
