import Link from 'next/link';
import { notFound } from 'next/navigation';
import { z } from 'zod';
import { Badge } from '@usalyt/ui/badge';
import { Card } from '@usalyt/ui/card';
import { requireSubject } from '../../lib/auth';
import { RefreshOrders } from './refresh';
import { api, CommerceError, errorMessage } from '../../lib/api';
import { orderSchema, money, statusLabels, type Order } from '../../lib/contracts';
const explanation: Record<Order['status'], string> = { PAYMENT_PROCESSING: 'El pedido se ha creado. Este entorno no procesa pagos reales.', PAID_PENDING_FULFILLMENT: 'El pago está registrado; la preparación sigue pendiente.', CONFIRMED: 'El pedido está confirmado.', OUT_OF_STOCK_COMPENSATED: 'No hay stock. El pedido figura como compensado.' };
export async function Orders({ id }: { id?: string }) {
  const subject = await requireSubject();
  let orders: Order[];
  try { orders = id ? [await api(`/v1/orders/${encodeURIComponent(id)}`, orderSchema, { subject })] : await api('/v1/orders', z.array(orderSchema).max(20), { subject }); } catch (error) { if (id && error instanceof CommerceError && error.code === 'not_found') notFound(); return <p role="alert">{errorMessage(error)}</p>; }
  return <><p className="eyebrow">Tu cuenta</p><h1>{id ? 'Seguimiento de pedido' : 'Mis pedidos'}</h1><p className="muted">Estados informados por Go. Los datos de demostración no acreditan cobros reales.</p>{orders.length === 0 && <div className="empty"><h2>Aún no tienes pedidos</h2><Link href="/">Explorar catálogo</Link></div>}<ul className="order-list">{orders.map(order => <li key={order.id}><Card className="panel"><h2><Link href={`/orders/${encodeURIComponent(order.id)}`}>Pedido {order.id}</Link></h2><Badge variant="outline">{statusLabels[order.status]}</Badge><output>{explanation[order.status]}</output>{id && <ul>{order.items.map(item => <li key={item.sku}><span>{item.name}</span> · {item.quantity} × {money(item.unitPriceCents)}</li>)}</ul>}<p className="total">Total <strong>{money(order.totalCents)}</strong></p></Card></li>)}</ul><RefreshOrders /></>;
}
