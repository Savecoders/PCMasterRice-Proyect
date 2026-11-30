# E-commerce storefront — Phase 2

Tecnosmart's demo storefront runs beside the Go API. You can browse and filter the catalog, save a cart across reloads, create an **unpaid test order**, and check its status. It does not connect to ERP, RabbitMQ, or Stripe.

## Run locally

Requires the project's pinned Node.js 24.18.0, pnpm 12.21.0 and Go 1.27.4, Python 3, and a local Docker daemon with `postgres:18` and `redis:7-alpine` cached. Use local credentials only; never reuse an account password.

From the repository root:

```bash
cd apps/ecommerce-web
pnpm install --frozen-lockfile
pnpm build
cd ../ecommerce-api
read -rsp 'Demo shopper password (24+ characters): ' COMMERCE_DEMO_BUYER_PASSWORD; printf '\n'
read -rsp 'Other demo account password (different): ' COMMERCE_DEMO_OTHER_PASSWORD; printf '\n'
export COMMERCE_DEMO_BUYER_PASSWORD COMMERCE_DEMO_OTHER_PASSWORD
bash scripts/storefront-demo.sh run
```

Open the loopback URL it prints and sign in as `demo-shopper` or `demo-other` with the respective password. The runner creates a fresh database, applies the three migrations and synthetic fixtures, and uses ephemeral host ports. It removes only the two containers and processes it started. The two cached image defaults can be overridden with `STOREFRONT_PG_IMAGE` and `STOREFRONT_REDIS_IMAGE`. No images are pulled by the runner.

The `demo-shopper` order history includes confirmed, pending, and compensated examples. An order you create cannot be paid in this phase. Prices and availability come from Go; only Go reads PostgreSQL or Redis. Its demo routes require a separate short-lived server credential, not the browser's Better Auth cookie. The runner sets `BETTER_AUTH_URL` and generates a `BETTER_AUTH_SECRET` distinct from `COMMERCE_API_SECRET`.

Better Auth keeps the two fixture accounts and sessions in memory. Restarting the web process signs everyone out; public registration and account modification are disabled. Sign in again if you were using a previous demo session. Both apps bind to loopback; this is not production identity or payments.

## Verify

```bash
# apps/ecommerce-web
pnpm typecheck
pnpm lint
pnpm build
PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/playwright" pnpm exec playwright install --only-shell chromium
# apps/ecommerce-api (uses generated disposable credentials)
bash scripts/storefront-demo.sh test
```

The last command exercises Go under the race detector and Playwright against the built storefront. Browser measurements are local, not real-user Core Web Vitals percentiles. No production credentials, external services, or native reviews are required.
