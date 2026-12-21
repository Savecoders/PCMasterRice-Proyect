"use client";

import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { AlertHeading } from "../features/shell/alert-heading";

export default function ErrorPage({ reset }: { reset: () => void }) {
  return (
    <Card
      variant="default"
      className="mx-auto my-8 max-w-lg space-y-5 rounded-[22px] p-8 shadow-(--shadow-subtle-2)"
    >
      <Alert variant="destructive" role="alert">
        <AlertHeading>Algo no salió como esperábamos</AlertHeading>
        <AlertDescription>
          No pudimos cargar esta página. Vuelve a intentarlo.
        </AlertDescription>
      </Alert>
      <Button variant="pill" size="md" onClick={reset}>
        Reintentar
      </Button>
    </Card>
  );
}
