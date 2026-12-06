# E-commerce API

Independent Go module in the PcMasterPiece e-commerce monorepo; no nested
repository. ERP stays separate. Next.js and the frozen legacy app are unaffected.
The master plan is maintained in `docs/architecture/PLAN.md` at the repository root.

## Local quick start

To run the API for the storefront, use `make up && make api` from the repository
root. This starts the local stores and loads `apps/api/.env`. In another terminal,
`curl --fail 'http://127.0.0.1:8080/v1/catalog?page=1'` should return catalog JSON.

### Health-only smoke check

The commands below start the API without storefront routes when `COMMERCE_DEMO`
is unset. Use the storefront command above when working on `apps/web`.

Use Go **1.27.4** (exact patch in `go.mod`) and golangci-lint **2.15.0**.
The builder pins the same Go release and its immutable official image digest;
CI selects Go from `go.mod`. No implicit SDK upgrades:

```sh
cd apps/api
export GOTOOLCHAIN=local
go version
go run ./cmd/api
```

In another terminal, `curl --fail http://127.0.0.1:8080/healthz` returns
`{"status":"ok"}` followed by a newline. The API defaults to `127.0.0.1:8080`;
`HTTP_ADDR` overrides its listener. Start the independent worker in another terminal:

```sh
cd apps/api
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
golangci-lint run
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
host loopback as shown. The default build target is `api`.

## Phase 1: transactional outbox

The order transition and its validated event are written in one PostgreSQL transaction.
The relay leases up to eight events per statement, then releases the database connection
before waiting for RabbitMQ. Publication requires both a broker confirm and a route.
A lost lease or crash can cause redelivery; the test consumer commits its inbox entry
and effect together before acknowledging.

Run the integration suite and the warm, eight-event batch benchmark separately from the repository root:

```sh
make test-outbox
make bench-outbox
```

These commands require local Docker, Python 3, Go 1.27.4, and cached `postgres:18`
and `rabbitmq:3.10.5-management` images. Set `OUTBOX_PG_IMAGE` or
`OUTBOX_RABBIT_IMAGE` for another cached version. The runner prints the exact image
IDs and starts only disposable loopback instances. The regular Go checks skip
service-backed tests unless their disposable endpoints are set. The benchmark measures claim,
confirmed sends and publish bookkeeping; it excludes row setup, queue cleanup,
and consumer timing. It is a local baseline, not a throughput target.

On Linux amd64 (Go 1.27.4, i5-12450H), six runs of 30 eight-event batches had
an 84.5 ms median per batch (10.6 ms per event, with run means from 3.9 to
14.5 ms/event). Median Go allocation was 35.6 kB and 631 allocations per batch.
These timings include PostgreSQL and broker I/O. Profile those stages separately
before changing parallelism or optimizing Go allocations.

The test payload and topology are synthetic. There is no simulated-payment HTTP
route. `cmd/worker` does not start the relay until the canonical v1 paid-event
schema and routing from `platform-infra` are available and validated.

## Phase 2: storefront HTTP API

See the [storefront runbook](../web/README.md) for the disposable demo, hot-reload dev mode, and tests.
Without `COMMERCE_DEMO=1`, the Go API still serves only `GET /healthz`. Demo mode
requires a loopback bind, explicit PostgreSQL (database `storefront_demo`) and Redis URLs,
and a separate signing key. It never runs migrations on startup or launches the outbox.

| Route | Purpose |
| --- | --- |
| `GET /v1/catalog`, `GET /v1/catalog/{sku}` | Public product reads. URL filters: `q`, `category`, `available=true`, `page`. |
| `GET /v1/cart`, `PUT /v1/cart/{sku}` | Private cart. Set `{"quantity":2}`; zero removes. Prices and totals come from Go, in USD cents. |
| `POST /v1/orders` | Create a payment-processing test order with `revision` and `expectedTotalCents`. One order per owner and cart revision; 409 if the quote no longer matches. |
| `GET /v1/orders`, `GET /v1/orders/{id}` | Owner-scoped order history and detail. Another shopper's ID returns 404. |

Private requests require a short-lived storefront Bearer credential and responses are
not cached. No stock is reserved and no payment is collected. Redis carts have a 24-hour
expiry; checkout clears only the revision it used. The catalog and example order states
are seeded data, not synchronized ERP data.
