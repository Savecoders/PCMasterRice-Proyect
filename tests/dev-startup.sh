#!/usr/bin/env bash
set -euo pipefail

makefile=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)/Makefile
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{bin,apps/api,apps/web}
touch "$scratch/apps/api/.env"

cat >"$scratch/bin/go" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == build && "$2" == -o ]]
cat >"$3" <<'API'
#!/usr/bin/env bash
echo "$$" >api.pid
exec sleep 30
API
chmod +x "$3"
EOF
cat >"$scratch/bin/pnpm" <<'EOF'
#!/usr/bin/env bash
echo 'web started'
sleep 0.2
EOF
cat >"$scratch/bin/curl" <<'EOF'
#!/usr/bin/env bash
case "${!#}" in
  http://127.0.0.1:8080/healthz) ;;
  'http://127.0.0.1:8080/v1/catalog?page=1') [[ "$CATALOG_READY" == 1 ]] || exit 22 ;;
  *) exit 2 ;;
esac
printf '200 application/json'
EOF
cat >"$scratch/bin/timeout" <<'EOF'
#!/usr/bin/env bash
shift
exec "$REAL_TIMEOUT" 1 "$@"
EOF
chmod +x "$scratch"/bin/*
export REAL_TIMEOUT=$(command -v timeout)
export PATH="$scratch/bin:$PATH"

# Exercise the public target without starting real services or using local env files.
if CATALOG_READY=0 make -C "$scratch" -f "$makefile" -o up dev >"$scratch/output" 2>&1; then
  echo 'make dev accepted the health-only API' >&2
  exit 1
fi
grep -Fq 'Go storefront API not ready' "$scratch/output"
if grep -Fq 'web started' "$scratch/output"; then
  echo 'make dev started the web before the catalog was ready' >&2
  exit 1
fi
if kill -0 "$(cat "$scratch/apps/api/api.pid")" 2>/dev/null; then
  echo 'make dev left its API running after startup failed' >&2
  exit 1
fi

CATALOG_READY=1 make -C "$scratch" -f "$makefile" -o up dev >"$scratch/output" 2>&1
grep -Fq 'Go API ready' "$scratch/output"
grep -Fq 'web started' "$scratch/output"
