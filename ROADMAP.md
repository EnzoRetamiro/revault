# Roadmap

The current scope is [Phase 1](docs/phase-1.md). Later phases are proposals.
There is no hosted service or promised delivery schedule.

| Phase | Engineering question | Evidence required to advance |
| --- | --- | --- |
| 1 · Local drills | Can a restored PostgreSQL database satisfy a declared contract? | Real restore, meaningful failures, independent cleanup and repeatable measurements |
| 2 · Cloud inputs | Can an immutable object be retrieved and verified safely? | Start with MinIO, object version, digest and snapshot metadata. Then test S3 with scoped IAM, Terraform, teardown and budget limits before temporary cloud targets. |
| 3 · Operations | How often do drills fail and who needs to act? | Scheduled jobs, retained reports, Prometheus metrics, Grafana views, alerts and incident runbooks |
| 4 · Distributed execution | Can a failed worker be replaced without duplicating work? | Durable queue, job leases, idempotency, concurrency limits, bounded retries and backoff |
| 5 · Management | Who may request, inspect or audit a drill? | Authenticated REST and OpenAPI contracts, RBAC, audit history and a React/TypeScript interface for comparing runs |
| 6 · Recovery depth | Which point in time and location are recoverable? | PostgreSQL WAL replay with trusted watermarks, then evaluate MySQL, Kubernetes, additional regions, cost and provider trade-offs |

Before storing real archives, review isolation, encryption, privileged runner
access and retention. Before adding a scheduler, make crash reconciliation
durable and test daemon outages.
