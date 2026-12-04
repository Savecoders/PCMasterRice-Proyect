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

Open `http://127.0.0.1:3000`. Sign in as `demo-shopper` or `demo-other` using the passwords written to your gitignored `apps/web/.env.local` (or set your own 24+ character distinct passwords there).

- `make down` stops Postgres and Redis.
- `make reset-db` wipes the Postgres volume and reapplies migrations + seed fixtures.
- Prices and availability come from Go; only Go reads PostgreSQL or Redis. Private demo routes require a separate short-lived HS256 server credential (`COMMERCE_API_SECRET`), distinct from `BETTER_AUTH_SECRET`.
- Better Auth keeps the two fixture accounts and sessions in memory. Restarting Next.js signs everyone out; public registration and account modification are disabled.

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
make test-e2e
```
