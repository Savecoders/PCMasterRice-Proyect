import Link from 'next/link';
import { Button } from '@usalyt/ui/button';
import { Card } from '@usalyt/ui/card';
import { Badge } from '@usalyt/ui/badge';
import { api, errorMessage } from '../../lib/api';
import { catalogSchema, money, type Product } from '../../lib/contracts';
export type Search = Record<string, string | string[] | undefined>;
const scalar = (value: string | string[] | undefined) => typeof value === 'string' ? value : '';
export function Availability({ product }: { product: Product }) {
  return <><Badge variant={product.availableQty > 0 ? 'pulse-green' : 'neutral'}>{product.availableQty > 0 ? `${product.availableQty} disponibles` : 'Sin stock'}</Badge>{product.restockEta && <p className="muted">Reposición estimada: <time dateTime={product.restockEta}>{new Intl.DateTimeFormat('es-EC', { dateStyle: 'medium', timeZone: 'UTC' }).format(new Date(product.restockEta))}</time></p>}</>;
}
export function Alternatives({ product }: { product: Product }) {
  if (!product.alternatives.length) return null;
  return <div><h3>Alternativas para explorar</h3><ul>{product.alternatives.map(sku => <li key={sku}><Link href={`/products/${encodeURIComponent(sku)}`}>{sku}</Link></li>)}</ul></div>;
}
export async function Catalog({ search }: { search: Search }) {
  const params = new URLSearchParams();
  for (const key of ['q', 'category', 'available']) { const value = scalar(search[key]); if (value) params.set(key, value); }
  const page = Math.max(1, Math.min(10000, Number(scalar(search.page)) || 1));
  params.set('page', String(Math.floor(page)));
  let catalog;
  try { catalog = await api(`/v1/catalog?${params}`, catalogSchema); } catch (error) { return <p role="alert">{errorMessage(error)} <Link href="/">Volver a intentar</Link></p>; }
  const pageLink = (value: number) => { const next = new URLSearchParams(params); next.set('page', String(value)); return `/?${next}`; };
  return <><form method="get" action="/" className="search-panel"><label className="search-field">Buscar productos<input type="search" name="q" defaultValue={params.get('q') ?? ''} placeholder="Procesadores, memorias, periféricos…" maxLength={200} /></label><label>Categoría<select name="category" defaultValue={params.get('category') ?? ''}><option value="">Todas las categorías</option>{catalog.categories.map(category => <option key={category}>{category}</option>)}</select></label><label className="check"><input name="available" type="checkbox" value="true" defaultChecked={params.get('available') === 'true'} />Solo disponibles</label><Button type="submit">Buscar</Button><Link href="/">Limpiar</Link></form><div className="section-heading"><h2>Encuentra tu próxima mejora</h2><span className="muted">Página {catalog.page} · USD</span></div>{catalog.items.length === 0 ? <div className="empty"><h3>No encontramos productos</h3><p>Prueba otra búsqueda o cambia los filtros.</p></div> : <ul className="product-grid">{catalog.items.map(product => <li key={product.sku}><Card className="product-card"><div className="product-art" aria-hidden="true"><span className="chip">PC</span><span className="art-label">{product.category}</span></div><div className="product-content"><p className="eyebrow">{product.category} · {product.sku}</p><h3><Link href={`/products/${encodeURIComponent(product.sku)}`}>{product.name}</Link></h3><p className="description">{product.description}</p><Availability product={product} /><p className="price">{money(product.priceCents)}</p><Link className="text-link" href={`/products/${encodeURIComponent(product.sku)}`}>Ver producto <span aria-hidden="true">↗</span></Link><Alternatives product={product} /></div></Card></li>)}</ul>}<nav aria-label="Paginación" className="pagination">{catalog.page > 1 && <Link href={pageLink(catalog.page - 1)}>← Anterior</Link>}{catalog.hasMore && <Link href={pageLink(catalog.page + 1)}>Siguiente →</Link>}</nav></>;
}
