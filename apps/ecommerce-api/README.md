# E-commerce API — Phase 0

Independent Go module in the PcMasterPiece e-commerce monorepo; no nested
repository. ERP stays separate. Next.js and the frozen legacy app are unaffected.
The master plan is maintained in `docs/architecture/PLAN.md` at the repository root.

## Local quick start

Use Go **1.27.4** (exact patch in `go.mod`) and golangci-lint **2.15.0**.
The builder pins the same Go release and its immutable official image digest;
CI selects Go from `go.mod`. No implicit SDK upgrades:

```sh
cd apps/ecommerce-api
export GOTOOLCHAIN=local
go version
go run ./cmd/api
```

In another terminal, `curl --fail http://127.0.0.1:8080/healthz` returns
`{"status":"ok"}` followed by a newline. The API defaults to `127.0.0.1:8080`;
`HTTP_ADDR` overrides its listener. Start the independent worker in another terminal:

```sh
cd apps/ecommerce-api
GOTOOLCHAIN=local go run ./cmd/worker
```

Both processes JSON-log startup and stop to stderr and handle SIGINT/SIGTERM.
Stop with Ctrl-C. The worker only waits for a signal; neither process requires
credentials, PostgreSQL, RabbitMQ, Redis, or Stripe in Phase 0.

## Checks

From this directory with `GOTOOLCHAIN=local` exported:

```sh
go test -short ./...
go test -race ./...
go vet ./...
golangci-lint run --no-config
```

Race tests require a supported C toolchain. CI runs these checks and builds both
images, but never publishes or deploys. Its Linux amd64 linter archive is pinned
to 2.15.0 and SHA-256-verified before extraction or execution; no local installer
is supplied. Recheck official releases and compatibility before updating pins.

## Containers

From this directory with Docker available:

```sh
docker build --target api -t ecommerce-api:local .
docker build --target worker -t ecommerce-worker:local .
docker run --rm --name ecommerce-api -p 127.0.0.1:8080:8080 ecommerce-api:local
# In another terminal:
curl --fail http://127.0.0.1:8080/healthz
docker run --rm --name ecommerce-worker ecommerce-worker:local
# Stop each from another terminal:
docker stop ecommerce-api ecommerce-worker
```

Both images use static binaries and a non-root scratch runtime (no shell).
The API image sets `HTTP_ADDR=:8080` for container reachability; publish only on
host loopback as shown. The default build target is `api`. No business endpoints,
database migrations, broker connections, Outbox publisher, payments, or deployment
configuration exist yet; transactional Outbox and idempotent event handling belong
to Phase 1, not this scaffold.
