"use client";

import { useActionState, useId } from "react";
import { Button } from "@usalyt/ui/button";
import { Input } from "@usalyt/ui/input";
import { updateCart, createOrder } from "./actions";
import type { Cart } from "../../lib/contracts";

const initial = { ok: false, message: "" };

export function CartForm({
  sku,
  quantity = 1,
  add = false,
}: {
  sku: string;
  quantity?: number;
  add?: boolean;
}) {
  const [state, action, pending] = useActionState(updateCart, initial);
  const qtyId = useId();

  return (
    <form action={action} className="flex flex-wrap items-end gap-3">
      <input type="hidden" name="sku" value={sku} />
      {add && <input type="hidden" name="next" value={`/products/${encodeURIComponent(sku)}`} />}
      <div className="flex w-24 flex-col gap-1.5">
        <label
          htmlFor={qtyId}
          className="text-xs font-medium text-muted-foreground"
        >
          Cantidad
        </label>
        <Input
          id={qtyId}
          name="quantity"
          type="number"
          inputSize="md"
          min={add ? 1 : 0}
          max="10"
          step="1"
          defaultValue={quantity}
          required
          className="bg-background font-mono tabular-nums"
        />
      </div>

      <Button
        type="submit"
        variant={add ? "pill" : "outline"}
        size={add ? "lg" : "md"}
        disabled={pending}
        className={add ? "px-6" : "rounded-full px-4"}
      >
        {pending
          ? "Guardando…"
          : add
            ? "Agregar al carrito"
            : "Actualizar carrito"}
      </Button>

      <output
        className={
          state.ok
            ? "basis-full text-sm font-medium text-pulse-green-foreground"
            : "basis-full text-sm font-medium text-coral-red-foreground"
        }
      >
        {state.message}
      </output>

      {!add && (
        <small className="basis-full text-xs text-muted-foreground">
          Usa 0 para eliminar.
        </small>
      )}
    </form>
  );
}

export function CheckoutForm({ cart }: { cart: Cart }) {
  const [state, action, pending] = useActionState(createOrder, initial);

  return (
    <form action={action} className="space-y-3">
      <input type="hidden" name="revision" value={cart.revision} />
      <input type="hidden" name="expectedTotalCents" value={cart.totalCents} />
      <Button
        type="submit"
        variant="pill"
        size="lg"
        className="w-full"
        disabled={pending || cart.items.length === 0}
      >
        {pending ? "Creando…" : "Crear pedido de prueba"}
      </Button>
      <output className="block text-sm font-medium text-coral-red-foreground">
        {state.message}
      </output>
    </form>
  );
}
