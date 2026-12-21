ALTER TABLE catalog_products
    ADD COLUMN brand text NOT NULL DEFAULT '',
    ADD COLUMN specs jsonb NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE catalog_products
    ADD CONSTRAINT catalog_products_specs_object_check
    CHECK (jsonb_typeof(specs) = 'object');

CREATE INDEX catalog_products_brand_idx ON catalog_products (brand COLLATE "C")
    WHERE brand <> '';
