"use client";

import { useState } from "react";
import { createAuthClient } from "better-auth/react";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { Separator } from "@usalyt/ui/separator";
import { demoAccounts } from "../../lib/demo-accounts";

const authClient = createAuthClient();

export function SignIn() {
  const [message, setMessage] = useState("");
  const [pending, setPending] = useState(false);

  return (
    <section className="mx-auto max-w-[480px] py-4">
      <Card
        variant="default"
        className="space-y-6 rounded-[22px] p-7 shadow-(--shadow-subtle-2) sm:p-9"
      >
        <div className="space-y-2">
          <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground">
            Tu espacio PcMasterPiece
          </h1>
          <p className="m-0 text-sm leading-relaxed text-muted-foreground">
            Acceso local de demostración. Usa una cuenta de prueba:{" "}
            <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs text-foreground">
              demo-shopper
            </code>{" "}
            o{" "}
            <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs text-foreground">
              demo-other
            </code>
            . La clave la proporciona quien configura el entorno local.
          </p>
        </div>

        <form
          className="space-y-4"
          onSubmit={async (event) => {
            event.preventDefault();
            setPending(true);
            setMessage("");
            const form = new FormData(event.currentTarget);
            try {
              const account = demoAccounts.find(
                (item) => item.subject === form.get("username")
              );
              const password = form.get("password");
              if (!account || typeof password !== "string") {
                setMessage(
                  "Acceso rechazado. Revisa la cuenta, la clave y la configuración de demostración."
                );
                return;
              }
              const result = await authClient.signIn.email({
                email: account.email,
                password,
                callbackURL: "/cart",
              });
              if (!result.error) window.location.assign("/cart");
              else
                setMessage(
                  "Acceso rechazado. Revisa la cuenta, la clave y la configuración de demostración."
                );
            } catch {
              setMessage("No pudimos iniciar sesión. Inténtalo de nuevo.");
            } finally {
              setPending(false);
            }
          }}
        >
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="demo-username"
              className="text-xs font-medium text-foreground"
            >
              Cuenta
            </label>
            <Input
              id="demo-username"
              name="username"
              autoComplete="username"
              inputSize="lg"
              required
              maxLength={64}
              className="bg-background"
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="demo-password"
              className="text-xs font-medium text-foreground"
            >
              Clave
            </label>
            <Input
              id="demo-password"
              name="password"
              type="password"
              autoComplete="current-password"
              inputSize="lg"
              required
              maxLength={256}
              className="bg-background"
            />
          </div>

          <Button
            type="submit"
            variant="pill"
            size="lg"
            className="w-full"
            disabled={pending}
          >
            {pending ? "Entrando…" : "Iniciar sesión"}
          </Button>

          <output className="block text-sm font-medium text-coral-red-foreground">
            {message}
          </output>
        </form>

        <Separator />

        <div className="flex flex-col gap-3">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="self-start px-0 text-muted-foreground underline underline-offset-4 hover:bg-transparent hover:text-foreground"
            onClick={async () => {
              try {
                const result = await authClient.signOut();
                if (!result.error) window.location.assign("/sign-in");
                else
                  setMessage("No pudimos cerrar sesión. Inténtalo de nuevo.");
              } catch {
                setMessage("No pudimos cerrar sesión. Inténtalo de nuevo.");
              }
            }}
          >
            Cerrar sesión
          </Button>

          <p className="m-0 text-xs leading-relaxed text-muted-foreground">
            Las cuentas son fixtures visibles, no identidades reales. Acceso
            deshabilitado salvo activación explícita del modo demo.
          </p>
        </div>
      </Card>
    </section>
  );
}
