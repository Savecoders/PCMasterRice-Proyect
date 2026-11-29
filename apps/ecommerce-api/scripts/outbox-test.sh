#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."

case "${1:---help}" in
  test|bench) mode=$1 ;;
  --help|-h) printf 'Usage: bash scripts/outbox-test.sh {test|bench}\nStarts isolated PostgreSQL and RabbitMQ from local images; no pulls.\n'; exit 0 ;;
  *) printf 'Expected test or bench; see --help.\n' >&2; exit 2 ;;
esac
if (( $# != 1 )); then
  printf 'Expected exactly one mode; see --help.\n' >&2
  exit 2
fi

context=$(docker context show)
if [[ -n "${DOCKER_CONTEXT:-}" || -z "${DOCKER_HOST:-}" ]]; then
  endpoint=$(docker context inspect "$context" --format '{{ (index .Endpoints "docker").Host }}')
else
  endpoint=$DOCKER_HOST
fi
case "$endpoint" in
  unix://*) ;;
  *) printf 'This test requires a local Docker Unix socket.\n' >&2; exit 1 ;;
esac
# Pin the inspected endpoint. Do not let ambient context override it on a later call.
unset DOCKER_CONTEXT
export DOCKER_HOST=$endpoint

pg_image=$(docker image inspect --format '{{.Id}}' "${OUTBOX_PG_IMAGE:-postgres:18}")
broker_image=$(docker image inspect --format '{{.Id}}' "${OUTBOX_RABBIT_IMAGE:-rabbitmq:3.10.5-management}")
[[ "$pg_image" =~ ^sha256:[a-f0-9]{64}$ && "$broker_image" =~ ^sha256:[a-f0-9]{64}$ ]]
password=$(python3 -c 'import secrets; print(secrets.token_hex(20))')
pg=''
broker=''
cleanup() {
  for id in "$broker" "$pg"; do
    if [[ "$id" =~ ^[a-f0-9]{64}$ ]]; then
      docker stop --time 5 "$id" >/dev/null || printf 'Could not stop test container %s\n' "$id" >&2
    fi
  done
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

pg=$(docker run --detach --rm --pull=never --publish 127.0.0.1::5432 \
  -e POSTGRES_DB=outbox_test -e POSTGRES_USER=outbox_test -e "POSTGRES_PASSWORD=$password" \
  "$pg_image")
broker=$(docker run --detach --rm --pull=never --publish 127.0.0.1::5672 \
  -e RABBITMQ_DEFAULT_VHOST=outbox_test -e RABBITMQ_DEFAULT_USER=outbox_test \
  -e "RABBITMQ_DEFAULT_PASS=$password" "$broker_image")

timeout 60 bash -c 'until docker exec "$1" pg_isready -h 127.0.0.1 -q; do sleep 1; done' _ "$pg"
timeout 60 bash -c 'until docker exec "$1" rabbitmq-diagnostics -q check_port_listener 5672 >/dev/null 2>&1; do sleep 1; done' _ "$broker"
pg_address=$(docker port "$pg" 5432/tcp)
rabbit_address=$(docker port "$broker" 5672/tcp)
[[ "$pg_address" =~ ^127\.0\.0\.1:[0-9]+$ && "$rabbit_address" =~ ^127\.0\.0\.1:[0-9]+$ ]]
export OUTBOX_TEST_PG_URL="postgres://outbox_test:$password@$pg_address/outbox_test?sslmode=disable"
export OUTBOX_TEST_AMQP_URL="amqp://outbox_test:$password@$rabbit_address/outbox_test"
export GOTOOLCHAIN=local
printf 'Isolated outbox test images: PostgreSQL %s; RabbitMQ %s\n' "$pg_image" "$broker_image"

if [[ "$mode" == test ]]; then
  go test -mod=readonly -race -count=1 -v -timeout=90s ./...
else
  go test -mod=readonly -run '^$' -bench '^BenchmarkConfirmedOutboxBatch$' -benchmem -benchtime=30x -count=6 -timeout=90s ./internal/outboxflow
fi
