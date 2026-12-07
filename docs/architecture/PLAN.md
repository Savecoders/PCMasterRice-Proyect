# Plan Maestro de Implementación — Ecosistema Tecnosmart / PcMasterPiece

**`PcMasterPiece` es el monorepo de e-commerce:** reúne el backend en Go y el storefront en Next.js. **El ERP vive en otro repositorio**, con su API y su frontend. Ambos usan la infraestructura compartida de `platform-infra`. El alcance funcional se basa en la [Propuesta de Proyecto de Curso V2 - Night City.pdf](../Propuesta%20de%20Proyecto%20de%20Curso%20V2%20-%20Night%20City.pdf).

> **Regla sobre el proyecto legacy:** La landing (Node.js + Express + Handlebars) queda fuera de los cambios de e-commerce: no modificar `src/` ni el `package.json` de la raíz. El storefront de la **Fase 2** vive en `apps/web/`. La validación como reemplazo corresponde a la **Fase 4**; conciliar la regla legacy con el estado del repositorio queda pendiente por separado.

---

## Mapa de repositorios y aplicaciones

| Repositorio                                   | Ruta relativa a su raíz                            | Stack y estilo                                                                          | Rol en el ecosistema                                                                                              |
| --------------------------------------------- | -------------------------------------------------- | --------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `PcMasterPiece` (monorepo de e-commerce)      | `apps/api/`                                        | Go + PostgreSQL + Redis + RabbitMQ + Stripe (**Hexagonal + DDD + Event-Driven Design**) | Único backend de negocio del e-commerce: catálogo público, precios, carritos, pedidos, pagos y worker de eventos. |
| `PcMasterPiece` (monorepo de e-commerce)      | `apps/web/`                                        | [Next.js App Router + TypeScript 7](#stack-del-storefront)                              | Storefront (SSR/ISR), sesión web y checkout que consume la API Go.                                                |
| `erp` (repositorio separado)                  | `apps/erp-api/`                                    | NestJS + PostgreSQL + RabbitMQ (Monolito Modular + Hexagonal + DDD)                     | **Fuente de verdad** de inventario, ventas, ensamblaje, compras, contabilidad/SRI y MIS.                          |
| `erp` (repositorio separado)                  | `apps/erp-web/`                                    | React + Vite + TypeScript + TanStack Query                                              | Interfaz operativa y gerencial por rol (RBAC), semáforo y lectores de código de barras.                           |
| `platform-infra` (infraestructura compartida) | `docker-compose.yml`, `rabbitmq/`, `contracts/v1/` | Docker Compose + RabbitMQ + JSON Schemas                                                | Infraestructura local, topología declarativa de colas/DLQ y contratos de eventos versionados.                     |

El módulo Go tiene su propio `go.mod` y Next.js su propio `package.json`. Comparten un repositorio Git, no un proceso de compilación ni un despliegue. **Next.js consume la API Go por HTTP** y maneja la presentación y la sesión web, sin lógica de negocio ni acceso directo a bases de datos, Redis, RabbitMQ o Stripe. Go valida la identidad y autoriza las operaciones de negocio. El ERP sigue siendo la fuente de verdad del catálogo maestro, el inventario y las reservas; se integra con Go mediante eventos RabbitMQ `v1`, sin compartir código ni bases de datos.

Este mapa define la ubicación de las aplicaciones. Para el scaffolding, adaptar las referencias y plantillas que todavía suponen un repositorio por aplicación; las reglas arquitectónicas de cada componente y los contratos de eventos se mantienen.

---

## Orden de ejecución por fases

**La demo de e-commerce (Fase 2) está implementada y verificada localmente:** Next.js consume por HTTP la API Go para catálogo, carrito, checkout de prueba y seguimiento. El siguiente entregable del plan es el núcleo del ERP en su propio repositorio (Fase 3A); la integración con ERP y Stripe corresponde a la Fase 4 y la validación del ecosistema completo, a la Fase 5.

La base Go de las Fases 0–1 ya tiene `GET /healthz` y un flujo Outbox probado con PostgreSQL y RabbitMQ de prueba. Sigue pendiente validar el contrato canónico de `platform-infra` antes de activar la publicación real del worker.

### Fase 0 — Monorepo de e-commerce y base del backend Go

- **Objetivo:** Definir la estructura de `PcMasterPiece` y poder ejecutar la API y el worker de forma independiente, con infraestructura local reproducible y un primer contrato de eventos.
- **Tareas:**
  1. En el repositorio existente `PcMasterPiece`, definir `apps/api/` para Go y `apps/web/` para Next.js, sin repositorios Git anidados. Inicializar solo el módulo Go en esta fase: definir primero su ruta canónica y adaptar la plantilla de Go a `apps/api/AGENTS.md`. Dentro del módulo, crear `cmd/api` para HTTP, `cmd/worker` para procesos asíncronos, `internal/orders/{domain,application,infrastructure}` para el primer contexto, `internal/platform` para infraestructura compartida y `migrations/` para el esquema propio. Mantener las dependencias hacia el dominio, sin imports de adaptadores desde este.
  2. Una vez definida la estructura, preparar la [toolchain de Go](#toolchain-de-go) y registrar la versión en el proyecto.
  3. En `platform-infra`, crear `AGENTS.md` y un Compose mínimo con `postgres-ecommerce` (`ecommerce_db`, puerto `5433`) y `rabbitmq` con Management UI (puertos `5672`, `15672`). Mantener la topología en `rabbitmq/definitions.json`: exchanges `topic` `tecnosmart.ecommerce.events` y `tecnosmart.dlx`, binding `ecommerce.order.*` a la cola duradera `erp.web_orders.ingest` y su DLQ `erp.web_orders.dlq`. La Fase 1 usa esa cola en un entorno de prueba, no en un ERP real.
  4. Versionar el envelope y el esquema de `ecommerce.order.paid` en `platform-infra/contracts/v1/`, con fixtures válidos e inválidos, conforme a [la arquitectura global](SYSTEM-ARCHITECTURE.md). Completar los demás contratos y bindings antes de activar sus flujos en las Fases 3A y 4.
- **Criterio de salida:** En `platform-infra`, `docker compose up -d --wait` deja PostgreSQL y RabbitMQ listos con la topología declarada y los fixtures pasan su validación. Desde `apps/api/`, la API responde al chequeo de salud, el worker arranca y se detiene limpiamente, y pasan `go test -short ./...`, `go vet ./...` y `golangci-lint run`.

#### Toolchain de Go

Después de definir el módulo y antes de instalar o actualizar herramientas, consultar [las descargas oficiales de Go](https://go.dev/dl/) y elegir la **última versión estable exacta**, incluido el parche. No usar una versión antigua de la documentación, ni una beta o RC. Reutilizar el SDK local si coincide; si no, aprovisionar esa versión para el proyecto y verificar el SHA-256 oficial del artefacto, sin sustituir la instalación del sistema.

Declarar la versión en `apps/api/go.mod` y fijar la misma versión del SDK en el entorno de desarrollo, CI y la imagen de build de Go. Verificar la coincidencia con `GOTOOLCHAIN=local go version`. Fijar también una versión compatible de `golangci-lint`: si aún no admite el nuevo Go, registrar el bloqueo en lugar de bajar la versión de Go. Usar pines exactos para builds reproducibles, no etiquetas `latest` ni actualizaciones implícitas.

### Fase 1 — Go y diseño orientado a eventos: Outbox transaccional

El flujo se implementa en `apps/api/`, sin depender del storefront ni del repositorio del ERP.

- **Objetivo:** Probar `pago simulado en un test → pedido pagado + Outbox en PostgreSQL → RabbitMQ → consumidor idempotente`. No habilitar pagos simulados por HTTP ni depender de Stripe o del ERP para esta prueba.
- **Tareas:**
  1. En `orders`, definir la transición a `PAID_PENDING_FULFILLMENT`. Guardar el cambio de estado y el envelope validado de `ecommerce.order.paid` en `outbox_events` **en la misma transacción**. Si hay rollback, no queda ni el cambio de estado ni el evento. Conservar un `event_id` único y estable en todos los reintentos; el handler no publica en RabbitMQ.
  2. En `cmd/worker`, publicar desde la Outbox a `tecnosmart.ecommerce.events`. Reclamar lotes pequeños de filas pendientes con `FOR UPDATE SKIP LOCKED` y un lease recuperable, sin mantener abierta la transacción durante I/O de red. Publicar mensajes persistentes y marcar `published_at` solo tras confirmación positiva del broker y sin devolución por falta de ruta. Si falla la publicación o el worker cae, el evento sigue siendo recuperable; reintentar con backoff acotado y observar la antigüedad de los pendientes.
  3. Probar la recepción con un consumidor de integración que registre el `event_id` en `inbox_processed_events` y aplique su efecto en una sola transacción, con ACK posterior al commit. La entrega es **al menos una vez**: si el publicador cae tras la confirmación y antes de marcar la fila, puede emitir el mismo evento nuevamente. La restricción única del Inbox evita repetir el efecto. El consumidor productivo se implementa en `erp-api` en la Fase 3A y se conecta al e-commerce en la Fase 4.
- **Criterio de salida:** Las pruebas de integración verifican rollback sin evento, persistencia durante una caída del broker y entrega tras recuperarlo, mensajes no enrutados que no se marcan como publicados, y redelivery sin duplicar el efecto. Pasan `go test -race ./...` y las pruebas con PostgreSQL y RabbitMQ reales, sin Stripe ni ERP.

### Fase 2 — E-commerce: API Go y storefront Next.js

- **Objetivo:** Entregar un recorrido de catálogo, carrito, checkout y seguimiento de pedido en `PcMasterPiece`, con Next.js conectado a Go por HTTP y sin depender del ERP.
- **Tareas:**
  1. Definir el contrato HTTP para catálogo, carrito, checkout y pedidos. Implementar los casos de uso en `apps/api/`: catálogo y precios desde PostgreSQL, carrito persistente en Redis con TTL, y creación y consulta de pedidos. Preparar PostgreSQL y Redis locales para el e-commerce (ver `platform-infra`; usar instancias desechables si todavía no están disponibles). Cargar datos de prueba en Go para catálogo, disponibilidad y estados de pedido; no agregar endpoints que simulen pagos.
  2. Crear `apps/web/` con App Router, su `package.json`, lockfile y `AGENTS.md`, sin cambiar el paquete legacy. Usar [el stack del storefront](#stack-del-storefront). Better Auth gestiona las sesiones de la demo en memoria, sin registro público. El cliente HTTP del servidor Next.js usa una credencial que Go valida; ni la cookie de sesión ni una cabecera de identidad aportada por el navegador reemplazan esa autorización.
  3. Construir catálogo público (SSR/ISR) con búsqueda, filtros, disponibilidad, ETA y alternativos cuando estén presentes; carrito, checkout sin cobros reales y seguimiento de estados asíncronos (`PAYMENT_PROCESSING`, `PAID_PENDING_FULFILLMENT`, `CONFIRMED`, `OUT_OF_STOCK_COMPENSATED`). No cachear entre usuarios carritos ni pedidos. Los estados de prueba provienen de fixtures en Go, no de lógica duplicada en Next.js.
  4. Verificar `tsc --noEmit`, el build de producción con Turbopack, la integración de Tailwind con `@usalyt/ui`, la accesibilidad (WCAG 2.2), Core Web Vitals y el flujo E2E de Playwright contra la API Go local.
- **Criterio de salida:** Playwright verifica catálogo, carrito persistente y seguimiento de un pedido de prueba contra Go, sin ERP ni Stripe reales. Go calcula los importes y no permite consultar pedidos ajenos. No se activa la publicación real del worker sin validar el contrato canónico de `platform-infra`.

#### Evidencia de aceptación local

Validación sobre `0d1de15` con cambios locales sin commit; no certifica esa revisión por sí sola.

- En `apps/web/` pasaron `pnpm typecheck`, `pnpm lint`, `pnpm test:unit` (9 pruebas) y `pnpm build`.
- Desde la raíz, `make test-e2e` pasó contra el build de producción, con PostgreSQL y Redis desechables. La integración Go con `-race` verificó persistencia del carrito, importes, deduplicación del checkout y aislamiento de pedidos. Playwright pasó sus 3 pruebas y cubrió el checkout sin cobros y los cuatro estados de pedido. Axe no detectó infracciones en los chequeos automatizados WCAG 2.2 AA de catálogo, carrito, checkout ni seguimiento; no reemplaza una auditoría manual.
- Muestra local del catálogo en Chromium sin interfaz (390 × 844, clic en «Menú»): **LCP 384 ms**, **CLS 0,023**, **INP 24 ms**. Es una sola medición de laboratorio, no un resultado de campo.

### Fase 2B — Evolución funcional del e-commerce (componentes PC, audio/headsets, periféricos y gadgets)

Extensión incremental sobre `apps/api/` y `apps/web/` (sin bloquear el inicio del ERP en la Fase 3A ni romper la frontera arquitectónica). **Regla invariable:** toda lógica de negocio (especificaciones, filtros, compatibilidad, precios de bundles, listas de espera y validación de identidad) vive en **Go (`apps/api/`)**; Next.js (`apps/web/`) permanece como capa fina de presentación con `@usalyt/ui`, WCAG 2.2 AA (`0` violaciones `axe-core`) y **cero datos fabricados** (sin reseñas, calificaciones ni conteos de usuarios inventados).

#### Nivel 1 — Funcionalidades de alto impacto (implementables antes de ERP/Stripe)
1. **Especificaciones estructuradas, taxonomía ampliada y filtrado multifaceta (base obligatoria):**
   - Ampliar el catálogo más allá de los 6 componentes base hacia **Audio y headsets**, **Periféricos** (teclados/mouse), **Monitores** y **Gadgets y accesorios** (hubs/docks USB-C).
   - Agregar `brand` y `specs` (`jsonb`) en `catalog_products` (ej. `socket`, `vram`, `tdp`, `conexion`, `drivers`, `anc`, `bateria`, `switches`, `dpi`, `panel`, `puertos`) con migración aditiva `0004_catalog_specs.up.sql`.
   - Extender `GET /v1/catalog` con ordenamiento validado por allowlist (`sku`, `price_asc`, `price_desc`, `available`), rango de precios en centavos USD (`minPrice`, `maxPrice`) y filtro por `brand`, además de búsqueda sobre `sku`, `name` y `brand`.
2. **Comparador técnico lado a lado (`/compare?skus=...`):**
   - Endpoint `GET /v1/catalog/compare?skus=...` en Go (1–4 SKUs únicos válidos reutilizando `Repository.Find`).
   - Bandeja ligera de comparación en cliente (Zustand solo para estado de UI + URL compartible) y matriz `@usalyt/ui` con `tabular-nums`, resaltado de diferencias y filtro «Solo diferencias».
3. **Armador guiado de PC con validación de compatibilidad (`/builder`):**
   - Selector por ranura (CPU → Motherboard → RAM → GPU → SSD → PSU → Gabinete → periféricos/headset opcionales).
   - Go valida reglas reales (socket, generación DDR, consumo estimado vs. holgura de PSU), sugiere alternativos en stock/ETA y agrega la configuración completa al carrito en Redis en un solo paso.
4. **Lista de espera FIFO por reposición («Avísame cuando vuelva»):**
   - Suscripción en PDP para SKUs sin stock, enlazada a la cuenta autenticada en Go y preparada para integrarse con la lista de espera FIFO del ERP (Fase 3B/4).
5. **Listas guardadas / wishlists y bundles con precio en servidor:**
   - Listas persistentes por cuenta (ej. setup de oficina o gaming) y combinaciones sugeridas en PDP y carrito calculadas exclusivamente en Go.

#### Nivel 2 — Mejoras rápidas de conversión sobre `@usalyt/ui`
- **Carrito deslizable (drawer)** con `@usalyt/ui/sheet` / `drawer` para ver subtotales y ajustar cantidades sin abandonar el catálogo.
- **Búsqueda instantánea (`⌘K`)** con `@usalyt/ui/command` filtrando por SKU, marca, modelo o categoría con badge de stock y precio USD.
- **Estimador de entrega y garantía (Ecuador):** retiro local en Guayaquil vs. envío nacional (costo/ETA referencial) y seguimiento de garantía/RMA por línea de pedido.
- **Reseñas y preguntas verificadas:** habilitar únicamente cuando existan pedidos reales en estado `CONFIRMED` (nunca con datos semilla simulados).

#### Nivel 3 — Capacidades sujetas a Fases 3–4
- **Stripe Checkout alojado** con compensación Saga automática (reembolso o backorder ante contención de última unidad).
- **Facturación electrónica SRI** (consumidor final vs. RUC/cédula para pymes en Ecuador, cumpliendo higiene PII/LOPDP en logs).
- **Sincronización en vivo de stock de 3 estados** desde el ERP vía RabbitMQ (`ecommerce.catalog.sync`, `ecommerce.stock.sync`).

#### Secuencia recomendada de ejecución
`#1 (specs, categorías, filtros/ordenamiento)` → `#2 (comparador /compare)` → `#3 (armador /builder)` → `#4 (lista de espera FIFO)` → `#5 (wishlists/bundles)` y mejoras de Nivel 2. Todo depende de `#1` para evitar lógica frágil sobre descripciones de texto plano.

#### Stack del storefront

Versiones estables verificadas en el [registro público de npm](https://registry.npmjs.org/) el **2026-11-30**. Volver a comprobar las versiones estables y sus compatibilidades al inicializar la app, y fijar versiones exactas en `package.json` y el lockfile. No dejar etiquetas `latest`, previews ni rangos abiertos para estas dependencias.

| Tecnología                     | Paquete                                                                   | Versión        | Responsabilidad                                                                                                              |
| ------------------------------ | ------------------------------------------------------------------------- | -------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| Next.js App Router + Turbopack | `next`                                                                    | `16.4.6`       | Rutas y renderizado. Turbopack viene integrado para `next dev` y `next build`; no se instala aparte.                         |
| React                          | `react`, `react-dom`                                                      | `19.3.1` ambos | Mantener las dos versiones alineadas. Server Components por defecto.                                                         |
| TypeScript 7                   | `typescript`                                                              | `7.0.2`        | Modo estricto y `tsc --noEmit`; no usar `@typescript/native-preview`.                                                        |
| Zustand                        | `zustand`                                                                 | `5.1.0`        | Estado de UI en componentes cliente. No almacenar credenciales ni usarlo como fuente de verdad de precios, stock o carritos. |
| Zod                            | `zod`                                                                     | `4.6.7`        | Validar formularios, entradas y respuestas de la API Go en tiempo de ejecución. No reemplaza la validación de dominio en Go. |
| Better Auth                    | `better-auth`                                                             | `1.7.29`       | Inicio de sesión del storefront. En la demo usa dos cuentas de prueba, sesiones en memoria y registro público deshabilitado. |
| Tailwind CSS 4                 | `tailwindcss`, `@tailwindcss/postcss`                                     | `4.3.5` ambos  | Estilos y procesamiento CSS mediante PostCSS.                                                                                |
| Biblioteca UI                  | [`@usalyt/ui`](https://www.npmjs.com/package/@usalyt/ui?activeTab=readme) | `0.0.2`        | Componentes y tema del storefront; declara compatibilidad con React 19 y Tailwind 4.                                         |

Fijar una versión LTS de Node.js compatible con `next` (`>=20.9.0`) y una versión exacta de pnpm para desarrollo y CI. Los rangos publicados no sustituyen el typecheck ni una compilación con estas versiones instaladas.

### Fase 3 — ERP (repositorio separado `erp`)

#### Fase 3A — Núcleo transaccional y contratos con el backend Go

- **Objetivo:** Construir el núcleo transaccional del ERP con invariantes ACID de stock y publicación confiable a RabbitMQ.
- **Tareas:**
  1. Inicializar el repositorio `erp` fuera de `PcMasterPiece` y crear `apps/erp-api/` (NestJS + TypeScript estricto + PostgreSQL) con su `AGENTS.md`. Agregar `postgres-erp` (`erp_db`, puerto `5432`) a `platform-infra`, separado de `ecommerce_db`, y completar `tecnosmart.erp.events` y los bindings, esquemas y DLQs para catálogo, stock e integración de pedidos según la arquitectura global.
  2. Implementar módulos base bajo Arquitectura Hexagonal + DDD:
     - `iam`: autenticación JWT/Refresh, RBAC para los 6 perfiles del PDF (Gerencia, Ventas, Logística, Administración/Contabilidad, Atención al Cliente, Tecnología) y auditoría.
     - `catalog`: CRUD del catálogo maestro (>2.800 SKUs), categorías y grafo de productos similares/compatibles.
     - `inventory`: stock de 3 estados (`physical_qty`, `reserved_qty`, `available_qty`), constraints `CHECK` en PostgreSQL, locks `SELECT ... FOR UPDATE`, kardex inmutable en tiempo real y políticas (`min_stock`, `safety_stock`, `reorder_point`).
     - `integration`: tabla `outbox_events` + worker publicador hacia `tecnosmart.erp.events` + tabla `inbox_processed_events` + consumidor de `erp.web_orders.ingest`.
  3. Escribir tests unitarios de dominio + **tests de integración de concurrencia** (reservas simultáneas sobre la última unidad).
- **Criterio de salida:** Crear/actualizar un SKU o registrar un movimiento de stock en `erp-api` persiste en PostgreSQL con invariantes ACID y publica automáticamente el evento validado contra `contracts/v1/` en RabbitMQ. Con fixtures del contrato v1, el ERP consume `ecommerce.order.paid` de manera idempotente, decide la reserva y publica el resultado por su propia Outbox. No depende del storefront para estas pruebas.

#### Fase 3B — ERP operativo, innovaciones y frontend

- **Objetivo:** Completar toda la lógica de negocio de la propuesta V2 (TPS + MIS) y la interfaz de usuario por rol.
- **Tareas Backend (`erp-api`):**
  1. `assembly`: flujo de reserva temporal de componentes para ensamblaje de PC (`DRAFT → RESERVED → CONSUMED | CANCELLED`).
  2. `sales`: base unificada de clientes, cotizaciones, pedidos físicos/web, reservas sobre stock en tránsito, sugerencia de alternativos y **lista de espera FIFO con aviso automático** (incluyendo job diario de alertas por retraso de reposición).
  3. `procurement`: maestro de proveedores (`lead_time`, condiciones de pago, precios), **motor de reabastecimiento semi-automatizado** basado en historial ≥12 meses, flujo de aprobación multinivel (Logística → Administración → Gerencia según umbral), Órdenes de Compra (OC) y recepción en bodega.
  4. `accounting`: registro de facturas de proveedores, **conciliación 3-way match** (OC + recepción + factura), pagos, retenciones y puerto `FiscalProviderPort` para cumplimiento SRI (con adaptador sandbox + interfaz lista para producción).
  5. `analytics` (MIS): **panel de semáforo de abastecimiento** (Verde/Amarillo/Rojo), alertas Ventas → Logística en tiempo real (WebSocket/SSE) y KPIs gerenciales (quiebres, cancelaciones, rotación, compras de emergencia, lead time, satisfacción).
  6. CLI idempotente de migración inicial (`scripts/migrate-spreadsheets`) con modo `--dry-run` para cargar catálogo, conteo físico inicial, proveedores, clientes e historial de 12 meses.
- **Tareas Frontend (`erp-web`):**
  1. Crear `apps/erp-web/` (React + Vite + TypeScript + TanStack Query) con su `AGENTS.md` en el mismo repositorio `erp` que `apps/erp-api/`.
  2. Implementar vistas protegidas por RBAC para todas las áreas.
  3. Implementar hook `useBarcodeScanner` (USB-HID) en recepción de OC y despacho de bodega.
  4. Conectar suscripción en tiempo real al semáforo de abastecimiento, alertas críticas y avisos FIFO.
- **Criterio de salida:** Todas las áreas definidas en el organigrama de Tecnosmart operan el ciclo completo (venta física, ensamblaje, recepción con escáner, reposición automática, aprobación, 3-way match y tablero MIS) con tests pasando.

### Fase 4 — Integración del e-commerce con ERP y Stripe

- **Objetivo:** Conectar el storefront de la Fase 2 al catálogo real y probar el ciclo de pago y fulfillment completo a través de Go. Validar el reemplazo de la landing sin modificar la app legacy.
- **Tareas:**
  1. Verificar en `platform-infra` Redis (puerto `6379`) y los contratos, bindings y DLQs canónicos, incluido `ecommerce.order.paid` v1, antes de activar el worker que publica.
  2. Actualizar el catálogo expuesto por Go con la proyección real del ERP: worker pools consumiendo `ecommerce.catalog.sync` y `ecommerce.stock.sync` con Inbox idempotente, proyección en PostgreSQL (`ecommerce_db`) y caché en Redis. Conservar el contrato HTTP del storefront.
  3. Completar `orders` en Go (Stripe Checkout + Saga):
     - Go crea la sesión de Stripe Checkout para el pedido y el storefront redirige al checkout alojado. Next.js no procesa tarjetas ni usa claves privadas de Stripe.
     - Go verifica el webhook de Stripe y deduplica por `stripe_event_id` en la misma transacción que actualiza el pedido y escribe `ecommerce.order.paid` en la Outbox de la Fase 1.
     - El consumidor de `ecommerce.order.saga` procesa `sales.web_order.confirmed` y `sales.web_order.stock_rejected`; ante rechazo compensa con reembolso de Stripe o backorder con alternativos/ETA.
  4. Ejecutar `go test -race ./...`, pruebas de carga de catálogo y consumo concurrente, y Playwright con los servicios integrados. Medir el tiempo que tarda el storefront en reflejar una actualización real de stock.
- **Criterio de salida:** El storefront muestra el catálogo sincronizado, completa una compra con tarjeta de prueba Stripe y refleja la confirmación o compensación sin duplicados. El corte productivo queda sujeto a la aceptación de la Fase 5.

### Fase 5 — Integración E2E, Migración de Datos y Validación de Aceptación

- **Objetivo:** Validar el ecosistema completo frente a los 4 objetivos específicos del proyecto de curso.
- **Tareas:**
  1. Ejecutar pruebas E2E del ecosistema completo (las 4 aplicaciones de `PcMasterPiece` y `erp`, más RabbitMQ, 2 PostgreSQL y Redis):
     - Escenario de carrera: compra web en Stripe + venta física + reserva de ensamblaje compitiendo por la última unidad → 0 sobreventa, compensación limpia en el perdedor.
     - Escenario de reposición: salida de stock cruza punto de reorden → semáforo cambia a Amarillo/Rojo → solicitud automática → aprobación → OC → recepción con lector → aviso FIFO a cliente en espera → evento `inventory.stock.updated` habilita compra en Next.js.
  2. Ejecutar migración inicial de datos depurados (catálogo, inventario físico inicial, proveedores, clientes, historial 12 meses).
  3. Generar manuales de usuario por rol, guías rápidas y manual técnico para capacitación y validación con usuarios clave.
- **Criterio de salida:** Checklist de aceptación completo contra todos los requerimientos de `docs/architecture/ERP-ARCHITECTURE.md` y `docs/architecture/SYSTEM-ARCHITECTURE.md` antes del reemplazo productivo de la landing.

---

## Referencias cruzadas

- Reglas de agentes y estándares: [AGENTS.md](../../AGENTS.md)
- Plantillas de `AGENTS.md` por componente, para adaptar al mapa de este plan: [AGENTS-TEMPLATES.md](AGENTS-TEMPLATES.md)
- Arquitectura global y contratos RabbitMQ: [SYSTEM-ARCHITECTURE.md](SYSTEM-ARCHITECTURE.md)
- Arquitectura profunda del ERP: [ERP-ARCHITECTURE.md](ERP-ARCHITECTURE.md)
