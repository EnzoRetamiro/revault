#!/usr/bin/env bash
set -euo pipefail

case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) exec powershell.exe -NoProfile -File scripts/benchmark.ps1 ;;
esac

orders=${ORDERS:-10000}
runs=${RUNS:-1}
if ! [[ "$orders" =~ ^[1-9][0-9]*$ && "$runs" =~ ^[1-9][0-9]*$ ]] ||
    ! [ "$orders" -le 1000000 ] || ! [ "$runs" -le 2147483647 ]; then
    echo "Expected ORDERS from 1 to 1000000 and a positive integer RUNS." >&2
    exit 2
fi

image=$(awk -F'"' '/^const Image = "/ {print $2}' internal/sandbox/sandbox.go)
postgres=$(docker image inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$image" |
    sed -n 's/^PG_VERSION=//p')
[[ -n "$postgres" ]] || { echo "Missing PostgreSQL version in pinned image." >&2; exit 1; }
engine=$(docker info --format '{{.OperatingSystem}}|{{.NCPU}}|{{.MemTotal}}|{{.ServerVersion}}')
IFS='|' read -r docker_os docker_cpus docker_memory docker_version <<< "$engine"
commit=$(git rev-parse HEAD)
status=$(git status --porcelain)
dirty=false
if [[ -n "$status" ]]; then dirty=true; fi
version=$(bin/revault version)
cpu=$(awk -F ': ' '/^(model name|Hardware)[[:space:]]*:/ {print $2; exit}' /proc/cpuinfo)
memory=$(awk '/^MemTotal:/ {printf "%.0f", $2 * 1024}' /proc/meminfo)

mkdir -p results
stamp=$(date -u +%Y%m%dT%H%M%SZ)
directory=$(mktemp -d "results/$stamp-XXXXXXXX")
echo "Benchmark results in $directory"
cat > "$directory/metadata.txt" <<EOF
started_utc=$stamp
orders=$orders
runs=$runs
os=$(uname -srm)
cpu_model=${cpu:-$(uname -m)}
logical_cpus=$(getconf _NPROCESSORS_ONLN)
memory_bytes=$memory
docker_os=$docker_os
docker_cpus=$docker_cpus
docker_memory_bytes=$docker_memory
docker_server_version=$docker_version
postgres_image=$image
postgres_version=$postgres
git_commit=$commit
git_dirty=$dirty
revault_version=$version
EOF

for ((i=1; i<=runs; i++)); do
    echo "Run $i/$runs"
    bin/revault demo --orders "$orders" --format json > "$directory/run-$i.json"
done
