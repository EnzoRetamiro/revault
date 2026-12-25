# Reading a drill report

A passing drill means the supported archive restored, every declared check
passed, both measured intervals were within their configured limits, and
cleanup succeeded. An empty validation policy checks database access only.
It cannot establish that the database contains the expected business data.

## Timing contract

```mermaid
flowchart LR
    A["Open and stat"] --> B["Provision"]
    B --> C["Restore"]
    C --> D["Validate"]
    D --> E["Cleanup"]
    B -.-> F["RTO interval starts"]
    D -.-> G["RTO interval ends"]
```

Durations are decimal milliseconds measured with Go's monotonic clock.
Timestamps and age use wall time. Time comparisons use unrounded durations.

| JSON field | Boundary |
| --- | --- |
| `backup.bytes` | File length on the open handle, before restore |
| `backup.age_ms` | Verification start minus snapshot timestamp |
| `timings.provision_ms` | Docker context and image check through authenticated setup |
| `timings.restore_ms` | Launch of the restore command through its exit, including streaming |
| `timings.validation_ms` | Check script creation, SQL execution and response parsing |
| `timings.recovery_ms` | Elapsed from start of provisioning to a complete validation result |
| `timings.cleanup_ms` | Attempt to reconcile and release the sandbox |
| `timings.total_ms` | Entire verification including archive preflight and cleanup |

A stage that never started has a null duration. An interrupted stage records
time spent attempting it. A failed restore or incomplete validation leaves
`recovery_ms` null. A complete run with failed predicates has a measured
interval, but its database failed acceptance. Always check `exit_code`,
`restore_succeeded`, `failed`, `violations` and `failures` together.

For a successful demo setup the clock excludes synthetic source creation,
dump generation and host-side fixture disposal. If generation itself fails,
the report describes that attempt, with no target recovery interval. YAML
loading, process startup and report serialization are outside verification.

## Objectives and evidence

- **RTO.** Compare `recovery_ms` with `rto` only when validation completes.
  The interval measures this database drill. Incident detection, backup
  retrieval, application startup, cache warmup and traffic cutover are
  outside it. A fast broken database is still a failed drill.
- **RPO.** Compare archive age with `rpo`. Prefer an independently recorded
  `captured_at` for the database snapshot. File modification time is a weak
  fallback. Copying an old file may reset it. A stale demo deliberately shifts
  the timestamp and reports `age_source: simulated`. ReVault has no independent
  source transaction watermark, so it cannot estimate actual data loss.
- Equality meets the objective. Exceeding an objective records `rto` or
  `rpo` in `violations`. A stale archive still proceeds through restoration.
  An operational error can override the objective exit code without deleting
  its evidence. Timeouts bound work independently of the objectives.

## CI contract

`--format json` writes one report with `report_version: 1` for accepted demo
or verify invocations. Argument parsing errors print usage on stderr. Use
`--verbose` for separate JSON stage logs. Check names identify which policy
assertion to investigate. SQL errors are deliberately summarized.

| Exit | Meaning |
| ---: | --- |
| 0 | All required checks and objectives passed |
| 1 | Check failure or objective violation |
| 2 | Invalid argument, policy or input file |
| 3 | Dependency, provisioning or fixture environment failure |
| 4 | Restore command failed |
| 5 | Incomplete validation session or report output error |
| 6 | Resource cleanup could not be confirmed |
| 124 | Stage deadline exceeded |
| 130 | Cancellation or interrupted demo |

Capture the process status before parsing a JSON report. After a hard kill
or a broken output pipe, a report may be absent. Treat missing evidence as
an incomplete drill.
