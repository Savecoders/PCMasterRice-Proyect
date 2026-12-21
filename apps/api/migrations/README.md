# E-commerce migrations

Apply the forward migrations in numeric order to the e-commerce database through the
migration owner. Application startup does not run SQL; there are no destructive down migrations.

- `0001_orders_outbox.up.sql` adds the Phase 1 orders and transactional outbox.
- `0002_storefront_catalog.up.sql` creates the PostgreSQL catalog read model.
- `0003_storefront_orders.up.sql` adds optional owner, cart revision, and pricing snapshots.
  Older Phase 1 rows remain ownerless and are not exposed in the storefront. The read
  model also accepts confirmed and compensated sample states; the checkout endpoint
  creates only `PAYMENT_PROCESSING`.
- `0004_catalog_specs.up.sql` adds `brand` and structured `specs` (`jsonb` object) columns
  to `catalog_products` with an index on `brand` for faceted storefront filtering and comparison.
- `0005_restock_waitlist.up.sql` creates `restock_waitlist_entries` with partial unique
  `(sku, owner_id)` and FIFO `(sku, created_at, id)` indexes for authenticated restock notifications.
- `0006_wishlists.up.sql` creates `wishlists` and `wishlist_items` for authenticated named
  saved hardware lists with per-owner case-insensitive name uniqueness and SKU foreign keys.
- `0007_reviews_questions.up.sql` creates `product_reviews` (requiring a `web_orders` foreign key
  and unique `(sku, owner_id)`) and `product_questions` for verified-buyer feedback and Q&A.
- `0008_phase4_integration.up.sql` creates `inbox_processed_events` for idempotent RabbitMQ and
  Stripe webhook processing, adds `in_transit_qty` to `catalog_products`, and adds Stripe/Saga/SRI
  billing columns to `web_orders`.
`outbox_events` stores unique event IDs and immutable validated envelope bytes.
The pending partial index supports due-time polling and recoverable leases via
`next_attempt_at`; `attempts` starts at zero and `published_at` is initially null.
No inbox is created: the Phase 1 consumer owns its test-only inbox separately.
ERP persistence is independent and is not accessed by this migration.
