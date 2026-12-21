import type { Metadata } from "next";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { api, CommerceError, errorMessage } from "../../lib/api";
import {
  builderEvaluationSchema,
  builderSlotSchema,
  catalogSchema,
  type BuilderEvaluation,
  type BuilderSlot,
  type Product,
} from "../../lib/contracts";
import { BuilderWorkspace } from "../../features/builder/builder-client";
import { AlertHeading } from "../../features/shell/alert-heading";
import { ButtonLink } from "../../features/shell/button-link";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Armador guiado de PC",
  description:
    "Configura tu equipo por ranura con validación real en Go de socket, DDR, formato de gabinete, consumo eléctrico y stock en USD.",
};

type Search = Record<string, string | string[] | undefined>;

const skuPattern = /^[A-Z0-9-]{1,40}$/;

function parseSelectedSlots(search: Search): Partial<Record<BuilderSlot, string>> {
  const slots: Partial<Record<BuilderSlot, string>> = {};
  for (const [key, value] of Object.entries(search)) {
    const slot = builderSlotSchema.safeParse(key);
    if (!slot.success) continue;
    const raw = typeof value === "string" ? value.trim() : "";
    if (skuPattern.test(raw)) {
      slots[slot.data] = raw;
    }
  }
  return slots;
}

export default async function BuilderPage({
  searchParams,
}: {
  searchParams: Promise<Search>;
}) {
  const search = await searchParams;
  let selectedSlots = parseSelectedSlots(search);

  let products: Product[] = [];
  let evaluation: BuilderEvaluation | null = null;
  let loadError = "";
  let droppedNotice = "";

  try {
    const listing = await api("/v1/catalog?page=1", catalogSchema);
    products = listing.items;

    try {
      evaluation = await api("/v1/builder/evaluate", builderEvaluationSchema, {
        method: "POST",
        body: { slots: selectedSlots },
      });
    } catch (error) {
      if (error instanceof CommerceError && error.code === "not_found") {
        const known = new Set(products.map((p) => p.sku));
        const filtered: Partial<Record<BuilderSlot, string>> = {};
        for (const [slot, sku] of Object.entries(selectedSlots) as Array<[BuilderSlot, string]>) {
          if (known.has(sku)) filtered[slot] = sku;
        }
        selectedSlots = filtered;
        droppedNotice =
          "Omitimos uno o más códigos SKU de la URL que ya no están en el catálogo.";
        evaluation = await api("/v1/builder/evaluate", builderEvaluationSchema, {
          method: "POST",
          body: { slots: selectedSlots },
        });
      } else {
        throw error;
      }
    }
  } catch (error) {
    loadError = errorMessage(error);
  }

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-2">
          <Link
            href="/#catalogo"
            className="inline-flex min-h-8 items-center gap-1.5 font-mono text-xs text-muted-foreground no-underline hover:text-foreground"
          >
            ← Volver al catálogo
          </Link>
          <h1 className="m-0 text-3xl font-semibold tracking-[-0.03em] text-foreground sm:text-4xl">
            Armador guiado de PC
          </h1>
          <p className="m-0 max-w-[60ch] text-sm leading-relaxed text-muted-foreground">
            Selecciona cada componente por ranura. El servidor Go verifica compatibilidad de
            socket, memoria DDR, formato de gabinete, consumo eléctrico y disponibilidad real en USD.
          </p>
        </div>

        <ButtonLink
          href="/compare"
          variant="outline"
          size="sm"
          className="rounded-full font-mono text-xs uppercase"
        >
          Comparador técnico
        </ButtonLink>
      </div>

      {droppedNotice && (
        <Alert className="rounded-2xl">
          <AlertHeading>Selección ajustada</AlertHeading>
          <AlertDescription>{droppedNotice}</AlertDescription>
        </Alert>
      )}

      {loadError || !evaluation ? (
        <Alert variant="destructive" className="rounded-2xl">
          <AlertHeading>No pudimos cargar el armador</AlertHeading>
          <AlertDescription>{loadError || "Inténtalo de nuevo en unos momentos."}</AlertDescription>
        </Alert>
      ) : (
        <BuilderWorkspace
          products={products}
          evaluation={evaluation}
          selectedSlots={selectedSlots}
        />
      )}
    </div>
  );
}
