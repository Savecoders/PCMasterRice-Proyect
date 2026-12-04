import Image from "next/image";
import Link from "next/link";
import { Alert, AlertDescription, AlertTitle } from "@usalyt/ui/alert";
import { AspectRatio } from "@usalyt/ui/aspect-ratio";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { api, errorMessage } from "../../lib/api";
import { catalogSchema, money, type Product } from "../../lib/contracts";
import { ButtonLink } from "../shell/button-link";
import { ArrowRightIcon, ArrowUpRightIcon } from "../shell/icons";
import { productVisual } from "./media";

export type Search = Record<string, string | string[] | undefined>;

const scalar = (value: string | string[] | undefined) =>
  typeof value === "string" ? value : "";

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

export async function Catalog({ search }: { search: Search }) {
  const params = new URLSearchParams();
  for (const key of ["q", "category", "available"]) {
    const value = scalar(search[key]);
    if (value) params.set(key, value);
  }
  const page = Math.max(1, Math.min(10000, Number(scalar(search.page)) || 1));
  params.set("page", String(Math.floor(page)));

  const currentQuery = params.get("q") ?? "";
  const currentCategory = params.get("category") ?? "";
  const onlyAvailable = params.get("available") === "true";

  let catalog;
  try {
    catalog = await api(`/v1/catalog?${params}`, catalogSchema);
  } catch (error) {
    return (
      <Alert variant="destructive" role="alert">
        <AlertTitle>No pudimos cargar el catálogo</AlertTitle>
        <AlertDescription>
          {errorMessage(error)}{" "}
          <Link href="/" className="font-semibold underline underline-offset-4">
            Volver a intentar
          </Link>
        </AlertDescription>
      </Alert>
    );
  }

  const pageLink = (value: number) => {
    const next = new URLSearchParams(params);
    next.set("page", String(value));
    return `/?${next}#catalogo`;
  };

  const categoryLink = (category: string) => {
    const next = new URLSearchParams();
    if (currentQuery) next.set("q", currentQuery);
    if (category) next.set("category", category);
    if (onlyAvailable) next.set("available", "true");
    const qs = next.toString();
    return qs ? `/?${qs}#catalogo` : "/#catalogo";
  };

  const hasFilters = Boolean(currentQuery || currentCategory || onlyAvailable);

  return (
    <div className="space-y-8">
      <div className="rounded-[20px] border border-border bg-secondary/50 p-4 sm:p-5">
        <form
          method="get"
          action="/"
          className="grid grid-cols-1 items-end gap-3 md:grid-cols-[1.6fr_1fr_auto_auto]"
        >
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="catalog-search"
              className="text-xs font-medium text-muted-foreground"
            >
              Buscar productos
            </label>
            <Input
              id="catalog-search"
              type="search"
              name="q"
              inputSize="lg"
              defaultValue={currentQuery}
              placeholder="Procesadores, memorias, tarjetas gráficas…"
              maxLength={200}
              className="rounded-full bg-background px-4"
            />
          </div>

          <label className="flex flex-col gap-1.5 text-xs font-medium text-muted-foreground">
            Categoría
            <select
              name="category"
              defaultValue={currentCategory}
              className="h-10 w-full rounded-full border border-input bg-background px-4 text-sm text-foreground transition-colors"
            >
              <option value="">Todas las categorías</option>
              {catalog.categories.map((category) => (
                <option key={category} value={category}>
                  {category}
                </option>
              ))}
            </select>
          </label>

          <label className="inline-flex h-10 cursor-pointer items-center gap-2 rounded-full border border-border bg-secondary/70 px-4 text-xs font-medium whitespace-nowrap text-foreground">
            <input
              name="available"
              type="checkbox"
              value="true"
              defaultChecked={onlyAvailable}
              className="h-4 w-4 accent-foreground"
            />
            Solo disponibles
          </label>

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
        </form>

        <div
          aria-label="Filtros rápidos por categoría"
          className="mt-4 flex flex-wrap items-center gap-2 border-t border-border pt-4"
        >
          <Link
            href={categoryLink("")}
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
                href={categoryLink(category)}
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
            (currentQuery
              ? `Resultados para «${currentQuery}»`
              : "Catálogo de hardware")}
        </h2>
        <span className="font-mono text-xs text-muted-foreground tabular-nums">
          {catalog.items.length} productos · Página {catalog.page} · USD
        </span>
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

                    <p className="mt-0 mb-4 line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                      {product.description}
                    </p>

                    <Availability product={product} />

                    <Alternatives product={product} />

                    <div className="mt-auto flex items-center justify-between gap-3 border-t border-border pt-4">
                      <p className="m-0 font-mono text-xl font-semibold tracking-[-0.03em] text-foreground tabular-nums">
                        {money(product.priceCents)}
                      </p>
                      <Link
                        href={`/products/${encodeURIComponent(product.sku)}`}
                        className="inline-flex items-center gap-1.5 text-sm font-medium text-foreground underline decoration-border underline-offset-4 transition-colors hover:text-primary hover:decoration-primary"
                      >
                        <span>Ver producto</span>
                        <ArrowUpRightIcon className="h-3.5 w-3.5" />
                      </Link>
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
              href={pageLink(catalog.page - 1)}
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
              href={pageLink(catalog.page + 1)}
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
