"use client";

import { useActionState, useState, useTransition } from "react";
import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import {
  builderSlotsMeta,
  formatSpecLabel,
  maxCompareSkus,
  money,
  type BuilderEvaluation,
  type BuilderIssue,
  type BuilderSlot,
  type Product,
} from "../../lib/contracts";
import { productVisual } from "../catalog/media";
import { AlertHeading } from "../shell/alert-heading";
import { ArrowRightIcon, CheckIcon } from "../shell/icons";
import { addBuildToCart, type BuilderActionResult } from "./actions";

const initialActionState: BuilderActionResult = { ok: false, message: "" };

const presets: ReadonlyArray<{
  id: string;
  label: string;
  detail: string;
  slots: Partial<Record<BuilderSlot, string>>;
}> = [
  {
    id: "am5-gaming",
    label: "Equipo AM5 1080p equilibrado",
    detail: "Ryzen 5 7600 · B650M · 32 GB DDR5 · RTX 4060 · 650 W",
    slots: {
      cpu: "CPU-7600",
      motherboard: "MB-B650M",
      ram: "RAM-32G",
      gpu: "GPU-4060",
      storage: "SSD-1TB",
      psu: "PSU-650",
      case: "CASE-4000D",
    },
  },
  {
    id: "full-setup",
    label: "Estación completa + monitor y audio",
    detail: "Base AM5 + Gigabyte G27Q QHD + HyperX Cloud III + K65",
    slots: {
      cpu: "CPU-7600",
      motherboard: "MB-B650M",
      ram: "RAM-32G",
      gpu: "GPU-4060",
      storage: "SSD-1TB",
      psu: "PSU-650",
      case: "CASE-4000D",
      monitor: "MON-G27Q",
      audio: "AUD-CLOUD3",
      peripheral: "KEY-K65",
    },
  },
];

function buildUrl(slots: Partial<Record<BuilderSlot, string>>): string {
  const params = new URLSearchParams();
  for (const meta of builderSlotsMeta) {
    const sku = slots[meta.slot];
    if (sku) params.set(meta.slot, sku);
  }
  const qs = params.toString();
  return qs ? `/builder?${qs}` : "/builder";
}

function slotForCategory(category: string): BuilderSlot | null {
  const match = builderSlotsMeta.find((meta) => meta.categories.includes(category));
  return match ? match.slot : null;
}

function topSpecs(product: Product): Array<[string, string]> {
  const preferred = [
    "socket",
    "memoria",
    "tipo",
    "vram",
    "potencia",
    "consumo",
    "formato",
    "placas_compatibles",
    "capacidad",
    "resolucion",
    "conexion",
    "autonomia",
  ];
  const entries: Array<[string, string]> = [];
  for (const key of preferred) {
    if (Object.hasOwn(product.specs, key) && product.specs[key]) {
      entries.push([key, product.specs[key]]);
    }
    if (entries.length >= 2) break;
  }
  if (entries.length < 2) {
    for (const [key, value] of Object.entries(product.specs)) {
      if (!entries.some(([k]) => k === key) && value) {
        entries.push([key, value]);
      }
      if (entries.length >= 2) break;
    }
  }
  return entries;
}

function issueBadgeLabel(issue: BuilderIssue): string {
  switch (issue.code) {
    case "SOCKET_MISMATCH":
      return "Socket incompatible";
    case "MEMORY_TYPE_MISMATCH":
      return "Memoria DDR incompatible";
    case "FORM_FACTOR_MISMATCH":
      return "Formato incompatible";
    case "PSU_UNDERPOWERED":
      return "Fuente insuficiente";
    case "PSU_TIGHT_HEADROOM":
      return "Holgura ajustada";
    case "OUT_OF_STOCK":
      return "Sin stock inmediato";
    default:
      return "Revisión técnica";
  }
}

export function BuilderWorkspace({
  products,
  evaluation,
  selectedSlots,
}: {
  products: Product[];
  evaluation: BuilderEvaluation;
  selectedSlots: Partial<Record<BuilderSlot, string>>;
}) {
  const router = useRouter();
  const [isPending, startTransition] = useTransition();
  const [editingSlots, setEditingSlots] = useState<Partial<Record<BuilderSlot, boolean>>>({});
  const [actionState, formAction, submitting] = useActionState(addBuildToCart, initialActionState);

  const selectedEntries = builderSlotsMeta
    .map((meta) => {
      const slotResult = evaluation.slots.find((item) => item.slot === meta.slot);
      return { meta, product: slotResult?.product ?? null };
    })
    .filter(
      (entry): entry is { meta: (typeof builderSlotsMeta)[number]; product: Product } =>
        entry.product !== null,
    );

  const selectedCount = selectedEntries.length;
  const requiredCoreSlots = builderSlotsMeta.filter((meta) => meta.required);
  const completedCoreCount = requiredCoreSlots.filter((meta) =>
    Boolean(selectedSlots[meta.slot]),
  ).length;

  const currentHref = buildUrl(selectedSlots);
  const compareSkus = selectedEntries.map((entry) => entry.product.sku).slice(0, maxCompareSkus);

  const navigateWithSlots = (next: Partial<Record<BuilderSlot, string>>) => {
    startTransition(() => {
      router.replace(buildUrl(next), { scroll: false });
    });
  };

  const selectSlot = (slot: BuilderSlot, sku: string) => {
    setEditingSlots((prev) => ({ ...prev, [slot]: false }));
    navigateWithSlots({ ...selectedSlots, [slot]: sku });
  };

  const clearSlot = (slot: BuilderSlot) => {
    const next = { ...selectedSlots };
    delete next[slot];
    setEditingSlots((prev) => ({ ...prev, [slot]: false }));
    navigateWithSlots(next);
  };

  const applyPreset = (slots: Partial<Record<BuilderSlot, string>>) => {
    setEditingSlots({});
    navigateWithSlots(slots);
  };

  const resetAll = () => {
    setEditingSlots({});
    navigateWithSlots({});
  };

  const swapAlternative = (alt: Product, fallbackSlot?: BuilderSlot) => {
    const targetSlot = slotForCategory(alt.category) ?? fallbackSlot;
    if (!targetSlot) return;
    selectSlot(targetSlot, alt.sku);
  };

  const issuesForSlot = (slot: BuilderSlot) =>
    evaluation.issues.filter((issue) => issue.slots.includes(slot));

  const powerDenominator = Math.max(
    evaluation.selectedPsuWatts,
    evaluation.recommendedPsuWatts,
    evaluation.estimatedWatts,
    1,
  );
  const estPct = Math.min(100, Math.round((evaluation.estimatedWatts / powerDenominator) * 100));
  const recPct = Math.min(
    100,
    Math.round((evaluation.recommendedPsuWatts / powerDenominator) * 100),
  );

  const canAddToCart =
    selectedCount > 0 && evaluation.compatible && evaluation.allInStock && !isPending;

  const renderSection = (section: "core" | "setup", title: string, subtitle: string) => {
    const slots = builderSlotsMeta.filter((meta) => meta.section === section);
    return (
      <section aria-labelledby={`builder-section-${section}`} className="space-y-4">
        <div className="space-y-1">
          <h2
            id={`builder-section-${section}`}
            className="m-0 text-xl font-semibold tracking-[-0.025em] text-foreground sm:text-2xl"
          >
            {title}
          </h2>
          <p className="m-0 text-sm text-muted-foreground">{subtitle}</p>
        </div>

        <div className="space-y-4">
          {slots.map((meta) => {
            const slotResult = evaluation.slots.find((item) => item.slot === meta.slot);
            const selected = slotResult?.product ?? null;
            const slotIssues = issuesForSlot(meta.slot);
            const hasError = slotIssues.some((issue) => issue.severity === "error");
            const hasWarning = slotIssues.some((issue) => issue.severity === "warning");
            const candidates = products.filter((product) =>
              meta.categories.includes(product.category),
            );
            const showPicker = !selected || Boolean(editingSlots[meta.slot]);

            return (
              <Card
                key={meta.slot}
                variant="subtle"
                className={
                  hasError
                    ? "overflow-hidden rounded-[20px] border border-destructive/60 bg-card p-5 shadow-none"
                    : hasWarning
                      ? "overflow-hidden rounded-[20px] border border-signal-orange/60 bg-card p-5 shadow-none"
                      : "overflow-hidden rounded-[20px] border border-border bg-card p-5 shadow-none"
                }
              >
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-[11px] font-semibold tracking-[0.08em] text-muted-foreground tabular-nums">
                        {meta.number}
                      </span>
                      <h3 className="m-0 text-base font-semibold tracking-[-0.015em] text-foreground">
                        {meta.label}
                      </h3>
                      <Badge
                        variant={meta.required ? "secondary" : "outline"}
                        className="text-[11px]"
                      >
                        {meta.required ? "Base" : "Opcional"}
                      </Badge>
                      {hasError && (
                        <Badge variant="destructive" className="text-[11px]">
                          Incompatible
                        </Badge>
                      )}
                      {!hasError && hasWarning && (
                        <Badge variant="signal-teal" className="text-[11px]">
                          Revisar
                        </Badge>
                      )}
                    </div>
                    <p className="m-0 text-xs text-muted-foreground">{meta.hint}</p>
                  </div>

                  {selected && (
                    <div className="flex items-center gap-2">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        aria-label={
                          showPicker ? `Ocultar opciones de ${meta.label}` : `Cambiar ${meta.label}`
                        }
                        onClick={() =>
                          setEditingSlots((prev) => ({
                            ...prev,
                            [meta.slot]: !prev[meta.slot],
                          }))
                        }
                        className="rounded-full px-3 font-mono text-[11px] uppercase"
                      >
                        {showPicker ? "Ocultar" : "Cambiar"}
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        aria-label={`Quitar ${meta.label}`}
                        onClick={() => clearSlot(meta.slot)}
                        className="rounded-full px-3 font-mono text-[11px] text-muted-foreground uppercase hover:text-foreground"
                      >
                        Quitar
                      </Button>
                    </div>
                  )}
                </div>

                {selected && (
                  <div className="mt-4 flex flex-col gap-3 rounded-2xl border border-border bg-secondary/45 p-3.5 sm:flex-row sm:items-center sm:gap-4">
                    <div className="flex min-w-0 flex-1 items-start gap-3 sm:items-center sm:gap-4">
                      <div className="relative h-16 w-20 shrink-0 overflow-hidden rounded-xl border border-border bg-secondary">
                        <Image
                          src={productVisual(selected.sku, selected.category, selected.name).src}
                          alt={selected.name}
                          fill
                          sizes="80px"
                          className="object-cover"
                        />
                      </div>
                      <div className="min-w-0 flex-1 space-y-1.5">
                        <p className="m-0 font-mono text-[11px] tracking-[0.06em] text-muted-foreground uppercase">
                          {selected.brand || "PcMasterPiece"} · {selected.sku}
                        </p>
                        <Link
                          href={`/products/${encodeURIComponent(selected.sku)}`}
                          className="inline-flex min-h-7 items-center text-sm leading-snug font-semibold text-foreground no-underline hover:text-primary"
                        >
                          {selected.name}
                        </Link>
                        <div className="flex flex-wrap items-center gap-1.5">
                          {topSpecs(selected).map(([key, value]) => (
                            <span
                              key={key}
                              className="rounded-lg border border-border bg-card px-2 py-0.5 font-mono text-[11px] leading-snug text-foreground"
                            >
                              {formatSpecLabel(key)}: {value}
                            </span>
                          ))}
                        </div>
                      </div>
                    </div>
                    <div className="flex items-center justify-between gap-2 border-t border-border/60 pt-2.5 sm:shrink-0 sm:flex-col sm:items-end sm:border-t-0 sm:pt-0">
                      <span className="font-mono text-base font-semibold text-foreground tabular-nums">
                        {money(selected.priceCents)}
                      </span>
                      {selected.availableQty > 0 ? (
                        <Badge variant="pulse-green" className="font-mono text-[11px] tabular-nums">
                          {selected.availableQty} disponibles
                        </Badge>
                      ) : (
                        <Badge variant="signal-teal" className="font-mono text-[11px]">
                          Sin stock
                        </Badge>
                      )}
                    </div>
                  </div>
                )}

                {showPicker && (
                  <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                    {candidates.map((product) => {
                      const isChosen = selected?.sku === product.sku;
                      const visual = productVisual(product.sku, product.category, product.name);
                      const specs = topSpecs(product);
                      return (
                        <div
                          key={product.sku}
                          className={
                            isChosen
                              ? "flex flex-col justify-between gap-3 rounded-2xl border-2 border-foreground bg-secondary/40 p-3.5"
                              : "flex flex-col justify-between gap-3 rounded-2xl border border-border bg-background p-3.5 transition-colors hover:border-foreground/45"
                          }
                        >
                          <div className="flex items-start gap-3">
                            <div className="relative h-16 w-20 shrink-0 overflow-hidden rounded-xl border border-border bg-secondary">
                              <Image
                                src={visual.src}
                                alt={visual.alt}
                                fill
                                sizes="80px"
                                className="object-cover"
                              />
                            </div>
                            <div className="min-w-0 flex-1 space-y-1">
                              <p className="m-0 font-mono text-[11px] tracking-[0.06em] text-muted-foreground uppercase">
                                {product.brand || "PcMasterPiece"} · {product.sku}
                              </p>
                              <p className="m-0 text-sm leading-snug font-semibold text-foreground">
                                {product.name}
                              </p>
                              <p className="m-0 font-mono text-sm font-semibold text-foreground tabular-nums">
                                {money(product.priceCents)}
                              </p>
                            </div>
                          </div>

                          {specs.length > 0 && (
                            <dl className="m-0 space-y-1 rounded-xl bg-secondary/50 px-2.5 py-2 text-xs">
                              {specs.map(([key, value]) => (
                                <div
                                  key={key}
                                  className="flex items-baseline justify-between gap-2"
                                >
                                  <dt className="shrink-0 font-mono text-[11px] text-muted-foreground uppercase">
                                    {formatSpecLabel(key)}
                                  </dt>
                                  <dd className="m-0 truncate text-right font-medium text-foreground">
                                    {value}
                                  </dd>
                                </div>
                              ))}
                            </dl>
                          )}

                          <div className="flex items-center justify-between gap-2 pt-1">
                            {product.availableQty > 0 ? (
                              <Badge
                                variant="pulse-green"
                                className="font-mono text-[11px] tabular-nums"
                              >
                                {product.availableQty} disponibles
                              </Badge>
                            ) : (
                              <Badge variant="signal-teal" className="font-mono text-[11px]">
                                Sin stock
                              </Badge>
                            )}

                            <Button
                              type="button"
                              variant={isChosen ? "pill" : "outline"}
                              size="sm"
                              disabled={isPending}
                              aria-label={
                                isChosen
                                  ? `Seleccionado ${product.name}`
                                  : `Seleccionar ${product.name}`
                              }
                              aria-pressed={isChosen}
                              onClick={() => selectSlot(meta.slot, product.sku)}
                              className="h-8 rounded-full px-3.5 font-mono text-[11px] uppercase"
                            >
                              {isChosen ? "Seleccionado ✓" : "Seleccionar"}
                            </Button>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </Card>
            );
          })}
        </div>
      </section>
    );
  };

  return (
    <div className="space-y-8" aria-busy={isPending}>
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-[20px] border border-border bg-secondary/45 p-4 sm:p-5">
        <div className="space-y-1">
          <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.08em] text-muted-foreground uppercase">
            Plantillas verificadas en stock
          </p>
          <p className="m-0 text-sm text-foreground">
            Carga una configuración base o selecciona cada ranura manualmente.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {presets.map((preset) => (
            <Button
              key={preset.id}
              type="button"
              variant="outline"
              size="sm"
              disabled={isPending}
              title={preset.detail}
              onClick={() => applyPreset(preset.slots)}
              className="rounded-full bg-card px-4 text-xs font-medium"
            >
              {preset.label}
            </Button>
          ))}
          {selectedCount > 0 && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={isPending}
              onClick={resetAll}
              className="rounded-full px-3 text-xs text-muted-foreground hover:text-foreground"
            >
              Reiniciar
            </Button>
          )}
        </div>
      </div>

      <div className="grid grid-cols-1 items-start gap-8 lg:grid-cols-[1.45fr_0.95fr]">
        <div className="min-w-0 space-y-10">
          {renderSection(
            "core",
            "Componentes del equipo",
            "Go valida socket, generación DDR, formato de gabinete y holgura de fuente en cada cambio.",
          )}
          {renderSection(
            "setup",
            "Setup y periféricos opcionales",
            "Agrega monitor, audio o periféricos para llevar la estación completa en un solo paso.",
          )}
        </div>

        <aside
          aria-labelledby="builder-summary-heading"
          className="min-w-0 space-y-5 lg:sticky lg:top-24"
        >
          <Card className="overflow-hidden rounded-[22px] border border-border bg-card p-0 shadow-(--shadow-subtle-2)">
            <div className="bg-inverse-canvas px-6 py-5 text-inverse-ink">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="font-mono text-[11px] tracking-[0.14em] text-signal-orange uppercase">
                  Validación en Go
                </span>
                {selectedCount === 0 ? (
                  <span className="rounded-full border border-white/20 px-2.5 py-0.5 font-mono text-[11px] text-white/80 uppercase">
                    Sin selección
                  </span>
                ) : !evaluation.compatible ? (
                  <span className="rounded-full bg-destructive px-2.5 py-0.5 font-mono text-[11px] font-semibold text-white uppercase">
                    Incompatible
                  </span>
                ) : !evaluation.allInStock ? (
                  <span className="rounded-full bg-signal-orange px-2.5 py-0.5 font-mono text-[11px] font-semibold text-white uppercase">
                    Revisar stock
                  </span>
                ) : (
                  <span className="inline-flex items-center gap-1 rounded-full bg-(--surface-bento-mint) px-2.5 py-0.5 font-mono text-[11px] font-semibold text-(--ink-on-mint) uppercase">
                    <CheckIcon className="h-3 w-3" />
                    Compatible
                  </span>
                )}
              </div>

              <h2
                id="builder-summary-heading"
                className="mt-2 mb-0 text-xl font-semibold tracking-[-0.02em] text-white"
              >
                Resumen del armado
              </h2>
              <p className="mt-1 mb-0 font-mono text-xs text-(--ink-on-dark-muted) tabular-nums">
                {completedCoreCount} de {requiredCoreSlots.length} piezas base · {selectedCount}{" "}
                seleccionadas
              </p>
            </div>

            <div className="space-y-5 p-6">
              <div className="space-y-3 rounded-2xl border border-border bg-secondary/45 p-4">
                <div className="flex items-baseline justify-between gap-2">
                  <span className="font-mono text-[11px] font-semibold tracking-[0.06em] text-muted-foreground uppercase">
                    Energía estimada
                  </span>
                  <span className="font-mono text-sm font-semibold text-foreground tabular-nums">
                    {evaluation.estimatedWatts} W
                  </span>
                </div>

                <progress
                  value={evaluation.estimatedWatts}
                  max={powerDenominator}
                  aria-label="Relación de consumo estimado frente a la fuente"
                  className="sr-only"
                />
                <div
                  aria-hidden="true"
                  className="relative h-2.5 w-full overflow-hidden rounded-full bg-border"
                >
                  {evaluation.recommendedPsuWatts > 0 && (
                    <div
                      className="absolute inset-y-0 left-0 bg-foreground/20"
                      style={{ width: `${recPct}%` }}
                    />
                  )}
                  <div
                    className={
                      evaluation.issues.some((i) => i.code === "PSU_UNDERPOWERED")
                        ? "relative h-full rounded-full bg-destructive transition-all"
                        : "relative h-full rounded-full bg-foreground transition-all"
                    }
                    style={{ width: `${estPct}%` }}
                  />
                </div>

                <div className="grid grid-cols-2 gap-3 pt-1 font-mono text-xs tabular-nums">
                  <div>
                    <p className="m-0 text-[11px] text-muted-foreground uppercase">
                      PSU recomendada
                    </p>
                    <p className="mt-0.5 mb-0 font-semibold text-foreground">
                      {evaluation.recommendedPsuWatts > 0
                        ? `${evaluation.recommendedPsuWatts} W`
                        : "—"}
                    </p>
                  </div>
                  <div className="text-right">
                    <p className="m-0 text-[11px] text-muted-foreground uppercase">PSU elegida</p>
                    <p className="mt-0.5 mb-0 font-semibold text-foreground">
                      {evaluation.selectedPsuWatts > 0
                        ? `${evaluation.selectedPsuWatts} W`
                        : "Sin elegir"}
                    </p>
                  </div>
                </div>
              </div>

              {evaluation.issues.length > 0 && (
                <div className="space-y-3" aria-live="polite">
                  {evaluation.issues.map((issue) => (
                    <Alert
                      key={`${issue.code}-${issue.slots.join("-")}`}
                      variant={issue.severity === "error" ? "destructive" : "default"}
                      className="rounded-2xl"
                    >
                      <AlertHeading className="font-mono text-xs uppercase">
                        {issueBadgeLabel(issue)}
                      </AlertHeading>
                      <AlertDescription className="space-y-2.5 text-xs leading-relaxed">
                        <p className="m-0">{issue.message}</p>
                        {issue.alternatives.length > 0 && (
                          <div className="flex flex-wrap gap-2 pt-1">
                            {issue.alternatives.map((alt) => (
                              <Button
                                key={alt.sku}
                                type="button"
                                variant="outline"
                                size="sm"
                                disabled={isPending}
                                onClick={() => swapAlternative(alt, issue.slots[0])}
                                className="h-auto rounded-full bg-background px-3 py-1.5 text-left text-[11px] font-medium text-foreground"
                              >
                                Cambiar a {alt.name} ({money(alt.priceCents)})
                              </Button>
                            ))}
                          </div>
                        )}
                      </AlertDescription>
                    </Alert>
                  ))}
                </div>
              )}

              {selectedEntries.length > 0 ? (
                <ul className="m-0 divide-y divide-border p-0 list-none">
                  {selectedEntries.map(({ meta, product }) => (
                    <li
                      key={meta.slot}
                      className="flex items-baseline justify-between gap-3 py-2.5 text-sm"
                    >
                      <div className="min-w-0">
                        <p className="m-0 font-mono text-[11px] text-muted-foreground uppercase">
                          {meta.label}
                        </p>
                        <p className="m-0 truncate font-medium text-foreground">{product.name}</p>
                      </div>
                      <span className="shrink-0 font-mono text-sm font-semibold text-foreground tabular-nums">
                        {money(product.priceCents)}
                      </span>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="m-0 rounded-2xl border border-dashed border-border px-4 py-5 text-center text-sm text-muted-foreground">
                  Elige una plantilla arriba o selecciona tus componentes para ver la validación en
                  tiempo real.
                </p>
              )}

              <div className="flex items-baseline justify-between border-t border-border pt-4">
                <span className="font-mono text-xs font-semibold tracking-[0.06em] text-muted-foreground uppercase">
                  Total estimado (USD)
                </span>
                <span
                  data-testid="builder-total"
                  className="font-mono text-2xl font-semibold tracking-[-0.02em] text-foreground tabular-nums"
                >
                  {money(evaluation.totalCents)}
                </span>
              </div>

              {actionState.message && (
                <Alert variant={actionState.ok ? "default" : "destructive"} className="rounded-2xl">
                  <AlertDescription className="text-xs">{actionState.message}</AlertDescription>
                </Alert>
              )}

              <form action={formAction} className="space-y-2.5">
                <input type="hidden" name="next" value={currentHref} />
                <input type="hidden" name="slots" value={JSON.stringify(selectedSlots)} />
                <Button
                  type="submit"
                  variant="pill"
                  size="lg"
                  disabled={!canAddToCart || submitting}
                  className="w-full rounded-full font-mono text-xs tracking-[0.08em] uppercase"
                >
                  {submitting ? "Agregando armado..." : "Agregar armado al carrito"}
                </Button>
                {!canAddToCart && selectedCount > 0 && (
                  <p className="m-0 text-center text-xs text-muted-foreground">
                    {!evaluation.compatible
                      ? "Corrige las incompatibilidades técnicas para agregar el armado al carrito."
                      : "Reemplaza o quita los componentes sin stock antes de agregar al carrito."}
                  </p>
                )}
              </form>

              {compareSkus.length >= 2 && (
                <Link
                  href={`/compare?skus=${encodeURIComponent(compareSkus.join(","))}`}
                  className="inline-flex w-full items-center justify-center gap-2 rounded-full border border-border px-4 py-2.5 font-mono text-[11px] font-semibold tracking-[0.06em] text-foreground no-underline uppercase transition-colors hover:bg-secondary"
                >
                  <span>Comparar piezas ({compareSkus.length})</span>
                  <ArrowRightIcon className="h-3.5 w-3.5" />
                </Link>
              )}
            </div>
          </Card>
        </aside>
      </div>
    </div>
  );
}
