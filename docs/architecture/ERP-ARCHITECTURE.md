# Arquitectura Profunda y Requerimientos del ERP — Tecnosmart

Especificación completa del dominio, requerimientos y diseño técnico del **ERP independiente** (`erp-api` en NestJS + PostgreSQL y `erp-web` en React), extraída íntegramente de [Propuesta de Proyecto de Curso V2 - Night City.pdf](file:///home/save/Dev/Projects/PcMasterPiece/docs/Propuesta%20de%20Proyecto%20de%20Curso%20V2%20-%20Night%20City.pdf).

---

## 1. Contexto de negocio y naturaleza del sistema

- **Empresa:** Tecnosmart (Guayaquil, Ecuador) — venta de computadoras, laptops, componentes, periféricos y accesorios + servicios de ensamblaje de PC, asesoría y soporte técnico.
- **Escala:** >2.800 productos en stock, >7.000 pedidos anuales, envíos a nivel nacional.
- **Problemas que resuelve:** sobreventa por hojas de cálculo aisladas (falta de visibilidad unificada), cancelaciones por quiebres de stock (insatisfacción de clientes) y compras de emergencia de bajo margen.
- **Tipo de sistema:** Híbrido **TPS** (operaciones transaccionales diarias en tiempo real) + **MIS** (semáforo de abastecimiento, reportes y KPIs para toma de decisiones).
- **Estilo arquitectónico:** **Monolito Modular con Arquitectura Hexagonal (Ports & Adapters) y DDD** en NestJS sobre **PostgreSQL centralizado**, para asegurar transacciones ACID reales entre Ventas, Inventarios, Ensamblaje y Compras.

---

## 2. Actores y control de acceso (RBAC)

| Área | Rol | Permisos y responsabilidades clave |
| --- | --- | --- |
| **Gerencia** | Gerente General | Aprobar presupuesto y compras sobre umbral alto, validar políticas de abastecimiento, consultar KPIs MIS. |
| **Ventas** | Jefe de Ventas / Asesores Comerciales | Consultar stock en tiempo real, cotizar, confirmar pedidos, ver alternativos/ETA de reposición, gestionar lista de espera FIFO, alertar stock crítico a Logística. |
| **Logística** | Jefe de Logística / Almacén y Envíos | Definir `min_stock`, `safety_stock` y `reorder_point`; registrar entradas, salidas, recepciones y devoluciones en tiempo real con lectores de código de barras; revisar solicitudes de reposición. |
| **Administración** | Jefe Administrativo / Contabilidad | Aprobar solicitudes de reposición dentro de umbral, emitir Órdenes de Compra (OC), registrar facturas de proveedores, ejecutar conciliación 3-way, gestionar pagos y retenciones (SRI). |
| **Atención al Cliente** | Soporte / Reclamos | Consultar estado de pedidos, disponibilidad y fechas estimadas de reposición para atender reclamos. |
| **Tecnología** | Jefe de Tecnología / Técnicos de Ensamblaje | Reservar temporalmente componentes para ensamblaje de PC, confirmar consumo definitivo o cancelar/liberar stock. |

---

## 3. Módulos del Monolito Modular (`erp-api` en NestJS)

| Módulo | Dominio y alcance |
| --- | --- |
| `iam` | Autenticación JWT/Refresh, RBAC por área/rol y bitácora de auditoría inmutable. |
| `catalog` | Catálogo maestro depurado (>2.800 SKUs, código único, categoría, precio, sin duplicados) y grafo de **productos similares/compatibles**. |
| `inventory` | Stock de 3 estados (`physical`, `reserved`, `available`), kardex inmutable en tiempo real, soporte para lectores de código de barras, conteo físico inicial y políticas por SKU. |
| `assembly` | **Reserva temporal de componentes para ensamblaje de PC** (Tecnología). |
| `sales` | Base unificada de clientes, cotizaciones, pedidos físicos y web, reservas en tránsito, sugerencia de alternativos y **lista de espera FIFO con avisos automáticos**. |
| `procurement` | Maestro de proveedores (`lead_time`, condiciones de pago, precios), **reabastecimiento semi-automatizado**, aprobación multinivel, OC y recepción de mercancía. |
| `accounting` | Facturas de proveedores, **conciliación 3-way match** (OC + recepción + factura), pagos, retenciones y puerto `FiscalProviderPort` (SRI). |
| `analytics` | Capa MIS: **panel de semáforo de abastecimiento** (Verde/Amarillo/Rojo), alertas Ventas → Logística y KPIs gerenciales. |
| `integration` | Transactional Outbox (publicación a RabbitMQ), Inbox idempotente (consumo de pedidos web desde Go) y WebSocket/SSE para alertas internas. |

---

## 4. Modelo Entidad-Relación (PostgreSQL)

```mermaid
erDiagram
    PRODUCTS ||--|| INVENTORY_BALANCES : "balance"
    PRODUCTS ||--o{ INVENTORY_MOVEMENTS : "kardex"
    PRODUCTS ||--o{ PRODUCT_ALTERNATIVES : "compatible"
    PRODUCTS ||--o{ STOCK_RESERVATIONS : "bloquea"
    PRODUCTS ||--o{ WAITLIST_ENTRIES : "esperado por"

    CUSTOMERS ||--o{ SALES_ORDERS : "realiza"
    CUSTOMERS ||--o{ WAITLIST_ENTRIES : "se suscribe"
    SALES_ORDERS ||--o{ SALES_ORDER_ITEMS : "contiene"
    SALES_ORDERS ||--o{ STOCK_RESERVATIONS : "genera"

    ASSEMBLY_ORDERS ||--o{ STOCK_RESERVATIONS : "reserva"

    SUPPLIERS ||--o{ SUPPLIER_PRODUCTS : "provee"
    PRODUCTS ||--o{ SUPPLIER_PRODUCTS : "asociado"
    PRODUCTS ||--o{ REPLENISHMENT_REQUESTS : "solicita"
    REPLENISHMENT_REQUESTS ||--o| PURCHASE_ORDERS : "origina"
    SUPPLIERS ||--o{ PURCHASE_ORDERS : "recibe"
    PURCHASE_ORDERS ||--o{ PURCHASE_ORDER_ITEMS : "detalla"
    PURCHASE_ORDERS ||--o{ GOODS_RECEIPTS : "ingresa"
    PURCHASE_ORDERS ||--o{ SUPPLIER_INVOICES : "concilia 3-way"

    PRODUCTS {
        uuid id PK
        string sku UK
        string barcode UK
        string name
        uuid category_id FK
        decimal unit_price
        boolean is_active
    }

    INVENTORY_BALANCES {
        uuid product_id PK
        int physical_qty
        int reserved_qty
        int in_transit_qty
        int min_stock
        int safety_stock
        int reorder_point
        int version
    }

    STOCK_RESERVATIONS {
        uuid id PK
        uuid product_id FK
        string source_type
        uuid source_id
        int qty
        string status
        timestamp expires_at
    }

    OUTBOX_EVENTS {
        uuid id PK
        string aggregate_type
        string event_type
        jsonb payload
        timestamp created_at
        timestamp processed_at
    }
```

### Invariantes de base de datos (obligatorias)
- `CHECK (physical_qty >= 0)`
- `CHECK (reserved_qty >= 0)`
- `CHECK (physical_qty - reserved_qty >= 0)`
- Bloqueo pesimista (`SELECT ... FOR UPDATE`) al mutar balances/reservas.
- `INVENTORY_MOVEMENTS` es **append-only** (nunca `UPDATE`/`DELETE`), registrando usuario, motivo, referencia y timestamp en tiempo real.

---

## 5. Reglas de negocio y características innovadoras

### 5.1 Reabastecimiento semi-automatizado y aprobación multinivel

```mermaid
stateDiagram-v2
    [*] --> AUTO_GENERATED : Stock <= Punto de Reorden
    AUTO_GENERATED --> LOGISTICS_REVIEWED : Revision Jefe de Logistica
    AUTO_GENERATED --> REJECTED : Descartada por Logistica
    LOGISTICS_REVIEWED --> APPROVED : Admin aprueba (monto <= umbral)
    LOGISTICS_REVIEWED --> PENDING_CEO : Monto > umbral administrativo
    PENDING_CEO --> APPROVED : Gerente General aprueba
    PENDING_CEO --> REJECTED : Rechazada por Gerencia
    APPROVED --> PO_ISSUED : Emision Orden de Compra
    PO_ISSUED --> PARTIALLY_RECEIVED : Recepcion parcial
    PO_ISSUED --> RECEIVED : Recepcion completa
    PARTIALLY_RECEIVED --> RECEIVED : Recepcion restante
    RECEIVED --> CONCILIATED : 3-Way Match (OC + Recepcion + Factura)
```

- **Fórmula:** `reorder_point = (demanda_diaria_promedio * lead_time_proveedor) + safety_stock` calculada con historial de ventas ≥ 12 meses.
- **Disparador:** cuando `available_qty + in_transit_qty <= reorder_point` y no existe una solicitud abierta, el sistema genera la `REPLENISHMENT_REQUEST` automáticamente para revisión humana antes de emitir la OC.

### 5.2 Reserva temporal de componentes para ensamblaje (Tecnología)
- `DRAFT → RESERVED` (`reserved_qty += qty`): impide venta física o web de esos componentes.
- `RESERVED → CONSUMED` (`reserved_qty -= qty`, `physical_qty -= qty`, movimiento `ASSEMBLY_CONSUMPTION`).
- `RESERVED → CANCELLED` (`reserved_qty -= qty`): libera stock inmediatamente y emite `inventory.stock.updated`.

### 5.3 Semáforo de abastecimiento (MIS)
- **Rojo:** `available_qty <= min_stock` o `available_qty == 0` o cobertura (`available_qty / demanda_diaria`) menor al `lead_time` del proveedor.
- **Amarillo:** `available_qty > min_stock` y `available_qty <= reorder_point`.
- **Verde:** `available_qty > reorder_point`.
- Ventas puede notificar directamente a Logística sobre ítems críticos desde el mismo panel.

### 5.4 Productos agotados, alternativos y lista de espera FIFO
- Al agotarse un SKU: muestra productos compatibles (`PRODUCT_ALTERNATIVES`), fecha estimada de llegada de OC activas y opción de reserva en tránsito.
- Al recibirse una OC (`GOODS_RECEIPT`): el motor cubre primero reservas confirmadas en tránsito y luego notifica a asesores en estricto orden FIFO (`WAITLIST_ENTRIES`).
- Job diario de control: si una OC supera `expected_delivery_date` sin cerrarse, alerta automáticamente a los asesores con clientes en espera.

### 5.5 KPIs MIS, normativa y migración
- **KPIs gerenciales:** quiebres de stock, pedidos cancelados por falta de existencias, rotación, productos más vendidos/agotados, costo de compras de emergencia, tiempo real de reposición y satisfacción del cliente.
- **SRI (Ecuador):** puerto `FiscalProviderPort` desacoplado para facturación electrónica, retenciones y reportes fiscales.
- **LOPDP:** cifrado en tránsito/reposo, enmascaramiento de PII en logs y auditoría de accesos a datos de clientes.
- **Migración inicial:** script ETL idempotente con `--dry-run` para importar catálogo (>2.800 SKUs), inventario físico inicial verificado, proveedores, clientes e historial de 12 meses.
- **Frontend (`erp-web`):** React + Vite + TanStack Query, Container/Presentational, RBAC por ruta/acción, hook `useBarcodeScanner` (USB-HID) y alertas en tiempo real por WebSocket/SSE.
