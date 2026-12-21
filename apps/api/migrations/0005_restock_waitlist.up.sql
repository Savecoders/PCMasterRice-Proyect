-- Forward-only migration: FIFO restock waitlist subscriptions linked to authenticated accounts.
CREATE TABLE IF NOT EXISTS restock_waitlist_entries (
    id          BIGSERIAL PRIMARY KEY,
    sku         TEXT NOT NULL REFERENCES catalog_products (sku) ON DELETE CASCADE,
    owner_id    TEXT NOT NULL CHECK (length(owner_id) BETWEEN 1 AND 128),
    status      TEXT NOT NULL DEFAULT 'WAITING' CHECK (status IN ('WAITING', 'NOTIFIED', 'CANCELLED')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Enforce at most one active WAITING FIFO slot per owner and SKU.
CREATE UNIQUE INDEX IF NOT EXISTS restock_waitlist_active_unique_idx
    ON restock_waitlist_entries (sku, owner_id)
    WHERE status = 'WAITING';

-- Deterministic FIFO ordering per SKU: oldest subscription first, tie-broken by monotonic id.
CREATE INDEX IF NOT EXISTS restock_waitlist_fifo_idx
    ON restock_waitlist_entries (sku, created_at ASC, id ASC)
    WHERE status = 'WAITING';

-- Fast per-owner active waitlist listing.
CREATE INDEX IF NOT EXISTS restock_waitlist_owner_idx
    ON restock_waitlist_entries (owner_id, created_at DESC, id DESC)
    WHERE status = 'WAITING';
