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
  wishlistListSchema,
  type Wishlist,
} from "../../lib/contracts";
import { productVisual } from "../../features/catalog/media";
import { AlertHeading } from "../../features/shell/alert-heading";
import { ButtonLink } from "../../features/shell/button-link";
import {
  CreateWishlistForm,
  RemoveWishlistItemButton,
  WishlistCardActions,
} from "../../features/wishlists/components";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Mis listas guardadas",
  description:
    "Organiza tus setups de PC, audio y periféricos en listas persistentes verificadas en Go.",
};

export default async function WishlistsPage() {
  const subject = await requireSubject("/wishlists");

  let lists: Wishlist[] = [];
  let loadError = "";
  try {
    const res = await api("/v1/wishlists", wishlistListSchema, { subject });
    lists = res.items;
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
            Mis listas guardadas
          </h1>
          <p className="m-0 max-w-[58ch] text-sm leading-relaxed text-muted-foreground">
            Agrupa componentes y periféricos por proyecto y lleva todas las
            piezas disponibles al carrito en un solo paso.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <ButtonLink
            href="/waitlist"
            prefetch={false}
            variant="outline"
            size="sm"
            className="rounded-full font-mono text-xs uppercase"
          >
            Lista de espera
          </ButtonLink>
          <ButtonLink
            href="/orders"
            prefetch={false}
            variant="outline"
            size="sm"
            className="rounded-full font-mono text-xs uppercase"
          >
            Mis pedidos
          </ButtonLink>
        </div>
      </div>

      <CreateWishlistForm />

      {loadError ? (
        <Alert variant="destructive" role="alert">
          <AlertHeading>No pudimos cargar tus listas</AlertHeading>
          <AlertDescription>{loadError}</AlertDescription>
        </Alert>
      ) : lists.length === 0 ? (
        <Card
          variant="subtle"
          className="rounded-[22px] border border-border bg-secondary/45 p-8 text-center sm:p-10"
        >
          <div className="mx-auto max-w-md space-y-4">
            <h2 className="m-0 text-xl font-semibold tracking-[-0.02em] text-foreground">
              Aún no creaste ninguna lista
            </h2>
            <p className="m-0 text-sm leading-relaxed text-muted-foreground">
              Crea una lista arriba o guarda cualquier componente directamente
              desde su ficha de producto.
            </p>
            <ButtonLink
              href="/#catalogo"
              variant="pill"
              size="md"
              className="rounded-full font-mono text-xs uppercase"
            >
              Explorar catálogo
            </ButtonLink>
          </div>
        </Card>
      ) : (
        <div className="space-y-6">
          {lists.map((wl) => (
            <Card
              key={wl.id}
              className="space-y-5 rounded-[22px] border border-border bg-card p-6 shadow-(--shadow-subtle-2)"
            >
              <div className="flex flex-col gap-4 border-b border-border pb-4 sm:flex-row sm:items-center sm:justify-between">
                <div className="space-y-1">
                  <h2 className="m-0 text-2xl font-semibold tracking-[-0.025em] text-foreground">
                    {wl.name}
                  </h2>
                  <p className="m-0 font-mono text-xs text-muted-foreground tabular-nums">
                    {wl.items.length}{" "}
                    {wl.items.length === 1 ? "producto" : "productos"} · Total
                    estimado:{" "}
                    <strong className="text-foreground">
                      {money(wl.totalCents)}
                    </strong>
                  </p>
                </div>

                <WishlistCardActions
                  wishlistId={wl.id}
                  wishlistName={wl.name}
                  inStockCount={wl.inStockCount}
                />
              </div>

              {wl.items.length === 0 ? (
                <p className="m-0 text-sm text-muted-foreground">
                  Esta lista está vacía. Agrega productos desde cualquier ficha
                  del catálogo.
                </p>
              ) : (
                <ul className="m-0 list-none divide-y divide-border p-0">
                  {wl.items.map((item) => {
                    const visual = productVisual(
                      item.sku,
                      item.category,
                      item.name
                    );
                    return (
                      <li
                        key={item.sku}
                        className="flex flex-col gap-3 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
                      >
                        <div className="flex min-w-0 flex-1 items-center gap-4">
                          <div className="relative h-16 w-20 shrink-0 overflow-hidden rounded-xl border border-border bg-secondary">
                            <Image
                              src={visual.src}
                              alt={item.name}
                              fill
                              sizes="80px"
                              className="object-cover"
                            />
                          </div>
                          <div className="min-w-0 space-y-1">
                            <p className="m-0 font-mono text-[11px] tracking-[0.06em] text-muted-foreground uppercase">
                              {item.brand || "PcMasterPiece"} · {item.sku}
                            </p>
                            <Link
                              href={`/products/${encodeURIComponent(item.sku)}`}
                              className="block truncate text-base font-semibold text-foreground no-underline hover:text-primary"
                            >
                              {item.name}
                            </Link>
                            <div>
                              {item.availableQty > 0 ? (
                                <Badge
                                  variant="pulse-green"
                                  className="font-mono text-[11px] tabular-nums"
                                >
                                  {item.availableQty} disponibles
                                </Badge>
                              ) : (
                                <Badge
                                  variant="signal-teal"
                                  className="font-mono text-[11px]"
                                >
                                  Sin stock
                                </Badge>
                              )}
                            </div>
                          </div>
                        </div>

                        <div className="flex items-center justify-between gap-3 sm:shrink-0">
                          <span className="font-mono text-base font-semibold text-foreground tabular-nums">
                            {money(item.priceCents)}
                          </span>
                          <RemoveWishlistItemButton
                            wishlistId={wl.id}
                            sku={item.sku}
                            productName={item.name}
                          />
                        </div>
                      </li>
                    );
                  })}
                </ul>
              )}
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
