# Architecture

One invoker, one archive, one fresh target. A demo also uses a separate
source instance, which is removed before the target starts. No running
service, application credentials or persistent database is required.

```mermaid
flowchart LR
  Y["YAML contract"] --> C["Go CLI"]
  B["Local custom archive"] -->|"read only"| C
  C -->|"Docker CLI via local socket"| T
  subgraph T["Disposable container · network none"]
    L["pg_restore as rv_loader"] --> P[("PostgreSQL 17 on tmpfs")]
    R["psql as rv_reader"] -->|"read-only snapshot"| P
  end
  T -->|"booleans and counts"| C
  C --> J["Report on stdout"]
  C --> E["Exit code"]
  C -.-> V["Optional JSON log on stderr"]
```

## From file to verdict

1. [config](../internal/config/config.go) checks the policy, resolves paths
   relative to it and bounds the YAML size. [drill](../internal/drill/verify.go)
   opens one regular file for reading. A missing, empty or future-dated archive
   fails before Docker is contacted.
2. [sandbox](../internal/sandbox/sandbox.go) resolves a local Docker endpoint,
   checks the pinned image and creates a uniquely labelled container. A
   fixed [startup script](../internal/sandbox/start.sh) generates credentials,
   initializes a private cluster and starts PostgreSQL without TCP listeners.
   A readiness probe is followed by authenticated role and database setup.
3. The host streams the archive over `docker exec -i`. The loader uses a
   single transaction with ownership, ACL and tablespace restoration disabled.
   Incompatible objects or missing privileges fail the restore. No fallback
   attempts to run as the database administrator.
4. [validation](../internal/validation/validation.go) prepares one psql batch.
   A single repeatable-read snapshot keeps counts and predicates comparable.
   Savepoints contain ordinary SQL errors. The host rejects malformed or
   incomplete output. It never interprets SQL result text as a command.
5. The orchestrator evaluates objectives, removes the owned target using an
   independent deadline, then writes one report. A cleanup error takes
   precedence in the exit status while previous failures remain visible.

## Where the boundaries are

The Docker socket stays on the host. The target receives no bind mount, host
credentials, published port or external network. The database, socket and
password file use temporary filesystems. A non-root process runs with all
Linux capabilities dropped, a read-only root filesystem, a process limit of
128, a CPU limit of two cores and a memory limit of 4 GiB. The data filesystem
has a 3 GiB ceiling. Its capacity includes indexes, WAL and temporary files.
A compressed archive's size cannot predict the space needed for a restore.

The reader has broad visibility within this disposable cluster. It cannot
certify production permissions, role mappings, application behavior or backup
provenance. See [trust assumptions](../SECURITY.md).

## Why a CLI at this stage

CI, an operator or a future scheduler can consume the same exit status and
versioned report. The execution path has no database of its own to recover.
A future object-store adapter can stage an immutable local archive and pass
trusted capture metadata into the existing drill. A worker fleet would
require durable ownership and reconciliation after process death. Those are
separate engineering decisions, tracked in the [roadmap](../ROADMAP.md).
