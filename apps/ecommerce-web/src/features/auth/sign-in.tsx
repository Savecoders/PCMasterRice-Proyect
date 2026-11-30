'use client';
import { useState } from 'react';
import { createAuthClient } from 'better-auth/react';
import { Button } from '@usalyt/ui/button';
import { demoAccounts } from '../../lib/demo-accounts';
const authClient = createAuthClient();
export function SignIn() {
  const [message, setMessage] = useState('');
  const [pending, setPending] = useState(false);
  return <section className="sign-in panel"><p className="eyebrow">Acceso local · demostración</p><h1>Tu espacio Tecnosmart</h1><p>Usa una cuenta de prueba: <code>demo-shopper</code> o <code>demo-other</code>. La clave la proporciona quien configura el entorno local.</p><form onSubmit={async event => {
    event.preventDefault(); setPending(true); setMessage('');
    const form = new FormData(event.currentTarget);
    try {
      const account = demoAccounts.find(account => account.subject === form.get('username'));
      const password = form.get('password');
      if (!account || typeof password !== 'string') {
        setMessage('Acceso rechazado. Revisa la cuenta, la clave y la configuración de demostración.');
        return;
      }
      const result = await authClient.signIn.email({ email: account.email, password, callbackURL: '/cart' });
      if (!result.error) window.location.assign('/cart');
      else setMessage('Acceso rechazado. Revisa la cuenta, la clave y la configuración de demostración.');
    } catch { setMessage('No pudimos iniciar sesión. Inténtalo de nuevo.'); }
    finally { setPending(false); }
  }}><label>Cuenta<input name="username" autoComplete="username" required maxLength={64} /></label><label>Clave<input name="password" type="password" autoComplete="current-password" required maxLength={256} /></label><Button type="submit" disabled={pending}>{pending ? 'Entrando…' : 'Iniciar sesión'}</Button><output className="feedback">{message}</output></form><button className="text-link" type="button" onClick={async () => {
    try {
      const result = await authClient.signOut();
      if (!result.error) window.location.assign('/sign-in');
      else setMessage('No pudimos cerrar sesión. Inténtalo de nuevo.');
    } catch { setMessage('No pudimos cerrar sesión. Inténtalo de nuevo.'); }
  }}>Cerrar sesión</button><p className="muted">Las cuentas son fixtures visibles, no identidades reales. Acceso deshabilitado salvo activación explícita del modo demo.</p></section>;
}
