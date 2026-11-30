'use client';
import { Button } from '@usalyt/ui/button';
export default function ErrorPage({ reset }: { reset: () => void }) { return <section className="empty" role="alert"><h1>Algo no salió como esperábamos</h1><p>No pudimos cargar esta página. Vuelve a intentarlo.</p><Button onClick={reset}>Reintentar</Button></section>; }
