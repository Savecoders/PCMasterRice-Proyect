import Image from "next/image";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { AspectRatio } from "@usalyt/ui/aspect-ratio";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { Label } from "@usalyt/ui/label";
import { api, errorMessage } from "../../lib/api";
import {
  catalogSchema,
  catalogSortOptions,
  formatSpecLabel,
  money,
  type Product,
} from "../../lib/contracts";
import { AlertHeading } from "../shell/alert-heading";
import { ButtonLink } from "../shell/button-link";
import { ArrowRightIcon, ArrowUpRightIcon } from "../shell/icons";
import { CompareToggleButton } from "./compare-client";
import { productVisual } from "./media";

export type Search = Record<string, string | string[] | undefined>;

const scalar = (value: string | string[] | undefined) =>
  typeof value === "string" ? value.trim() : "";

const validSortSet = new Set<string>(
  catalogSortOptions.map((option) => option.value)
);

function parseUsdToCents(raw: string): number | null {
  if (!raw || !/^\d{1,7}(?:\.\d{1,2})?$/.test(raw)) return null;
  const parsed = Math.round(Number(raw) * 100);
  return Number.isSafeInteger(parsed) && parsed >= 0 && parsed <= 100_000_000
    ? parsed
    : null;
}

function parseDirectCents(raw: string): number | null {
  if (!raw || !/^\d{1,9}$/.test(raw)) return null;
  const parsed = Number(raw);
  return Number.isSafeInteger(parsed) && parsed >= 0 && parsed <= 100_000_000
    ? parsed
    : null;
}

export function formatRestockDate(iso: string) {
  return new Intl.DateTimeFormat("es-EC", {
    dateStyle: "medium",
    timeZone: "UTC",
  }).format(new Date(iso));
}

export function Availability({ product }: { product: Product }) {
  const variant =
    product.availableQty > 0
      ? "pulse-green"
      : product.restockEta
        ? "signal-teal"
        : "neutral";

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Badge variant={variant} className="font-mono text-[11px] tabular-nums">
        {product.availableQty > 0
          ? `${product.availableQty} disponibles`
          : "Sin stock"}
      </Badge>
      {product.restockEta && (
        <p className="m-0 font-mono text-xs text-muted-foreground">
          Reposición estimada:{" "}
          <time dateTime={product.restockEta}>
            {formatRestockDate(product.restockEta)}
          </time>
        </p>
      )}
    </div>
  );
}

export function Alternatives({ product }: { product: Product }) {
  if (!product.alternatives.length) return null;
  return (
    <div className="mt-3 rounded-lg border border-border bg-secondary/70 p-3">
      <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.1em] text-muted-foreground uppercase">
        Alternativas compatibles
      </p>
      <ul className="mt-1.5 mb-0 flex list-none flex-wrap gap-2 p-0">
        {product.alternatives.map((sku) => (
          <li key={sku}>
            <Link
              href={`/products/${encodeURIComponent(sku)}`}
              className="inline-flex items-center gap-1 rounded-full border border-border bg-card px-2.5 py-1 font-mono text-xs font-medium text-foreground no-underline transition-colors hover:border-hairline-strong hover:text-primary"
            >
              <span>{sku}</span>
              <ArrowUpRightIcon className="h-3 w-3" />
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

function previewSpecs(product: Product): Array<[string, string]> {
  return Object.entries(product.specs)
    .sort(([a], [b]) => formatSpecLabel(a).localeCompare(formatSpecLabel(b), "es"))
    .slice(0, 2);
}

export async function Catalog({ search }: { search: Search }) {
  const currentQuery = scalar(search.q);
  const currentCategory = scalar(search.category);
  const currentBrand = scalar(search.brand);
  const rawSort = scalar(search.sort);
  const currentSort = validSortSet.has(rawSort) ? rawSort : "";
  const onlyAvailable = scalar(search.available) === "true";

  const minUsdRaw = scalar(search.minUsd);
  const maxUsdRaw = scalar(search.maxUsd);
  const minPriceRaw = scalar(search.minPrice);
  const maxPriceRaw = scalar(search.maxPrice);
  const minUsdCents = parseUsdToCents(minUsdRaw);
  const maxUsdCents = parseUsdToCents(maxUsdRaw);
  const minCents = minUsdCents ?? parseDirectCents(minPriceRaw);
  const maxCents = maxUsdCents ?? parseDirectCents(maxPriceRaw);
  const priceRangeInvalid =
    minCents !== null && maxCents !== null && minCents > maxCents;

  const page = Math.max(1, Math.min(10000, Number(scalar(search.page)) || 1));

  const apiParams = new URLSearchParams();
  if (currentQuery) apiParams.set("q", currentQuery);
  if (currentCategory) apiParams.set("category", currentCategory);
  if (currentBrand) apiParams.set("brand", currentBrand);
  if (currentSort) apiParams.set("sort", currentSort);
  if (onlyAvailable) apiParams.set("available", "true");
  if (!priceRangeInvalid) {
    if (minCents !== null) apiParams.set("minPrice", String(minCents));
    if (maxCents !== null) apiParams.set("maxPrice", String(maxCents));
  }
  apiParams.set("page", String(Math.floor(page)));

  let catalog;
  try {
    catalog = await api(`/v1/catalog?${apiParams}`, catalogSchema);
  } catch (error) {
    return (
      <Alert variant="destructive" role="alert">
        <AlertHeading>No pudimos cargar el catálogo</AlertHeading>
        <AlertDescription>
          {errorMessage(error)}{" "}
          <Link href="/" className="font-semibold underline underline-offset-4">
            Volver a intentar
          </Link>
        </AlertDescription>
      </Alert>
    );
  }

  const buildUiParams = (overrides: { category?: string; page?: number }) => {
    const next = new URLSearchParams();
    if (currentQuery) next.set("q", currentQuery);
    const cat = overrides.category !== undefined ? overrides.category : currentCategory;
    if (cat) next.set("category", cat);
    if (currentBrand) next.set("brand", currentBrand);
    if (currentSort) next.set("sort", currentSort);
    if (onlyAvailable) next.set("available", "true");
    if (minUsdCents !== null) next.set("minUsd", minUsdRaw);
    else if (minCents !== null) next.set("minPrice", String(minCents));
    if (maxUsdCents !== null) next.set("maxUsd", maxUsdRaw);
    else if (maxCents !== null) next.set("maxPrice", String(maxCents));
    if (overrides.page && overrides.page > 1) next.set("page", String(overrides.page));
    const qs = next.toString();
    return qs ? `/?${qs}#catalogo` : "/#catalogo";
  };

  const hasFilters = Boolean(
    currentQuery ||
      currentCategory ||
      currentBrand ||
      currentSort ||
      onlyAvailable ||
      minUsdRaw ||
      maxUsdRaw ||
      minPriceRaw ||
      maxPriceRaw ||
      minCents !== null ||
      maxCents !== null
  );

  const minUsdValue =
    minUsdCents !== null
      ? minUsdRaw
      : minCents !== null
        ? String(minCents / 100)
        : "";
  const maxUsdValue =
    maxUsdCents !== null
      ? maxUsdRaw
      : maxCents !== null
        ? String(maxCents / 100)
        : "";

  const selectClass =
    "h-10 w-full rounded-full border border-input bg-background px-4 text-sm text-foreground transition-colors";

  return (
    <div className="space-y-8">
      <div className="rounded-[20px] border border-border bg-secondary/50 p-4 sm:p-5">
        <form method="get" action="/" className="space-y-3">
          <div className="grid grid-cols-1 items-end gap-3 md:grid-cols-[1.6fr_1fr_1fr_auto]">
            <div className="flex flex-col gap-1.5">
              <Label
                htmlFor="catalog-search"
                className="text-xs font-medium text-muted-foreground"
              >
                Buscar productos
              </Label>
              <Input
                id="catalog-search"
                type="search"
                name="q"
                inputSize="lg"
                defaultValue={currentQuery}
                placeholder="SKU, marca, headset, teclado, GPU…"
                maxLength={120}
                className="rounded-full bg-background px-4"
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <Label
                htmlFor="catalog-category"
                className="text-xs font-medium text-muted-foreground"
              >
                Categoría
              </Label>
              <select
                id="catalog-category"
                name="category"
                defaultValue={currentCategory}
                className={selectClass}
              >
                <option value="">Todas las categorías</option>
                {catalog.categories.map((category) => (
                  <option key={category} value={category}>
                    {category}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex flex-col gap-1.5">
              <Label
                htmlFor="catalog-brand"
                className="text-xs font-medium text-muted-foreground"
              >
                Marca
              </Label>
              <select
                id="catalog-brand"
                name="brand"
                defaultValue={currentBrand}
                className={selectClass}
              >
                <option value="">Todas las marcas</option>
                {catalog.brands.map((brand) => (
                  <option key={brand} value={brand}>
                    {brand}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex items-center gap-2">
              <Button type="submit" variant="pill" size="lg" className="px-6">
                Buscar
              </Button>
              {hasFilters && (
                <ButtonLink
                  href="/#catalogo"
                  variant="ghost"
                  size="sm"
                  className="rounded-full px-3 text-muted-foreground"
                >
                  Limpiar
                </ButtonLink>
              )}
            </div>
          </div>

          <div className="grid grid-cols-1 items-end gap-3 sm:grid-cols-2 lg:grid-cols-[1.2fr_0.75fr_0.75fr_auto]">
            <div className="flex flex-col gap-1.5">
              <Label
                htmlFor="catalog-sort"
                className="text-xs font-medium text-muted-foreground"
              >
                Ordenar por
              </Label>
              <select
                id="catalog-sort"
                name="sort"
                defaultValue={currentSort}
                className={selectClass}
              >
                {catalogSortOptions.map((option) => (
                  <option key={option.value || "default"} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex flex-col gap-1.5">
              <Label
                htmlFor="catalog-min-usd"
                className="text-xs font-medium text-muted-foreground"
              >
                Precio mín. (USD)
              </Label>
              <Input
                id="catalog-min-usd"
                name="minUsd"
                type="number"
                min={0}
                max={1000000}
                step="1"
                inputMode="numeric"
                defaultValue={minUsdValue}
                placeholder="0"
                className="h-10 rounded-full bg-background px-4 font-mono tabular-nums"
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <Label
                htmlFor="catalog-max-usd"
                className="text-xs font-medium text-muted-foreground"
              >
                Precio máx. (USD)
              </Label>
              <Input
                id="catalog-max-usd"
                name="maxUsd"
                type="number"
                min={0}
                max={1000000}
                step="1"
                inputMode="numeric"
                defaultValue={maxUsdValue}
                placeholder="600"
                className="h-10 rounded-full bg-background px-4 font-mono tabular-nums"
              />
            </div>

            <label className="inline-flex h-10 cursor-pointer items-center gap-2 rounded-full border border-border bg-secondary/70 px-4 text-xs font-medium whitespace-nowrap text-foreground">
              <input
                name="available"
                type="checkbox"
                value="true"
                defaultChecked={onlyAvailable}
                className="h-6 w-6 cursor-pointer accent-foreground"
              />
              Solo disponibles
            </label>
          </div>
        </form>

        {priceRangeInvalid && (
          <p role="alert" className="mt-3 mb-0 text-xs font-medium text-coral-red-foreground">
            El precio mínimo no puede superar al máximo; mostramos el catálogo sin rango de precio.
          </p>
        )}

        <div
          aria-label="Filtros rápidos por categoría"
          className="mt-4 flex flex-wrap items-center gap-2 border-t border-border pt-4"
        >
          <Link
            href={buildUiParams({ category: "", page: 1 })}
            className={
              !currentCategory
                ? "rounded-full bg-(--surface-bento-charcoal) px-3.5 py-1.5 font-mono text-[11px] font-medium tracking-[0.06em] text-(--surface-paper) no-underline uppercase"
                : "rounded-full border border-border bg-(--surface-paper) px-3.5 py-1.5 font-mono text-[11px] font-medium tracking-[0.06em] text-muted-foreground no-underline uppercase transition-colors hover:border-hairline-graphite hover:text-foreground"
            }
          >
            Todas
          </Link>
          {catalog.categories.map((category) => {
            const active = currentCategory === category;
            return (
              <Link
                key={category}
                href={buildUiParams({ category, page: 1 })}
                className={
                  active
                    ? "rounded-full bg-(--surface-bento-charcoal) px-3.5 py-1.5 font-mono text-[11px] font-medium tracking-[0.06em] text-(--surface-paper) no-underline uppercase"
                    : "rounded-full border border-border bg-(--surface-paper) px-3.5 py-1.5 font-mono text-[11px] font-medium tracking-[0.06em] text-muted-foreground no-underline uppercase transition-colors hover:border-hairline-graphite hover:text-foreground"
                }
              >
                {category}
              </Link>
            );
          })}
        </div>
      </div>

      <div className="flex flex-wrap items-end justify-between gap-4">
        <h2 className="m-0 text-2xl font-semibold tracking-[-0.03em] text-foreground sm:text-3xl">
          {currentCategory ||
            (currentBrand
              ? `Marca: ${currentBrand}`
              : currentQuery
                ? `Resultados para «${currentQuery}»`
                : "Catálogo de hardware y periféricos")}
        </h2>
        <div className="flex flex-wrap items-center gap-4">
          <Link
            href="/compare"
            className="inline-flex min-h-8 items-center font-mono text-xs font-semibold text-foreground underline underline-offset-4 hover:text-primary"
          >
            Comparar productos →
          </Link>
          <span className="font-mono text-xs text-muted-foreground tabular-nums">
            {catalog.items.length} productos · Página {catalog.page} · USD
          </span>
        </div>
      </div>

      {catalog.items.length === 0 ? (
        <div className="rounded-[20px] border border-dashed border-hairline-strong bg-card px-6 py-14 text-center">
          <h3 className="m-0 text-lg font-semibold text-foreground">
            No encontramos productos
          </h3>
          <p className="mx-auto mt-2 mb-6 max-w-md text-sm text-muted-foreground">
            Prueba otra búsqueda o quita alguno de los filtros activos para ver
            todo el catálogo disponible.
          </p>
          <ButtonLink href="/#catalogo" variant="pill" size="md">
            Restablecer filtros
          </ButtonLink>
        </div>
      ) : (
        <ul className="m-0 grid list-none grid-cols-1 gap-6 p-0 sm:grid-cols-2 lg:grid-cols-3">
          {catalog.items.map((product) => {
            const visual = productVisual(
              product.sku,
              product.category,
              product.name
            );
            const highlights = previewSpecs(product);
            return (
              <li key={product.sku} className="min-w-0">
                <Card
                  variant="default"
                  className="store-card-hover group flex h-full flex-col overflow-hidden rounded-[18px] border border-border bg-(--surface-paper) p-0 shadow-none"
                >
                  <div className="relative border-b border-border bg-secondary">
                    <AspectRatio ratio={4 / 3}>
                      <Image
                        src={visual.src}
                        alt={visual.alt}
                        fill
                        sizes="(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 33vw"
                        className="object-cover transition-transform duration-300 group-hover:scale-[1.03]"
                      />
                    </AspectRatio>
                    {product.brand && (
                      <span className="absolute top-3 left-3 rounded-full border border-border bg-card/92 px-2.5 py-0.5 font-mono text-[11px] font-semibold tracking-[0.08em] text-foreground uppercase">
                        {product.brand}
                      </span>
                    )}
                  </div>

                  <div className="flex flex-1 flex-col p-5">
                    <h3 className="m-0 text-lg leading-snug font-semibold tracking-[-0.02em] text-foreground">
                      <Link
                        href={`/products/${encodeURIComponent(product.sku)}`}
                        className="text-foreground no-underline transition-colors hover:text-primary"
                      >
                        {product.name}
                      </Link>
                    </h3>

                    <p className="mt-1 mb-3 font-mono text-[11px] tracking-[0.06em] text-muted-foreground uppercase">
                      {product.category} · {product.sku}
                    </p>

                    <p className="mt-0 mb-3 line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                      {product.description}
                    </p>

                    {highlights.length > 0 && (
                      <dl className="mt-0 mb-4 grid grid-cols-1 gap-1.5 rounded-xl border border-border/70 bg-secondary/45 px-3 py-2.5 text-xs">
                        {highlights.map(([key, value]) => (
                          <div key={key} className="flex items-baseline justify-between gap-2">
                            <dt className="shrink-0 font-mono text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
                              {formatSpecLabel(key)}
                            </dt>
                            <dd className="m-0 truncate text-right font-medium text-foreground">
                              {value}
                            </dd>
                          </div>
                        ))}
                      </dl>
                    )}

                    <Availability product={product} />

                    <Alternatives product={product} />

                    <div className="mt-auto space-y-3 border-t border-border pt-4">
                      <div className="flex items-center justify-between gap-3">
                        <p className="m-0 font-mono text-xl font-semibold tracking-[-0.03em] text-foreground tabular-nums">
                          {money(product.priceCents)}
                        </p>
                        <Link
                          href={`/products/${encodeURIComponent(product.sku)}`}
                          className="inline-flex min-h-8 items-center gap-1.5 px-1 text-sm font-medium text-foreground underline decoration-border underline-offset-4 transition-colors hover:text-primary hover:decoration-primary"
                        >
                          <span>Ver producto</span>
                          <ArrowUpRightIcon className="h-3.5 w-3.5" />
                        </Link>
                      </div>
                      <div className="flex items-center justify-between gap-2">
                        <CompareToggleButton
                          sku={product.sku}
                          name={product.name}
                          compact
                        />
                      </div>
                    </div>
                  </div>
                </Card>
              </li>
            );
          })}
        </ul>
      )}

      {(catalog.page > 1 || catalog.hasMore) && (
        <nav
          aria-label="Paginación"
          className="flex items-center justify-center gap-3 pt-2"
        >
          {catalog.page > 1 && (
            <ButtonLink
              href={buildUiParams({ page: catalog.page - 1 })}
              variant="outline"
              size="md"
              className="rounded-full px-5"
            >
              <ArrowRightIcon className="h-3.5 w-3.5 rotate-180" />
              <span>Anterior</span>
            </ButtonLink>
          )}
          {catalog.hasMore && (
            <ButtonLink
              href={buildUiParams({ page: catalog.page + 1 })}
              variant="outline"
              size="md"
              className="rounded-full px-5"
            >
              <span>Siguiente</span>
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </ButtonLink>
          )}
        </nav>
      )}
    </div>
  );
}
