import { Card } from "@usalyt/ui/card";
import { ButtonLink } from "../features/shell/button-link";

export default function NotFound() {
  return (
    <Card
      variant="default"
      className="mx-auto my-8 max-w-lg space-y-4 rounded-[22px] p-10 text-center shadow-(--shadow-subtle-2)"
    >
      <p className="m-0 font-mono text-xs tracking-[0.16em] text-muted-foreground uppercase">
        404 · No encontrado
      </p>
      <h1 className="m-0 text-3xl font-semibold tracking-[-0.03em] text-foreground">
        No encontramos esta página
      </h1>
      <p className="m-0 text-sm leading-relaxed text-muted-foreground">
        El producto o pedido no está disponible para esta cuenta.
      </p>
      <div className="pt-2">
        <ButtonLink href="/" variant="pill" size="lg">
          Volver al catálogo
        </ButtonLink>
      </div>
    </Card>
  );
}
