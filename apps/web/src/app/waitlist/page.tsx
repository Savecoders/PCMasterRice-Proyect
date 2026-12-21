import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Badge } from "@usalyt/ui/badge";
import { Card } from "@usalyt/ui/card";
import { api, errorMessage } from "../../lib/api";
import { requireSubject } from "../../lib/auth";
import {
  money,
  waitlistListSchema,
  type WaitlistSubscription,
} from "../../lib/contracts";
import { formatRestockDate } from "../../features/catalog/catalog";
import { productVisual } from "../../features/catalog/media";
import { AlertHeading } from "../../features/shell/alert-heading";
import { ButtonLink } from "../../features/shell/button-link";
import { LeaveWaitlistButton } from "../../features/waitlist/waitlist-panel";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Lista de espera FIFO",
  description:
    "Consulta tu turno FIFO y fecha estimada de reposición para productos sin stock en PcMasterPiece.",
};

export default async function WaitlistPage() {
  const subject = await requireSubject("/waitlist");

  let items: WaitlistSubscription[] = [];
  let loadError = "";
  try {
    const res = await api("/v1/waitlist", waitlistListSchema, { subject });
    items = res.items;
  } catch (error) {
    loadError = errorMessage(error);
  }

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-2">
          <p className="m-0 font-mono text-xs tracking-[0.12em] text-muted-foreground uppercase">
            Tu cuenta
          </p>
          <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground sm:text-4xl">
            Lista de espera FIFO
          </h1>
          <p className="m-0 max-w-[58ch] text-sm leading-relaxed text-muted-foreground">
            Cada suscripción reserva tu orden de llegada en Go para recibir
            prioridad cuando vuelva el stock del producto.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <ButtonLink
            href="/orders"
            prefetch={false}
            variant="outline"
            size="sm"
            className="rounded-full font-mono text-xs uppercase"
          >
            Mis pedidos
          </ButtonLink>
          <ButtonLink
            href="/#catalogo"
            variant="outline"
            size="sm"
            className="rounded-full font-mono text-xs uppercase"
          >
            Explorar catálogo
          </ButtonLink>
        </div>
      </div>

      {loadError ? (
        <Alert variant="destructive" role="alert">
          <AlertHeading>No pudimos cargar tu lista de espera</AlertHeading>
          <AlertDescription>{loadError}</AlertDescription>
        </Alert>
      ) : items.length === 0 ? (
        <Card
          variant="subtle"
          className="rounded-[22px] border border-border bg-secondary/45 p-8 text-center sm:p-10"
        >
          <div className="mx-auto max-w-md space-y-4">
            <h2 className="m-0 text-xl font-semibold tracking-[-0.02em] text-foreground">
              No tienes avisos activos por ahora
            </h2>
            <p className="m-0 text-sm leading-relaxed text-muted-foreground">
              Cuando un componente o periférico esté sin stock, usa el botón
              «Avísame cuando vuelva» en su ficha para asegurar tu turno FIFO.
            </p>
            <div className="pt-1">
              <ButtonLink
                href="/#catalogo"
                variant="pill"
                size="md"
                className="rounded-full font-mono text-xs uppercase"
              >
                Ir al catálogo
              </ButtonLink>
            </div>
          </div>
        </Card>
      ) : (
        <ul className="m-0 grid list-none grid-cols-1 gap-4 p-0">
          {items.map((item) => {
            const visual = productVisual(
              item.sku,
              item.category,
              item.productName
            );
            return (
              <li key={item.sku}>
                <Card className="rounded-[20px] border border-border bg-card p-5 shadow-(--shadow-subtle-2)">
                  <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div className="flex min-w-0 flex-1 items-start gap-4">
                      <div className="relative h-20 w-24 shrink-0 overflow-hidden rounded-xl border border-border bg-secondary">
                        <Image
                          src={visual.src}
                          alt={item.productName}
                          fill
                          sizes="96px"
                          className="object-cover"
                        />
                      </div>

                      <div className="min-w-0 flex-1 space-y-1.5">
                        <p className="m-0 font-mono text-[11px] tracking-[0.06em] text-muted-foreground uppercase">
                          {item.brand || "PcMasterPiece"} · {item.category} ·{" "}
                          {item.sku}
                        </p>
                        <h2 className="m-0 text-lg leading-snug font-semibold tracking-[-0.02em] text-foreground">
                          <Link
                            href={`/products/${encodeURIComponent(item.sku)}`}
                            className="text-foreground no-underline hover:text-primary"
                          >
                            {item.productName}
                          </Link>
                        </h2>
                        <div className="flex flex-wrap items-center gap-2 pt-0.5">
                          <Badge
                            variant="pulse-green"
                            className="font-mono text-[11px] tabular-nums"
                          >
                            Turno #{item.position} de {item.queueLength}
                          </Badge>
                          {item.restockEta ? (
                            <Badge
                              variant="signal-teal"
                              className="font-mono text-[11px]"
                            >
                              Reposición estimada:{" "}
                              {formatRestockDate(item.restockEta)}
                            </Badge>
                          ) : (
                            <Badge variant="outline" className="font-mono text-[11px]">
                              Sin fecha confirmada
                            </Badge>
                          )}
                        </div>
                      </div>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border/70 pt-3 sm:shrink-0 sm:flex-col sm:items-end sm:border-t-0 sm:pt-0">
                      <p className="m-0 font-mono text-lg font-semibold text-foreground tabular-nums">
                        {money(item.priceCents)}
                      </p>
                      <div className="flex flex-wrap items-center gap-2">
                        <Link
                          href={`/products/${encodeURIComponent(item.sku)}`}
                          aria-label={`Ver ficha de ${item.productName}`}
                          className="inline-flex h-8 items-center rounded-full px-3 text-xs font-semibold text-foreground underline underline-offset-4 hover:text-primary"
                        >
                          Ver ficha
                        </Link>
                        <LeaveWaitlistButton
                          sku={item.sku}
                          productName={item.productName}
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
    </div>
  );
}
