#!/usr/bin/env bash
# Lance `go test ./...` dans un conteneur golang:1.22, contre un MySQL 8 jetable
# initialisé avec database/schema.sql, seed.sql et demo.sql. Rien à installer
# sur la machine à part Docker.
set -euo pipefail
cd "$(dirname "$0")"

NET=testaform_test_net
DB=testaform_test_db
PASS=test_pass

cleanup() { docker rm -f "$DB" >/dev/null 2>&1 || true; docker network rm "$NET" >/dev/null 2>&1 || true; }
trap cleanup EXIT
cleanup

docker network create "$NET" >/dev/null
docker run -d --name "$DB" --network "$NET" \
  -e MYSQL_ROOT_PASSWORD="$PASS" -e MYSQL_DATABASE=testaform \
  -v "$PWD/../database/schema.sql:/docker-entrypoint-initdb.d/01-schema.sql:ro" \
  -v "$PWD/../database/seed.sql:/docker-entrypoint-initdb.d/02-seed.sql:ro" \
  -v "$PWD/../database/demo.sql:/docker-entrypoint-initdb.d/03-demo.sql:ro" \
  mysql:8 --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci >/dev/null

echo "Attente de MySQL (initialisation du schéma)…"
for _ in $(seq 1 90); do
  if docker exec "$DB" mysql -h127.0.0.1 -uroot -p"$PASS" -e 'SELECT 1 FROM testaform.test_session LIMIT 1' >/dev/null 2>&1 \
     && [ "$(docker exec "$DB" mysql -h127.0.0.1 -uroot -p"$PASS" -N -e 'SELECT COUNT(*) FROM testaform.result' 2>/dev/null)" -gt 0 ] 2>/dev/null; then
    break
  fi
  sleep 2
done

docker run --rm --network "$NET" -v "$PWD:/src" -w /src \
  -v testaform_gomod:/go/pkg/mod \
  -e TEST_DB_HOST="$DB" -e TEST_DB_PORT=3306 -e TEST_DB_USER=root -e TEST_DB_PASSWORD="$PASS" -e TEST_DB_NAME=testaform \
  golang:1.22 go test -count=1 "${@:-./...}"
