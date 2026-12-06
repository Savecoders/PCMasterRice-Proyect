-- Synthetic local catalog and order states for dev/demo and E2E runs.
-- Never apply this to a production database.
INSERT INTO catalog_products (sku, name, category, description, price_cents, available_qty, restock_eta, alternatives) VALUES
  ('CPU-7600', 'AMD Ryzen 5 7600', 'Procesadores', 'Seis núcleos para un equipo de uso mixto en plataforma AM5.', 21900, 12, NULL, '{}'),
  ('GPU-4060', 'ASUS Dual GeForce RTX 4060', 'Tarjetas gráficas', 'GPU de 8 GB para juegos en 1080p, con doble ventilador.', 32900, 6, NULL, '{}'),
  ('GPU-4070', 'Gigabyte GeForce RTX 4070', 'Tarjetas gráficas', 'GPU de 12 GB orientada a juegos en 1440p.', 54900, 0, CURRENT_DATE + 14, '{GPU-4060}'),
  ('PSU-750', 'Corsair RM750e', 'Fuentes', 'Fuente modular de 750 W con certificación 80 PLUS Gold.', 10900, 0, CURRENT_DATE + 21, '{}'),
  ('RAM-32G', 'Kingston Fury Beast 32 GB', 'Memorias', 'Kit de dos módulos DDR5 de 16 GB.', 8900, 15, NULL, '{}'),
  ('SSD-1TB', 'Samsung 990 EVO 1 TB', 'Almacenamiento', 'SSD NVMe de 1 TB en formato M.2.', 9900, 12, NULL, '{}')
ON CONFLICT (sku) DO NOTHING;

INSERT INTO web_orders (id, status, owner_id, cart_revision, total_cents, items) VALUES
  ('10000000-0000-4000-8000-000000000001', 'CONFIRMED', 'demo-shopper', 'AAAAAAAAAAAAAAAAAAAAAAAAAA', 8900,
    '[{"sku":"RAM-32G","name":"Kingston Fury Beast 32 GB","quantity":1,"unitPriceCents":8900}]'),
  ('10000000-0000-4000-8000-000000000002', 'OUT_OF_STOCK_COMPENSATED', 'demo-shopper', 'AAAAAAAAAAAAAAAAAAAAAAAAAB', 10900,
    '[{"sku":"PSU-750","name":"Corsair RM750e","quantity":1,"unitPriceCents":10900}]'),
  ('10000000-0000-4000-8000-000000000003', 'PAID_PENDING_FULFILLMENT', 'demo-shopper', 'AAAAAAAAAAAAAAAAAAAAAAAAAC', 9900,
    '[{"sku":"SSD-1TB","name":"Samsung 990 EVO 1 TB","quantity":1,"unitPriceCents":9900}]')
ON CONFLICT DO NOTHING;
