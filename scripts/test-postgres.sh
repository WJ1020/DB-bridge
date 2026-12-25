#!/usr/bin/env bash
# A disposable PostgreSQL cluster. Requires initdb and pg_ctl on PATH.
# Set DBBRIDGE_TEST_VAULT=1 to exercise a private test keychain entry too.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
work=$(mktemp -d "${TMPDIR:-/tmp}/db-bridge-pg.XXXXXXXX")
cleanup() {
    if [[ -f "$work/data/postmaster.pid" ]]; then
        pg_ctl -D "$work/data" -m fast -w stop >/dev/null || return 1
    fi
    rm -rf -- "$work"
}
trap cleanup EXIT
user="fixture_$(openssl rand -hex 8)"
port=$((49152 + RANDOM % 16384))
openssl rand -hex 24 >"$work/password"
initdb -D "$work/data" --no-locale -E UTF8 -U "$user" \
    --auth=scram-sha-256 --pwfile="$work/password" >/dev/null
pg_ctl -D "$work/data" -l "$work/server.log" -w start \
    -o "-h 127.0.0.1 -p $port -c unix_socket_directories='' -c ssl=off" >/dev/null
export DBBRIDGE_TEST_PORT="$port" DBBRIDGE_TEST_ENGINE=postgres DBBRIDGE_TEST_WRITES=1
export DBBRIDGE_TEST_DATABASE=postgres DBBRIDGE_TEST_USER="$user" DBBRIDGE_TEST_NO_TLS=1
DBBRIDGE_TEST_PASSWORD=$(<"$work/password")
export DBBRIDGE_TEST_PASSWORD
go test -count=1 ./internal/db ./internal/server -run 'TestIntegration|TestStdio' -v
