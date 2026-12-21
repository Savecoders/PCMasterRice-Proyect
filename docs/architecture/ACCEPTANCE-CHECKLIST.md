# Checklist de Aceptación del Ecosistema Tecnosmart / PcMasterPiece (Fase 5)

Validación contra [SYSTEM-ARCHITECTURE.md](SYSTEM-ARCHITECTURE.md), [ERP-ARCHITECTURE.md](ERP-ARCHITECTURE.md) y [PLAN.md](PLAN.md).

## 1. Arquitectura e Independencia de Repositorios
- [x] **Repositorios independientes:** `PcMasterPiece`, `erp` y `platform-infra` operan sin imports cruzados ni esquemas de BD compartidos.
- [x] **Congelamiento legacy:** `PcMasterPiece/src/` y el `package.json` raíz permanecen sin modificaciones.
- [x] **Bases aisladas:** `erp_db` (`5432`) y `ecommerce_db` (`5433`) en instancias separadas de PostgreSQL 18 + Redis 7 + RabbitMQ 3.10.5.
- [x] **Topología declarativa y contratos v1:** `platform-infra/rabbitmq/definitions.json` (3 exchanges, 8 colas, 9 bindings) y 8 esquemas JSON v1 validados automáticamente con AJV (`pnpm test`).

## 2. ERP (`erp-api` + `erp-web` — Fases 3A y 3B)
- [x] **Hexagonal + DDD + aislamiento modular:** capas `domain/` puras sin decoradores NestJS ni drivers DB; comunicación entre módulos vía puertos exportados.
- [x] **Invariantes de stock de 3 estados:** `CHECK (physical_qty >= 0)`, `CHECK (reserved_qty >= 0)`, `CHECK (physical_qty - reserved_qty >= 0)`, `SELECT ... FOR UPDATE` y trigger append-only en `inventory_movements`.
- [x] **Prueba de concurrencia obligatoria:** 10 reservas simultáneas sobre la última unidad producen exactamente 1 ganador y 9 rechazos (`available_qty = 0`, 0 sobreventa).
- [x] **IAM + RBAC + LOPDP:** 6 perfiles Tecnosmart (`GERENCIA`, `VENTAS`, `LOGISTICA`, `ADMINISTRACION`, `ATENCION_CLIENTE`, `TECNOLOGIA`), guard deny-by-default, auditoría inmutable (`audit_logs`) y redacción PII en logs.
- [x] **Ensamblaje PC:** máquina de estados `DRAFT → RESERVED → CONSUMED | CANCELLED` con bloqueo y liberación atómica de stock.
- [x] **Ventas, alternativos y FIFO:** clientes unificados, ventas físicas, reservas en tránsito y avisos automáticos FIFO al recibir Órdenes de Compra.
- [x] **Reabastecimiento semi-automatizado:** cálculo `reorder_point`, generación automática `AUTO_GENERATED`, aprobación multinivel (`Logística → Administración → Gerencia` sobre `$2.000 USD`), OC y recepción en bodega.
- [x] **Contabilidad y SRI:** conciliación 3-Way Match (OC + Recepción + Factura) y puerto desacoplado `FiscalProviderPort` con adaptador sandbox de clave de acceso de 49 dígitos.
- [x] **MIS y Frontend (`erp-web`):** semáforo Verde/Amarillo/Rojo, alertas Ventas → Logística en tiempo real vía SSE, hook USB-HID `useBarcodeScanner` y vistas filtradas por permisos RBAC.
- [x] **Migración de planillas:** CLI idempotente `migrate-spreadsheets` con modo `--dry-run` y ejecución repetible verificada.

## 3. E-commerce (`PcMasterPiece` — Fases 2, 2B y 4)
- [x] **Storefront completo:** catálogo con specs/filtros, comparador `/compare`, armador `/builder`, lista de espera `/waitlist`, wishlists y combos cotizados en Go, carrito deslizable, búsqueda `⌘K`, estimador Ecuador + garantía/RMA 12 meses y reseñas verificadas únicamente sobre pedidos `CONFIRMED`.
- [x] **Accesibilidad y calidad:** `0` violaciones WCAG 2.2 AA en Playwright + Axe, `0px` overflow móvil `390×844`, `0` warnings en `oxlint` y `golangci-lint`.
- [x] **Integración viva RabbitMQ + Stripe + Saga:** `cmd/worker` publica Outbox hacia `tecnosmart.ecommerce.events` y consume `ecommerce.catalog.sync`, `ecommerce.stock.sync` y `ecommerce.order.saga` con Inbox idempotente y ACK manual; webhooks Stripe verificados con HMAC-SHA256 + reembolso automático ante `sales.web_order.stock_rejected`.

## 4. Validación E2E del Ecosistema Completo (Fase 5)
- [x] **Escenario de carrera (última unidad):** webhook Stripe + venta física + ensamblaje compitiendo en paralelo → exactamente 1 ganador, 0 sobreventa, pedido web perdedor compensado a `OUT_OF_STOCK_COMPENSATED` con `refund_id` automático.
- [x] **Escenario de reposición y FIFO:** quiebre → semáforo ROJO → solicitud automática → aprobación multinivel → OC → recepción → aviso FIFO → 3-way/SRI → proyección en vivo al catálogo Go (`availableQty` actualizado vía RabbitMQ).
- [x] **Manuales y documentación:** manuales por rol (`docs/manuals/USER-MANUALS-BY-ROLE.md`) y runbook técnico (`docs/manuals/TECHNICAL-RUNBOOK.md`) entregados.
