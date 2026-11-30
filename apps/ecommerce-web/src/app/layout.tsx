import type { Metadata } from 'next';
import Link from 'next/link';
import { Navigation, Vitals } from '../features/shell/client';
import '@usalyt/ui/styles.css';
import './globals.css';
export const metadata: Metadata = { title: { default: 'Tecnosmart | PcMasterPiece', template: '%s | Tecnosmart' }, description: 'Tecnología para tu próxima gran idea. Catálogo de componentes y periféricos PcMasterPiece.' };
export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="es"><body><a className="skip-link" href="#main">Saltar al contenido</a><div className="announcement">ENTORNO LOCAL DE PRUEBA <span>Sin cobros reales · Precios en USD</span></div><header className="site-header"><Link className="brand" href="/"><span className="brand-mark" aria-hidden="true">T<span>↗</span></span><span>tecnosmart<small>PCMASTERPIECE</small></span></Link><Navigation /></header><main id="main" className="container">{children}</main><footer className="site-footer"><div className="brand">tecnosmart<span className="footer-dot">.</span></div><p>Tu próxima gran idea empieza aquí.</p><p>PcMasterPiece · Demostración local sin pagos ni reservas reales.</p><Link href="/">Volver al catálogo ↑</Link></footer><Vitals /></body></html>;
}
