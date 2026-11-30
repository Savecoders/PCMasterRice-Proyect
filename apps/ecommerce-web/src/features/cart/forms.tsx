'use client';
import { useActionState } from 'react';
import { Button } from '@usalyt/ui/button';
import { updateCart, createOrder } from './actions';
import type { Cart } from '../../lib/contracts';
const initial = { ok: false, message: '' };
export function CartForm({ sku, quantity = 1, add = false }: { sku: string; quantity?: number; add?: boolean }) {
  const [state, action, pending] = useActionState(updateCart, initial);
  return <form action={action} className="action-form"><input type="hidden" name="sku" value={sku} /><label>Cantidad<input name="quantity" type="number" min={add ? 1 : 0} max="10" step="1" defaultValue={quantity} required /></label><Button type="submit" disabled={pending}>{pending ? 'Guardando…' : add ? 'Agregar al carrito' : 'Actualizar carrito'}</Button><output className={state.ok ? 'success' : 'feedback'}>{state.message}</output>{!add && <small>Usa 0 para eliminar.</small>}</form>;
}
export function CheckoutForm({ cart }: { cart: Cart }) {
  const [state, action, pending] = useActionState(createOrder, initial);
  return <form action={action}><input type="hidden" name="revision" value={cart.revision} /><input type="hidden" name="expectedTotalCents" value={cart.totalCents} /><Button type="submit" disabled={pending || cart.items.length === 0}>{pending ? 'Creando…' : 'Crear pedido de prueba'}</Button><output className="feedback">{state.message}</output></form>;
}
