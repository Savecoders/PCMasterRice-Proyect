"use client";
import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@usalyt/ui/button";
export function RefreshOrders() {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  return (
    <Button
      type="button"
      variant="outline"
      disabled={pending}
      onClick={() => startTransition(() => router.refresh())}
    >
      {pending ? "Actualizando…" : "Actualizar estado"}
    </Button>
  );
}
