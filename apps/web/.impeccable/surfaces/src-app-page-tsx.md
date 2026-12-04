---
version: 1
slug: "src-app-page-tsx"
primary_target: "src/app/page.tsx"
related_targets: ["src/app/layout.tsx","src/features/shell/client.tsx","src/features/catalog/sections.tsx","src/app/globals.css"]
---

# Surface Brief — Storefront Homepage (`src/app/page.tsx`)

- **Scope:** Primary storefront landing route (`apps/ecommerce-web/src/app/page.tsx`) and shared top navigation shell (`src/app/layout.tsx`, `src/features/shell/client.tsx`).
- **Visitor mode:** Persuade
- **Audience & job:** Ecuador PC builders, gamers, creatives, and SMBs landing on `PcMasterPiece` to gauge catalog depth, trust stock availability, and jump directly into component search or guided PC assembly.
- **Primary action:** Explore the live catalog (`#catalogo`) or enter guided PC assembly (`#ensamblaje`) without leaving the above-the-fold frame.
- **Proof & content constraints:** Only verified figures (`+2,800 SKUs`, `+7,000 pedidos/año`, garantía de hasta 1 año, envío nacional desde Guayaquil) and live catalog results; never hardcode fixture product names outside `<Catalog>` or invent ratings/testimonials. Preserve all Playwright accessibility selectors (`Buscar`, `Menú` with `aria-expanded`, zero hydration/axe errors).
- **Memorable moment:** The crisp Asymmetric 4-Tile Bento Hero where the full-height Warm Stone `1:1` photographic tile locks against the condensed-display Anodized Mint statement tile and the two dark Charcoal/Gunmetal tiles with Button-in-Button pill triggers and 38px circular corner arrows.
- **Unresolved decisions:** None — homepage implementation and visual direction are locked and under finish verification.

## Direction contract

- **THESIS:** An asymmetric four-tile editorial bento showroom that puts flagship hardware photography, a condensed high-contrast mint statement, and two dark machined dark-metal quick-entry tiles above the fold—refusing the generic e-commerce chalk banner + floating 3-column trust stack.
- **OWN-WORLD:** Pure white studio page frame with 14px architectural gutters and 24px rounded tile corners; single-row 68px minimal header (`pcmasterpiece` lowercase wordmark, centered dot-separated uppercase links, 38px circular icon triggers); Anodized Mint statement surface in self-hosted Barlow Condensed 700 paired with Warm Stone photographic tile, Matte Charcoal, and a horizontal Gunmetal Graphite metallic gradient; Button-in-Button pills with flush circular arrow badges and 38px circular corner `↗` triggers.
- **STORY:** The visitor immediately sees PcMasterPiece as an independent, curated PC hardware & custom assembly destination in Ecuador, trusts its live verified stock and warranty discipline, and clicks straight into the filtered catalog, assembly studio, or featured category.
- **FIRST VIEWPORT:** Directly beneath the 68px minimal single-row header sits the 2-column (50/50 on desktop, 14px gap) Asymmetric 4-Tile Bento Hero (`min-h-[590px]`): left full-height 1:1 Warm Stone studio hardware photo card with translucent top-left pill tag (`Catálogo en vivo · Ecuador`), bold bottom-left display headline (`Tu setup habla por ti.`), and bottom-right white pill CTA (`VER STOCK →`); right column split vertically (`1.06fr / 0.94fr`) into a top Anodized Mint statement tile with condensed uppercase headline (`ELEVA TU EQUIPO CON HARDWARE DE PRECISIÓN`) and dual side-by-side Button-in-Button pill CTAs, over a bottom 2-column sub-grid pairing a Matte Charcoal editorial tile and a Gunmetal-gradient dark-studio GPU tile (`tile-gunmetal-gpu.jpg`), each topped by a 38px circular `↗` button.
- **FORM:** Asymmetric 4-Tile Editorial Bento Hero + Minimal Single-Row Header — `seed: none (pinned)` ("asi deberia de ser el home page del eccomerce, analiza el estado actual y corrige el DESIGN.md para que lleve a cabo ese design", anchored to the user's uploaded 4-tile bento layout and horizontal gunmetal metallic gradient references).
- **FINISH:** unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
