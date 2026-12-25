# PostgreSQL recovery measurements

These are local observations from three consecutive healthy drills. Each
drill generated a new synthetic archive and restored it into a new target.
The measured interval excludes fixture generation. The image was already
present, host caches were not flushed and the machine was not dedicated.
Some integration tests overlapped with preparation of the first archive.
Three samples are insufficient for a tail-latency estimate or capacity plan.

## Environment

- Windows 11 Home 10.0.26300, Intel Core i5-12450H, 8 physical cores,
  12 logical CPUs and 34,046,550,016 bytes of physical memory.
- Docker Desktop, Engine 29.9.3, Linux backend with 12 logical CPUs and
  16,616,529,920 bytes of memory available to Docker.
- Per sandbox, two CPUs, a 4 GiB memory limit and a 3 GiB tmpfs for data.
  These numbers do not characterize a disk-backed production system.
- Go 1.26.12 windows/amd64, PostgreSQL 17.12, Git commit `f353fbc`,
  clean working tree at benchmark start. [Full metadata](evidence/metadata.txt)
  includes the image digest and full commit ID.

## Workload and results

The deterministic generator produced 250,000 customers, 50,000 products,
50,000 inventory records, 1,000,000 orders, 1,999,999 order items and
1,000,000 payments. Each compressed archive was 40,288,174 bytes. Fixed
logical rows do not imply byte-identical archive headers. Each report shows
16 passing checks, no violations, successful cleanup and process exit 0.

All durations below are seconds, rounded independently to three decimals.

| Raw run | Provision | Restore | Validate | Through validation | Cleanup | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [1](evidence/run-1.json) | 2.195 | 7.119 | 8.225 | 17.540 | 0.358 | 17.899 |
| [2](evidence/run-2.json) | 1.532 | 7.362 | 7.493 | 16.387 | 0.555 | 16.943 |
| [3](evidence/run-3.json) | 1.995 | 7.155 | 7.351 | 16.501 | 0.534 | 17.035 |
| Median | 1.995 | 7.155 | 7.493 | 16.501 | 0.534 | 17.035 |

Medians are computed per column. Recovery includes time between stages.
Summing the median stages will not generally reproduce the median interval.
Validation took roughly as long as restoration on this workload. A budget
based on pg_restore alone would omit a substantial part of this drill.

## Reproduce

From a clean checkout after setup, on Linux run

```sh
ORDERS=1000000 RUNS=3 make benchmark
```

On Windows PowerShell run

```powershell
.\scripts\setup.ps1
$env:ORDERS = '1000000'
$env:RUNS = '3'
.\scripts\benchmark.ps1
```

Start with 10,000 orders and one run on a small machine. The scripts use
those defaults when the environment variables are unset. They write a new
directory under `results/` with metadata and one JSON report per attempt.
They stop on the first failure and preserve its report. Keep failed runs
when investigating memory or timeout limits.

Compare like-for-like dataset sizes, image digests, limits and storage.
Disable unrelated heavy jobs, state the cache policy and use more
repetitions before making performance decisions. For stage definitions,
see the [recovery model](recovery-model.md).
