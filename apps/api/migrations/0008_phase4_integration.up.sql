-- Forward-only migration 0008: Phase 4 RabbitMQ Inbox, ERP in-transit projection, Stripe & SRI metadata.
CREATE TABLE IF NOT EXISTS inbox_processed_events (
    event_id     TEXT PRIMARY KEY,
    event_type   TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE catalog_products
    ADD COLUMN IF NOT EXISTS in_transit_qty INTEGER NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'catalog_products_in_transit_qty_check'
    ) THEN
        ALTER TABLE catalog_products
            ADD CONSTRAINT catalog_products_in_transit_qty_check CHECK (in_transit_qty >= 0);
    END IF;
END $$;

ALTER TABLE web_orders
    ADD COLUMN IF NOT EXISTS stripe_session_id TEXT,
    ADD COLUMN IF NOT EXISTS stripe_payment_intent_id TEXT,
    ADD COLUMN IF NOT EXISTS refund_id TEXT,
    ADD COLUMN IF NOT EXISTS compensation_reason TEXT,
    ADD COLUMN IF NOT EXISTS billing_doc_type TEXT NOT NULL DEFAULT 'CONSUMIDOR_FINAL';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'web_orders_billing_doc_type_check'
    ) THEN
        ALTER TABLE web_orders
            ADD CONSTRAINT web_orders_billing_doc_type_check
            CHECK (billing_doc_type IN ('CONSUMIDOR_FINAL', 'RUC', 'CEDULA'));
    END IF;
END $$;
