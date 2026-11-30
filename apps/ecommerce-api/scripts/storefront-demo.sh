#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
api=$PWD
web=$(cd ../ecommerce-web && pwd -P)

usage() {
  printf 'Usage: bash scripts/storefront-demo.sh {run|test}\nUses disposable local PostgreSQL and Redis; no image pulls.\n'
}
case "${1:---help}" in
  --help|-h) usage; exit 0 ;;
  run|test) mode=$1 ;;
  *) printf 'Expected run or test; see --help.\n' >&2; exit 2 ;;
esac
if (($# != 1)); then
  printf 'Expected exactly one mode; see --help.\n' >&2
  exit 2
fi

random_secret() { python3 -c 'import secrets; print(secrets.token_hex(32))'; }
if [[ "$mode" == test ]]; then
  COMMERCE_DEMO_BUYER_PASSWORD=$(random_secret)
  COMMERCE_DEMO_OTHER_PASSWORD=$(random_secret)
else
  buyer=${COMMERCE_DEMO_BUYER_PASSWORD:-}
  other=${COMMERCE_DEMO_OTHER_PASSWORD:-}
  if [[ ${#buyer} -lt 24 || ${#buyer} -gt 256 || ${#other} -lt 24 || ${#other} -gt 256 || "$buyer" == "$other" ]]; then
    printf 'Set distinct COMMERCE_DEMO_BUYER_PASSWORD and COMMERCE_DEMO_OTHER_PASSWORD (24+ characters).\n' >&2
    exit 2
  fi
fi
export COMMERCE_DEMO_BUYER_PASSWORD COMMERCE_DEMO_OTHER_PASSWORD
export GOTOOLCHAIN=local NEXT_TELEMETRY_DISABLED=1 COMMERCE_DEMO=1
export PLAYWRIGHT_BROWSERS_PATH="$web/.cache/playwright"
[[ -x "$web/node_modules/.bin/next" ]] || { printf 'Install the locked web dependencies first.\n' >&2; exit 1; }

context=$(docker context show)
if [[ -n ${DOCKER_CONTEXT:-} || -z ${DOCKER_HOST:-} ]]; then
  endpoint=$(docker context inspect "$context" --format '{{ (index .Endpoints "docker").Host }}')
else
  endpoint=$DOCKER_HOST
fi
case "$endpoint" in
  unix://*) ;;
  *) printf 'This demo requires a local Docker Unix socket.\n' >&2; exit 1 ;;
esac
unset DOCKER_CONTEXT
export DOCKER_HOST="$endpoint"
pg_image=$(docker image inspect --format '{{.Id}}' "${STOREFRONT_PG_IMAGE:-postgres:18}")
redis_image=$(docker image inspect --format '{{.Id}}' "${STOREFRONT_REDIS_IMAGE:-redis:7-alpine}")
[[ "$pg_image" =~ ^sha256:[a-f0-9]{64}$ && "$redis_image" =~ ^sha256:[a-f0-9]{64}$ ]]

umask 077
scratch=$(mktemp -d)
pg=''; redis=''; api_pid=''; web_pid=''
cleanup() {
  set +e
  for pid in "$web_pid" "$api_pid"; do
    if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null; wait "$pid" 2>/dev/null; fi
  done
  for id in "$redis" "$pg"; do
    if [[ "$id" =~ ^[a-f0-9]{64}$ ]]; then docker stop --time 5 "$id" >/dev/null; fi
  done
  rm -f -- "$scratch/api" "$scratch/api.log" "$scratch/web.log"
  rmdir -- "$scratch"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Compile before creating the disposable services. No runtime installs.
go build -mod=readonly -o "$scratch/api" ./cmd/api
if [[ ! -s "$web/.next/BUILD_ID" ]]; then
  printf 'Build the web app with pnpm build first.\n' >&2
  exit 1
fi
password=$(random_secret)
pg=$(docker run --detach --rm --pull=never --publish 127.0.0.1::5432 \
  -e POSTGRES_DB=storefront_demo -e POSTGRES_USER=storefront_demo -e "POSTGRES_PASSWORD=$password" "$pg_image")
redis=$(docker run --detach --rm --pull=never --publish 127.0.0.1::6379 \
  "$redis_image" redis-server --save '' --appendonly no --requirepass "$password")
timeout 45 bash -c 'until docker exec "$1" pg_isready -q -h 127.0.0.1 -d storefront_demo -U storefront_demo; do sleep 1; done' _ "$pg"
{
  for file in migrations/000{1_orders_outbox,2_storefront_catalog,3_storefront_orders}.up.sql testdata/storefront.sql; do
    test -s "$file"
    # psql reads from stdin inside the container; no host paths are mounted.
    printf '\n'
    tee < "$file"
  done
} | docker exec -i "$pg" psql -qX -1 -v ON_ERROR_STOP=1 -U storefront_demo -d storefront_demo
pg_host=$(docker port "$pg" 5432/tcp)
redis_host=$(docker port "$redis" 6379/tcp)
[[ "$pg_host" =~ ^127\.0\.0\.1:[0-9]+$ && "$redis_host" =~ ^127\.0\.0\.1:[0-9]+$ ]]
export COMMERCE_PG_URL="postgres://storefront_demo:$password@$pg_host/storefront_demo?sslmode=disable"
export COMMERCE_REDIS_URL="redis://:$password@$redis_host/0"
COMMERCE_API_SECRET=$(random_secret)
BETTER_AUTH_SECRET=$(random_secret)
export COMMERCE_API_SECRET BETTER_AUTH_SECRET

# Reserve distinct local ports together; bind failures still fail closed.
read -r api_port web_port < <(python3 - <<'PY'
from socket import socket
with socket() as api, socket() as web:
    for sock in (api, web):
        sock.bind(('127.0.0.1', 0))
    print(api.getsockname()[1], web.getsockname()[1])
PY
)
export HTTP_ADDR="127.0.0.1:$api_port"
export COMMERCE_API_URL="http://$HTTP_ADDR"
export BETTER_AUTH_URL="http://127.0.0.1:$web_port"

await_http() {
  if ! timeout 30 bash -c 'until curl --fail --silent --max-time 2 --noproxy "*" "$1" >/dev/null; do kill -0 "$2" || exit 1; sleep 0.25; done' _ "$1" "$2"; then
    printf '%s did not become ready.\n' "$3" >&2
    tail -n 16 "$4" >&2
    exit 1
  fi
}

"$scratch/api" > "$scratch/api.log" 2>&1 & api_pid=$!
await_http "$COMMERCE_API_URL/healthz" "$api_pid" Go "$scratch/api.log"
(
  cd "$web"
  unset COMMERCE_PG_URL COMMERCE_REDIS_URL
  exec node node_modules/next/dist/bin/next start --hostname 127.0.0.1 --port "$web_port"
) > "$scratch/web.log" 2>&1 & web_pid=$!
await_http "$BETTER_AUTH_URL/sign-in" "$web_pid" Next.js "$scratch/web.log"

if [[ "$mode" == test ]]; then
  export COMMERCE_TEST_HTTP_URL="$COMMERCE_API_URL" STOREFRONT_TEST_URL="$BETTER_AUTH_URL"
  go test -mod=readonly -race -count=1 -v -timeout=40s ./internal/storefrontflow
  (cd "$web" && pnpm test)
else
  printf 'Local storefront: %s\nSign in with demo-shopper or demo-other and the passwords you set.\n' "$BETTER_AUTH_URL"
  wait -n "$api_pid" "$web_pid"
fi
