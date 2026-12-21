# Manual Técnico y Runbook Operativo — Ecosistema Tecnosmart / PcMasterPiece

## 1. Topología de repositorios independientes
| Repositorio | Ruta | Responsabilidad | Base de datos |
| --- | --- | --- | --- |
| `platform-infra` | `../platform-infra` | Docker Compose, topología declarativa RabbitMQ (`definitions.json`), contratos JSON v1 y E2E del ecosistema | — |
| `erp` | `../erp` (`apps/erp-api`, `apps/erp-web`) | Fuente de verdad (NestJS + React/Vite): IAM, catálogo maestro, stock 3 estados, ensamblaje, ventas/FIFO, compras, 3-way/SRI, MIS | `erp_db` (`5432`) |
| `PcMasterPiece` | `.` (`apps/api`, `apps/web`) | E-commerce de alta concurrencia (Go + Next.js 16): proyección de lectura, carrito Redis, Stripe Checkout/Webhooks, Saga | `ecommerce_db` (`5433`) + Redis (`6379`) |

## 2. Arranque local integrado
```bash
# 1. Infraestructura compartida (2 PostgreSQL aislados + Redis + RabbitMQ)
cd ../platform-infra
cp .env.example .env
docker compose up -d --wait
pnpm install && pnpm test

# 2. ERP (migraciones + API + Web)
cd ../erp
pnpm install && pnpm build
ERP_DATABASE_URL="postgres://erp_app:<pass>@127.0.0.1:5432/erp_db?sslmode=disable" \
ERP_RABBITMQ_URL="amqp://tecnosmart:<pass>@127.0.0.1:5672/" \
ERP_JWT_SECRET="<32+ chars>" ERP_RUN_MIGRATIONS=1 \
pnpm --filter @tecnosmart/erp-api start
# En otra terminal (frontend operacional ERP):
VITE_ERP_API_URL="http://127.0.0.1:4000" pnpm --filter @tecnosmart/erp-web dev

# 3. Migración inicial de hojas de cálculo (idempotente)
ERP_DATABASE_URL="..." pnpm --filter @tecnosmart/erp-api migrate:spreadsheets -- --dry-run
ERP_DATABASE_URL="..." pnpm --filter @tecnosmart/erp-api migrate:spreadsheets

# 4. E-commerce Go API + Worker RabbitMQ
cd ../PcMasterPiece/apps/api
COMMERCE_DEMO=1 HTTP_ADDR="127.0.0.1:8080" \
COMMERCE_PG_URL="postgres://ecommerce_app:<pass>@127.0.0.1:5433/ecommerce_db?sslmode=disable" \
COMMERCE_REDIS_URL="redis://:<pass>@127.0.0.1:6379/0" \
COMMERCE_API_SECRET="<32+ chars>" STRIPE_WEBHOOK_SECRET="<whsec_...>" \
BETTER_AUTH_URL="http://127.0.0.1:3000" go run ./cmd/api
# En otra terminal (worker Outbox + consumidor RabbitMQ):
ECOMMERCE_WORKER_ENABLED=1 \
COMMERCE_PG_URL="postgres://ecommerce_app:<pass>@127.0.0.1:5433/ecommerce_db?sslmode=disable" \
COMMERCE_RABBITMQ_URL="amqp://tecnosmart:<pass>@127.0.0.1:5672/" \
go run ./cmd/worker
```

## 3. Contratos RabbitMQ, DLQ e idempotencia
- **Exchanges:** `tecnosmart.erp.events`, `tecnosmart.ecommerce.events`, `tecnosmart.dlx`.
- **Colas y DLQs:** `ecommerce.catalog.sync` (`*.dlq`), `ecommerce.stock.sync` (`*.dlq`), `ecommerce.order.saga` (`*.dlq`), `erp.web_orders.ingest` (`*.dlq`).
- **Manual ACK:** ningún consumidor usa auto-ACK. Errores permanentes de esquema van a DLQ (`requeue=false`); errores transitorios se reintentan y se deduplican por `event_id` en `inbox_processed_events`.

## 4. Seguridad, Stripe, SRI y LOPDP
- **Stripe:** Go verifica `Stripe-Signature` (HMAC-SHA256 en tiempo constante con ventana de 5 minutos) y deduplica `stripe_event_id` en `inbox_processed_events` en la misma transacción que registra `PAID_PENDING_FULFILLMENT` y `outbox_events`. Para producción basta definir `STRIPE_SECRET_KEY` y `STRIPE_WEBHOOK_SECRET`; nunca exponer claves en Next.js.
- **SRI Ecuador:** `FiscalProviderPort` usa `SriSandboxAdapter` en desarrollo/pruebas (claves de acceso de 49 dígitos módulo 11). Para producción, inyectar el adaptador SOAP/REST firmado con certificado `.p12` sin tocar el dominio de `accounting`.
- **LOPDP:** `apps/erp-api/src/shared/infrastructure/logger.ts` enmascara correos, cédulas, RUC, teléfonos y tokens en logs JSON estructurados; `audit_logs` e `inventory_movements` tienen triggers PostgreSQL que prohíben `UPDATE`/`DELETE`.

## 5. Prueba E2E integral del ecosistema (Fase 5)
```bash
node ../platform-infra/scripts/e2e-ecosystem.mjs
```
Valida de punta a punta el escenario de carrera sobre la última unidad (Stripe webhook + venta física + ensamblaje → 0 sobreventa + reembolso Saga automático) y el ciclo completo de reposición → semáforo ROJO → aprobación multinivel → OC → recepción → aviso FIFO → conciliación 3-way/SRI → actualización en vivo del catálogo Go.
