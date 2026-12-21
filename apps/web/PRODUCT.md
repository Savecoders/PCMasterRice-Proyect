# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Two primary buyer profiles operating in Ecuador (centered in Guayaquil with nationwide shipping):

- **PC builders and enthusiasts** comparing individual hardware components (GPUs, CPUs, DDR5 memory, NVMe storage, PSUs), checking real-time stock, restock ETAs, and compatible alternatives before committing to a build.
- **General consumers and SMB buyers** purchasing complete computers, laptops, peripherals, or guided custom PC assembly and technical support without risking canceled orders from out-of-stock items.

## Product Purpose

**PcMasterPiece** is the public e-commerce storefront (`apps/ecommerce-web`) paired with the Go commerce backend (`apps/ecommerce-api`). It exists to eliminate overselling and post-purchase cancellations by giving shoppers live, server-verified availability, USD pricing calculated exclusively by Go, clear restock dates, compatible alternatives when an SKU is out of stock, and transparent asynchronous order status tracking.

Success means a shopper can browse, filter, build a persistent cart, check out, and track fulfillment or compensation states reliably—with zero fabricated stock, zero client-computed totals, and strict per-account isolation.

## Positioning

Unlike generic electronics storefronts backed by manual spreadsheets or delayed batch syncs, PcMasterPiece decouples high-concurrency storefront reads from the back-office ERP through an asynchronous CQRS + Saga event pipeline (Go + RabbitMQ + ERP):

- Storefront availability, restock ETAs, and compatible alternatives reflect verified warehouse state (3-state stock: physical, reserved, available) including temporary component reservations held by PC assembly technicians.
- Post-payment fulfillment is modeled explicitly as an asynchronous lifecycle (`PAYMENT_PROCESSING`, `PAID_PENDING_FULFILLMENT`, `CONFIRMED`, `OUT_OF_STOCK_COMPENSATED`), preventing silent overselling when the last unit is contended.

## Operating Context

- **Current phase (Phase 2 local demo):** Loopback-only, opt-in (`COMMERCE_DEMO=1`) storefront (`apps/web`) connected to the local Go API (`apps/api`) over HTTP, backed by local PostgreSQL and Redis orchestrated from the repository root (`compose.dev.yml` + `Makefile`, with standard `apps/web/.env.local` for `pnpm dev`). Sessions use in-memory Better Auth with two operator-provisioned fixture accounts (`demo-shopper`, `demo-other`) and disabled public registration. No real Stripe charges, no live ERP connection, and no production RabbitMQ publishing yet.
- **Target production integration (Phases 4–5):** Go projects real catalog, stock, and restock ETAs from the separate ERP repository via RabbitMQ `v1` contracts, creates hosted Stripe Checkout sessions, verifies Stripe webhooks idempotently, and handles warehouse confirmation or automatic compensation.
- **Legacy freeze:** Root `src/` and root `package.json` contain a frozen Node.js + Express + Handlebars landing page that must not be modified.

## Capabilities and Constraints

- **Go owns all commerce state and totals:** Next.js never reads PostgreSQL, Redis, RabbitMQ, or the ERP directly, never calculates authoritative totals, and never handles card data or Stripe private keys.
- **Auth boundary:** Browser Better Auth cookies/session tokens are never forwarded as Go credentials; the Next.js server mints a short-lived (60s) HS256 JWT (`iss: pcmasterpiece-web`, `aud: pcmasterpiece-api`) using a distinct `COMMERCE_API_SECRET`.
- **Storefront capabilities:**
  - Public catalog browsing with URL-driven search (`q`), category filter (`category`), availability filter (`available=true`), pagination (24 items/page), restock ETA display, and compatible SKU alternatives.
  - Persistent per-account cart (0–10 quantity per item, max 24 distinct SKUs, 24h Redis TTL, server-generated revision for optimistic checkout protection).
  - Order creation and per-account order history/detail views displaying the 4 canonical asynchronous states (`PAYMENT_PROCESSING`, `PAID_PENDING_FULFILLMENT`, `CONFIRMED`, `OUT_OF_STOCK_COMPENSATED`).
- **Compliance and privacy:** Ecuador LOPDP hygiene (never expose credentials or PII in logs or public session payloads); all private routes return `Cache-Control: no-store`.
- **Spanish UI copy:** All customer-facing storefront copy is in neutral Spanish (`lang="es"`), pricing in USD (`es-EC` date formatting).
- **Open/deferred product decisions:** Live Stripe payment activation, public customer registration/account management, and real ERP catalog imagery URLs are deferred to Phase 4.

## Brand Commitments

- **Public brand name:** **PcMasterPiece** exclusively as an independent public e-commerce brand, separate from the internal Tecnosmart ERP brand.
- **Voice:** Direct, transparent, technically grounded Spanish. Never hide demo/unpaid limitations or asynchronous order states from the buyer.
- **Legacy brand constraint:** Never reintroduce the deprecated 2020 `PcMasterRace` name from frozen `src/`.

## Evidence on Hand

- **Documented operating figures** (`docs/Propuesta de Proyecto de Curso V2 - Night City.pdf`): catalog scale of 2,800+ products, 7,000+ orders/year, nationwide shipping across Ecuador from Guayaquil, up to 1-year hardware component warranty, and PC assembly / technical support services.
- **Architecture and plan:** `docs/architecture/PLAN.md`, `docs/architecture/SYSTEM-ARCHITECTURE.md`, `docs/architecture/ERP-ARCHITECTURE.md`.
- **Live synthetic demo data:** 17 SKUs across PC components (`CPU-7600`, `MB-B650M`, `MB-B760M`, `GPU-4060`, `GPU-4070`, `PSU-750`, `PSU-650`, `PSU-450`, `RAM-32G`, `SSD-1TB`, `CASE-4000D`), audio/headsets (`AUD-CLOUD3`, `AUD-WH720`), peripherals (`KEY-K65`, `MOU-GPX2`), monitors (`MON-G27Q`), and gadgets (`GAD-DOCK7`) with `brand` + structured `specs`, plus 3 order-status fixtures in `apps/api/seeds/storefront.sql`.
- **Local studio hardware assets:** `apps/web/public/images/{hero-bento-studio,tile-gunmetal-gpu,gpu-4060,gpu-4070,cpu-7600,mb-b650m,mb-b760m,ram-32g,ssd-1tb,psu-750,psu-650,psu-450,case-4000d,aud-cloud3,aud-wh720,key-k65,mou-gpx2,mon-g27q,gad-dock7}.jpg` mapped via `apps/web/src/features/catalog/media.ts`.
- **Absences future work must NOT fabricate:** No real customer testimonials, star ratings, review counts, real-user Core Web Vitals percentiles, press logos, live shipping carrier SLAs, or real payment confirmation claims.

## Product Principles

1. **Truthful inventory over optimistic sales:** Show exact Go-verified availability, restock ETAs, and compatible alternatives rather than letting a buyer add unfulfillable items blindly.
2. **Explicit asynchronous transparency:** Communicate payment processing, pending warehouse confirmation, and out-of-stock compensation plainly so buyers always know what happened to their order.
3. **Server authority, zero client trust:** Every price, subtotal, stock check, and order ownership gate is enforced by Go; the storefront presents canonical state without duplicating business rules.
4. **Accessible and fast on real devices:** Maintain clean mobile reflow, keyboard navigation, and fast initial rendering without external runtime dependencies that break local/offline operation.
5. **Independent brand clarity:** Present PcMasterPiece cleanly as a standalone public hardware storefront without leaking internal ERP branding or demo implementation jargon into customer flows.

## Accessibility & Inclusion

- **Standard:** WCAG 2.2 AA (`wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa`, `wcag22aa`), continuously verified via `@axe-core/playwright` in `apps/ecommerce-web/e2e/storefront.spec.ts` with zero violations allowed.
- **Responsive reflow:** Zero horizontal overflow down to `390×844` mobile viewports (`scrollWidth <= innerWidth`), accessible skip-to-content link, visible keyboard focus indicators, semantic live regions (`<output>` / `role="alert"`), and full `prefers-reduced-motion: reduce` support.
