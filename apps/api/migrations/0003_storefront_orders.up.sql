-- Existing Phase 1 orders remain ownerless and invisible to the storefront.
ALTER TABLE web_orders
    ADD COLUMN owner_id text,
    ADD COLUMN cart_revision text,
    ADD COLUMN total_cents bigint,
    ADD COLUMN items jsonb,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE web_orders DROP CONSTRAINT web_orders_status_check;
ALTER TABLE web_orders ADD CONSTRAINT web_orders_status_check CHECK (
    status IN ('PAYMENT_PROCESSING', 'PAID_PENDING_FULFILLMENT',
               'CONFIRMED', 'OUT_OF_STOCK_COMPENSATED')
);
ALTER TABLE web_orders ADD CONSTRAINT web_orders_total_cents_check
    CHECK (total_cents IS NULL OR total_cents >= 0);
ALTER TABLE web_orders ADD CONSTRAINT web_orders_owner_cart_revision_key
    UNIQUE (owner_id, cart_revision);
CREATE INDEX web_orders_owner_created_at ON web_orders (owner_id, created_at DESC, id DESC)
    WHERE owner_id IS NOT NULL;
