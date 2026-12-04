# Standalone `AGENTS.md` Templates — Independent Repositories

Copy the corresponding section as the root `AGENTS.md` when initializing each independent repository. Each template is self-contained and enforces zero source-code coupling across repositories.

---

## Template 1: `ecommerce-api/AGENTS.md` (Go — Hexagonal Architecture + DDD + Event-Driven Design)

```markdown
# AGENTS.md — E-commerce API (Go)

## Mission & Architectural Style
High-concurrency, asynchronous e-commerce backend built in **Go** using **Hexagonal Architecture (Ports & Adapters)**, **Domain-Driven Design (DDD)**, and **Event-Driven Design (CQRS Read Side + Saga Choreography)**.

This service owns storefront reads, carts, Stripe payments/webhooks, and web order lifecycle. It is **NOT** the source of truth for warehouse stock; it projects catalog and stock from RabbitMQ events published by the ERP and reconciles paid orders asynchronously via Saga events.

## Universal Engineering Rules
- **Repo Independence:** Never reference sibling repository paths, share DB schemas with the ERP, or bypass RabbitMQ contracts.
- **Conventional Commits Only:** Use `feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `chore:`, `perf:`. Never include `Co-Authored-By` or AI attribution trailers.
- **Contract-First Events:** Every RabbitMQ message MUST match the versioned JSON schema (`event_id`, `event_type`, `version`, `occurred_at`, `correlation_id`, `producer`, `payload`).
- **Secrets & PII Hygiene:** Never commit `.env` files, Stripe keys, or credentials. Redact customer PII in structured logs (`log/slog`).

## Hard Architectural Rules (Non-Negotiable)

### 1. Hexagonal Dependency Rule
- Dependencies point **strictly inward**: `infrastructure -> application -> domain`.
- `internal/<context>/domain/` MUST have **ZERO imports** from:
  - HTTP frameworks (`chi`, `fiber`, `gin`, `net/http`)
  - Database/cache drivers (`pgx`, `sqlx`, `gorm`, `redis`)
  - Message brokers (`amqp091-go`)
  - Payment SDKs (`stripe-go`)
  - Serialization struct tags (`json:`, `db:`) on core domain aggregates (keep DTOs and persistence models in `infrastructure/`).
- Define **Ports (interfaces)** in `domain/ports/` or `application/ports/` — small, consumer-owned interfaces (1–4 methods max).

### 2. Domain-Driven Design (DDD)
- Organize strictly by **Bounded Context** (`catalog`, `cart`, `orders`), never by top-level technical folders (`models/`, `controllers/`, `services/`).
- Enforce all invariants inside **Aggregates** and **Value Objects** via constructors (`NewMoney`, `NewSKU`, `NewWebOrder`) returning typed domain errors. Never bypass constructors with raw struct literals outside tests.
- Use **Ubiquitous Language**: `WebOrder`, `CatalogItem`, `StockProjection`, `PaymentIntent`, `StockCompensation`, `CartItem`.
- Model state transitions as explicit aggregate methods (`order.MarkPaid()`, `order.ConfirmByWarehouse()`, `order.RejectAndCompensate()`) that record **Domain Events** (`order.PullEvents()`).

### 3. Event-Driven Design (CQRS + Saga + Concurrency)
- **CQRS Separation:** Queries (`application/queries`) read from optimized projections (PostgreSQL Read Model + Redis cache). Commands (`application/commands`) mutate aggregates and emit events via Transactional Outbox.
- **Transactional Outbox & Idempotent Inbox:**
  - Persist outgoing events to `outbox_events` in the same DB transaction as aggregate writes; relay via background worker.
  - Every RabbitMQ consumer MUST deduplicate `event_id` in `inbox_processed_events` inside the same DB transaction as the state update.
  - Use **manual ACK** only after DB commit. NACK (`requeue=false`) to DLQ on permanent deserialization/validation errors; retry transient errors with bounded backoff.
- **Stripe Webhooks:** Verify signature (`stripe.ConstructEvent`), deduplicate by `stripe_event_id`, persist state + outbox event atomically, and respond `200 OK` fast.
- **Saga Compensation:** On `sales.web_order.stock_rejected`, execute compensation idempotently (Stripe Refund API or backorder transition).
- **Go Concurrency Discipline:**
  - Propagate `context.Context` as the first parameter across all I/O boundaries.
  - Bound concurrency with explicit worker pools and RabbitMQ `QoS` (`prefetch`). Never spawn unbounded goroutines.
  - Every goroutine MUST honor `ctx.Done()` and support graceful shutdown (`SIGINT`/`SIGTERM`).

## Canonical File Structure

```text
.
├── AGENTS.md
├── Makefile                          # test, lint, migrate, run-api, run-worker
├── go.mod
├── go.sum
├── cmd/
│   ├── api/main.go                   # HTTP API composition root (DI wiring only)
│   └── worker/main.go                # RabbitMQ consumers & Outbox relay root
├── migrations/                       # SQL migrations (golang-migrate / goose)
├── contracts/                        # Versioned JSON schema validators
└── internal/
    ├── platform/                     # Technical infra only (no business rules)
    │   ├── config/                   # Env config & validation
    │   ├── logger/                   # Structured log/slog with PII redaction
    │   ├── postgres/                 # pgxpool + TxManager (Unit of Work)
    │   ├── redis/                    # Redis client & cache helpers
    │   ├── rabbitmq/                 # Connection, channel pool, topology, DLQ consumer
    │   ├── outbox/                   # Outbox store & background publisher
    │   └── httpserver/               # Middleware (correlation-id, recovery, metrics)
    ├── shared/
    │   └── kernel/                   # Shared Value Objects (Money, SKU, EventEnvelope, DomainEvent)
    ├── catalog/                      # Bounded Context: Public Catalog Read Model (CQRS Query)
    │   ├── domain/                   # entities/, valueobjects/, errors.go, ports/
    │   ├── application/              # queries/, handlers/ (OnProductUpserted, OnStockUpdated, OnRestockETAUpdated)
    │   └── infrastructure/           # postgres/, redis/, rabbitmq/, http/
    ├── cart/                         # Bounded Context: Shopping Cart (Redis-backed)
    │   ├── domain/
    │   ├── application/
    │   └── infrastructure/
    └── orders/                       # Bounded Context: Checkout, Stripe & Order Saga
        ├── domain/                   # aggregates/ (WebOrder), events/, errors.go, ports/
        ├── application/              # commands/, queries/
        └── infrastructure/           # postgres/, stripe/, rabbitmq/, http/
```

## Error Handling & Testing Gates
- Wrap infrastructure errors with `fmt.Errorf("op: %w", err)`; map domain sentinel errors to HTTP codes only in `infrastructure/http`.
- Prefer table-driven tests (`t.Run(tt.name, ...)`) with small fakes/mocks at port boundaries.
- Run `go test -race ./...` and `golangci-lint run` before completion.
- Guard DB/RabbitMQ integration tests with `if testing.Short() { t.Skip() }` and use `t.TempDir()` for filesystem tests.
```

---

## Template 2: `apps/ecommerce-web/AGENTS.md` (Next.js App Router + TypeScript 7)

```markdown
# AGENTS.md — E-commerce Web (Next.js)

## Mission & Architectural Style
Build the Phase 2 storefront in the PcMasterPiece monorepo. Use the versions in `docs/architecture/PLAN.md` under “Stack del storefront”: Next.js App Router with Turbopack, strict TypeScript 7, Tailwind CSS, and `@usalyt/ui`. The storefront consumes commerce data and actions only through `ecommerce-api` (Go) over HTTP.

## Hard Architectural Rules
- **Thin `src/app/` Layer:** Route files (`page.tsx`, `layout.tsx`, `loading.tsx`, `error.tsx`) compose feature modules and handle metadata/params only.
- **Server Components First:** Default to RSC; place `'use client'` only on interactive leaf components. Use Zustand for local UI state, not authoritative cart contents, prices, or credentials.
- **Web Session:** Better Auth handles the storefront's demo sessions in memory, with public registration disabled. Go validates identity and authorizes commerce operations. Keep server credentials server-side; never rely on browser-supplied identity headers.
- **Async Order UX:** Explicitly render async Saga states (`PAYMENT_PROCESSING`, `PAID_PENDING_FULFILLMENT`, `CONFIRMED`, `OUT_OF_STOCK_COMPENSATED`).
- **Stripe PCI Discipline:** Redirect to hosted Stripe Checkout using the URL Go returns in Phase 4. Never collect card data or initialize a server-side Stripe SDK in Next.js.
- **Boundary Validation:** Use Zod for API payloads and forms; no `any` types. Do not access ERP, databases, Redis, or RabbitMQ from Next.js.
- **Accessibility & Performance:** Semantic HTML, WCAG 2.2 AA compliance, `next/image` with explicit dimensions.
- **Conventional Commits Only:** Never include `Co-Authored-By` or AI attribution trailers.

## Canonical File Structure

```text
.
├── AGENTS.md
├── next.config.ts
├── tsconfig.json                     # strict: true, noUncheckedIndexedAccess: true
└── src/
    ├── app/
    │   ├── (storefront)/
    │   │   ├── page.tsx
    │   │   ├── products/[sku]/page.tsx
    │   │   ├── cart/page.tsx
    │   │   ├── checkout/page.tsx
    │   │   └── orders/[id]/page.tsx
    │   └── layout.tsx
    ├── features/
    │   ├── catalog/                  # domain/, api/, components/, hooks/
    │   ├── cart/                     # domain/, api/, store/, components/
    │   ├── checkout/                 # api/, components/
    │   └── orders/                   # domain/, api/, components/
    └── shared/
        ├── ui/                       # Compositions of @usalyt/ui primitives
        ├── lib/                      # Typed HTTP client, env validation, formatters
        └── types/
```

## Verification Gates
- Vitest + React Testing Library for UI utilities and flows; Playwright exercises checkout against the Go API (test data in Phase 2, integrated payments in Phase 4).
- Run `pnpm typecheck`, `pnpm lint`, `pnpm test`, and `pnpm build` (Turbopack) before completion.
```

---

## Template 3: `erp-api/AGENTS.md` (NestJS + PostgreSQL — Modular Monolith + Hexagonal + DDD)

```markdown
# AGENTS.md — ERP API (NestJS + PostgreSQL)

## Mission & Architectural Style
Source-of-truth business engine for Tecnosmart built as a **Modular Monolith** with **Hexagonal Architecture (Ports & Adapters)** and **DDD** in **NestJS** over **PostgreSQL**. Implements TPS + MIS and integrates asynchronously with `ecommerce-api` via **RabbitMQ (Transactional Outbox + Idempotent Inbox)**.

## Hard Architectural Rules
- **Strict Module Encapsulation:** Modules (`iam`, `catalog`, `inventory`, `assembly`, `sales`, `procurement`, `accounting`, `analytics`, `integration`) MUST NEVER import another module's repositories or ORM entities. Cross-module calls go only through exported application ports or internal domain events.
- **Pure Domain Layer:** `src/modules/<module>/domain/` MUST contain pure TypeScript only — zero NestJS decorators, zero ORM decorators, zero HTTP exceptions.
- **Stock Invariants (Zero Overselling):**
  - 3-state stock (`physical_qty`, `reserved_qty`, `available_qty = physical_qty - reserved_qty`).
  - Enforce `CHECK (physical_qty >= 0)`, `CHECK (reserved_qty >= 0)`, `CHECK (physical_qty - reserved_qty >= 0)` in PostgreSQL.
  - Lock rows with `SELECT ... FOR UPDATE` inside ACID transactions before updating stock or reservations.
  - Append immutable real-time rows to `inventory_movements` (never end-of-day batch updates).
- **Transactional Outbox & Idempotent Inbox:** Persist `outbox_events` inside the same DB transaction as state mutations; deduplicate inbound RabbitMQ events in `inbox_processed_events`.
- **SRI & LOPDP Compliance:** Isolate SRI invoicing/retentions behind `FiscalProviderPort`; enforce deny-by-default RBAC guards, immutable audit logs, and PII redaction in logs.
- **Conventional Commits Only:** Never include `Co-Authored-By` or AI attribution trailers.

## Canonical File Structure

```text
.
├── AGENTS.md
├── nest-cli.json
├── tsconfig.json                     # strict: true
├── prisma/ (or migrations/)
├── scripts/
│   └── migrate-spreadsheets/         # Idempotent ETL with --dry-run
└── src/
    ├── main.ts
    ├── app.module.ts
    ├── shared/
    │   ├── domain/                   # Entity, AggregateRoot, ValueObject, DomainEvent, Result
    │   ├── infrastructure/           # TxManager, Logger (PII redaction), RabbitMQ, WS Gateway
    │   └── security/                 # RBAC decorators, Guards, Audit interceptor
    └── modules/
        ├── iam/                      # Auth, Roles, Permissions, AuditLog
        ├── catalog/                  # Master SKUs (>2,800), Categories, Alternatives
        ├── inventory/                # 3-state balances, Kardex, Barcode ops, Policies
        ├── assembly/                 # Temp PC component reservations
        ├── sales/                    # Physical & Web orders, Customers, In-transit & FIFO Waitlist
        ├── procurement/              # Suppliers, Auto-replenishment, Multi-level Approvals, POs, Receipts
        ├── accounting/               # Supplier invoices, 3-way match, Payments, SRI FiscalProviderPort
        ├── analytics/                # MIS Traffic-Light Board & Management KPIs
        └── integration/              # Outbox Publisher, Inbox Consumer, Realtime Alerts
```

Each module follows: `domain/ (entities, value-objects, events, ports, errors)`, `application/ (commands, queries, handlers, dto)`, `infrastructure/ (persistence, http, adapters)`.

## Verification Gates
- Pure domain unit tests without booting NestJS/DB.
- Mandatory concurrency integration tests proving parallel reservations on the last unit never produce negative available stock.
- Contract tests validating Outbox payloads against `contracts/v1/`.
- Run `pnpm typecheck`, `pnpm lint`, `pnpm test`, and `pnpm test:integration` before completion.
```

---

## Template 4: `erp-web/AGENTS.md` (React + Vite + TypeScript)

```markdown
# AGENTS.md — ERP Web (React + TypeScript)

## Mission & Architectural Style
Internal ERP workspace built with **React**, **Vite**, and **TypeScript (strict)**. Consumes ONLY `erp-api` (REST + WebSocket/SSE).

## Hard Architectural Rules
- **Screaming Features + Container/Presentational:** Mirror ERP modules under `src/features/`; isolate stateful hooks/containers from pure presentational components.
- **Server State Discipline:** Use **TanStack Query** for all server state and WebSocket-driven cache invalidation; never copy API entities into client stores.
- **RBAC Everywhere:** Guard routes and UI actions by session permissions (backend remains authoritative).
- **Barcode Ergonomics:** Use shared `useBarcodeScanner` hook (USB-HID) on receiving/dispatch screens without losing focus.
- **Strict TypeScript:** Zero `any`; validate forms with `zod` + `react-hook-form`.
- **Conventional Commits Only:** Never include `Co-Authored-By` or AI attribution trailers.

## Canonical File Structure

```text
.
├── AGENTS.md
├── vite.config.ts
├── tsconfig.json
└── src/
    ├── app/                          # Router, Providers, Role layouts
    ├── features/                     # auth, catalog, inventory, assembly, sales, procurement, accounting, analytics
    └── shared/
        ├── ui/                       # Atomic design primitives (Table, StatusBadge, TrafficLight, Modal)
        ├── hooks/                    # useBarcodeScanner, useRealtimeAlerts, usePermissions
        └── api/                      # Typed HTTP client & error normalizer
```

## Verification Gates
- Vitest + React Testing Library + MSW for hooks and role workflows.
- Run `pnpm typecheck`, `pnpm lint`, and `pnpm test` before completion.
```

---

## Template 5: `platform-infra/AGENTS.md` (Docker Compose + RabbitMQ + Contracts)

```markdown
# AGENTS.md — Platform Infra & Event Contracts

## Mission
Provides reproducible local infrastructure (Docker Compose) and versioned **RabbitMQ topology + JSON event contracts** shared across independent repositories without coupling source code.

## Hard Rules
- **Database Isolation:** ERP PostgreSQL (`erp_db`, port `5432`) and E-commerce PostgreSQL (`ecommerce_db`, port `5433`) run as separate instances/credentials.
- **Declarative RabbitMQ Topology:** Exchanges (`tecnosmart.erp.events`, `tecnosmart.ecommerce.events`, `tecnosmart.dlx`), durable queues, bindings, and DLQs live in `rabbitmq/definitions.json`.
- **Schema Evolution:** Never remove or rename fields in `contracts/v1/*.schema.json`; breaking changes require `v2`.
- **Conventional Commits Only:** Never include `Co-Authored-By` or AI attribution trailers.

## Canonical File Structure

```text
.
├── AGENTS.md
├── docker-compose.yml                # postgres-erp, postgres-ecommerce, redis, rabbitmq
├── rabbitmq/
│   ├── rabbitmq.conf
│   └── definitions.json
└── contracts/
    └── v1/
        ├── envelope.schema.json
        ├── catalog.product.upserted.schema.json
        ├── inventory.stock.updated.schema.json
        ├── procurement.restock.eta_updated.schema.json
        ├── ecommerce.order.paid.schema.json
        ├── ecommerce.order.cancelled.schema.json
        ├── sales.web_order.confirmed.schema.json
        └── sales.web_order.stock_rejected.schema.json
```
```
