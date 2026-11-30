import Link from 'next/link';
import { Card } from '@usalyt/ui/card';
import { requireSubject } from '../../lib/auth';
import { api, errorMessage } from '../../lib/api';
import { cartSchema, money, type Cart } from '../../lib/contracts';
import { CartForm, CheckoutForm } from './forms';
export function CartLines({ cart, editable = false }: { cart: Cart; editable?: boolean }) {
  return <><ul className="line-list">{cart.items.map(item => <li key={item.sku}><div><Link href={`/products/${encodeURIComponent(item.sku)}`}>{item.name}</Link><p className="muted">{item.quantity} × {money(item.unitPriceCents)}</p></div>{editable && <CartForm sku={item.sku} quantity={item.quantity} />}</li>)}</ul><p className="total">Total <strong>{money(cart.totalCents)}</strong></p><small>USD · Importe calculado por Go</small></>;
}
export async function CartView({ checkout = false }: { checkout?: boolean }) {
  const subject = await requireSubject();
  let cart;
  try { cart = await api('/v1/cart', cartSchema, { subject }); } catch (error) { return <p role="alert">{errorMessage(error)}</p>; }
  return <><p className="eyebrow">Tu selección</p><h1>{checkout ? 'Revisa tu pedido' : 'Carrito'}</h1>{cart.items.length === 0 ? <div className="empty"><h2>Tu carrito está vacío</h2><Link href="/">Explorar catálogo</Link></div> : <div className="cart-layout"><Card className="panel"><CartLines cart={cart} editable={!checkout} /></Card><aside className="panel"><h2>{checkout ? 'Pedido de prueba' : 'Todo listo para revisar'}</h2><p>Entorno local de demostración. No se realiza ningún cobro ni se reserva inventario.</p>{checkout ? <><p>El pedido comienza en «Pago en proceso». No confirma un pago real.</p><CheckoutForm cart={cart} /><Link href="/cart">Volver al carrito</Link></> : <Link className="primary-link" href="/checkout">Revisar pedido</Link>}</aside></div>}</>;
}
