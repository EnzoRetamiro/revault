#!/bin/sh
# Runs as the image's postgres user on disposable tmpfs mounts.
set -eu
umask 077
password() {
    od -An -N32 -tx1 /dev/urandom | tr -d ' \n'
}
for role in postgres rv_loader rv_reader; do
    secret=$(password)
    test "${#secret}" = 64
    printf '*:*:*:%s:%s\n' "$role" "$secret" >> "$PGPASSFILE"
done
sed -n '1s/.*://p' "$PGPASSFILE" > /tmp/initpw
initdb --no-instructions --encoding=UTF8 --locale=C --auth-local=scram-sha-256 \
    --auth-host=reject --pwfile=/tmp/initpw >/dev/null
rm /tmp/initpw
exec postgres -c listen_addresses= -c jit=off -c work_mem=32MB -c log_min_error_statement=panic
