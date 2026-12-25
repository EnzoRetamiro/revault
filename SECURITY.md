# Security and trust assumptions

ReVault is experimental. Use synthetic data, reviewed policies and a
dedicated local Linux Docker engine or Docker Desktop with Linux containers.
Keep the Docker context stable. ReVault accepts local Unix sockets and
Windows named pipes only. A local socket can still proxy to a remote system.
Check what it actually controls before starting a drill.

## Restoring a dump executes code

PostgreSQL documents that [restoring an archive can run code chosen by the
source database's superusers](https://www.postgresql.org/docs/17/app-pgrestore.html).
Treat the archive as untrusted input. Verify provenance and review its contents
in a separate, disposable environment before using it. Never run a suspected
hostile dump on a workstation or a shared CI runner. Use a disposable VM,
without secrets or access to sensitive networks, for stronger isolation.
Keep PostgreSQL, Docker, the host and the pinned image up to date.

- ReVault does not accept a database URL. It never needs a live source
  connection. The host opens the registered regular file read-only. Protect
  the policy and archive directory from concurrent replacement and mutation.
- The [none network driver](https://docs.docker.com/engine/network/drivers/none/)
  leaves loopback only. No host paths, Docker socket or ports reach the
  sandbox. User namespaces and a separate kernel are not guaranteed.
- Container startup creates independent random passwords in a private tmpfs.
  The fixed bootstrap alone runs as the cluster administrator. The restore
  login can create objects within the drill database. The separate reader
  uses [pg_read_all_data](https://www.postgresql.org/docs/17/predefined-roles.html),
  read-only transactions and no temporary-table privilege. Reads that would
  silently filter rows through RLS fail. Restored functions, type operators
  and security-definer objects remain a trust boundary. A SELECT is capable
  of resource consumption and side effects.
- Database stderr and container logs are suppressed. Host reports include
  configured names and counts. Keep secrets and personal information out of
  names, input paths, queries, CI artifacts and bug reports. A Docker
  administrator or a compromised host can access a live container.
- Time and resource caps reduce exposure to mistakes. They do not prevent
  every denial of service or guarantee cleanup after daemon failure, power
  loss or a hard kill. Temporary memory can be swapped to disk. Follow the
  [cleanup runbook](docs/runbooks/cleanup.md) after an incomplete drill.

## Reporting an issue

Use the repository's private vulnerability reporting channel if enabled,
or contact the maintainer privately through the profile linked from the
repository. Do not include real archives, credentials or sensitive SQL.
Provide a synthetic reproduction, tool versions and the affected commit.
No supported release or security response SLA has been established.
