"use client";

import { useActionState } from "react";
import Image from "next/image";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { Label } from "@usalyt/ui/label";
import {
  money,
  type Bundle,
  type Wishlist,
} from "../../lib/contracts";
import { productVisual } from "../catalog/media";
import {
  addBundleToCart,
  addWishlistToCart,
  createWishlist,
  deleteWishlist,
  removeWishlistItem,
  saveSkuToWishlist,
  type WishlistActionResult,
} from "./actions";

const initial: WishlistActionResult = { ok: false, message: "" };

export function CreateWishlistForm() {
  const [state, action, pending] = useActionState(createWishlist, initial);
  return (
    <form
      action={action}
      className="flex flex-col gap-3 rounded-[20px] border border-border bg-secondary/45 p-5 sm:flex-row sm:items-end"
    >
      <div className="flex-1 space-y-1.5">
        <Label
          htmlFor="new-wishlist-name"
          className="font-mono text-[11px] tracking-[0.08em] text-muted-foreground uppercase"
        >
          Nueva lista guardada
        </Label>
        <Input
          id="new-wishlist-name"
          name="name"
          maxLength={60}
          placeholder="Ej. Setup oficina, Upgrade 1440p..."
          required
          className="h-10 rounded-full bg-card px-4"
        />
      </div>
      <Button
        type="submit"
        variant="pill"
        size="md"
        disabled={pending}
        className="rounded-full font-mono text-xs tracking-[0.06em] uppercase"
      >
        {pending ? "Creando..." : "Crear lista"}
      </Button>
      {state.message && (
        <output aria-live="polite" className="w-full sm:w-auto">
          <span
            className={
              state.ok
                ? "text-xs font-medium text-foreground"
                : "text-xs font-medium text-destructive"
            }
          >
            {state.message}
          </span>
        </output>
      )}
    </form>
  );
}

export function WishlistCardActions({
  wishlistId,
  wishlistName,
  inStockCount,
}: {
  wishlistId: string;
  wishlistName: string;
  inStockCount: number;
}) {
  const [cartState, cartAction, adding] = useActionState(
    addWishlistToCart,
    initial
  );
  const [delState, delAction, deleting] = useActionState(
    deleteWishlist,
    initial
  );

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <form action={cartAction}>
          <input type="hidden" name="wishlistId" value={wishlistId} />
          <Button
            type="submit"
            variant="pill"
            size="sm"
            disabled={inStockCount === 0 || adding}
            aria-label={`Agregar disponibles al carrito (${inStockCount}) desde ${wishlistName}`}
            className="rounded-full font-mono text-[11px] uppercase"
          >
            {adding
              ? "Agregando..."
              : `Agregar disponibles al carrito (${inStockCount})`}
          </Button>
        </form>
        <form action={delAction}>
          <input type="hidden" name="wishlistId" value={wishlistId} />
          <Button
            type="submit"
            variant="ghost"
            size="sm"
            disabled={deleting}
            aria-label={`Eliminar lista ${wishlistName}`}
            className="rounded-full font-mono text-[11px] text-muted-foreground uppercase hover:text-destructive"
          >
            {deleting ? "Eliminando..." : "Eliminar lista"}
          </Button>
        </form>
      </div>
      {(cartState.message || delState.message) && (
        <p role="alert" className="m-0 text-xs text-destructive">
          {cartState.message || delState.message}
        </p>
      )}
    </div>
  );
}

export function RemoveWishlistItemButton({
  wishlistId,
  sku,
  productName,
}: {
  wishlistId: string;
  sku: string;
  productName: string;
}) {
  const [state, action, pending] = useActionState(removeWishlistItem, initial);
  return (
    <form action={action} className="inline-flex items-center gap-2">
      <input type="hidden" name="wishlistId" value={wishlistId} />
      <input type="hidden" name="sku" value={sku} />
      <Button
        type="submit"
        variant="outline"
        size="sm"
        disabled={pending}
        aria-label={`Quitar ${productName}`}
        className="rounded-full font-mono text-[11px] uppercase"
      >
        {pending ? "Quitando..." : "Quitar"}
      </Button>
      {state.message && !state.ok && (
        <span role="alert" className="text-xs text-destructive">
          {state.message}
        </span>
      )}
    </form>
  );
}

export function SaveToWishlistPanel({
  sku,
  wishlists,
  signedIn,
}: {
  sku: string;
  wishlists: Wishlist[];
  signedIn: boolean;
}) {
  const [state, action, pending] = useActionState(saveSkuToWishlist, initial);
  const alreadyIn = wishlists.filter((wl) =>
    wl.items.some((item) => item.sku === sku)
  );

  return (
    <Card variant="subtle" className="rounded-[18px] p-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.12em] text-muted-foreground uppercase">
          Guardar en lista
        </p>
        {signedIn && (
          <Link
            href="/wishlists"
            prefetch={false}
            className="text-xs font-medium text-foreground underline underline-offset-4 hover:text-primary"
          >
            Ver mis listas
          </Link>
        )}
      </div>

      {alreadyIn.length > 0 && (
        <div className="mt-2.5 flex flex-wrap gap-1.5">
          {alreadyIn.map((wl) => (
            <Badge key={wl.id} variant="pulse-green" className="font-mono text-[11px]">
              En «{wl.name}»
            </Badge>
          ))}
        </div>
      )}

      <form action={action} className="mt-3 space-y-3">
        <input type="hidden" name="sku" value={sku} />

        {signedIn && wishlists.length > 0 ? (
          <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-[1fr_auto]">
            <select
              name="wishlistId"
              aria-label="Elegir lista guardada"
              defaultValue={wishlists[0].id}
              className="h-10 w-full rounded-full border border-input bg-background px-4 text-sm text-foreground"
            >
              {wishlists.map((wl) => (
                <option key={wl.id} value={wl.id}>
                  {wl.name} ({wl.items.length})
                </option>
              ))}
            </select>
            <Button
              type="submit"
              variant="outline"
              size="md"
              disabled={pending}
              className="rounded-full font-mono text-xs uppercase"
            >
              {pending ? "Guardando..." : "Guardar en lista"}
            </Button>
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-[1fr_auto]">
            <Input
              name="newName"
              maxLength={60}
              aria-label="Nombre de tu lista"
              placeholder={
                signedIn
                  ? "Nombre de nueva lista (ej. Setup gaming)"
                  : "Inicia sesión para crear tu lista"
              }
              defaultValue={signedIn ? "" : "Mi lista"}
              className="h-10 rounded-full bg-card px-4"
            />
            <Button
              type="submit"
              variant="outline"
              size="md"
              disabled={pending}
              className="rounded-full font-mono text-xs uppercase"
            >
              {pending ? "Guardando..." : "Guardar en lista"}
            </Button>
          </div>
        )}

        {!signedIn && (
          <p className="m-0 text-xs text-muted-foreground">
            Te pediremos iniciar sesión y volverás a esta ficha.
          </p>
        )}

        {state.message && (
          <output aria-live="polite" className="block">
            <Alert
              variant={state.ok ? "default" : "destructive"}
              className="rounded-xl py-2"
            >
              <AlertDescription className="text-xs">
                {state.message}
              </AlertDescription>
            </Alert>
          </output>
        )}
      </form>
    </Card>
  );
}

function BundleCard({
  bundle,
  nextPath,
}: {
  bundle: Bundle;
  nextPath: string;
}) {
  const [state, action, pending] = useActionState(addBundleToCart, initial);

  return (
    <Card className="flex flex-col justify-between gap-4 rounded-[20px] border border-border bg-card p-5 shadow-(--shadow-subtle-2)">
      <div className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="font-mono text-[11px] font-semibold tracking-[0.08em] text-muted-foreground uppercase">
            {bundle.code}
          </span>
          <Badge variant="pulse-green" className="font-mono text-[11px] tabular-nums">
            -{bundle.discountPct}% combo en Go
          </Badge>
        </div>

        <div className="space-y-1">
          <h3 className="m-0 text-lg leading-snug font-semibold tracking-[-0.02em] text-foreground">
            {bundle.title}
          </h3>
          <p className="m-0 text-xs leading-relaxed text-muted-foreground">
            {bundle.subtitle}
          </p>
        </div>

        <ul className="m-0 space-y-2 p-0 list-none">
          {bundle.items.map((item) => {
            const visual = productVisual(item.sku, item.category, item.name);
            return (
              <li
                key={item.sku}
                className="flex items-center gap-3 rounded-xl border border-border/70 bg-secondary/40 p-2.5"
              >
                <div className="relative h-11 w-14 shrink-0 overflow-hidden rounded-lg border border-border bg-secondary">
                  <Image
                    src={visual.src}
                    alt={item.name}
                    fill
                    sizes="56px"
                    className="object-cover"
                  />
                </div>
                <div className="min-w-0 flex-1">
                  <Link
                    href={`/products/${encodeURIComponent(item.sku)}`}
                    className="flex min-h-7 items-center truncate text-xs font-semibold text-foreground no-underline hover:text-primary"
                  >
                    <span className="truncate">{item.name}</span>
                  </Link>
                  <p className="m-0 font-mono text-[11px] text-muted-foreground tabular-nums">
                    {money(item.priceCents)}
                  </p>
                </div>
              </li>
            );
          })}
        </ul>
      </div>

      <div className="space-y-3 border-t border-border pt-4">
        <div className="flex items-baseline justify-between gap-2">
          <div>
            <p className="m-0 font-mono text-[11px] text-muted-foreground line-through tabular-nums">
              Regular: {money(bundle.regularTotalCents)}
            </p>
            <p className="m-0 font-mono text-xl font-semibold text-foreground tabular-nums">
              {money(bundle.bundleTotalCents)}
            </p>
          </div>
          <span className="font-mono text-[11px] font-medium text-muted-foreground tabular-nums">
            Ahorro ref.: {money(bundle.discountCents)}
          </span>
        </div>

        <p className="m-0 text-[11px] leading-snug text-muted-foreground">
          Precio calculado en Go. El carrito agrega los {bundle.items.length} SKUs
          verificados; el descuento promocional se liquida en Fase 4.
        </p>

        <form action={action}>
          <input type="hidden" name="code" value={bundle.code} />
          <input type="hidden" name="next" value={nextPath} />
          <Button
            type="submit"
            variant="pill"
            size="sm"
            disabled={!bundle.allInStock || pending}
            aria-label={`Agregar combo al carrito: ${bundle.title}`}
            className="w-full rounded-full font-mono text-[11px] uppercase"
          >
            {!bundle.allInStock
              ? "Sin stock completo"
              : pending
                ? "Agregando combo..."
                : "Agregar combo al carrito"}
          </Button>
        </form>

        {state.message && !state.ok && (
          <p role="alert" className="m-0 text-xs text-destructive">
            {state.message}
          </p>
        )}
      </div>
    </Card>
  );
}

export function BundleShelf({
  bundles,
  heading = "Combinaciones sugeridas",
  nextPath,
}: {
  bundles: Bundle[];
  heading?: string;
  nextPath: string;
}) {
  if (bundles.length === 0) return null;

  return (
    <section aria-labelledby="bundles-heading" className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-2">
        <div className="space-y-1">
          <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.12em] text-muted-foreground uppercase">
            Precio calculado en Go
          </p>
          <h2
            id="bundles-heading"
            className="m-0 text-xl font-semibold tracking-[-0.025em] text-foreground sm:text-2xl"
          >
            {heading}
          </h2>
        </div>
      </div>

      <div
        className={
          bundles.length === 1
            ? "grid grid-cols-1 gap-4 lg:max-w-[520px]"
            : "grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3"
        }
      >
        {bundles.map((bundle) => (
          <BundleCard key={bundle.code} bundle={bundle} nextPath={nextPath} />
        ))}
      </div>
    </section>
  );
}
