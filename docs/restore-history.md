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
