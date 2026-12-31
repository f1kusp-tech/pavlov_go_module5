#!/bin/sh
set -eu

# Use a fresh container, a random localhost port and no project volumes.
password=$(openssl rand -hex 20)
container=$(docker run --rm -d -e POSTGRES_DB=petshop_test \
  -e POSTGRES_PASSWORD="$password" -p 127.0.0.1::5432 postgres:16)
trap 'docker stop "$container" >/dev/null' EXIT
trap 'exit 1' INT TERM

attempt=0
until docker exec "$container" pg_isready -q -h 127.0.0.1 -U postgres -d petshop_test; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 60 ]; then
    echo "PostgreSQL did not start in 60 seconds" >&2
    exit 1
  fi
  sleep 1
done

address=$(docker port "$container" 5432/tcp)
export DATABASE_URL="postgres://postgres:$password@$address/petshop_test?sslmode=disable"
go run ./cmd/migrator --migrations-path ./migrations
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -race -v -cover ./internal/storage/postgres
