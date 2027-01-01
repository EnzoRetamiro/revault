# PostgreSQL restore history

GitHub Actions records the first [daily drill](https://github.com/EnzoRetamiro/revault/actions/workflows/daily-restore.yml)
each day in Luxembourg, keeping the latest 30 entries here. Each run uses
two newly generated backups of 1,000 synthetic orders.

**Passed** means both restores succeeded, all 16 checks passed on the original
and only the order total check failed after adding a cent to one order and
its payment. Both test containers were removed. Failed jobs link to their logs
and omit timings.

Times cover provisioning, restoration and validation on a GitHub-hosted runner.
Runner load varies. These measurements do not represent application downtime.

| Date | Result | Original | One cent extra | Tested revision | Evidence |
| --- | --- | ---: | ---: | --- | --- |
| 2027-01-01 | Passed | 0.93 s | 1.05 s | [3d70f1c](https://github.com/EnzoRetamiro/revault/commit/3d70f1cc9fbc612f7e4b1aef255c1dbcd6af793d) | [Run 53161453225](https://github.com/EnzoRetamiro/revault/actions/runs/53161453225) |
| 2026-12-31 | Passed | 1.05 s | 1.05 s | [7503df6](https://github.com/EnzoRetamiro/revault/commit/7503df64f92c8c256e8baa6f2056695b99e3a62b) | [Run 52989327542](https://github.com/EnzoRetamiro/revault/actions/runs/52989327542) |
| 2026-12-30 | Passed | 1.25 s | 1.24 s | [d052c3c](https://github.com/EnzoRetamiro/revault/commit/d052c3c03b53dca2a3cb1485895b6f1499aa358c) | [Run 52778202195](https://github.com/EnzoRetamiro/revault/actions/runs/52778202195) |
| 2026-12-29 | Passed | 0.97 s | 0.95 s | [213ed72](https://github.com/EnzoRetamiro/revault/commit/213ed729302a66c60adf91d3f3752a6e6a59533f) | [Run 52556215147](https://github.com/EnzoRetamiro/revault/actions/runs/52556215147) |
| 2026-12-28 | Passed | 0.93 s | 1.07 s | [eb0bc5e](https://github.com/EnzoRetamiro/revault/commit/eb0bc5e3aa9103b6e414a7679f1b606560525ecc) | [Run 52351787815](https://github.com/EnzoRetamiro/revault/actions/runs/52351787815) |
| 2026-12-27 | Passed | 0.82 s | 0.82 s | [e0b2a58](https://github.com/EnzoRetamiro/revault/commit/e0b2a587d163ca1ea071053728a3281c88f9e3d5) | [Run 52123804870](https://github.com/EnzoRetamiro/revault/actions/runs/52123804870) |
| 2026-12-26 | Passed | 1.21 s | 1.10 s | [22b3ef8](https://github.com/EnzoRetamiro/revault/commit/22b3ef859c16ed0149d9b098b86f1a35c2af68a7) | [Run 51959382441](https://github.com/EnzoRetamiro/revault/actions/runs/51959382441) |
| 2026-12-25 | Passed | 0.81 s | 0.80 s | [c3f2a07](https://github.com/EnzoRetamiro/revault/commit/c3f2a07130fbe255caab1a849c68b239dcbfd730) | [Run 51839008068](https://github.com/EnzoRetamiro/revault/actions/runs/51839008068) |
