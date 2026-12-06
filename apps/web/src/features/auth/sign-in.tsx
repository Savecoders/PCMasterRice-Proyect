"use client";

import { useState, type FormEvent } from "react";
import Image from "next/image";
import Link from "next/link";
import { createAuthClient } from "better-auth/react";
import { Button } from "@usalyt/ui/button";
import { accountHref, authReturnPath, type AccountIntent } from "../../lib/auth-navigation";
import type { SocialProvider } from "../../lib/social-providers";

const authClient = createAuthClient();
const providerName = { google: "Google", github: "GitHub" };
const socialFailure = "No pudimos completar el acceso con ese proveedor. Inténtalo de nuevo.";
const panelLink = "text-sm font-semibold text-foreground underline underline-offset-4";
const inputClass = "min-h-11 w-full rounded-lg border border-border bg-secondary/60 px-3 text-base text-foreground";

export function SignIn({
  intent,
  next,
  enabledProviders,
  signedIn,
  socialError,
}: {
  intent: AccountIntent;
  next?: string | string[];
  enabledProviders: readonly SocialProvider[];
  signedIn: boolean;
  socialError: boolean;
}) {
  const [message, setMessage] = useState(socialError ? socialFailure : "");
  const [pending, setPending] = useState<SocialProvider | "email" | "sign-out" | null>(null);
  const registering = intent === "register";
  const returnTo = authReturnPath(next);
  const hasProviders = enabledProviders.length > 0;
  const title = signedIn ? "Tu cuenta" : registering ? "Crear cuenta" : "Iniciar sesión";

  async function submitEmail(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const fields = new FormData(event.currentTarget);
    const email = String(fields.get("email") ?? "").trim();
    const password = String(fields.get("password") ?? "");
    setPending("email");
    setMessage("");
    try {
      const result = registering
        ? await authClient.signUp.email({ name: String(fields.get("name") ?? "").trim(), email, password, callbackURL: returnTo })
        : await authClient.signIn.email({ email, password, callbackURL: returnTo, rememberMe: fields.has("remember") });
      if (!result.error) {
        window.location.assign(returnTo);
        return;
      }
      setMessage(result.error.status === 429
        ? "Demasiados intentos. Espera un momento y vuelve a intentarlo."
        : !registering && result.error.status === 401
          ? "El correo o la contraseña no son correctos."
          : registering && result.error.status === 422
            ? "No pudimos crear la cuenta. Si ya tienes una, inicia sesión."
            : "No pudimos completar el acceso. Revisa los datos e inténtalo de nuevo.");
    } catch {
      setMessage("No pudimos conectar con el servicio de acceso. Inténtalo de nuevo.");
    } finally {
      setPending(null);
    }
  }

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
    <section className="mx-auto grid max-w-[1050px] items-stretch gap-8 py-4 md:grid-cols-[minmax(0,0.92fr)_minmax(0,1.08fr)] md:gap-10 md:py-7" aria-labelledby="account-title">
      <div className="mx-auto flex w-full max-w-[420px] flex-col justify-center gap-6 p-2 sm:px-6 md:py-8">
        <header className="space-y-2">
          <h1 id="account-title" className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground sm:text-4xl">{title}</h1>
          <p className="m-0 text-sm leading-relaxed text-muted-foreground">
            {signedIn ? "Tu sesión está activa." : registering
              ? "Crea tu cuenta para guardar tu carrito y hacer seguimiento a tus pedidos."
              : "Usa tu cuenta de PcMasterPiece para continuar."}
          </p>
        </header>

        {signedIn ? (
          <>
            <Link href={returnTo} className={panelLink}>Continuar a la tienda</Link>
            <Button type="button" variant="outline" className="self-start rounded-full" disabled={pending !== null} onClick={signOut}>
              {pending === "sign-out" ? "Cerrando sesión…" : "Cerrar sesión"}
            </Button>
          </>
        ) : (
          <>
            <form method="post" onSubmit={submitEmail} className="grid gap-4" aria-busy={pending === "email"}>
              {registering && (
                <div className="grid gap-1.5">
                  <label htmlFor="account-name" className="text-sm font-medium">Nombre</label>
                  <input id="account-name" name="name" autoComplete="name" required maxLength={100} className={inputClass} />
                </div>
              )}
              <div className="grid gap-1.5">
                <label htmlFor="account-email" className="text-sm font-medium">Correo electrónico</label>
                <input id="account-email" name="email" type="email" autoComplete={registering ? "email" : "username"} required maxLength={254} className={inputClass} />
              </div>
              <div className="grid gap-1.5">
                <label htmlFor="account-password" className="text-sm font-medium">Contraseña</label>
                <input id="account-password" name="password" type="password" autoComplete={registering ? "new-password" : "current-password"}
                  required minLength={registering ? 12 : undefined} maxLength={128}
                  aria-describedby={registering ? "password-hint" : undefined} className={inputClass} />
                {registering && <p id="password-hint" className="m-0 text-xs text-muted-foreground">Usa al menos 12 caracteres.</p>}
              </div>
              {!registering && (
                <label className="flex w-fit cursor-pointer items-center gap-2 text-sm text-muted-foreground">
                  <input name="remember" type="checkbox" className="size-4 accent-foreground" />
                  Mantener mi sesión
                </label>
              )}
              <Button type="submit" size="lg" className="min-h-11 w-full rounded-full" disabled={pending !== null}>
                {pending === "email" ? (registering ? "Creando cuenta…" : "Iniciando sesión…") : title}
              </Button>
            </form>
            {hasProviders && (
              <>
                <div className="flex items-center gap-3 text-xs text-muted-foreground before:h-px before:flex-1 before:bg-border after:h-px after:flex-1 after:bg-border">
                  O usa un proveedor
                </div>
                <fieldset className="m-0 grid min-w-0 gap-2 border-0 p-0">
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
            )}
            <nav aria-label="Opciones de cuenta" className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3 border-t border-border pt-4">
              {registering ? (
                <Link href={accountHref("sign-in", next)} className={panelLink}>
                  Iniciar sesión
                </Link>
              ) : (
                <Link href={accountHref("register", next)} className={panelLink}>Crear cuenta</Link>
              )}
              <Link href="/" className={panelLink}>Ver catálogo</Link>
            </nav>
          </>
        )}

        <div aria-live="polite" className="empty:hidden">
          {message && <p className="m-0 text-sm font-medium text-coral-red-foreground">{message}</p>}
        </div>
      </div>

      <aside className="relative hidden min-h-[510px] overflow-hidden rounded-[24px] bg-(--surface-bento-charcoal) md:flex md:items-end">
        <Image src="/images/hero-bento-studio.jpg" alt="" fill loading="eager" sizes="(min-width: 1100px) 540px, 50vw" className="object-cover" />
        <div className="relative w-full bg-gradient-to-t from-black via-black/80 to-transparent px-8 pb-9 pt-24 text-white lg:px-10">
          <p className="m-0 max-w-[15ch] text-3xl leading-tight font-semibold tracking-[-0.03em] text-balance lg:text-4xl">Tu próximo equipo, a tu ritmo.</p>
          <p className="mb-0 mt-3 max-w-[34ch] text-sm leading-relaxed text-neutral-100">Guarda tus componentes favoritos en el carrito y retoma tu compra cuando quieras.</p>
        </div>
      </aside>
    </section>
  );
}
