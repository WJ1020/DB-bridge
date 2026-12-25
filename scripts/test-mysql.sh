#!/usr/bin/env bash
# Run opt-in integration checks on a disposable MySQL with no mounted data.
# Set DBBRIDGE_TEST_VAULT=1 to exercise a private test keychain entry too.
set -euo pipefail
cd "$(dirname "$0")/.."
export MYSQL_DATABASE=bridge_fixture MYSQL_USER=fixture_only
MYSQL_PASSWORD=$(openssl rand -hex 24)
MYSQL_ROOT_PASSWORD=$(openssl rand -hex 24)
export MYSQL_PASSWORD MYSQL_ROOT_PASSWORD
id=$(docker run --pull=never --rm -d --tmpfs /var/lib/mysql:rw,size=512m \
  -p 127.0.0.1::3306 -e MYSQL_ROOT_PASSWORD -e MYSQL_DATABASE -e MYSQL_USER -e MYSQL_PASSWORD mysql:8.4)
trap 'docker stop --time 5 "$id" >/dev/null' EXIT
unset MYSQL_ROOT_PASSWORD
for n in {1..60}; do
    if docker exec "$id" mysqladmin ping --protocol=tcp --silent >/dev/null 2>&1; then break; fi
    sleep 1
done
port=$(docker port "$id" 3306/tcp)
export DBBRIDGE_TEST_PORT="${port##*:}" DBBRIDGE_TEST_ENGINE=mysql DBBRIDGE_TEST_WRITES=1
export DBBRIDGE_TEST_DATABASE="$MYSQL_DATABASE" DBBRIDGE_TEST_USER="$MYSQL_USER" DBBRIDGE_TEST_PASSWORD="$MYSQL_PASSWORD"
unset MYSQL_PASSWORD
export DBBRIDGE_TEST_DATABASE2=bridge_fixture_extra
docker exec -i "$id" sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysql -uroot' <<'SQL'
CREATE DATABASE bridge_fixture_extra;
CREATE TABLE bridge_fixture_extra.bridge_marker (marker_id INT PRIMARY KEY);
GRANT SELECT ON bridge_fixture_extra.* TO 'fixture_only'@'%';
SQL
go test -count=1 ./internal/db ./internal/server -run 'TestIntegration|TestStdio' -v
