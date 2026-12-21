import Image from "next/image";
import Link from "next/link";
import { Card } from "@usalyt/ui/card";
import {
  ArrowDownIcon,
  ArrowRightIcon,
  ArrowUpRightIcon,
  CheckIcon,
  WrenchIcon,
} from "../shell/icons";
import {
  categoryVisual,
  heroHardwareVisual,
  tileGunmetalGpuVisual,
} from "./media";

const categoryTiles = [
  {
    category: "Tarjetas gráficas",
    title: "Tarjetas gráficas",
    summary:
      "Arquitecturas dedicadas para 1080p, 1440p y creación de contenido con refrigeración de precisión.",
  },
  {
    category: "Procesadores",
    title: "Procesadores",
    summary:
      "Plataformas AM5 y multinúcleo para estaciones de trabajo, desarrollo y rendimiento sostenido.",
  },
  {
    category: "Audio y headsets",
    title: "Audio y headsets",
    summary:
      "Headsets inalámbricos de baja latencia y audífonos over-ear con cancelación activa de ruido.",
  },
  {
    category: "Periféricos",
    title: "Periféricos",
    summary:
      "Teclados mecánicos compactos 75% hot-swap y mouse ultraligeros para precisión diaria.",
  },
  {
    category: "Monitores",
    title: "Monitores",
    summary:
      "Paneles IPS QHD de alta tasa de refresco calibrados para trabajo y juego fluido.",
  },
  {
    category: "Gadgets y accesorios",
    title: "Gadgets y hubs USB-C",
    summary:
      "Docks multipuerto de aluminio con carga PD de 100 W, video 4K y conectividad Gigabit.",
  },
];

const operationalLedger = [
  {
    metric: "+2.800 SKUs",
    title: "Disponibilidad verificada",
    detail:
      "Cada referencia refleja existencias actuales y fecha estimada cuando entra en reposición.",
  },
  {
    metric: "AM5 · PCIe",
    title: "Alternativos inmediatos",
    detail:
      "Si una pieza se agota, exploras opciones compatibles sin frenar tu armado.",
  },
  {
    metric: "+7.000 / año",
    title: "Reserva para armado",
    detail:
      "El equipo técnico de PcMasterPiece valida compatibilidad y pruebas antes del despacho.",
  },
  {
    metric: "USD verificado",
    title: "Importes transparentes",
    detail:
      "Totales confirmados en dólares sin sorpresas antes de finalizar tu pedido.",
  },
];

export function StoreHero() {
  return (
    <section
      aria-label="Destacados de PcMasterPiece"
      data-testid="bento-hero"
      className="grid grid-cols-1 gap-3.5 lg:min-h-[590px] lg:grid-cols-2"
    >
      {/* Tile 1: Left full-height 1:1 Warm Stone studio hardware feature card */}
      <div className="group relative flex min-h-[420px] flex-col justify-between overflow-hidden rounded-[24px] bg-(--surface-bento-stone) p-6 sm:p-8 lg:min-h-[590px]">
        <Image
          src={heroHardwareVisual.src}
          alt={heroHardwareVisual.alt}
          fill
          priority
          sizes="(max-width: 1024px) 100vw, 50vw"
          className="object-cover object-center transition-transform duration-500 ease-out group-hover:scale-[1.02]"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 bottom-0 h-[42%] bg-gradient-to-t from-[#121213]/75 via-[#121213]/25 to-transparent"
        />

        <div className="relative z-10 inline-flex items-center gap-3 self-start rounded-full border border-white/30 bg-[#121213]/55 px-4 py-1.5 font-mono text-[11px] font-medium tracking-[0.06em] text-white backdrop-blur-sm">
          <span>Catálogo en vivo</span>
          <span aria-hidden="true" className="opacity-55">
            ·
          </span>
          <span>Ecuador</span>
        </div>

        <div className="relative z-10 flex flex-wrap items-end justify-between gap-4 pt-12">
          <h2 className="m-0 max-w-[11ch] text-[2.25rem] leading-[1.04] font-semibold tracking-[-0.035em] text-white sm:text-[2.75rem]">
            Tu setup habla por ti.
          </h2>

          <Link
            href="/?available=true#catalogo"
            className="bento-cta inline-flex h-11 items-center gap-3 rounded-full bg-(--surface-paper) pl-5 pr-4 font-mono text-[11px] font-semibold tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
          >
            <span>VER STOCK</span>
            <ArrowRightIcon className="h-3.5 w-3.5" />
          </Link>
        </div>
      </div>

      {/* Right Column: Condensed Anodized Mint statement tile + 2 dark machined tiles */}
      <div className="grid grid-cols-1 gap-3.5 lg:grid-rows-[1.06fr_0.94fr]">
        {/* Tile 2: Top-right Anodized Mint editorial statement */}
        <div className="flex flex-col justify-between rounded-[24px] bg-(--surface-bento-mint) p-6 text-(--ink-on-mint) sm:p-8">
          <div className="space-y-3.5">
            <h1 className="font-display-condensed m-0 text-[2.75rem] leading-[0.98] text-(--ink-on-mint) uppercase xl:text-[3.25rem]">
              ELEVA TU EQUIPO CON{" "}
              <span className="inline-block rounded-full border-[1.75px] border-(--ink-on-mint) px-3 py-0.5 leading-[0.92]">
                HARDWARE
              </span>{" "}
              DE PRECISIÓN
            </h1>
            <p className="m-0 max-w-[46ch] font-mono text-xs leading-relaxed text-(--ink-on-mint-muted)">
              +2.800 SKUs · Stock verificado en USD · Despacho nacional desde
              Guayaquil.
            </p>
          </div>

          <div className="mt-6 grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Link
              href="#catalogo"
              data-testid="hero-primary-cta"
              className="bento-cta flex h-11 items-center justify-between gap-3 rounded-full bg-(--surface-paper) pl-5 pr-1.5 font-mono text-[11px] font-semibold tracking-[0.08em] text-(--ink-on-mint) no-underline uppercase hover:bg-secondary"
            >
              <span>EXPLORAR CATÁLOGO</span>
              <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-(--surface-bento-charcoal) text-(--surface-paper)">
                <ArrowDownIcon className="h-3.5 w-3.5" />
              </span>
            </Link>

            <Link
              href="/builder"
              className="bento-cta flex h-11 items-center justify-between gap-3 rounded-full border border-(--ink-on-mint)/45 bg-transparent pl-5 pr-1.5 font-mono text-[11px] font-semibold tracking-[0.08em] text-(--ink-on-mint) no-underline uppercase hover:border-(--ink-on-mint) hover:bg-(--ink-on-mint)/5"
            >
              <span>ARMAR PC</span>
              <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-(--ink-on-mint)/15 bg-(--surface-paper) text-(--ink-on-mint)">
                <WrenchIcon className="h-3.5 w-3.5" />
              </span>
            </Link>
          </div>
        </div>

        {/* Bottom-right sub-grid: Matte Charcoal + Gunmetal Graphite Gradient */}
        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
          {/* Tile 3: Matte Charcoal editorial tile */}
          <Link
            href="/builder"
            className="bento-cta group flex min-h-[240px] flex-col justify-between rounded-[24px] bg-(--surface-bento-charcoal) p-6 text-(--ink-on-dark) no-underline hover:bg-[#1b1b1c]"
          >
            <div className="flex items-start justify-end">
              <span className="inline-flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-full bg-(--surface-paper) text-foreground transition-transform duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5">
                <ArrowUpRightIcon className="h-4 w-4" />
              </span>
            </div>

            <div className="space-y-3 py-3">
              <p className="m-0 font-mono text-base leading-snug text-(--ink-on-dark)">
                Armado a medida
              </p>
              <span
                aria-hidden="true"
                className="block h-px w-full bg-white/15"
              />
            </div>

            <div>
              <p className="m-0 text-3xl leading-[1.06] font-semibold tracking-[-0.03em] text-white">
                Ensamblaje
                <span className="block pl-6">Garantizado</span>
              </p>
            </div>
          </Link>

          {/* Tile 4: Gunmetal Graphite Gradient dark-studio hardware showcase tile */}
          <Link
            href="/?category=Tarjetas+gr%C3%A1ficas#catalogo"
            className="bento-cta bg-gunmetal-gradient group relative flex min-h-[240px] flex-col justify-between overflow-hidden rounded-[24px] p-6 text-white no-underline"
          >
            <Image
              src={tileGunmetalGpuVisual.src}
              alt=""
              fill
              sizes="(max-width: 768px) 100vw, 26vw"
              className="object-cover object-center transition-transform duration-500 ease-out group-hover:scale-[1.04]"
            />
            <div
              aria-hidden="true"
              className="pointer-events-none absolute inset-0 bg-gradient-to-t from-[#18181a]/90 via-[#18181a]/35 to-transparent"
            />

            <div className="relative z-10 flex items-start justify-end">
              <span className="inline-flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-full border border-white/20 bg-[#121213]/85 text-white transition-transform duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5">
                <ArrowUpRightIcon className="h-4 w-4" />
              </span>
            </div>

            <div className="relative z-10 space-y-2.5 pt-8">
              <p className="m-0 font-mono text-xs leading-relaxed text-(--ink-on-dark)">
                Sin stock fantasma ni demoras ocultas: existencias reales en USD
                y reposición con fecha clara.
              </p>
              <p className="m-0 font-mono text-sm font-semibold tracking-[0.06em] text-white uppercase">
                #STOCK REAL
              </p>
            </div>
          </Link>
        </div>
      </div>
    </section>
  );
}

export function CategoryBento() {
  return (
    <section
      id="categorias"
      aria-labelledby="categorias-heading"
      className="mt-16 space-y-6"
    >
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h2
          id="categorias-heading"
          className="m-0 text-2xl font-semibold tracking-[-0.03em] text-foreground sm:text-3xl"
        >
          Explora por arquitectura
        </h2>
        <Link
          href="/#catalogo"
          className="inline-flex min-h-8 items-center gap-1.5 text-sm font-medium text-foreground underline underline-offset-4 hover:text-primary"
        >
          <span>Ver todo el catálogo</span>
          <ArrowRightIcon className="h-3.5 w-3.5" />
        </Link>
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        {categoryTiles.map((tile) => {
          const visual = categoryVisual(tile.category);
          return (
            <Card
              key={tile.category}
              variant="subtle"
              className="store-card-hover group relative overflow-hidden rounded-[20px] border border-border bg-secondary/70 p-0 shadow-none"
            >
              <div className="grid grid-cols-1 items-center gap-4 p-6 sm:grid-cols-[1.15fr_0.85fr] sm:p-7">
                <div className="flex h-full flex-col justify-between space-y-4">
                  <div className="space-y-2">
                    <h3 className="m-0 text-xl font-semibold tracking-[-0.025em] text-foreground">
                      {tile.title}
                    </h3>
                    <p className="m-0 text-sm leading-relaxed text-muted-foreground">
                      {tile.summary}
                    </p>
                  </div>
                  <Link
                    href={`/?category=${encodeURIComponent(tile.category)}#catalogo`}
                    className="inline-flex min-h-8 items-center gap-2 font-mono text-xs font-semibold tracking-[0.06em] text-foreground no-underline uppercase transition-colors group-hover:text-primary"
                  >
                    <span>Explorar categoría</span>
                    <ArrowRightIcon className="h-3.5 w-3.5" />
                  </Link>
                </div>

                <div className="relative aspect-[4/3] w-full overflow-hidden rounded-xl bg-secondary">
                  <Image
                    src={visual.src}
                    alt={tile.title}
                    fill
                    sizes="(max-width: 768px) 100vw, 260px"
                    className="object-cover transition-transform duration-300 group-hover:scale-[1.03]"
                  />
                </div>
              </div>
            </Card>
          );
        })}
      </div>
    </section>
  );
}

export function EngineeringValueStrip() {
  return (
    <section aria-labelledby="operacion-heading" className="mt-16 space-y-6">
      <h2
        id="operacion-heading"
        className="m-0 text-2xl font-semibold tracking-[-0.03em] text-foreground sm:text-3xl"
      >
        Diseñado para comprar sin sorpresas
      </h2>

      <div className="grid grid-cols-1 divide-y divide-border border-y border-border sm:grid-cols-2 sm:divide-y-0 lg:grid-cols-4 lg:divide-x">
        {operationalLedger.map((entry) => (
          <div
            key={entry.metric}
            className="space-y-2 py-6 sm:px-5 sm:first:pl-0 lg:last:pr-0"
          >
            <p className="m-0 font-mono text-lg font-semibold tracking-[-0.02em] text-foreground tabular-nums">
              {entry.metric}
            </p>
            <h3 className="m-0 text-sm font-semibold text-foreground">
              {entry.title}
            </h3>
            <p className="m-0 text-sm leading-relaxed text-muted-foreground">
              {entry.detail}
            </p>
          </div>
        ))}
      </div>
    </section>
  );
}

export function AssemblyEditorialBanner() {
  return (
    <section
      id="ensamblaje"
      aria-labelledby="ensamblaje-heading"
      className="mt-16"
    >
      <div className="bg-gunmetal-gradient overflow-hidden rounded-[24px] p-7 text-(--ink-on-dark) sm:p-10 lg:p-12">
        <div className="grid grid-cols-1 items-center gap-8 lg:grid-cols-[1.2fr_0.8fr]">
          <div className="space-y-5">
            <h2
              id="ensamblaje-heading"
              className="m-0 text-2xl font-semibold tracking-[-0.03em] text-white sm:text-3xl lg:text-4xl"
            >
              Ensamblaje profesional con reserva dedicada de componentes.
            </h2>
            <p className="m-0 max-w-[54ch] text-sm leading-relaxed text-(--ink-on-dark-muted) sm:text-base">
              El equipo técnico de PcMasterPiece valida compatibilidad térmica,
              potencia de fuente y pruebas de estabilidad antes de despachar tu
              equipo desde Guayaquil a cualquier ciudad del país.
            </p>

            <ul className="m-0 grid list-none grid-cols-1 gap-2.5 p-0 text-sm text-(--ink-on-dark) sm:grid-cols-2">
              <li className="flex items-center gap-2">
                <CheckIcon className="h-4 w-4 shrink-0 text-(--surface-bento-mint)" />
                <span>Validación de compatibilidad AM5 / PCIe</span>
              </li>
              <li className="flex items-center gap-2">
                <CheckIcon className="h-4 w-4 shrink-0 text-(--surface-bento-mint)" />
                <span>Gestión térmica y cableado limpio</span>
              </li>
              <li className="flex items-center gap-2">
                <CheckIcon className="h-4 w-4 shrink-0 text-(--surface-bento-mint)" />
                <span>Garantía directa de hasta 1 año</span>
              </li>
              <li className="flex items-center gap-2">
                <CheckIcon className="h-4 w-4 shrink-0 text-(--surface-bento-mint)" />
                <span>Soporte postventa especializado</span>
              </li>
            </ul>

            <div className="pt-2">
              <Link
                href="/builder"
                className="bento-cta inline-flex h-11 items-center gap-4 rounded-full bg-(--surface-paper) pl-5 pr-1.5 font-mono text-[11px] font-semibold tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
              >
                <span>ABRIR ARMADOR PC</span>
                <span className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-(--surface-bento-charcoal) text-(--surface-paper)">
                  <ArrowRightIcon className="h-3.5 w-3.5" />
                </span>
              </Link>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="relative aspect-[4/3] overflow-hidden rounded-xl border border-white/10 bg-[#18181a]">
              <Image
                src="/images/gpu-4070.jpg"
                alt="Tarjeta gráfica de estudio para ensamblaje"
                fill
                sizes="(max-width: 1024px) 50vw, 240px"
                className="object-cover"
              />
            </div>
            <div className="relative aspect-[4/3] overflow-hidden rounded-xl border border-white/10 bg-[#18181a]">
              <Image
                src="/images/cpu-7600.jpg"
                alt="Procesador de precisión para ensamblaje"
                fill
                sizes="(max-width: 1024px) 50vw, 240px"
                className="object-cover"
              />
            </div>
            <div className="relative col-span-2 aspect-[16/7] overflow-hidden rounded-xl border border-white/10 bg-[#18181a]">
              <Image
                src="/images/ssd-1tb.jpg"
                alt="Almacenamiento NVMe de alta velocidad para ensamblaje"
                fill
                sizes="(max-width: 1024px) 100vw, 480px"
                className="object-cover"
              />
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
