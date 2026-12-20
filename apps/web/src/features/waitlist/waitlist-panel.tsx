"use client";

import { useActionState } from "react";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import type { WaitlistSubscription } from "../../lib/contracts";
import {
  leaveWaitlist,
  toggleWaitlist,
  type WaitlistActionResult,
} from "./actions";

export function ProductWaitlistPanel({
  sku,
  productName,
  initialSubscription,
  signedIn,
}: {
  sku: string;
  productName: string;
  initialSubscription: WaitlistSubscription | null;
  signedIn: boolean;
}) {
  const initialState: WaitlistActionResult = {
    ok: false,
    message: "",
    subscription: initialSubscription,
  };

  const [state, action, pending] = useActionState(toggleWaitlist, initialState);
  const activeSubscription = state.subscription;
  const feedback = state.message ? { ok: state.ok, text: state.message } : null;

  return (
    <div className="mt-4 space-y-3 rounded-2xl border border-border bg-secondary/45 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.08em] text-muted-foreground uppercase">
          Lista de espera FIFO
        </p>
        {activeSubscription ? (
          <Badge variant="pulse-green" className="font-mono text-[11px]">
            En lista de espera
          </Badge>
        ) : (
          <Badge variant="outline" className="font-mono text-[11px]">
            Aviso por orden de llegada
          </Badge>
        )}
      </div>

      {activeSubscription ? (
        <div className="space-y-3">
          <p className="m-0 text-sm text-foreground">
            Tienes prioridad en la cola de reposición:{" "}
            <strong className="font-mono tabular-nums">
              Turno #{activeSubscription.position} de{" "}
              {activeSubscription.queueLength}
            </strong>
            .
          </p>
          <div className="flex flex-wrap items-center gap-2.5">
            <Link
              href="/waitlist"
              prefetch={false}
              className="inline-flex h-9 items-center rounded-full border border-border bg-card px-4 font-mono text-[11px] font-semibold text-foreground no-underline uppercase transition-colors hover:border-foreground"
            >
              Ver mi lista de espera
            </Link>
            <form action={action}>
              <input type="hidden" name="intent" value="leave" />
              <input type="hidden" name="sku" value={sku} />
              <input
                type="hidden"
                name="next"
                value={`/products/${encodeURIComponent(sku)}`}
              />
              <Button
                type="submit"
                variant="ghost"
                size="sm"
                disabled={pending}
                aria-label={`Salir de la lista de espera de ${productName}`}
                className="rounded-full px-3 font-mono text-[11px] text-muted-foreground uppercase hover:text-foreground"
              >
                {pending ? "Saliendo..." : "Salir de la lista de espera"}
              </Button>
            </form>
          </div>
        </div>
      ) : (
        <div className="space-y-3">
          <p className="m-0 text-sm leading-relaxed text-muted-foreground">
            Anota tu cuenta en orden FIFO para recibir prioridad apenas ingrese
            nueva mercadería.
          </p>
          <form action={action} className="space-y-2">
            <input type="hidden" name="intent" value="join" />
            <input type="hidden" name="sku" value={sku} />
            <Button
              type="submit"
              variant="pill"
              size="md"
              disabled={pending}
              className="w-full rounded-full font-mono text-xs tracking-[0.08em] uppercase sm:w-auto"
            >
              {pending ? "Registrando turno..." : "Avísame cuando vuelva"}
            </Button>
            {!signedIn && (
              <p className="m-0 text-xs text-muted-foreground">
                Te pediremos iniciar sesión y volverás automáticamente a este
                producto.
              </p>
            )}
          </form>
        </div>
      )}

      {feedback && (
        <output className="block" aria-live="polite">
          <Alert
            variant={feedback.ok ? "default" : "destructive"}
            className="rounded-xl py-2.5"
          >
            <AlertDescription className="text-xs">
              {feedback.text}
            </AlertDescription>
          </Alert>
        </output>
      )}
    </div>
  );
}

export function LeaveWaitlistButton({
  sku,
  productName,
}: {
  sku: string;
  productName: string;
}) {
  const [state, action, pending] = useActionState(leaveWaitlist, {
    ok: false,
    message: "",
    subscription: null,
  });

  return (
    <div className="space-y-1.5">
      <form action={action}>
        <input type="hidden" name="sku" value={sku} />
        <input type="hidden" name="next" value="/waitlist" />
        <Button
          type="submit"
          variant="outline"
          size="sm"
          disabled={pending}
          aria-label={`Salir de la lista de ${productName}`}
          className="rounded-full font-mono text-[11px] uppercase"
        >
          {pending ? "Saliendo..." : "Salir de la lista"}
        </Button>
      </form>
      {state.message && !state.ok && (
        <p role="alert" className="m-0 text-xs text-destructive">
          {state.message}
        </p>
      )}
    </div>
  );
}
