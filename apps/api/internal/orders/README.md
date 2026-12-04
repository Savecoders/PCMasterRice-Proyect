# Orders

Dependencies point inward: `domain` owns validated `WebOrder` transitions;
`application` owns the payment recorder and `PaidStore` port; `infrastructure/postgres`
implements the atomic transaction using a shared pgx pool.

`NewRecorder(store, validate).RecordPaid(ctx, Payment)` accepts a payment already
verified by its caller, not an HTTP payment simulator. Metadata must be nonempty,
the timestamp nonzero, and the payload a JSON object. Occurrence time is normalized
to UTC. IDs persisted by PostgreSQL must be UUIDs.

The mandatory injected validator receives this complete v1 envelope before any
store call (there is no default schema or invented payload contract):

- `event_id`: caller's EventID
- `event_type`: `ecommerce.order.paid`
- `version`: integer `1`
- `occurred_at`: caller's occurrence instant, serialized in UTC
- `correlation_id`: caller's CorrelationID
- `producer`: `ecommerce-api`
- `payload`: caller's JSON object

Production must inject validation against the canonical platform-infra schema;
these deterministic tests use only provisional payloads. The validated envelope
bytes are stored as-is and must not be reserialized by retries.

The store locks the order, invokes its domain transition, updates its state and
inserts the event in one short transaction. An already-paid order returns false
without modifying the original event, even if another payment carries a new ID.
Insert conflicts fail and roll back the state change. No broker I/O occurs here.

Run `go test -short ./internal/orders/...` and `go vet ./internal/orders/...`
with the pinned Go toolchain and prepared offline caches. Real PostgreSQL rollback
and concurrent-payment checks belong to the parent's disposable-service suite;
this package does not open an existing database or apply migrations automatically.
