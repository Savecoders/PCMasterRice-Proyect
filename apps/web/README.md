# E-commerce storefront — Phase 2

PcMasterPiece's demo storefront (`apps/web`) runs independently beside the Go API (`apps/api`). You can browse and filter the catalog, save a cart across reloads, create an **unpaid test order**, and check its status. It does not connect to ERP, RabbitMQ, or Stripe.

## Run locally (standard Next.js workflow)

Requires the project's pinned Node.js 24.18.0, pnpm 12.21.0, Go 1.27.4, Python 3, and Docker with `postgres:18` and `redis:7-alpine`.

From the repository root:

```bash
# 1. Generate gitignored local env files (.env.dev, apps/api/.env, apps/web/.env.local)
#    and start local Postgres (migrated + seeded) + Redis via compose.dev.yml:
make up

# 2. Run each app independently in its own terminal (or run `make dev` for both together):
# Terminal A — Go API (http://127.0.0.1:8080)
make api

# Terminal B — Standard Next.js dev server (http://127.0.0.1:3000, reads apps/web/.env.local)
cd apps/web
pnpm install --frozen-lockfile
pnpm dev
```

Open `http://127.0.0.1:3000`. Browsing is public. Customers can register with email and password without provider credentials. Google and GitHub are [optional sign-in methods](SOCIAL-AUTH.md).

If the catalog does not load, check `curl --fail 'http://127.0.0.1:8080/v1/catalog?page=1'`. A working `/healthz` with a 404 on the catalog means the Go server can be reached but its storefront routes are disabled. Stop the health-only process and use `make dev` (or `make up`, then `make api`) from the root. If you kept an existing `apps/api/.env`, verify that it sets `COMMERCE_DEMO=1`.

- `make down` stops Postgres and Redis.
- `make reset-db` wipes the Postgres volume and reapplies migrations + seed fixtures.
- Prices and availability come from Go; only Go reads PostgreSQL or Redis. Private demo routes require a separate short-lived HS256 server credential (`COMMERCE_API_SECRET`), distinct from `BETTER_AUTH_SECRET`.
- Better Auth stores local customer accounts and sessions in a private SQLite file managed by the web launcher, outside Next.js. Use `make dev` or the app's `pnpm dev` to start both. The disposable test runner uses isolated accounts; fixture identities are not offered in the storefront.

## Verify

```bash
# apps/web
cd apps/web
pnpm typecheck
pnpm lint
pnpm test:unit
pnpm build
PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/playwright" pnpm exec playwright install --only-shell chromium

# Repository root (runs isolated disposable Postgres + Redis + Go -race + Playwright WCAG 2.2 AA)
cd ../..
bash tests/dev-startup.sh
make test-e2e
```
