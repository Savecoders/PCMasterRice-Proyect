SHELL := bash
.SHELLFLAGS := -euo pipefail -c
.ONESHELL:

COMPOSE := docker compose -f compose.dev.yml --env-file .env.dev

.DEFAULT_GOAL := help

.PHONY: help init-env up down reset-db api web dev test-e2e test-outbox bench-outbox

help: ## Show available monorepo targets
	@printf 'PcMasterPiece monorepo commands:\n\n'
	printf '  make init-env      Generate gitignored .env.dev, apps/api/.env, and apps/web/.env.local\n'
	printf '  make up            Start local Postgres (migrated + seeded) and Redis via compose.dev.yml\n'
	printf '  make down          Stop local Postgres and Redis\n'
	printf '  make reset-db      Recreate local Postgres volume and re-run migrations + seed\n'
	printf '  make api           Run Go API independently on http://127.0.0.1:8080\n'
	printf '  make web           Run Next.js storefront independently via pnpm dev on http://127.0.0.1:3000\n'
	printf '  make dev           Start infra + Go API, then Next.js once the catalog responds (Ctrl+C stops API & Web)\n'
	printf '  make test-e2e      Run isolated disposable Go + Playwright WCAG E2E suite\n'
	printf '  make test-outbox   Run isolated disposable Go + Postgres + RabbitMQ outbox tests\n'
	printf '  make bench-outbox  Run isolated disposable Go + Postgres + RabbitMQ outbox benchmark\n'

init-env: ## Create local gitignored env files if missing (never overwrites existing files)
	@umask 077
	rand() { python3 -c "import secrets; print(secrets.token_hex($$1))"; }
	kv() { [[ -f "$$1" ]] && sed -n "s/^$$2=//p" "$$1" | head -n 1 || true; }
	store_pw=$$(kv .env.dev DEV_STORE_PASSWORD); [[ -n "$$store_pw" ]] || store_pw=$$(rand 24)
	pg_port=$$(kv .env.dev POSTGRES_PORT); [[ -n "$$pg_port" ]] || pg_port=5432
	redis_port=$$(kv .env.dev REDIS_PORT); [[ -n "$$redis_port" ]] || redis_port=6379
	api_secret=$$(kv apps/api/.env COMMERCE_API_SECRET)
	[[ -n "$$api_secret" ]] || api_secret=$$(kv apps/web/.env.local COMMERCE_API_SECRET)
	[[ -n "$$api_secret" ]] || api_secret=$$(rand 32)
	auth_secret=$$(kv apps/web/.env.local BETTER_AUTH_SECRET); [[ -n "$$auth_secret" ]] || auth_secret=$$(rand 32)
	buyer_pw=$$(kv apps/web/.env.local COMMERCE_DEMO_BUYER_PASSWORD); [[ -n "$$buyer_pw" ]] || buyer_pw=$$(rand 20)
	other_pw=$$(kv apps/web/.env.local COMMERCE_DEMO_OTHER_PASSWORD); [[ -n "$$other_pw" ]] || other_pw=$$(rand 20)
	if [[ -f .env.dev ]]; then echo "kept   .env.dev"; else printf '# Local Docker Compose infrastructure env (gitignored)\nDEV_STORE_PASSWORD=%s\nPOSTGRES_PORT=%s\nREDIS_PORT=%s\n' "$$store_pw" "$$pg_port" "$$redis_port" > .env.dev; echo "wrote  .env.dev"; fi
	if [[ -f apps/api/.env ]]; then echo "kept   apps/api/.env"; else printf '# Local Go API demo env (gitignored)\nCOMMERCE_DEMO=1\nHTTP_ADDR=127.0.0.1:8080\nCOMMERCE_PG_URL=postgres://storefront_demo:%s@127.0.0.1:%s/storefront_demo?sslmode=disable\nCOMMERCE_REDIS_URL=redis://:%s@127.0.0.1:%s/0\nCOMMERCE_API_SECRET=%s\n' "$$store_pw" "$$pg_port" "$$store_pw" "$$redis_port" "$$api_secret" > apps/api/.env; echo "wrote  apps/api/.env"; fi
	if [[ -f apps/web/.env.local ]]; then echo "kept   apps/web/.env.local"; else printf '# Standard Next.js local env (gitignored)\nCOMMERCE_DEMO=1\nCOMMERCE_API_URL=http://127.0.0.1:8080\nBETTER_AUTH_URL=http://127.0.0.1:3000\nCOMMERCE_API_SECRET=%s\nBETTER_AUTH_SECRET=%s\nCOMMERCE_DEMO_BUYER_PASSWORD=%s\nCOMMERCE_DEMO_OTHER_PASSWORD=%s\n' "$$api_secret" "$$auth_secret" "$$buyer_pw" "$$other_pw" > apps/web/.env.local; echo "wrote  apps/web/.env.local"; fi

up: init-env ## Start Postgres + Redis via compose.dev.yml and apply migrations + seed if empty
	@docker info >/dev/null 2>&1 || { printf 'Docker daemon is not reachable. Start Docker first (e.g. sudo systemctl start docker).\n' >&2; exit 1; }
	$(COMPOSE) up -d --wait
	if [[ -z "$$($(COMPOSE) exec -T postgres psql -tAq -U storefront_demo -d storefront_demo -c "SELECT to_regclass('public.catalog_products');")" ]]; then
		{ for f in apps/api/migrations/000{1_orders_outbox,2_storefront_catalog,3_storefront_orders,4_catalog_specs,5_restock_waitlist,6_wishlists,7_reviews_questions,8_phase4_integration}.up.sql apps/api/seeds/storefront.sql; do test -s "$$f"; printf '\n'; cat "$$f"; done; } \
			| $(COMPOSE) exec -T postgres psql -qX -1 -v ON_ERROR_STOP=1 -U storefront_demo -d storefront_demo
		echo "seeded storefront_demo database"
	fi

down: ## Stop local Postgres + Redis
	@if [[ -f .env.dev ]]; then $(COMPOSE) down; else docker compose -f compose.dev.yml down; fi

reset-db: init-env ## Wipe Postgres volume and re-apply migrations + seed
	@$(COMPOSE) down -v
	$(MAKE) up

api: init-env ## Run Go API independently on http://127.0.0.1:8080
	@cd apps/api && set -a && source ./.env && set +a && export GOTOOLCHAIN=local && exec go run ./cmd/api

web: init-env ## Run Next.js storefront independently via pnpm dev on http://127.0.0.1:3000
	@cd apps/web && exec pnpm dev

dev: up ## Run local infra + Go API (:8080), then start Next.js (:3000) when the catalog is ready
	@scratch=$$(mktemp -d); api_pid=''; web_pid=''
	cleanup() {
		set +e
		for pid in "$$web_pid" "$$api_pid"; do
			if [[ -n "$$pid" ]]; then kill "$$pid" 2>/dev/null; wait "$$pid" 2>/dev/null; fi
		done
		rm -f -- "$$scratch/api"; rmdir -- "$$scratch"
	}
	trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM
	(cd apps/api && GOTOOLCHAIN=local go build -o "$$scratch/api" ./cmd/api)
	(cd apps/api && set -a && source ./.env && set +a && exec "$$scratch/api") & api_pid=$$!
	if ! timeout 30 bash -c 'while kill -0 "$$1" 2>/dev/null; do
		response=$$(curl --fail --silent --max-time 2 --noproxy "*" --output /dev/null \
			--write-out "%{http_code} %{content_type}" "http://127.0.0.1:8080/v1/catalog?page=1") &&
			[[ "$$response" == "200 application/json" || "$$response" == "200 application/json;"* ]] &&
			kill -0 "$$1" 2>/dev/null && exit 0
		sleep 0.25
	done; exit 1' _ "$$api_pid"; then
		printf '%s\n' 'Go storefront API not ready: GET /v1/catalog?page=1 on 127.0.0.1:8080 must return HTTP 200 JSON.' \
			'Check the API output above. Stop any old API on port 8080 and verify COMMERCE_DEMO=1 in apps/api/.env.' >&2
		exit 1
	fi
	printf '\nGo API ready:     http://127.0.0.1:8080\nNext.js starting: http://127.0.0.1:3000\n\n'
	(cd apps/web && exec node scripts/next-with-auth.ts dev) & web_pid=$$!
	wait -n "$$api_pid" "$$web_pid"

test-e2e: ## Run isolated disposable Go + Playwright WCAG 2.2 AA integration suite
	@docker info >/dev/null 2>&1 || { printf 'Docker daemon is not reachable. Start Docker first.\n' >&2; exit 1; }
	api="$$PWD/apps/api"; web="$$PWD/apps/web"
	[[ -x "$$web/node_modules/.bin/next" ]] || { printf 'Install web dependencies first (cd apps/web && pnpm install --frozen-lockfile).\n' >&2; exit 1; }
	[[ -s "$$web/.next/BUILD_ID" ]] || { printf 'Build web app first (cd apps/web && pnpm build).\n' >&2; exit 1; }
	pg_image=$$(docker image inspect --format '{{.Id}}' "$${STOREFRONT_PG_IMAGE:-postgres:18}")
	redis_image=$$(docker image inspect --format '{{.Id}}' "$${STOREFRONT_REDIS_IMAGE:-redis:7-alpine}")
	[[ "$$pg_image" =~ ^sha256:[a-f0-9]{64}$$ && "$$redis_image" =~ ^sha256:[a-f0-9]{64}$$ ]]
	umask 077; scratch=$$(mktemp -d); pg=''; redis=''; api_pid=''; web_pid=''
	cleanup() {
		set +e
		for pid in "$$web_pid" "$$api_pid"; do [[ -n "$$pid" ]] && { kill "$$pid" 2>/dev/null; wait "$$pid" 2>/dev/null; }; done
		for id in "$$redis" "$$pg"; do [[ "$$id" =~ ^[a-f0-9]{64}$$ ]] && docker stop --time 5 "$$id" >/dev/null; done
		rm -f -- "$$scratch/api" "$$scratch/api.log" "$$scratch/web.log" "$$scratch/customer.sqlite" "$$scratch/customer.sqlite-journal"; rmdir -- "$$scratch"
	}
	trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM
	(cd "$$api" && GOTOOLCHAIN=local go build -mod=readonly -o "$$scratch/api" ./cmd/api)
	rand() { python3 -c 'import secrets; print(secrets.token_hex(32))'; }
	password=$$(rand)
	pg=$$(docker run --detach --rm --pull=never --publish 127.0.0.1::5432 -e POSTGRES_DB=storefront_demo -e POSTGRES_USER=storefront_demo -e "POSTGRES_PASSWORD=$$password" "$$pg_image")
	redis=$$(docker run --detach --rm --pull=never --publish 127.0.0.1::6379 "$$redis_image" redis-server --save '' --appendonly no --requirepass "$$password")
	timeout 45 bash -c 'until docker exec "$$1" pg_isready -q -h 127.0.0.1 -d storefront_demo -U storefront_demo; do sleep 1; done' _ "$$pg"
	{ for f in "$$api"/migrations/000{1_orders_outbox,2_storefront_catalog,3_storefront_orders,4_catalog_specs,5_restock_waitlist,6_wishlists,7_reviews_questions,8_phase4_integration}.up.sql "$$api"/seeds/storefront.sql; do test -s "$$f"; printf '\n'; tee < "$$f"; done; } \
		| docker exec -i "$$pg" psql -qX -1 -v ON_ERROR_STOP=1 -U storefront_demo -d storefront_demo
	pg_host=$$(docker port "$$pg" 5432/tcp); redis_host=$$(docker port "$$redis" 6379/tcp)
	export COMMERCE_PG_URL="postgres://storefront_demo:$$password@$$pg_host/storefront_demo?sslmode=disable"
	export COMMERCE_REDIS_URL="redis://:$$password@$$redis_host/0"
	export COMMERCE_API_SECRET=$$(rand) BETTER_AUTH_SECRET=$$(rand)
	export COMMERCE_DEMO_BUYER_PASSWORD=$$(rand) COMMERCE_DEMO_OTHER_PASSWORD=$$(rand)
	export GOTOOLCHAIN=local NEXT_TELEMETRY_DISABLED=1 COMMERCE_DEMO=1 COMMERCE_AUTH_MODE= PLAYWRIGHT_BROWSERS_PATH="$$web/.cache/playwright"
	read -r api_port web_port < <(python3 -c "from socket import socket; a,w=socket(),socket(); a.bind(('127.0.0.1',0)); w.bind(('127.0.0.1',0)); print(a.getsockname()[1], w.getsockname()[1])")
	export HTTP_ADDR="127.0.0.1:$$api_port" COMMERCE_API_URL="http://127.0.0.1:$$api_port" BETTER_AUTH_URL="http://127.0.0.1:$$web_port"
	STOREFRONT_TEST_FIXTURES=1 "$$scratch/api" > "$$scratch/api.log" 2>&1 & api_pid=$$!
	timeout 30 bash -c 'until curl --fail --silent --max-time 2 --noproxy "*" "$$1" >/dev/null; do kill -0 "$$2" || exit 1; sleep 0.25; done' _ "$$COMMERCE_API_URL/healthz" "$$api_pid"
	(cd "$$web" && unset COMMERCE_PG_URL COMMERCE_REDIS_URL && exec env STOREFRONT_TEST_FIXTURES=1 node node_modules/next/dist/bin/next start --hostname 127.0.0.1 --port "$$web_port") > "$$scratch/web.log" 2>&1 & web_pid=$$!
	timeout 30 bash -c 'until curl --fail --silent --max-time 2 --noproxy "*" "$$1" >/dev/null; do kill -0 "$$2" || exit 1; sleep 0.25; done' _ "$$BETTER_AUTH_URL/sign-in" "$$web_pid"
	export COMMERCE_TEST_HTTP_URL="$$COMMERCE_API_URL" STOREFRONT_TEST_URL="$$BETTER_AUTH_URL"
	(cd "$$api" && go test -mod=readonly -race -count=1 -v -timeout=40s ./internal/storefrontflow)
	(cd "$$web" && pnpm test storefront.spec.ts social-sign-in.spec.ts catalog-compare.spec.ts pc-builder.spec.ts waitlist.spec.ts wishlists-bundles.spec.ts conversion-ux.spec.ts)
	kill "$$web_pid"; wait "$$web_pid" || true; web_pid=''
	(cd "$$web" && unset COMMERCE_PG_URL COMMERCE_REDIS_URL && exec env STOREFRONT_TEST_FIXTURES=0 STOREFRONT_AUTH_DB="$$scratch/customer.sqlite" node scripts/next-with-auth.ts start --port "$$web_port") > "$$scratch/web.log" 2>&1 & web_pid=$$!
	timeout 30 bash -c 'until curl --fail --silent --max-time 2 --noproxy "*" "$$1" >/dev/null; do kill -0 "$$2" || exit 1; sleep 0.25; done' _ "$$BETTER_AUTH_URL/sign-in" "$$web_pid"
	(cd "$$web" && pnpm test customer-account.spec.ts)

test-outbox bench-outbox: ## Run isolated disposable Go + Postgres + RabbitMQ outbox test or benchmark
	@docker info >/dev/null 2>&1 || { printf 'Docker daemon is not reachable. Start Docker first.\n' >&2; exit 1; }
	pg_image=$$(docker image inspect --format '{{.Id}}' "$${OUTBOX_PG_IMAGE:-postgres:18}")
	broker_image=$$(docker image inspect --format '{{.Id}}' "$${OUTBOX_RABBIT_IMAGE:-rabbitmq:3.10.5-management}")
	[[ "$$pg_image" =~ ^sha256:[a-f0-9]{64}$$ && "$$broker_image" =~ ^sha256:[a-f0-9]{64}$$ ]]
	password=$$(python3 -c 'import secrets; print(secrets.token_hex(20))'); pg=''; broker=''
	cleanup() { for id in "$$broker" "$$pg"; do [[ "$$id" =~ ^[a-f0-9]{64}$$ ]] && docker stop --time 5 "$$id" >/dev/null; done; }
	trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM
	pg=$$(docker run --detach --rm --pull=never --publish 127.0.0.1::5432 -e POSTGRES_DB=outbox_test -e POSTGRES_USER=outbox_test -e "POSTGRES_PASSWORD=$$password" "$$pg_image")
	broker=$$(docker run --detach --rm --pull=never --publish 127.0.0.1::5672 -e RABBITMQ_DEFAULT_VHOST=outbox_test -e RABBITMQ_DEFAULT_USER=outbox_test -e "RABBITMQ_DEFAULT_PASS=$$password" "$$broker_image")
	timeout 60 bash -c 'until docker exec "$$1" pg_isready -h 127.0.0.1 -q; do sleep 1; done' _ "$$pg"
	timeout 60 bash -c 'until docker exec "$$1" rabbitmq-diagnostics -q check_port_listener 5672 >/dev/null 2>&1; do sleep 1; done' _ "$$broker"
	pg_addr=$$(docker port "$$pg" 5432/tcp); rabbit_addr=$$(docker port "$$broker" 5672/tcp)
	export OUTBOX_TEST_PG_URL="postgres://outbox_test:$$password@$$pg_addr/outbox_test?sslmode=disable"
	export OUTBOX_TEST_AMQP_URL="amqp://outbox_test:$$password@$$rabbit_addr/outbox_test" GOTOOLCHAIN=local
	if [[ "$@" == "test-outbox" ]]; then
		(cd apps/api && go test -mod=readonly -race -count=1 -v -timeout=90s ./...)
	else
		(cd apps/api && go test -mod=readonly -run '^$$' -bench '^BenchmarkConfirmedOutboxBatch$$' -benchmem -benchtime=30x -count=6 -timeout=90s ./internal/outboxflow)
	fi
