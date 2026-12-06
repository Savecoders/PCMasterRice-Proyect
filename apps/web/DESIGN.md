---
name: PcMasterPiece
description: Architectural hardware bento showroom on Usalyt Graphite (Pure Paper, Anodized Chalk, Matte Charcoal) with an Anodized Mint editorial accent and Gunmetal Graphite gradient cards.
colors:
  anodized-mint: "#bee0d0"
  anodized-mint-deep: "#96cbb2"
  signal-orange: "#c83e0b"
  signal-orange-focus: "#ea4b14"
  signal-orange-dark: "#f2541b"
  pure-paper: "#ffffff"
  auth-canvas: "#f5f5f4"
  auth-obsidian: "#0b0b0d"
  auth-panel: "#272729"
  anodized-chalk: "#f4f3ef"
  matte-aluminum: "#eae8e2"
  warm-stone: "#949286"
  hairline-ash: "#d8d5cd"
  hairline-graphite: "#bfbbb1"
  graphite-ink: "#121213"
  matte-charcoal: "#242424"
  gunmetal-start: "#272729"
  gunmetal-end: "#5d5d5f"
  slate-ink: "#52514e"
  matte-graphite: "#0e0e10"
  chalk-inverse: "#f2f1ed"
  mist-inverse: "#cfcbc2"
  pulse-green: "#1e8e3e"
  signal-teal: "#027a9e"
  cobalt-signal: "#2563eb"
  amber-signal: "#d97706"
  coral-red: "#dc2626"
typography:
  display:
    fontFamily: "\"Barlow Condensed\", \"Inter Variable\", ui-sans-serif, system-ui, sans-serif"
    fontSize: "3.25rem"
    fontWeight: 700
    lineHeight: 0.98
    letterSpacing: "-0.015em"
  headline:
    fontFamily: "\"Inter Variable\", ui-sans-serif, system-ui, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 590
    lineHeight: 1.04
    letterSpacing: "-0.035em"
  title:
    fontFamily: "\"Inter Variable\", ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 590
    lineHeight: 1.12
    letterSpacing: "-0.025em"
  body:
    fontFamily: "\"Inter Variable\", ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: "-0.011em"
  label:
    fontFamily: "\"Berkeley Mono\", \"JetBrains Mono\", ui-monospace, monospace"
    fontSize: "0.6875rem"
    fontWeight: 510
    lineHeight: 1.4
    letterSpacing: "0.1em"
  numeric:
    fontFamily: "\"Berkeley Mono\", \"JetBrains Mono\", ui-monospace, monospace"
    fontSize: "1.25rem"
    fontWeight: 590
    lineHeight: 1.2
    letterSpacing: "-0.03em"
rounded:
  sm: "4.5px"
  md: "6px"
  lg: "12px"
  card: "18px"
  bento: "24px"
  auth-showcase: "28px"
  full: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "14px"
  lg: "24px"
  xl: "32px"
  section: "56px"
components:
  button-pill:
    backgroundColor: "{colors.matte-charcoal}"
    textColor: "{colors.pure-paper}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "6px 6px 6px 20px"
    height: "44px"
  button-pill-light:
    backgroundColor: "{colors.pure-paper}"
    textColor: "{colors.graphite-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "6px 6px 6px 20px"
    height: "44px"
  button-circle-dark:
    backgroundColor: "{colors.matte-charcoal}"
    textColor: "{colors.pure-paper}"
    rounded: "{rounded.full}"
    size: "38px"
  button-circle-light:
    backgroundColor: "{colors.pure-paper}"
    textColor: "{colors.graphite-ink}"
    rounded: "{rounded.full}"
    size: "38px"
  chip-category:
    backgroundColor: "{colors.anodized-chalk}"
    textColor: "{colors.slate-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "6px 14px"
  chip-category-active:
    backgroundColor: "{colors.matte-charcoal}"
    textColor: "{colors.pure-paper}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "6px 14px"
  input-search:
    backgroundColor: "{colors.anodized-chalk}"
    textColor: "{colors.graphite-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.full}"
    padding: "10px 16px"
    height: "42px"
  bento-mint:
    backgroundColor: "{colors.anodized-mint}"
    textColor: "{colors.graphite-ink}"
    rounded: "{rounded.bento}"
    padding: "28px"
  bento-charcoal:
    backgroundColor: "{colors.matte-charcoal}"
    textColor: "{colors.chalk-inverse}"
    rounded: "{rounded.bento}"
    padding: "24px"
  card-product:
    backgroundColor: "{colors.pure-paper}"
    textColor: "{colors.graphite-ink}"
    rounded: "{rounded.card}"
    padding: "20px"
  spec-bar:
    backgroundColor: "{colors.pure-paper}"
    textColor: "{colors.graphite-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.card}"
    padding: "16px 20px"
  auth-showcase-panel:
    backgroundColor: "{colors.auth-obsidian}"
    textColor: "{colors.pure-paper}"
    rounded: "{rounded.auth-showcase}"
    padding: "44px"
  button-social-circle:
    backgroundColor: "{colors.pure-paper}"
    textColor: "{colors.graphite-ink}"
    rounded: "{rounded.full}"
    size: "48px"
---

# Design System: PcMasterPiece

## Overview

**Creative North Star: "The Machined Bento Showroom"**

PcMasterPiece opens as a crisp, tightly framed architectural bento grid on Pure Paper (`#ffffff`) and Anodized Chalk (`#f4f3ef`), grounded in `@usalyt/ui` Graphite (`src/app/globals.css`). Instead of a conventional single-banner hero, the homepage first viewport locks into an asymmetric **4-tile editorial bento**: a full-height studio photography feature on the left paired with a bold **Anodized Mint** (`#bee0d0`) statement tile on top right and two high-contrast dark tiles (**Matte Charcoal** `#242424` and a **Gunmetal Graphite** gradient `#272729 → #5d5d5f`) below.

Below the fold and across PDP, Cart, Checkout, and Orders, the system preserves the same gallery precision—clean `1px` hairlines, tabular monospace hardware specs, and WCAG AA calibrated semantic telemetry for live Go stock and async order states.

**Key Characteristics:**
- Asymmetric 4-tile first-viewport Bento Hero framed cleanly inside a crisp white/chalk showroom shell
- Committed **Anodized Mint** editorial hero tile paired with **Matte Charcoal** and **Gunmetal Graphite Gradient** (`#272729 → #5d5d5f`) hardware tiles
- **Button-in-Button** pill CTAs (pill body housing a flush circular trailing icon) and `38px` circular corner action buttons (`↗`)
- Offline-safe `Inter Variable` + `Berkeley Mono` / `JetBrains Mono` editorial contrast and `tabular-nums` currency
- Strict `PcMasterPiece` standalone public branding (`PRODUCT.md`), zero neon gaming cliches or fabricated ratings

## Colors

Committed neutral showroom palette anchored by Pure Paper, Matte Charcoal, one editorial color field (**Anodized Mint**), a directional **Gunmetal Graphite Gradient**, and surgical **Signal Orange** focus/active cues.

### Primary
- **Anodized Mint** (`colors.anodized-mint` / hover `colors.anodized-mint-deep`): Editorial hero statement field (`top-right` bento tile); holds crisp Graphite Ink uppercase headlines and white/outline pill buttons.
- **Signal Orange** (`colors.signal-orange`, focus `colors.signal-orange-focus`, dark-surface `colors.signal-orange-dark`): Keyboard `focus-visible` ring (`2px solid`), active link underline, and micro hardware eyebrows (≤10% of any viewport).

### Neutral & Surface Gradient
- **Pure Paper** (`colors.pure-paper`) & **Anodized Chalk** (`colors.anodized-chalk`): Outer showroom frame/topbar, cards, and catalog canvas; **Auth Canvas** (`--surface-auth-canvas`, `#f5f5f4`) for full-bleed `/sign-in` and `/register` pages; **Matte Aluminum** (`colors.matte-aluminum`) for studio stages; **Warm Stone** (`colors.warm-stone`) for full-bleed photographic backdrops.
- **Hairline Ash** (`colors.hairline-ash`) & **Hairline Graphite** (`colors.hairline-graphite`): `1px` structural borders and input/hover contours.
- **Graphite Ink** (`colors.graphite-ink`) & **Matte Charcoal** (`colors.matte-charcoal`): Primary typography, dark bento tile, circular icon buttons, and pill CTAs; **Auth Obsidian** (`--surface-auth-obsidian`, `#0b0b0d`) & **Auth Panel** (`--surface-auth-panel`, `#272729`) for the split-screen auth showcase and sculpted notched highlight card; **Slate Ink** (`colors.slate-ink`) for muted copy.
- **Gunmetal Graphite Gradient** (`linear-gradient(90deg, #272729 0%, #5d5d5f 100%)` from `colors.gunmetal-start` to `colors.gunmetal-end`): Dark metallic backdrop and photographic scrim for the bottom-right bento tile and inverted hardware cards; paired with **Chalk Inverse** (`colors.chalk-inverse`) and **Mist Inverse** (`colors.mist-inverse`).

### Semantic Telemetry
- **Pulse Green** (`colors.pulse-green`): In-stock, `CONFIRMED`. **Signal Teal** (`colors.signal-teal`): Out-of-stock with ETA. **Cobalt Signal** (`colors.cobalt-signal`): `PAID_PENDING_FULFILLMENT`. **Amber Signal** (`colors.amber-signal`): Warnings, `PAYMENT_PROCESSING`. **Coral Red** (`colors.coral-red`): `OUT_OF_STOCK_COMPENSATED`, errors.

### Named Rules
**The Committed Field Rule.** Anodized Mint (`#bee0d0`) and the Gunmetal Graphite Gradient (`#272729 → #5d5d5f`) belong to whole architectural bento tiles—never scattered as tiny decorative pills or random neon gradients.

**The Single Functional Focus Rule.** Keyboard focus and active navigation marks always use Signal Orange (`#ea4b14` / `#c83e0b`) so interaction state reads unmistakably against chalk, mint, and charcoal surfaces.

## Typography

**Display Font:** `Barlow Condensed` (self-hosted WOFF2 weights `600`/`700` under `public/fonts/`, bypassing `@usalyt/ui`'s `--font-weight-bold: 590` cap via `.font-display-condensed`)
**UI Font:** `Inter Variable` (offline in `@usalyt/ui/styles.css`, `"cv01" 1, "ss03" 1, "zero" 1`)
**Editorial Mono / Technical Font:** `Berkeley Mono` (`local()`), fallback `JetBrains Mono, ui-monospace, monospace`

**Character:** Tall, condensed uppercase `Barlow Condensed` 700 display headlines on the Mint statement panel contrast sharply with clean monospace editorial copy on the dark bento tiles and `tabular-nums` currency across the catalog.

### Hierarchy
- **Display** (`Barlow Condensed 700`, `2.75rem–3.25rem`, `0.98` lh, `-0.015em`, uppercase on Mint panel): Bento statement headline (`src/features/catalog/sections.tsx`), `text-wrap: balance`.
- **Headline** (`Inter Variable 590`, `2.25rem–2.75rem`, `1.04` lh, `-0.035em`): Photographic bento headline (`"Tu setup habla por ti."`) and interior page `H1`.
- **Title** (`Inter Variable 590`, `1.125rem–1.5rem`, `1.12` lh): Product cards and dark bento titles.
- **Body** (`400`, `15px`, `1.55` lh, `44ch–65ch`): Descriptions and UI copy.
- **Label** (`510`, `11px`, `0.1em`, uppercase mono): Nav items, pill CTA labels, SKU tags, `#STOCK REAL` tags, spec keys.
- **Numeric** (`590`, `1.25rem–1.875rem`, `tabular-nums` mono): USD prices, stock counts, totals.

### Named Rules
**The Tabular Currency Rule.** Every price, quantity, stock count, and order total renders in monospace with `tabular-nums`.

## Layout

Centered `1360px` container (`src/app/layout.tsx`, `16px/24px/40px` padding). Active search/category filters collapse the Bento Hero on `/` so live Go results lead immediately (`src/app/page.tsx`).

- **First-Viewport 4-Tile Bento Hero (`src/features/catalog/sections.tsx`):** `14px` gutter (`gap-3.5`), desktop 2-column `50% / 50%` split (`min-h-[590px]`):
  - **Left column (100% height):** Full-bleed `1:1` Warm Stone studio hardware photo tile (`rounded-[24px]`), top-left glass pill tag (`Catálogo en vivo · Ecuador`), bottom-left headline (`Tu setup habla por ti.`), bottom-right light pill CTA (`VER STOCK →`).
  - **Right column (vertical split `1.06fr / 0.94fr`):** Top row is the full-width **Anodized Mint** statement tile with bold condensed uppercase headline (`ELEVA TU EQUIPO CON HARDWARE DE PRECISIÓN`) and two bottom **Button-in-Button** pill CTAs (`EXPLORAR CATÁLOGO ↓`, `ARMAR PC`); bottom row splits `50% / 50%` into a **Matte Charcoal** tile (top-right white `↗` circle + mono callout + hairline rule + bold title) and a **Gunmetal Gradient** dark-studio GPU hardware tile (`tile-gunmetal-gpu.jpg`, top-right dark `↗` circle + mono statement + bottom `#STOCK REAL` tag).
  - **Mobile (`< 768px`):** Collapses cleanly to a single-column stack (`grid-cols-1`, `gap-3.5`) with zero horizontal overflow at `390×844`.
- **Catalog, PDP & Cart:** Search + category pills directly below the hero; `1/2/3`-col product grid (`24px` gap, bottom-pinned price footers); PDP `1.08fr/0.92fr` + 5-col spec bar; Cart `1.55fr/1fr`.
- **Auth Split-Screen (`/sign-in`, `/register`):** `AppShell` (`src/features/shell/app-shell.tsx`) hides the global storefront navbar and footer on auth routes so `<main id="main">` owns a full-bleed `#f5f5f4` viewport. Desktop renders an asymmetric `0.9fr / 1.1fr` split (`max-w-[1280px]`): narrow `390px` left form column topped by `<BrandLockup />` and circular `48px` Google/LinkedIn/Facebook CTAs; right `28px`-rounded Auth Obsidian showcase (`#0b0b0d`) carrying `<BrandMonolith />`, diagonal Gunmetal Graphite light slashes, and a `#272729` sculpted notched highlight card with real local hardware thumbnails (`gpu-4060.jpg`, `cpu-7600.jpg`, `ram-32g.jpg`, `+3`). Collapses cleanly to the single-column form below `768px`.

## Elevation & Depth

**Hairline-first and tactile on state.** Resting cards sit flat (`1px` Hairline Ash border on light cards; tonal contrast on Mint/Charcoal/Gunmetal bento tiles). Diffuse shadow and border darkening appear only on hover, sticky chrome, or focus. Motion uses `160ms` enter / `120ms` exit (`cubic-bezier(0.22, 1, 0.36, 1)`) honoring `prefers-reduced-motion: reduce`.

### Shadow Vocabulary
- **Subtle Hairline** (`0 1px 2px rgba(18,18,19,.05), 0 0 0 1px rgba(18,18,19,.04)`): Resting catalog cards.
- **Interactive Lift** (`0 2px 6px -1px rgba(18,18,19,.07), 0 1px 2px -1px rgba(18,18,19,.04)`): Hover on `.store-card-hover` and mobile drawer.

### Named Rules
**The Flat-By-Default Rule.** Surfaces are flat at rest; shadows respond only to interaction—never add heavy drop shadows to bento tiles or static cards.

## Shapes

Generous `24px` corners (`rounded-[24px]`) unify all 4 hero bento tiles and outer showcase frames with tight `14px` gutters. Interior product cards and the PDP spec bar step down cleanly to `18px`, nested stages to `12px`, inline form fields to `6px`, and all CTAs, corner action buttons (`38×38px`), search inputs, and filter chips to `9999px` full-pill/circle geometry.

## Components

Built on `@usalyt/ui@0.0.2` (`Button`, `Card`, `Badge`, `Input`, `Label`, `Checkbox`, `Alert`, `AspectRatio`, `Separator`, `Skeleton`), `src/features/shell/button-link.tsx` (`ButtonLink`), and `src/features/auth/brand-logo.tsx` (`BrandPrismMark`, `BrandLockup`, `BrandMonolith`).

### Buttons (Button-in-Button & Circular Actions)
- **Button-in-Button Pill (`44px` height, `9999px`):** White or Matte Charcoal pill (`padding: 6px 6px 6px 20px`) with uppercase mono text on the left and a flush `32×32px` circular icon well (`↓`, `→`, or outline icon) on the right; active press `scale(0.985)`, `2px` Signal Orange focus ring.
- **Circular Corner Action (`38×38px`, `9999px`):** Placed top-right inside dark bento tiles (white circle with dark `↗` on Matte Charcoal; dark circle with white `↗` on Gunmetal photo tiles) and top-right in the header (outline circle for account/search, dark filled circle for cart).

### Navigation
- Crisp `68px` Pure Paper single-row bar (`src/app/layout.tsx`, `src/features/shell/client.tsx`): bold lowercase `pcmasterpiece` wordmark left; centered uppercase mono links separated by subtle dot dividers (`CATÁLOGO · CATEGORÍAS · ENSAMBLAJE · MIS PEDIDOS`, active `2px` Signal Orange underline); circular `38px` account and dark cart buttons right. Below `768px`, `Menú` outline pill (`aria-expanded`) opens a Pure Paper drawer.

### Chips, Cards, Inputs & PDP Spec Bar
- **Chips:** Full-pill (`9999px`, `6px 14px`) category filters (`src/features/catalog/catalog.tsx`) inverting to Matte Charcoal when active.
- **Cards & Inputs:** `18px` Pure Paper product cards (`20px` padding, Matte Aluminum `4/3` stages); `@usalyt/ui/input` (`9999px` search, `6px` forms) always paired with `<label htmlFor>` + `id`.
- **Machined Spec Bar (`src/features/catalog/detail.tsx`):** `18px` Pure Paper bar joining a `210px` Matte Graphite anchor to 5 hairline-divided monospace columns (`SKU`, `CATEGORÍA`, `DISPONIBILIDAD`, `REPOSICIÓN`, `GARANTÍA`).

## Do's and Don'ts

### Do:
- **Do** build the homepage first viewport as the asymmetric 4-tile bento (`50/50` photo left; Mint top-right; Charcoal + Gunmetal gradient bottom-right) with `24px` corners and `14px` gaps.
- **Do** use `ButtonLink` (`src/features/shell/button-link.tsx`) for button-styled links in Server Components and explicit `<label htmlFor>` + `id` on every `@usalyt/ui/input`.
- **Do** render every USD price, SKU, stock count, and total in monospace `tabular-nums` from Go, keeping `0` `axe-core` WCAG 2.2 AA violations.
- **Do** keep public copy strictly under **PcMasterPiece** (`PRODUCT.md`) with local studio visuals under `public/images/` (`src/features/catalog/media.ts`).

### Don't:
- **Don't** use `<Button asChild>` in Server Components (triggers React 19 hydration mismatches) or override `--font-sans` with Arial/Helvetica.
- **Don't** use arbitrary neon/rainbow gradients—only the defined Gunmetal Graphite Gradient (`#272729 → #5d5d5f`) is permitted on dark showcase tiles.
- **Don't** hardcode fixture product names outside `<Catalog>`, fabricate testimonials/ratings, or modify frozen repo-root `src/`.
