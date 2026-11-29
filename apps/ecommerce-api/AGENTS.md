# E-commerce API — Go

This Go module lives in the `PcMasterPiece` monorepo alongside the planned Next.js storefront. It owns storefront catalog projections, carts, and the web-order lifecycle. The separate ERP owns warehouse stock and reservations.

## Boundaries

- Keep `cmd/api` and `cmd/worker` as independent composition roots. Put technical adapters in `internal/platform` and organize business code by bounded context: `orders`, `catalog`, and `cart`.
- Dependencies point inward: infrastructure → application → domain. Domain code does not import HTTP, storage, broker, or payment adapters, and does not carry serialization tags. Keep invariants in constructors and aggregate transitions.
- The storefront uses the Go HTTP API. The ERP and e-commerce integrate through the versioned RabbitMQ event contracts maintained by `platform-infra`. Do not import code across repositories or share database schemas.

## Event-driven design

- Keep catalog reads on a projection, separate from commands that mutate aggregates.
- Persist each outgoing event in `outbox_events` in the same transaction as the business change. Publish from the background worker, not from the HTTP handler.
- Deduplicate incoming events in the transaction that applies their effects; ACK only after commit. Retry transient failures with bounded backoff and route permanently invalid messages to their DLQ.
- When Stripe is introduced, verify webhook signatures and deduplicate provider event IDs. Handle stock rejection with idempotent compensation.
- Propagate context cancellation across I/O boundaries, bound concurrency, and handle SIGINT and SIGTERM. Do not log secrets or customer PII.

## Checks

Use the exact SDK in `go.mod`. Run `go test -short ./...`, `go test -race ./...`, `go vet ./...`, and `golangci-lint run` from this directory. Use `testing.Short()` to skip integration tests. Keep changes reviewable and use Conventional Commits without attribution trailers.
