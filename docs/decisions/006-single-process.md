# 006 · Keep the orchestration in one process

**Accepted.** A local operator and a CI job both need a bounded operation,
a stable exit code and an inspectable report. The CLI owns its resources
and can make cleanup part of the final result.

The Docker CLI adds process startup overhead, which is included in the
measurements. It avoids embedding a daemon API client and a second
configuration mechanism. Docker Compose supplies an optional development
environment for race tests. Direct Docker calls give individual drill
instances explicit identities and independent cleanup.

An API, queue and worker fleet would introduce job leases, persistent
state and distributed cleanup before there is demand for concurrency.
Revisit when independent scheduling, history or multi-host execution
requires durable coordination. Process death currently requires operator
reconciliation.
