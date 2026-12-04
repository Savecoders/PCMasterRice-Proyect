CREATE TABLE catalog_products (
    sku text PRIMARY KEY,
    name text NOT NULL,
    category text NOT NULL,
    description text NOT NULL,
    price_cents bigint NOT NULL CHECK (price_cents >= 0 AND price_cents <= 100000000),
    available_qty integer NOT NULL CHECK (available_qty >= 0),
    restock_eta date,
    alternatives text[] NOT NULL DEFAULT '{}'
);
