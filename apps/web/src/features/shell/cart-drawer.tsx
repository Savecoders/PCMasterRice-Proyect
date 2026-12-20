"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Button } from "@usalyt/ui/button";
import { Separator } from "@usalyt/ui/separator";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@usalyt/ui/sheet";
import { money, type Cart } from "../../lib/contracts";
import { CartIcon } from "./icons";

type CartPayload = {
  authenticated: boolean;
  cart: Cart | null;
};

export function CartDrawer() {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [updatingSku, setUpdatingSku] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState("");
  const [data, setData] = useState<CartPayload | null>(null);

  const loadCart = async () => {
    setLoading(true);
    setErrorMsg("");
    try {
      const res = await fetch("/api/storefront/cart", { cache: "no-store" });
      if (!res.ok) {
        setErrorMsg("No pudimos consultar tu carrito en Go.");
        return;
      }
      const payload = (await res.json()) as CartPayload;
      setData(payload);
    } catch {
      setErrorMsg("No pudimos conectar con la tienda.");
    } finally {
      setLoading(false);
    }
  };

  const handleOpenChange = (nextOpen: boolean) => {
    setOpen(nextOpen);
    if (nextOpen) {
      void loadCart();
    }
  };

  const setQuantity = async (sku: string, quantity: number) => {
    setUpdatingSku(sku);
    setErrorMsg("");
    try {
      const res = await fetch("/api/storefront/cart", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ sku, quantity }),
        cache: "no-store",
      });
      if (!res.ok) {
        setErrorMsg("No pudimos actualizar la cantidad. Revisa el stock disponible.");
        return;
      }
      const payload = (await res.json()) as CartPayload;
      setData(payload);
      router.refresh();
    } catch {
      setErrorMsg("No pudimos conectar con la tienda.");
    } finally {
      setUpdatingSku(null);
    }
  };

  return (
    <>
      <button
        type="button"
        onClick={() => handleOpenChange(true)}
        aria-label="Abrir carrito rápido"
        title="Carrito rápido"
        className="bento-cta inline-flex h-[38px] w-[38px] cursor-pointer items-center justify-center rounded-full border-0 bg-(--surface-bento-charcoal) text-(--surface-paper) hover:bg-foreground"
      >
        <CartIcon className="h-[17px] w-[17px]" />
      </button>

      <Sheet open={open} onOpenChange={handleOpenChange}>
        <SheetContent
          side="right"
          closeLabel="Cerrar carrito rápido"
          className="flex w-full max-w-md flex-col p-6"
        >
          <SheetHeader className="space-y-1 text-left">
            <SheetTitle className="text-xl font-semibold tracking-[-0.025em]">
              Tu carrito
            </SheetTitle>
            <SheetDescription className="text-xs text-muted-foreground">
              Precios y cantidades verificados en tiempo real por Go.
            </SheetDescription>
          </SheetHeader>

          <Separator className="my-4" />

          <div className="flex-1 overflow-y-auto">
            {errorMsg && (
              <p
                role="alert"
                className="mb-3 rounded-xl border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive"
              >
                {errorMsg}
              </p>
            )}
            {loading && !data ? (
              <p className="m-0 py-8 text-center text-sm text-muted-foreground">
                Cargando carrito...
              </p>
            ) : !data ? null : !data.authenticated ? (
              <div className="space-y-4 py-8 text-center">
                <p className="m-0 text-sm text-muted-foreground">
                  Inicia sesión para consultar y guardar tu carrito en la nube.
                </p>
                <Link
                  href="/sign-in?next=/cart"
                  prefetch={false}
                  onClick={() => setOpen(false)}
                  className="inline-flex h-10 items-center justify-center rounded-full bg-foreground px-5 font-mono text-xs font-semibold text-background no-underline uppercase"
                >
                  Iniciar sesión
                </Link>
              </div>
            ) : !data.cart || data.cart.items.length === 0 ? (
              <div className="space-y-4 py-8 text-center">
                <p className="m-0 text-sm text-muted-foreground">
                  Tu carrito está vacío por ahora.
                </p>
                <Link
                  href="/#catalogo"
                  onClick={() => setOpen(false)}
                  className="inline-flex h-10 items-center justify-center rounded-full border border-border px-5 font-mono text-xs font-semibold text-foreground no-underline uppercase"
                >
                  Explorar catálogo
                </Link>
              </div>
            ) : (
              <ul className="m-0 list-none divide-y divide-border p-0">
                {data.cart.items.map((item) => {
                  const busy = updatingSku === item.sku;
                  return (
                    <li key={item.sku} className="space-y-2 py-3.5 first:pt-0">
                      <div className="flex items-start justify-between gap-3">
                        <div className="min-w-0">
                          <p className="m-0 font-mono text-[11px] text-muted-foreground uppercase">
                            {item.sku}
                          </p>
                          <Link
                            href={`/products/${encodeURIComponent(item.sku)}`}
                            onClick={() => setOpen(false)}
                            className="block truncate text-sm font-semibold text-foreground no-underline hover:text-primary"
                          >
                            {item.name}
                          </Link>
                        </div>
                        <span className="shrink-0 font-mono text-sm font-semibold text-foreground tabular-nums">
                          {money(item.unitPriceCents * item.quantity)}
                        </span>
                      </div>

                      <div className="flex items-center justify-between gap-2">
                        <div className="inline-flex items-center gap-1.5">
                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={busy}
                            aria-label={`Disminuir cantidad de ${item.name}`}
                            onClick={() =>
                              void setQuantity(item.sku, item.quantity - 1)
                            }
                            className="h-7 w-7 rounded-full p-0 font-mono"
                          >
                            −
                          </Button>
                          <span className="min-w-6 text-center font-mono text-xs font-semibold tabular-nums">
                            {item.quantity}
                          </span>
                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={busy || item.quantity >= 10}
                            aria-label={`Aumentar cantidad de ${item.name}`}
                            onClick={() =>
                              void setQuantity(item.sku, item.quantity + 1)
                            }
                            className="h-7 w-7 rounded-full p-0 font-mono"
                          >
                            +
                          </Button>
                        </div>

                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          disabled={busy}
                          aria-label={`Quitar ${item.name} del carrito`}
                          onClick={() => void setQuantity(item.sku, 0)}
                          className="h-7 rounded-full px-2.5 font-mono text-[11px] text-muted-foreground uppercase hover:text-destructive"
                        >
                          Quitar
                        </Button>
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          {data?.authenticated && data.cart && data.cart.items.length > 0 && (
            <SheetFooter className="mt-4 flex-col gap-3 border-t border-border pt-4 sm:flex-col">
              <div className="flex w-full items-baseline justify-between">
                <span className="font-mono text-xs text-muted-foreground uppercase">
                  Subtotal (USD)
                </span>
                <strong className="font-mono text-xl font-semibold text-foreground tabular-nums">
                  {money(data.cart.totalCents)}
                </strong>
              </div>
              <div className="grid w-full grid-cols-2 gap-2.5">
                <Link
                  href="/cart"
                  prefetch={false}
                  onClick={() => setOpen(false)}
                  className="inline-flex h-10 items-center justify-center rounded-full border border-border font-mono text-xs font-semibold text-foreground no-underline uppercase hover:bg-secondary"
                >
                  Ver carrito
                </Link>
                <Link
                  href="/checkout"
                  prefetch={false}
                  onClick={() => setOpen(false)}
                  className="inline-flex h-10 items-center justify-center rounded-full bg-foreground font-mono text-xs font-semibold text-background no-underline uppercase hover:bg-foreground/90"
                >
                  Finalizar
                </Link>
              </div>
            </SheetFooter>
          )}
        </SheetContent>
      </Sheet>
    </>
  );
}
