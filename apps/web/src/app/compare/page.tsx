import type { Metadata } from "next";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Card } from "@usalyt/ui/card";
import { api, errorMessage } from "../../lib/api";
import { compareSchema, maxCompareSkus } from "../../lib/contracts";
import { CompareDiffTable } from "../../features/catalog/compare-client";
import { AlertHeading } from "../../features/shell/alert-heading";
import { ButtonLink } from "../../features/shell/button-link";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Comparar productos",
  description:
    "Compara especificaciones técnicas, precios en USD y stock verificado lado a lado en PcMasterPiece.",
};

const skuPattern = /^[A-Z0-9-]{1,40}$/;

const presets = [
  {
    label: "Tarjetas gráficas (1080p vs 1440p)",
    skus: "GPU-4060,GPU-4070",
    detail: "RTX 4060 vs RTX 4070",
  },
  {
    label: "Audio y headsets inalámbricos",
    skus: "AUD-CLOUD3,AUD-WH720",
    detail: "Cloud III Wireless vs WH-CH720N",
  },
  {
    label: "Periféricos inalámbricos",
    skus: "KEY-K65,MOU-GPX2",
    detail: "K65 Plus 75% vs G Pro X Superlight 2",
  },
] as const;

function parseRequestedSkus(raw: string | string[] | undefined): string[] {
  if (typeof raw !== "string" || !raw.trim()) return [];
  const seen = new Set<string>();
  const valid: string[] = [];
  for (const part of raw.split(",")) {
    const sku = part.trim().toUpperCase();
    if (skuPattern.test(sku) && !seen.has(sku)) {
      seen.add(sku);
      valid.push(sku);
      if (valid.length >= maxCompareSkus) break;
    }
  }
  return valid;
}

export default async function ComparePage({
  searchParams,
}: {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  const query = await searchParams;
  const skus = parseRequestedSkus(query.skus);

  let products = null;
  let loadError = "";

  if (skus.length > 0) {
    try {
      const response = await api(
        `/v1/catalog/compare?skus=${encodeURIComponent(skus.join(","))}`,
        compareSchema
      );
      products = response.items;
    } catch (error) {
      loadError = errorMessage(error);
    }
  }

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-2">
          <Link
            href="/#catalogo"
            className="inline-flex min-h-8 items-center font-mono text-xs text-foreground no-underline hover:text-primary"
          >
            ← Volver al catálogo
          </Link>
          <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground sm:text-4xl">
            Comparador técnico
          </h1>
          <p className="m-0 max-w-[60ch] text-sm leading-relaxed text-muted-foreground">
            Evalúa hasta {maxCompareSkus} productos lado a lado con precios en USD,
            stock real y especificaciones servidas directamente desde Go.
          </p>
        </div>

        <ButtonLink href="/#catalogo" variant="outline" size="md" className="rounded-full px-5">
          Agregar más productos
        </ButtonLink>
      </div>

      {loadError ? (
        <Alert variant="destructive" role="alert">
          <AlertHeading>No pudimos cargar la comparación</AlertHeading>
          <AlertDescription>{loadError}</AlertDescription>
        </Alert>
      ) : !products || products.length === 0 ? (
        <div className="space-y-6">
          <Card variant="subtle" className="rounded-[20px] p-8 text-center">
            <h2 className="m-0 text-xl font-semibold text-foreground">
              Selecciona productos para comparar
            </h2>
            <p className="mx-auto mt-2 mb-6 max-w-lg text-sm text-muted-foreground">
              Usa el botón «Comparar» en las tarjetas del catálogo o en la ficha de
              cualquier componente, headset, periférico o monitor. También puedes abrir
              una comparativa rápida:
            </p>
            <ButtonLink href="/#catalogo" variant="pill" size="md">
              Explorar catálogo
            </ButtonLink>
          </Card>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
            {presets.map((preset) => (
              <Link
                key={preset.skus}
                href={`/compare?skus=${encodeURIComponent(preset.skus)}`}
                className="store-card-hover block rounded-[18px] border border-border bg-card p-5 no-underline"
              >
                <p className="m-0 text-base font-semibold text-foreground">
                  {preset.label}
                </p>
                <p className="mt-1 mb-3 font-mono text-xs text-muted-foreground">
                  {preset.detail}
                </p>
                <span className="font-mono text-xs font-semibold text-primary uppercase">
                  Abrir tabla →
                </span>
              </Link>
            ))}
          </div>
        </div>
      ) : (
        <CompareDiffTable products={products} />
      )}
    </div>
  );
}
