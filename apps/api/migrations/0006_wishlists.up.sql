-- Forward-only migration: authenticated saved wishlists and wishlist items.
CREATE TABLE IF NOT EXISTS wishlists (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    TEXT NOT NULL CHECK (length(owner_id) BETWEEN 1 AND 128),
    name        TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 60),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Prevent duplicate list names (case-insensitive) within the same account.
CREATE UNIQUE INDEX IF NOT EXISTS wishlists_owner_name_idx
    ON wishlists (owner_id, lower(btrim(name)));

CREATE INDEX IF NOT EXISTS wishlists_owner_created_idx
    ON wishlists (owner_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS wishlist_items (
    wishlist_id UUID NOT NULL REFERENCES wishlists (id) ON DELETE CASCADE,
    sku         TEXT NOT NULL REFERENCES catalog_products (sku) ON DELETE CASCADE,
    added_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (wishlist_id, sku)
);

CREATE INDEX IF NOT EXISTS wishlist_items_wishlist_added_idx
    ON wishlist_items (wishlist_id, added_at ASC, sku COLLATE "C" ASC);
