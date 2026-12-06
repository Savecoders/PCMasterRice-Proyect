"use client";

import { useState, type FormEvent } from "react";
import { createAuthClient } from "better-auth/react";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { Separator } from "@usalyt/ui/separator";
import { demoAccounts } from "../../lib/demo-accounts";
import { socialProviders, type SocialProvider } from "../../lib/social-providers";

const authClient = createAuthClient();
const labels = { google: "Continuar con Google", github: "Continuar con GitHub" };
const denied = "Acceso rechazado. Revisa la cuenta, la clave y la configuración de demostración.";
const socialFailure = "No pudimos iniciar sesión con ese proveedor. Inténtalo de nuevo.";

export function SignIn({
  enabledProviders,
  socialOnly,
  socialError,
}: {
  enabledProviders: readonly SocialProvider[];
  socialOnly: boolean;
  socialError: boolean;
}) {
  const [message, setMessage] = useState(socialError ? socialFailure : "");
  const [pending, setPending] = useState<SocialProvider | "demo" | null>(null);

  async function signInSocial(provider: SocialProvider) {
    setPending(provider);
    setMessage("");
    try {
      const result = await authClient.signIn.social({
        provider,
        callbackURL: "/cart",
        errorCallbackURL: "/sign-in?social=error",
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
      const account = demoAccounts.find((item) => item.subject === form.get("username"));
      const password = form.get("password");
      if (!account || typeof password !== "string") {
        setMessage(denied);
        return;
      }
      const result = await authClient.signIn.email({
        email: account.email,
        password,
        callbackURL: "/cart",
      });
      if (!result.error) window.location.assign("/cart");
      else setMessage(denied);
    } catch {
      setMessage("No pudimos iniciar sesión. Inténtalo de nuevo.");
    } finally {
      setPending(null);
    }
  }

  async function signOut() {
    try {
      const result = await authClient.signOut();
      if (!result.error) window.location.assign("/sign-in");
      else setMessage("No pudimos cerrar sesión.");
    } catch {
      setMessage("No pudimos cerrar sesión.");
    }
  }

  return (
    <section className="mx-auto max-w-[480px] py-4">
      <Card variant="default" className="space-y-6 rounded-[22px] p-7 shadow-(--shadow-subtle-2) sm:p-9">
        <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground">
          Tu espacio PcMasterPiece
        </h1>

        <fieldset className="m-0 min-w-0 space-y-3 border-0 p-0">
          <legend className="sr-only">Ingreso con redes sociales</legend>
          {socialProviders.map((provider) => (
            <Button
              key={provider}
              type="button"
              variant="outline"
              size="lg"
              className="min-h-11 w-full rounded-full disabled:opacity-70"
              disabled={pending !== null || !enabledProviders.includes(provider)}
              onClick={() => signInSocial(provider)}
            >
              {pending === provider ? "Conectando…" : labels[provider]}
            </Button>
          ))}
          {enabledProviders.length < socialProviders.length && (
            <p className="m-0 text-xs leading-relaxed text-muted-foreground">
              {enabledProviders.length === 0
                ? "El acceso con redes sociales no está configurado en este entorno."
                : "Las opciones no disponibles aún no están configuradas."}
            </p>
          )}
        </fieldset>

        {!socialOnly && (
          <>
            <Separator />
            <form className="space-y-4" onSubmit={signInDemo}>
              <div className="space-y-1">
                <h2 className="m-0 text-sm font-semibold text-foreground">Acceso de demostración</h2>
                <p className="m-0 text-sm leading-relaxed text-muted-foreground">
                  Usa la cuenta <code className="rounded bg-secondary px-1.5">demo-shopper</code> o{" "}
                  <code className="rounded bg-secondary px-1.5">demo-other</code> y la clave del entorno local.
                </p>
              </div>
              <div className="flex flex-col gap-1.5">
                <label htmlFor="demo-username" className="text-xs font-medium text-foreground">Cuenta</label>
                <Input id="demo-username" name="username" autoComplete="username" inputSize="lg" required maxLength={64} className="bg-background" />
              </div>
              <div className="flex flex-col gap-1.5">
                <label htmlFor="demo-password" className="text-xs font-medium text-foreground">Clave</label>
                <Input id="demo-password" name="password" type="password" autoComplete="current-password" inputSize="lg" required maxLength={256} className="bg-background" />
              </div>
              <Button type="submit" variant="pill" size="lg" className="w-full" disabled={pending !== null}>
                {pending === "demo" ? "Entrando…" : "Iniciar sesión"}
              </Button>
            </form>
          </>
        )}

        {message && <output className="block text-sm font-medium text-coral-red-foreground">{message}</output>}
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="px-0 text-muted-foreground underline underline-offset-4 hover:bg-transparent hover:text-foreground"
          onClick={signOut}
        >
          Cerrar sesión
        </Button>
      </Card>
    </section>
  );
}
