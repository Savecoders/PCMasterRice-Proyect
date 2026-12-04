# Arquitectura Global del Ecosistema (3 Proyectos Independientes + RabbitMQ)

Documento de diseño arquitectónico que define la interacción entre el **E-commerce Frontend (Next.js + Stripe)**, el **E-commerce Backend (Go — Hexagonal + DDD + Event-Driven Design)** y el **ERP (React + NestJS + PostgreSQL)**, junto con los hallazgos del descubrimiento del repositorio legacy `PcMasterPiece`.

---

## 1. Descubrimiento del repositorio legacy (`PcMasterPiece`)

| Dimensión | Estado verificado | Decisión |
| --- | --- | --- |
| **Stack legacy** | Express 4.17 + `express-handlebars` 5.1 + Bootstrap 4.5 (`package.json`, `src/server.js`) | Congelado; no extender. |
| **Rutas y backend** | 1 sola ruta estática `GET /` (`src/routers/index.routes.js`); 0 BD, 0 API, 0 auth, 0 tests | Storefront nuevo en Fase 2, integración real en Fase 4 y reemplazo productivo tras la aceptación de Fase 5 (sin backend legacy que migrar). |
| **Assets y marca** | Marca `PcMasterRace` (2020) con varios links externos expirados; PDF de curso corresponde a `Tecnosmart` (Guayaquil, Ecuador) | Se preservan solo referencias documentales en `docs/`. |
| **Entorno local** | Node v26, pnpm 11, Docker 29 + Compose 5.8, PostgreSQL 18 | La versión estable de Go se verifica y fija durante el [bootstrap de `ecommerce-api`](PLAN.md#toolchain-de-go). |

---

## 2. Vista global de la arquitectura

```mermaid
flowchart LR
    subgraph P1["E-commerce Web (Next.js)"]
        NEXT["Next.js App Router + Stripe Checkout"]
    end

    subgraph P2["E-commerce API (Go: Hexagonal + DDD + EDD)"]
        GO["Go API + Worker Pools"]
        GODB[("PostgreSQL Read Model")]
        REDIS[("Redis Cache / Cart")]
    end

    subgraph MQ["Mensajeria (RabbitMQ)"]
        EX_ERP["Exchange: tecnosmart.erp.events (topic)"]
        EX_EC["Exchange: tecnosmart.ecommerce.events (topic)"]
        DLX["Dead Letter Exchange: tecnosmart.dlx"]
    end

    subgraph P3["ERP (React + NestJS)"]
        REACT["React ERP SPA"]
        NEST["NestJS Modular Monolith"]
        ERPDB[("PostgreSQL Write Model + Outbox")]
    end

    STRIPE["Stripe API & Webhooks"]

    NEXT <-->|"REST / JSON"| GO
    NEXT <-->|"Payment UI"| STRIPE
    GO <-->|"Read Catalog & Web Orders"| GODB
    GO <-->|"Fast Cache & Cart"| REDIS
    GO <-->|"Checkout & Refunds"| STRIPE

    NEST -->|"Transactional Outbox"| EX_ERP
    EX_ERP -->|"Async Projection & Saga"| GO
    GO -->|"Outbox: Order Paid / Cancelled"| EX_EC
    EX_EC -->|"Idempotent Inbox"| NEST
    EX_ERP -.->|"Failed msg"| DLX
    EX_EC -.->|"Failed msg"| DLX

    REACT <-->|"REST + WebSockets"| NEST
    NEST <-->|"ACID Transactions"| ERPDB
```

---

## 3. Frontera de responsabilidades (CQRS Distribuido + Saga)

El sistema aplica **CQRS a nivel de contextos acotados** y **Saga coreografiada** sobre RabbitMQ:

1. **ERP (`erp-api` en NestJS + PostgreSQL) = Write Model / Source of Truth:**
   - Dueño exclusivo del catálogo maestro (>2.800 SKUs), `physical_qty`, `reserved_qty`, `available_qty`, ensamblajes, compras, proveedores, clientes unificados, conciliación 3-way, SRI y MIS.
   - Publica cambios de catálogo, stock disponible y ETA de reposición mediante **Transactional Outbox**.
2. **E-commerce Backend (`ecommerce-api` en Go) = Query Side + Storefront/Payments Engine:**
   - Diseñado con **Hexagonal Architecture + DDD + Event-Driven Design** para máxima velocidad y concurrencia.
   - Mantiene su propia proyección de lectura (`ecommerce_db` + caché Redis) para responder búsquedas, filtros y detalle de producto sin golpear nunca al ERP.
   - Gestiona carritos en Redis, sesiones de Stripe Checkout y verificación idempotente de webhooks de Stripe.
3. **Resolución de consistencia en checkout 100% asíncrono (Saga de compensación):**
   - Cuando Stripe confirma el pago (`checkout.session.completed`), Go persiste el pedido como `PAID_PENDING_FULFILLMENT` y emite `ecommerce.order.paid`.
   - El ERP consume el evento de forma idempotente (Inbox) e intenta reservar/descontar stock atómicamente con `SELECT ... FOR UPDATE`:
     - **Camino feliz:** hay existencias → ERP crea pedido web confirmado y publica `sales.web_order.confirmed` + `inventory.stock.updated`.
     - **Compensación (race condition en la última unidad):** el stock fue tomado justo antes por Ventas o Ensamblaje → ERP publica `sales.web_order.stock_rejected` adjuntando `expected_restock_at` y productos alternativos → Go dispara reembolso automático vía Stripe Refund API (o deriva a backorder según regla de negocio) y notifica al cliente.

---

## 4. Topología de RabbitMQ y contratos de eventos (`v1`)

### Exchanges, colas y DLQ

| Exchange (`topic`) | Routing Key | Cola destino | Consumidor | DLQ (`tecnosmart.dlx`) |
| --- | --- | --- | --- | --- |
| `tecnosmart.erp.events` | `catalog.product.*` | `ecommerce.catalog.sync` | Go Worker Pool | `ecommerce.catalog.dlq` |
| `tecnosmart.erp.events` | `inventory.stock.*` | `ecommerce.stock.sync` | Go Worker Pool | `ecommerce.stock.dlq` |
| `tecnosmart.erp.events` | `procurement.restock.eta_updated` | `ecommerce.stock.sync` | Go Worker Pool | `ecommerce.stock.dlq` |
| `tecnosmart.erp.events` | `sales.web_order.*` | `ecommerce.order.saga` | Go Worker Pool | `ecommerce.order.dlq` |
| `tecnosmart.ecommerce.events` | `ecommerce.order.*` | `erp.web_orders.ingest` | NestJS Inbox | `erp.web_orders.dlq` |

### Catálogo de eventos

| Evento | Emisor | Consumidor | Propósito |
| --- | --- | --- | --- |
| `catalog.product.upserted` | `erp-api` | `ecommerce-api` | Sincroniza SKU, nombre, precio, categoría, estado activo y alternativos. |
| `inventory.stock.updated` | `erp-api` | `ecommerce-api` | Proyecta `available_qty` e `in_transit_qty` actualizados. |
| `procurement.restock.eta_updated` | `erp-api` | `ecommerce-api` | Actualiza fecha estimada de llegada para SKUs agotados. |
| `ecommerce.order.paid` | `ecommerce-api` | `erp-api` | Solicita confirmación y reserva definitiva de stock tras pago validado en Stripe. |
| `ecommerce.order.cancelled` | `ecommerce-api` | `erp-api` | Solicita liberación/cancelación si el cliente cancela antes del despacho. |
| `sales.web_order.confirmed` | `erp-api` | `ecommerce-api` | Confirma que la bodega reservó el pedido para preparación y despacho. |
| `sales.web_order.stock_rejected` | `erp-api` | `ecommerce-api` | Dispara compensación en Stripe (refund/backorder) por quiebre concurrente. |

### Envelope estándar obligatorio

```json
{
  "event_id": "01950a2c-7e4f-7b1a-9c2d-123456789abc",
  "event_type": "inventory.stock.updated",
  "version": 1,
  "occurred_at": "2026-11-24T22:30:00Z",
  "correlation_id": "550e8400-e29b-41d4-a716-446655440000",
  "producer": "erp-api",
  "payload": {
    "product_id": "uuid",
    "sku": "GPU-RTX4070-001",
    "available_qty": 12,
    "in_transit_qty": 20,
    "expected_restock_at": "2026-12-05T00:00:00Z"
  }
}
```

### Garantías de entrega
- **At-least-once delivery + Effectively-once processing:** ambos backends registran `event_id` en `inbox_processed_events` dentro de la misma transacción que procesa el negocio.
- **ACK manual obligatorio:** nunca usar auto-ACK. Errores permanentes (payload inválido) van a DLQ (`requeue=false`); errores transitorios reintentan con backoff acotado.
