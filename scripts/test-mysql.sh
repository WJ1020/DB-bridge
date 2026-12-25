#!/usr/bin/env bash
# Run opt-in integration checks on a disposable MySQL with no mounted data.
# Set DBBRIDGE_TEST_VAULT=1 to exercise a private test keychain entry too.
set -euo pipefail
cd "$(dirname "$0")/.."
export MYSQL_DATABASE=bridge_fixture MYSQL_USER=fixture_only
MYSQL_PASSWORD=$(openssl rand -hex 24)
export MYSQL_PASSWORD
id=$(docker run --pull=never --rm -d --tmpfs /var/lib/mysql:rw,size=512m \
  -p 127.0.0.1::3306 -e MYSQL_RANDOM_ROOT_PASSWORD=yes -e MYSQL_DATABASE -e MYSQL_USER -e MYSQL_PASSWORD mysql:8.4)
trap 'docker stop --time 5 "$id" >/dev/null' EXIT
for n in {1..60}; do
    if docker exec "$id" mysqladmin ping --protocol=tcp --silent >/dev/null 2>&1; then break; fi
    sleep 1
done
port=$(docker port "$id" 3306/tcp)
export DBBRIDGE_TEST_PORT="${port##*:}" DBBRIDGE_TEST_ENGINE=mysql DBBRIDGE_TEST_WRITES=1
export DBBRIDGE_TEST_DATABASE="$MYSQL_DATABASE" DBBRIDGE_TEST_USER="$MYSQL_USER" DBBRIDGE_TEST_PASSWORD="$MYSQL_PASSWORD"
unset MYSQL_PASSWORD
go test -count=1 ./internal/db ./internal/server -run 'TestIntegration|TestStdio' -v
