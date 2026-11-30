import Link from 'next/link';
import { notFound } from 'next/navigation';
import { api, CommerceError, errorMessage } from '../../lib/api';
import { money, productSchema } from '../../lib/contracts';
import { Availability, Alternatives } from './catalog';
import { CartForm } from '../cart/forms';
export async function ProductDetail({ sku }: { sku: string }) {
  let product;
  try { product = await api(`/v1/catalog/${encodeURIComponent(sku)}`, productSchema); } catch (error) { if (error instanceof CommerceError && error.code === 'not_found') notFound(); return <p role="alert">{errorMessage(error)}</p>; }
  return <><Link href="/">← Catálogo</Link><div className="detail"><div className="product-art large" aria-hidden="true"><span className="chip">PC</span><span>{product.category}</span></div><section><p className="eyebrow">{product.category} / {product.sku}</p><h1>{product.name}</h1><p>{product.description}</p><Availability product={product} /><p className="price">{money(product.priceCents)}</p>{product.availableQty > 0 ? <CartForm sku={product.sku} add /> : <p>Este producto no está disponible por ahora.</p>}<p className="muted">El precio y la disponibilidad se verifican en Go al crear el pedido.</p><Alternatives product={product} /></section></div></>;
}
