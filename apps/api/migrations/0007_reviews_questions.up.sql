-- Forward-only migration: verified-buyer product reviews (linked to CONFIRMED orders) and product Q&A.
CREATE TABLE IF NOT EXISTS product_reviews (
    id          BIGSERIAL PRIMARY KEY,
    sku         TEXT NOT NULL REFERENCES catalog_products (sku) ON DELETE CASCADE,
    owner_id    TEXT NOT NULL CHECK (length(owner_id) BETWEEN 1 AND 128),
    order_id    UUID NOT NULL REFERENCES web_orders (id) ON DELETE RESTRICT,
    rating      SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    title       TEXT NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 120),
    body        TEXT NOT NULL CHECK (length(btrim(body)) BETWEEN 1 AND 1000),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS product_reviews_sku_owner_idx
    ON product_reviews (sku, owner_id);

CREATE INDEX IF NOT EXISTS product_reviews_sku_created_idx
    ON product_reviews (sku, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS product_questions (
    id          BIGSERIAL PRIMARY KEY,
    sku         TEXT NOT NULL REFERENCES catalog_products (sku) ON DELETE CASCADE,
    owner_id    TEXT NOT NULL CHECK (length(owner_id) BETWEEN 1 AND 128),
    question    TEXT NOT NULL CHECK (length(btrim(question)) BETWEEN 5 AND 500),
    answer      TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    answered_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS product_questions_sku_created_idx
    ON product_questions (sku, created_at DESC, id DESC);
