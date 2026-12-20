-- Synthetic local catalog and order states for dev/demo and E2E runs.
-- Never apply this to a production database.
INSERT INTO catalog_products (sku, name, brand, category, description, price_cents, available_qty, restock_eta, alternatives, specs) VALUES
  ('CPU-7600', 'AMD Ryzen 5 7600', 'AMD', 'Procesadores', 'Seis núcleos para un equipo de uso mixto en plataforma AM5.', 21900, 12, NULL, '{}',
    '{"socket":"AM5","nucleos":"6 núcleos / 12 hilos","frecuencia_boost":"Hasta 5.1 GHz","tdp":"65 W","memoria":"DDR5 hasta 5200 MT/s","graficos":"Radeon integrados"}'::jsonb),
  ('GPU-4060', 'ASUS Dual GeForce RTX 4060', 'ASUS', 'Tarjetas gráficas', 'GPU de 8 GB para juegos en 1080p, con doble ventilador.', 32900, 6, NULL, '{}',
    '{"arquitectura":"Ada Lovelace","vram":"8 GB GDDR6","bus":"128 bits","consumo":"115 W","psu_recomendada":"550 W","salidas":"1x HDMI 2.1a, 3x DisplayPort 1.4a"}'::jsonb),
  ('GPU-4070', 'Gigabyte GeForce RTX 4070', 'Gigabyte', 'Tarjetas gráficas', 'GPU de 12 GB orientada a juegos en 1440p.', 54900, 0, CURRENT_DATE + 14, '{GPU-4060}',
    '{"arquitectura":"Ada Lovelace","vram":"12 GB GDDR6X","bus":"192 bits","consumo":"200 W","psu_recomendada":"650 W","salidas":"1x HDMI 2.1a, 3x DisplayPort 1.4a"}'::jsonb),
  ('PSU-750', 'Corsair RM750e', 'Corsair', 'Fuentes', 'Fuente modular de 750 W con certificación 80 PLUS Gold.', 10900, 0, CURRENT_DATE + 21, '{PSU-650}',
    '{"potencia":"750 W","certificacion":"80 PLUS Gold","modular":"Totalmente modular","formato":"ATX 3.0","conector_gpu":"12VHPWR PCIe 5.0","ventilador":"120 mm bajo ruido"}'::jsonb),
  ('RAM-32G', 'Kingston Fury Beast 32 GB', 'Kingston', 'Memorias', 'Kit de dos módulos DDR5 de 16 GB.', 8900, 15, NULL, '{}',
    '{"capacidad":"32 GB (2 x 16 GB)","tipo":"DDR5 UDIMM","velocidad":"5600 MT/s","latencia":"CL36","voltaje":"1.25 V","perfil":"Intel XMP 3.0 / AMD EXPO"}'::jsonb),
  ('SSD-1TB', 'Samsung 990 EVO 1 TB', 'Samsung', 'Almacenamiento', 'SSD NVMe de 1 TB en formato M.2.', 9900, 12, NULL, '{}',
    '{"capacidad":"1 TB","formato":"M.2 2280","interfaz":"PCIe 4.0 x4 / 5.0 x2 NVMe","lectura_seq":"5000 MB/s","escritura_seq":"4200 MB/s","resistencia":"600 TBW"}'::jsonb),
  ('AUD-CLOUD3', 'HyperX Cloud III Wireless', 'HyperX', 'Audio y headsets', 'Headset inalámbrico de 2.4 GHz con drivers de 53 mm y hasta 120 horas de batería.', 14900, 9, NULL, '{}',
    '{"conexion":"Inalámbrica 2.4 GHz (USB-C / USB-A)","drivers":"53 mm dinámicos en ángulo","anc":"Aislamiento pasivo","autonomia":"Hasta 120 horas","microfono":"Boom desmontable con filtro","peso":"342 g"}'::jsonb),
  ('AUD-WH720', 'Sony WH-CH720N', 'Sony', 'Audio y headsets', 'Audífonos over-ear con cancelación activa de ruido y diseño ultraligero.', 12900, 0, CURRENT_DATE + 10, '{AUD-CLOUD3}',
    '{"conexion":"Bluetooth 5.2 / cable 3.5 mm","drivers":"30 mm dinámicos","anc":"Cancelación activa (procesador V1)","autonomia":"Hasta 35 h con ANC","microfono":"Integrado beamforming","peso":"192 g"}'::jsonb),
  ('KEY-K65', 'Corsair K65 Plus Wireless', 'Corsair', 'Periféricos', 'Teclado mecánico compacto 75% inalámbrico con switches lineales lubricados y perilla giratoria.', 15900, 7, NULL, '{}',
    '{"formato":"75% compacto","conexion":"2.4 GHz / Bluetooth / USB-C","switches":"Mecánicos lineales MLX Red","hot_swap":"Sí (3 y 5 pines)","keycaps":"PBT sublimación","autonomia":"Hasta 266 h sin LED"}'::jsonb),
  ('MOU-GPX2', 'Logitech G Pro X Superlight 2', 'Logitech', 'Periféricos', 'Mouse inalámbrico simétrico de 60 g con sensor HERO 2 y switches híbridos.', 13900, 11, NULL, '{}',
    '{"conexion":"Inalámbrica LIGHTSPEED / USB-C","sensor":"HERO 2 óptico","dpi_max":"32000 DPI","switches":"LIGHTFORCE óptico-mecánicos","peso":"60 g","autonomia":"Hasta 95 horas"}'::jsonb),
  ('MON-G27Q', 'Gigabyte G27Q 27" QHD', 'Gigabyte', 'Monitores', 'Monitor IPS de 27 pulgadas 1440p a 144 Hz con FreeSync Premium y ajuste de altura.', 27900, 5, NULL, '{}',
    '{"tamano":"27 pulgadas","resolucion":"2560 x 1440 (QHD)","panel":"IPS mate antirreflejo","frecuencia":"144 Hz","tiempo_respuesta":"1 ms MPRT","salidas":"2x HDMI 2.0, 1x DisplayPort 1.2"}'::jsonb),
  ('GAD-DOCK7', 'Anker 555 Hub USB-C 8 en 1', 'Anker', 'Gadgets y accesorios', 'Hub compacto de aluminio con carga PD de 100 W, HDMI 4K 60 Hz, Ethernet y lectores SD.', 6900, 14, NULL, '{}',
    '{"puertos":"8 en 1 (USB-C, 2x USB-A, HDMI, RJ45, SD/microSD)","carga_pd":"Hasta 100 W pass-through","video":"HDMI 4K @ 60 Hz","ethernet":"Gigabit 1000 Mbps","lectores":"SD y microSD UHS-I","chasis":"Aluminio anodizado"}'::jsonb),
  ('MB-B650M', 'MSI PRO B650M-A WiFi', 'MSI', 'Placas madre', 'Placa madre Micro-ATX para procesadores AMD AM5 con soporte DDR5, Wi-Fi 6E y doble ranura M.2.', 16900, 8, NULL, '{}',
    '{"socket":"AM5","chipset":"AMD B650","memoria":"DDR5 (hasta 6400 MT/s)","formato":"Micro-ATX","ranuras_m2":"2x M.2 PCIe 4.0","conexion":"Wi-Fi 6E / Ethernet 2.5G"}'::jsonb),
  ('MB-B760M', 'ASUS Prime B760M-A D4', 'ASUS', 'Placas madre', 'Placa madre Micro-ATX para plataforma Intel LGA1700 con soporte DDR4 y doble ranura M.2.', 13900, 6, NULL, '{}',
    '{"socket":"LGA1700","chipset":"Intel B760","memoria":"DDR4 (hasta 5333 MT/s)","formato":"Micro-ATX","ranuras_m2":"2x M.2 PCIe 4.0","conexion":"Wi-Fi 6 / Ethernet 2.5G"}'::jsonb),
  ('PSU-650', 'Seasonic Focus GX-650', 'Seasonic', 'Fuentes', 'Fuente ATX totalmente modular de 650 W con certificación 80 PLUS Gold y ventilador silencioso.', 9900, 10, NULL, '{}',
    '{"potencia":"650 W","certificacion":"80 PLUS Gold","modular":"Totalmente modular","formato":"ATX","conector_gpu":"2x PCIe 8-pin","ventilador":"120 mm FDB"}'::jsonb),
  ('PSU-450', 'EVGA 450 BR', 'EVGA', 'Fuentes', 'Fuente ATX de 450 W con certificación 80 PLUS Bronze para equipos compactos o con gráficos integrados.', 4900, 8, NULL, '{}',
    '{"potencia":"450 W","certificacion":"80 PLUS Bronze","modular":"Cableado fijo","formato":"ATX","conector_gpu":"1x PCIe 8-pin","ventilador":"120 mm silencioso"}'::jsonb),
  ('CASE-4000D', 'Corsair 4000D Airflow', 'Corsair', 'Gabinetes', 'Gabinete Mid-Tower ATX con panel frontal perforado de alto flujo, vidrio templado y dos ventiladores.', 9400, 9, NULL, '{}',
    '{"formato":"Mid-Tower ATX","placas_compatibles":"ATX / Micro-ATX / Mini-ITX","gpu_max":"360 mm","panel":"Vidrio templado + frente mesh","ventiladores":"2x 120 mm incluidos","bahias":"2x 2.5\" + 2x 3.5\""}'::jsonb)
ON CONFLICT (sku) DO NOTHING;

INSERT INTO web_orders (id, status, owner_id, cart_revision, total_cents, items) VALUES
  ('10000000-0000-4000-8000-000000000001', 'CONFIRMED', 'demo-shopper', 'AAAAAAAAAAAAAAAAAAAAAAAAAA', 8900,
    '[{"sku":"RAM-32G","name":"Kingston Fury Beast 32 GB","quantity":1,"unitPriceCents":8900}]'),
  ('10000000-0000-4000-8000-000000000002', 'OUT_OF_STOCK_COMPENSATED', 'demo-shopper', 'AAAAAAAAAAAAAAAAAAAAAAAAAB', 10900,
    '[{"sku":"PSU-750","name":"Corsair RM750e","quantity":1,"unitPriceCents":10900}]'),
  ('10000000-0000-4000-8000-000000000003', 'PAID_PENDING_FULFILLMENT', 'demo-shopper', 'AAAAAAAAAAAAAAAAAAAAAAAAAC', 9900,
    '[{"sku":"SSD-1TB","name":"Samsung 990 EVO 1 TB","quantity":1,"unitPriceCents":9900}]')
ON CONFLICT DO NOTHING;
