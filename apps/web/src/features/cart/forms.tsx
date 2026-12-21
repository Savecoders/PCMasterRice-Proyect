"use client";

import { useActionState, useId, useState } from "react";
import { Button } from "@usalyt/ui/button";
import { Input } from "@usalyt/ui/input";
import { updateCart, createOrder } from "./actions";
import type { Cart } from "../../lib/contracts";

const initial = { ok: false, message: "" };

export function CartForm({
  sku,
  productName,
  quantity = 1,
  add = false,
}: {
  sku: string;
  productName?: string;
  quantity?: number;
  add?: boolean;
}) {
  const [state, action, pending] = useActionState(updateCart, initial);
  const [removeState, removeAction, removing] = useActionState(updateCart, initial);
  const [draft, setDraft] = useState({ base: quantity, value: quantity });
  const qty = draft.base === quantity ? draft.value : quantity;
  const setQty = (next: number) => setDraft({ base: quantity, value: next });
  const qtyId = useId();
  const labelTarget = productName ?? sku;

  const busy = pending || removing;
  const feedback = removeState.message ? removeState : state;

  return (
    <div className="flex flex-wrap items-end gap-3">
      <form action={action} className="flex flex-wrap items-end gap-3">
        <input type="hidden" name="sku" value={sku} />
        {add && (
          <input
            type="hidden"
            name="next"
            value={`/products/${encodeURIComponent(sku)}`}
          />
        )}
        <div className="flex flex-col gap-1.5">
          <label
            htmlFor={qtyId}
            className="text-xs font-medium text-muted-foreground"
          >
            Cantidad
          </label>
          <div className="inline-flex items-center gap-1.5">
            {!add && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={busy || qty <= 1}
                aria-label={`Reducir cantidad de ${labelTarget}`}
                onClick={() => setQty(Math.max(1, qty - 1))}
                className="h-9 w-9 rounded-full p-0 font-mono text-base"
              >
                −
              </Button>
            )}
            <Input
              id={qtyId}
              name="quantity"
              type="number"
              inputSize="md"
              min={add ? 1 : 0}
              max="10"
              step="1"
              value={qty}
              onChange={(event) => {
                const parsed = Number.parseInt(event.target.value, 10);
                if (Number.isNaN(parsed)) {
                  setQty(add ? 1 : 0);
                } else {
                  setQty(Math.min(10, Math.max(add ? 1 : 0, parsed)));
                }
              }}
              required
              className="w-20 bg-background text-center font-mono tabular-nums"
            />
            {!add && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={busy || qty >= 10}
                aria-label={`Aumentar cantidad de ${labelTarget}`}
                onClick={() => setQty(Math.min(10, qty + 1))}
                className="h-9 w-9 rounded-full p-0 font-mono text-base"
              >
                +
              </Button>
            )}
          </div>
        </div>

        <Button
          type="submit"
          variant={add ? "pill" : "outline"}
          size={add ? "lg" : "md"}
          disabled={busy}
          className={add ? "px-6" : "rounded-full px-4"}
        >
          {pending
            ? "Guardando…"
            : add
              ? "Agregar al carrito"
              : "Actualizar carrito"}
        </Button>
      </form>

      {!add && (
        <form action={removeAction}>
          <input type="hidden" name="sku" value={sku} />
          <input type="hidden" name="quantity" value="0" />
          <Button
            type="submit"
            variant="ghost"
            size="md"
            disabled={busy}
            aria-label={`Quitar ${labelTarget} del carrito`}
            className="rounded-full px-3.5 text-coral-red-foreground hover:bg-coral-red/10"
          >
            {removing ? "Quitando…" : "Quitar"}
          </Button>
        </form>
      )}

      <output
        className={
          feedback.ok
            ? "basis-full text-sm font-medium text-pulse-green-foreground"
            : "basis-full text-sm font-medium text-coral-red-foreground"
        }
      >
        {feedback.message}
      </output>
    </div>
  );
}

export function CheckoutForm({
  cart,
  liveCheckout = false,
}: {
  cart: Cart;
  liveCheckout?: boolean;
}) {
  const [state, action, pending] = useActionState(createOrder, initial);
  const billingId = useId();

  return (
    <form action={action} className="space-y-3">
      <input type="hidden" name="revision" value={cart.revision} />
      <input type="hidden" name="expectedTotalCents" value={cart.totalCents} />
      <div className="space-y-1.5">
        <label
          htmlFor={billingId}
          className="block text-xs font-medium text-muted-foreground"
        >
          Comprobante SRI (Ecuador)
        </label>
        <select
          id={billingId}
          name="billingDocType"
          defaultValue="CONSUMIDOR_FINAL"
          className="h-10 w-full rounded-full border border-input bg-background px-4 text-sm text-foreground"
        >
          <option value="CONSUMIDOR_FINAL">Consumidor final</option>
          <option value="CEDULA">Factura con Cédula</option>
          <option value="RUC">Factura con RUC (Pymes)</option>
        </select>
      </div>
      <Button
        type="submit"
        variant="pill"
        size="lg"
        className="w-full"
        disabled={pending || cart.items.length === 0}
      >
        {pending
          ? "Creando…"
          : liveCheckout
            ? "Continuar al pago"
            : "Crear pedido de prueba"}
      </Button>
      <output className="block text-sm font-medium text-coral-red-foreground">
        {state.message}
      </output>
    </form>
  );
}
