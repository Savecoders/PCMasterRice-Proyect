"use client";

import { useState } from "react";
import Image from "next/image";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { create } from "zustand";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import { Checkbox } from "@usalyt/ui/checkbox";
import { Label } from "@usalyt/ui/label";
import { formatSpecLabel, maxCompareSkus, money, type Product } from "../../lib/contracts";
import { productVisual } from "./media";

interface CompareEntry {
  sku: string;
  name: string;
}

interface CompareStore {
  items: CompareEntry[];
  toggle: (entry: CompareEntry) => void;
  remove: (sku: string) => void;
  clear: () => void;
}

export const useCompare = create<CompareStore>((set) => ({
  items: [],
  toggle: (entry) =>
    set((state) => {
      if (state.items.some((item) => item.sku === entry.sku)) {
        return { items: state.items.filter((item) => item.sku !== entry.sku) };
      }
      if (state.items.length >= maxCompareSkus) {
        return state;
      }
      return { items: [...state.items, entry] };
    }),
  remove: (sku) =>
    set((state) => ({
      items: state.items.filter((item) => item.sku !== sku),
    })),
  clear: () => set({ items: [] }),
}));

export function CompareToggleButton({
  sku,
  name,
  compact = false,
}: {
  sku: string;
  name: string;
  compact?: boolean;
}) {
  const items = useCompare((state) => state.items);
  const toggle = useCompare((state) => state.toggle);
  const selected = items.some((item) => item.sku === sku);
  const full = !selected && items.length >= maxCompareSkus;

  return (
    <Button
      type="button"
      variant={selected ? "pill" : "outline"}
      size="sm"
      aria-pressed={selected}
      disabled={full}
      title={
        full
          ? `Máximo ${maxCompareSkus} productos en el comparador`
          : selected
            ? `Quitar ${name} del comparador`
            : `Agregar ${name} al comparador`
      }
      onClick={() => toggle({ sku, name })}
      className={
        compact
          ? "h-8 rounded-full px-3 font-mono text-[11px] uppercase"
          : "rounded-full px-4 font-mono text-xs uppercase"
      }
    >
      {selected ? "En comparador ✓" : "Comparar"}
    </Button>
  );
}

export function CompareTray() {
  const pathname = usePathname();
  const items = useCompare((state) => state.items);
  const remove = useCompare((state) => state.remove);
  const clear = useCompare((state) => state.clear);

  if (
    items.length === 0 ||
    pathname === "/compare" ||
    pathname === "/builder" ||
    pathname === "/waitlist" ||
    pathname === "/wishlists" ||
    pathname === "/sign-in" ||
    pathname === "/register"
  ) {
    return null;
  }

  const href = `/compare?skus=${encodeURIComponent(items.map((item) => item.sku).join(","))}`;

  return (
    <aside
      aria-label="Bandeja de comparación"
      className="fixed inset-x-0 bottom-4 z-50 mx-auto w-[calc(100%-2rem)] max-w-[960px] rounded-[20px] border border-hairline-graphite bg-(--surface-bento-charcoal) px-4 py-3 text-(--surface-paper) shadow-lg sm:px-5"
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
          <span className="font-mono text-xs font-semibold tracking-[0.06em] text-(--ink-on-dark-muted) tabular-nums uppercase">
            Comparar ({items.length}/{maxCompareSkus})
          </span>
          {items.map((item) => (
            <span
              key={item.sku}
              className="inline-flex items-center gap-1.5 rounded-full border border-white/20 bg-white/10 px-3 py-1 font-mono text-xs text-white"
            >
              <span>{item.sku}</span>
              <button
                type="button"
                onClick={() => remove(item.sku)}
                aria-label={`Quitar ${item.name} de la comparación`}
                className="inline-flex size-6 cursor-pointer items-center justify-center rounded-full border-0 bg-transparent p-0 text-xs text-white/80 hover:bg-white/20 hover:text-white"
              >
                ×
              </button>
            </span>
          ))}
        </div>

        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={clear}
            className="rounded-full text-xs text-white/85 hover:bg-white/10 hover:text-white"
          >
            Limpiar
          </Button>
          <Link
            href={href}
            className="inline-flex h-9 items-center justify-center rounded-full bg-(--surface-bento-mint) px-4 font-mono text-xs font-semibold tracking-[0.06em] text-(--ink-on-mint) no-underline uppercase transition-colors hover:bg-(--surface-bento-mint-deep)"
          >
            Ver tabla →
          </Link>
        </div>
      </div>
    </aside>
  );
}

function formatRestock(iso: string) {
  return new Intl.DateTimeFormat("es-EC", {
    dateStyle: "medium",
    timeZone: "UTC",
  }).format(new Date(iso));
}

export function CompareDiffTable({ products }: { products: Product[] }) {
  const [onlyDiffs, setOnlyDiffs] = useState(false);
  const removeFromTray = useCompare((state) => state.remove);
  const tableMinWidthClass =
    products.length >= 4
      ? "min-w-[1012px]"
      : products.length === 3
        ? "min-w-[792px]"
        : products.length === 2
          ? "min-w-[572px]"
          : "min-w-[352px]";

  const specKeys = Array.from(
    new Set(products.flatMap((product) => Object.keys(product.specs))),
  ).sort((a, b) => formatSpecLabel(a).localeCompare(formatSpecLabel(b), "es"));

  const rows = specKeys.map((key) => {
    const values = products.map((product) => product.specs[key] ?? "—");
    const differs = products.length > 1 && new Set(values).size > 1;
    return { key, label: formatSpecLabel(key), values, differs };
  });

  const visibleRows = onlyDiffs ? rows.filter((row) => row.differs) : rows;
  const priceDiffers = products.length > 1 && new Set(products.map((p) => p.priceCents)).size > 1;
  const brandDiffers = products.length > 1 && new Set(products.map((p) => p.brand)).size > 1;
  const categoryDiffers = products.length > 1 && new Set(products.map((p) => p.category)).size > 1;

  const removeHref = (sku: string) => {
    const remaining = products.filter((p) => p.sku !== sku).map((p) => p.sku);
    return remaining.length > 0
      ? `/compare?skus=${encodeURIComponent(remaining.join(","))}`
      : "/compare";
  };

  return (
    <div className="space-y-5">
      {products.length > 1 && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-[16px] border border-border bg-secondary/50 px-4 py-3">
          <div className="flex items-center gap-2.5">
            <Checkbox
              id="compare-only-diffs"
              checked={onlyDiffs}
              onCheckedChange={(checked) => setOnlyDiffs(Boolean(checked))}
            />
            <Label
              htmlFor="compare-only-diffs"
              className="cursor-pointer text-sm font-medium text-foreground"
            >
              Solo diferencias
            </Label>
          </div>
          <span className="font-mono text-xs text-muted-foreground tabular-nums">
            {visibleRows.length} de {rows.length} especificaciones mostradas
          </span>
        </div>
      )}

      <section
        aria-label="Tabla comparativa de especificaciones"
        className="overflow-x-auto rounded-[18px] border border-border bg-card"
      >
        <table className={`w-full table-fixed border-collapse text-left ${tableMinWidthClass}`}>
          <colgroup>
            <col className="w-[132px] sm:w-[200px]" />
            {products.map((product) => (
              <col key={product.sku} />
            ))}
          </colgroup>
          <thead>
            <tr className="border-b border-border bg-secondary/40 align-top">
              <th
                scope="col"
                className="p-3.5 font-mono text-[11px] font-semibold tracking-[0.06em] break-words text-muted-foreground uppercase sm:p-5 sm:text-xs sm:tracking-[0.08em]"
              >
                Especificación
              </th>
              {products.map((product) => {
                const visual = productVisual(product.sku, product.category, product.name);
                return (
                  <th
                    key={product.sku}
                    scope="col"
                    aria-label={product.name}
                    className="border-l border-border p-3.5 sm:p-5"
                  >
                    <div className="space-y-3">
                      <div className="relative aspect-[4/3] w-full overflow-hidden rounded-xl border border-border bg-secondary">
                        <Image
                          src={visual.src}
                          alt={visual.alt}
                          fill
                          sizes="(max-width: 640px) 220px, 360px"
                          className="object-cover"
                        />
                      </div>
                      <div className="space-y-1">
                        <p className="m-0 font-mono text-[11px] font-medium tracking-[0.06em] text-muted-foreground uppercase">
                          {product.brand || "PcMasterPiece"} · {product.sku}
                        </p>
                        <Link
                          href={`/products/${encodeURIComponent(product.sku)}`}
                          className="inline-flex min-h-7 items-center text-sm leading-snug font-semibold text-foreground no-underline hover:text-primary sm:text-base"
                        >
                          {product.name}
                        </Link>
                      </div>
                      <div className="flex items-center justify-between gap-2">
                        <Link
                          href={`/products/${encodeURIComponent(product.sku)}`}
                          aria-label={`Ver producto ${product.name}`}
                          className="inline-flex min-h-8 items-center text-xs font-semibold text-foreground underline underline-offset-4 hover:text-primary"
                        >
                          Ver producto
                        </Link>
                        <Link
                          href={removeHref(product.sku)}
                          aria-label={`Quitar ${product.name} de la comparación`}
                          onClick={() => removeFromTray(product.sku)}
                          className="inline-flex min-h-8 items-center px-1.5 text-xs text-muted-foreground underline underline-offset-4 hover:text-foreground"
                        >
                          Quitar
                        </Link>
                      </div>
                    </div>
                  </th>
                );
              })}
            </tr>
          </thead>

          <tbody>
            <tr
              className={
                priceDiffers
                  ? "border-b border-border bg-(--surface-bento-mint)/25"
                  : "border-b border-border"
              }
            >
              <th
                scope="row"
                className="px-5 py-3.5 font-mono text-xs font-semibold text-foreground uppercase"
              >
                Precio (USD)
              </th>
              {products.map((product) => (
                <td
                  key={product.sku}
                  className="border-l border-border px-5 py-3.5 font-mono text-lg font-semibold text-foreground tabular-nums"
                >
                  {money(product.priceCents)}
                </td>
              ))}
            </tr>

            <tr className="border-b border-border">
              <th
                scope="row"
                className="px-5 py-3.5 font-mono text-xs font-semibold text-foreground uppercase"
              >
                Disponibilidad
              </th>
              {products.map((product) => (
                <td key={product.sku} className="border-l border-border px-5 py-3.5">
                  <div className="flex flex-col items-start gap-1">
                    <Badge
                      variant={
                        product.availableQty > 0
                          ? "pulse-green"
                          : product.restockEta
                            ? "signal-teal"
                            : "neutral"
                      }
                      className="font-mono text-[11px] tabular-nums"
                    >
                      {product.availableQty > 0
                        ? `${product.availableQty} disponibles`
                        : "Sin stock"}
                    </Badge>
                    {product.restockEta && (
                      <span className="font-mono text-xs text-muted-foreground">
                        ETA: {formatRestock(product.restockEta)}
                      </span>
                    )}
                  </div>
                </td>
              ))}
            </tr>

            {(!onlyDiffs || brandDiffers) && (
              <tr
                className={
                  brandDiffers ? "border-b border-border bg-secondary/45" : "border-b border-border"
                }
              >
                <th
                  scope="row"
                  className="px-5 py-3 font-mono text-xs text-muted-foreground uppercase"
                >
                  Marca
                </th>
                {products.map((product) => (
                  <td
                    key={product.sku}
                    className="border-l border-border px-5 py-3 text-sm text-foreground"
                  >
                    {product.brand || "—"}
                  </td>
                ))}
              </tr>
            )}

            {(!onlyDiffs || categoryDiffers) && (
              <tr
                className={
                  categoryDiffers
                    ? "border-b border-border bg-secondary/45"
                    : "border-b border-border"
                }
              >
                <th
                  scope="row"
                  className="px-5 py-3 font-mono text-xs text-muted-foreground uppercase"
                >
                  Categoría
                </th>
                {products.map((product) => (
                  <td
                    key={product.sku}
                    className="border-l border-border px-5 py-3 text-sm text-foreground"
                  >
                    {product.category}
                  </td>
                ))}
              </tr>
            )}

            {visibleRows.map((row) => (
              <tr
                key={row.key}
                className={
                  row.differs
                    ? "border-b border-border bg-(--surface-bento-mint)/20 last:border-b-0"
                    : "border-b border-border last:border-b-0"
                }
              >
                <th
                  scope="row"
                  className="px-3.5 py-3 font-mono text-[11px] break-words text-muted-foreground uppercase sm:px-5 sm:text-xs"
                >
                  {row.label}
                </th>
                {row.values.map((value, index) => (
                  <td
                    key={`${row.key}-${products[index].sku}`}
                    className="border-l border-border px-3.5 py-3 text-sm break-words text-foreground sm:px-5"
                  >
                    {value}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  );
}
