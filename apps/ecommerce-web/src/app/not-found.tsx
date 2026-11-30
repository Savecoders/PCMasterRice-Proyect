import Link from 'next/link';
export default function NotFound() { return <section className="empty"><p className="eyebrow">404</p><h1>No encontramos esta página</h1><p>El producto o pedido no está disponible para esta cuenta.</p><Link href="/">Volver al catálogo</Link></section>; }
