#!/usr/bin/env bash
set -euo pipefail

day=${1:?expected a date}
history=docs/restore-history.md
[[ $day =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]]
[[ $GITHUB_RUN_ID =~ ^[0-9]+$ && $GITHUB_SHA =~ ^[a-f0-9]{40}$ ]]

if grep -qF "| $day |" "$history"; then
    exit 0
fi

case "$RESULT" in
    success)
        [[ $HEALTHY =~ ^[0-9]+\.[0-9]{2}$ && $ALTERED =~ ^[0-9]+\.[0-9]{2}$ ]]
        metrics="Passed | $HEALTHY s | $ALTERED s"
        ;;
    failure) metrics="Failed | — | —" ;;
    *) exit 1 ;;
esac

repo=https://github.com/EnzoRetamiro/revault
revision="[${GITHUB_SHA:0:7}]($repo/commit/$GITHUB_SHA)"
run="[Run $GITHUB_RUN_ID]($repo/actions/runs/$GITHUB_RUN_ID)"
row="| $day | $metrics | $revision | $run |"

# Keep the first observation per day and the 30 most recent observations.
tmp=$(mktemp)
trap 'rm -f -- "$tmp"' EXIT
awk -v row="$row" '
    /^\| ---/ { print; print row; inserted++; next }
    /^\| [0-9]/ && ++previous >= 30 { next }
    { print }
    END { if (inserted != 1) exit 1 }
' "$history" > "$tmp"
cat "$tmp" > "$history"
