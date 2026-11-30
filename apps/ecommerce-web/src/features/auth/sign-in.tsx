'use client';
import { useState } from 'react';
import { signIn, signOut } from 'next-auth/react';
import { Button } from '@usalyt/ui/button';
export function SignIn() {
  const [message, setMessage] = useState('');
  const [pending, setPending] = useState(false);
  return <section className="sign-in panel"><p className="eyebrow">Acceso local · demostración</p><h1>Tu espacio Tecnosmart</h1><p>Usa una cuenta de prueba: <code>demo-shopper</code> o <code>demo-other</code>. La clave la proporciona quien configura el entorno local.</p><form onSubmit={async event => {
    event.preventDefault(); setPending(true); setMessage('');
    const form = new FormData(event.currentTarget);
    try {
      const result = await signIn('credentials', { username: form.get('username'), password: form.get('password'), redirect: false, callbackUrl: '/cart' });
      if (result?.ok && !result.error) window.location.assign('/cart');
      else setMessage('Acceso rechazado. Revisa la cuenta, la clave y la configuración de demostración.');
    } catch { setMessage('No pudimos iniciar sesión. Inténtalo de nuevo.'); }
    finally { setPending(false); }
  }}><label>Cuenta<input name="username" autoComplete="username" required maxLength={64} /></label><label>Clave<input name="password" type="password" autoComplete="current-password" required maxLength={256} /></label><Button type="submit" disabled={pending}>{pending ? 'Entrando…' : 'Iniciar sesión'}</Button><output className="feedback">{message}</output></form><button className="text-link" type="button" onClick={() => void signOut({ callbackUrl: '/sign-in' })}>Cerrar sesión</button><p className="muted">Las cuentas son fixtures visibles, no identidades reales. Acceso deshabilitado salvo activación explícita del modo demo.</p></section>;
}
