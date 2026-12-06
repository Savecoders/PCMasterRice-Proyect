"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { createAuthClient } from "better-auth/react";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { accountHref, authReturnPath, type AccountIntent } from "../../lib/auth-navigation";
import { demoAccounts } from "../../lib/demo-accounts";
import type { SocialProvider } from "../../lib/social-providers";

const authClient = createAuthClient();
const providerName = { google: "Google", github: "GitHub" };
const demoLabel = { "demo-shopper": "Comprador de prueba", "demo-other": "Otro comprador de prueba" };
const denied = "Acceso rechazado. Revisa el perfil y la clave de prueba.";
const socialFailure = "No pudimos completar el acceso con ese proveedor. Inténtalo de nuevo.";
const panelLink = "text-sm font-semibold text-foreground underline underline-offset-4";

export function SignIn({
  intent,
  next,
  enabledProviders,
  demoAvailable,
  signedIn,
  socialError,
}: {
  intent: AccountIntent;
  next?: string | string[];
  enabledProviders: readonly SocialProvider[];
  demoAvailable: boolean;
  signedIn: boolean;
  socialError: boolean;
}) {
  const [message, setMessage] = useState(socialError ? socialFailure : "");
  const [pending, setPending] = useState<SocialProvider | "demo" | "sign-out" | null>(null);
  const registering = intent === "register";
  const returnTo = authReturnPath(next);
  const hasProviders = enabledProviders.length > 0;
  const title = signedIn ? "Tu cuenta" : registering ? "Crear cuenta" : demoAvailable ? "Acceso de prueba" : "Iniciar sesión";

  async function signInSocial(provider: SocialProvider) {
    setPending(provider);
    setMessage("");
    try {
      const result = await authClient.signIn.social({
        provider,
        callbackURL: returnTo,
        errorCallbackURL: accountHref(intent, next, true),
      });
      if (result.error) setMessage(socialFailure);
    } catch {
      setMessage(socialFailure);
    } finally {
      setPending(null);
    }
  }

  async function signInDemo(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPending("demo");
    setMessage("");
    const form = new FormData(event.currentTarget);
    try {
      const account = demoAccounts.find((item) => item.subject === form.get("profile"));
      const password = form.get("password");
      if (!account || typeof password !== "string") {
        setMessage(denied);
        return;
      }
      const result = await authClient.signIn.email({ email: account.email, password, callbackURL: returnTo });
      if (!result.error) window.location.assign(returnTo);
      else setMessage(denied);
    } catch {
      setMessage("No pudimos iniciar sesión. Inténtalo de nuevo.");
    } finally {
      setPending(null);
    }
  }

  async function signOut() {
    setPending("sign-out");
    setMessage("");
    try {
      const result = await authClient.signOut();
      if (!result.error) window.location.assign(accountHref("sign-in"));
      else setMessage("No pudimos cerrar la sesión. Inténtalo de nuevo.");
    } catch {
      setMessage("No pudimos cerrar la sesión. Inténtalo de nuevo.");
    } finally {
      setPending(null);
    }
  }

  return (
    <section className="mx-auto max-w-[480px] py-4">
      <Card variant="default" className="flex flex-col gap-6 rounded-[22px] p-7 shadow-(--shadow-subtle-2) sm:p-9">
        <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground">{title}</h1>

        {signedIn ? (
          <>
            <p className="m-0 text-sm text-muted-foreground">Tu sesión está activa.</p>
            <Link href={returnTo} className={panelLink}>Continuar a la tienda</Link>
            <Button type="button" variant="outline" className="self-start rounded-full" disabled={pending !== null} onClick={signOut}>
              {pending === "sign-out" ? "Cerrando sesión…" : "Cerrar sesión"}
            </Button>
          </>
        ) : (
          <>
            {hasProviders ? (
              <>
                <p className="m-0 text-sm leading-relaxed text-muted-foreground">
                  {registering
                    ? "Elige cómo crear tu cuenta. Usa el mismo proveedor la próxima vez para encontrar tu carrito y tus pedidos."
                    : "Inicia sesión para acceder a tu carrito y tus pedidos."}
                </p>
                <fieldset className="m-0 min-w-0 space-y-3 border-0 p-0">
                  <legend className="sr-only">{registering ? "Registro con redes sociales" : "Ingreso con redes sociales"}</legend>
                  {enabledProviders.map(provider => (
                    <Button key={provider} type="button" variant="outline" size="lg" className="min-h-11 w-full rounded-full"
                      disabled={pending !== null} onClick={() => signInSocial(provider)}>
                      {pending === provider
                        ? "Conectando…"
                        : `${registering ? "Crear cuenta con" : "Continuar con"} ${providerName[provider]}`}
                    </Button>
                  ))}
                </fieldset>
              </>
            ) : !registering && demoAvailable ? (
              <>
                <p className="m-0 text-sm leading-relaxed text-muted-foreground">
                  En esta tienda de prueba no está habilitado el acceso con Google ni GitHub. Elige un perfil e ingresa su clave de prueba.
                </p>
                <form className="space-y-4" onSubmit={signInDemo}>
                  <div className="flex flex-col gap-1.5">
                    <label htmlFor="demo-profile" className="text-xs font-medium text-foreground">Perfil de prueba</label>
                    <select id="demo-profile" name="profile" defaultValue="demo-shopper"
                      className="min-h-11 w-full rounded-md border border-input bg-background px-4 text-sm text-foreground focus-visible:outline-2 focus-visible:outline-ring">
                      {demoAccounts.map(account => (
                        <option key={account.subject} value={account.subject}>{demoLabel[account.subject]}</option>
                      ))}
                    </select>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label htmlFor="demo-password" className="text-xs font-medium text-foreground">Clave de prueba</label>
                    <Input id="demo-password" name="password" type="password" autoComplete="off" inputSize="lg" required maxLength={256} className="bg-background" />
                  </div>
                  <Button type="submit" variant="pill" size="lg" className="w-full" disabled={pending !== null}>
                    {pending === "demo" ? "Entrando…" : "Iniciar sesión"}
                  </Button>
                </form>
              </>
            ) : (
              <p className="m-0 text-sm leading-relaxed text-muted-foreground">
                {registering && demoAvailable
                  ? "El registro de clientes no está disponible en este entorno de prueba."
                  : "El acceso a cuentas no está disponible en este entorno. Puedes seguir explorando el catálogo."}
              </p>
            )}
            <nav aria-label="Opciones de cuenta" className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3 border-t border-border pt-4">
              {registering ? (
                <Link href={accountHref("sign-in", next)} className={panelLink}>
                  {demoAvailable ? "Ir al acceso de prueba" : "Iniciar sesión"}
                </Link>
              ) : (
                <Link href={accountHref("register", next)} className={panelLink}>Crear cuenta</Link>
              )}
              <Link href="/" className={panelLink}>Ver catálogo</Link>
            </nav>
          </>
        )}

        {message && <output className="block text-sm font-medium text-coral-red-foreground">{message}</output>}
      </Card>
    </section>
  );
}
