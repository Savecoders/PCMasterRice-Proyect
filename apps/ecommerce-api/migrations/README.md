# E-commerce migrations

`0001_orders_outbox.up.sql` is the single forward migration for the first orders
slice. Apply explicitly to the e-commerce database through the deployment/test
owner; application startup never applies it. There is no destructive down migration.

`web_orders` admits only PAYMENT_PROCESSING and PAID_PENDING_FULFILLMENT.
`outbox_events` stores unique event IDs and immutable validated envelope bytes.
The pending partial index supports due-time polling and recoverable leases via
`next_attempt_at`; `attempts` starts at zero and `published_at` is initially null.
No inbox is created: the Phase 1 consumer owns its test-only inbox separately.
ERP persistence is independent and is not accessed by this migration.
