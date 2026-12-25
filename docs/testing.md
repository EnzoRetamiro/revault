# Test strategy

Use a local Linux Docker engine with the pinned image already pulled.
The commands below assume the repository root.

| Command | Scope |
| --- | --- |
| `make setup build` | Download the YAML dependency, pull PostgreSQL and compile the CLI |
| `make fmt` | Apply Go formatting |
| `make lint` | Check formatting and vet all packages, including integration code |
| `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 -tags integration ./...` | Run the additional static checks used in CI |
| `make test` | Unit tests without a live database |
| `make race` | Unit tests with the Go race detector and a compatible C toolchain |
| `docker compose run --rm --build checks` | Run lint and race checks under Linux without sharing the Docker socket |
| `make integration-test` | Rerun the full suite including real databases and a compiled CLI |
| `make clean` | Remove the two recognized local CLI binary names only |

On Windows, run `.\scripts\setup.ps1`, then `go test ./...` and
`go test -count=1 -tags integration -timeout 15m ./...`. Use the Compose
command for Linux race detection. A native Windows race build requires
a suitable C compiler. Commands that start Docker require daemon access.

## Scenario matrix

Run `bin/revault demo --scenario NAME --orders 1000 --format json`. A failing
scenario should produce a nonzero exit. The test harness checks the actual
process code and report, including the owned Docker label after exit.

| NAME | Injected condition | Expected observation | Exit |
| --- | --- | --- | ---: |
| `healthy` | No mutation | 16 checks pass | 0 |
| `corrupt` | Truncate the generated archive to 32 bytes | Restore fails before any check | 4 |
| `missing-table` | Drop inventory | Table and dependent relation fail | 1 |
| `missing-items` | Delete order 1's lines | Item count and `orders_have_items` fail | 1 |
| `wrong-totals` | Add one cent to order 1 and its payment | Only `order_totals_match` fails | 1 |
| `payment-mismatch` | Add one cent to the payment alone | `payments_match` fails | 1 |
| `orphan` | Drop the customer FK and set a nonexistent key | One orphan order | 1 |
| `stale` | Shift the declared timestamp back 48 hours | All checks pass, RPO proxy exceeded | 1 |
| `slow` | Set a 1 ms RTO | All checks pass, measured recovery exceeds target | 1 |
| `interrupted` | Pause the archive stream after a partial header and observe a live pg_restore before cancellation | Interrupted restore, no validation | 130 |
| `unavailable` | Request a randomly named absent image locally | Dependency fails without pulling or changing installed tools | 3 |

The slow drill lowers the budget. It does not inject a sleep or synthesize
a measured duration. The stale drill changes metadata only. The interrupted
case exercises cancellation during streaming, before applying rows.

## What to inspect

- [CLI tests](../cmd/revault/e2e_test.go) launch the binary, compare exit
  codes, inspect labels and reread the archive after both success and a
  validation deadline. To isolate one case, use
  `go test -tags integration -count=1 -run 'TestScenarios/wrong-totals' ./cmd/revault`.
- [Isolation tests](../internal/sandbox/sandbox_integration_test.go) examine
  Docker state, reader privileges, cleanup idempotence and ambiguous ownership.
- [Database tests](../internal/validation/validation_integration_test.go)
  exercise SQL errors, NULL, cardinality, data type, orphan counts, hidden
  rows and recovery after a failed query.
- [CI](../.github/workflows/ci.yml) runs on pushes and pull requests with
  read-only repository permissions. Integration tests require Docker access.
  Use ephemeral runners for untrusted code.

The suite does not simulate host power loss, every possible archive
incompatibility or malicious behavior. Benchmarks are separate from CI.
