import Link from "next/link";
import { notFound } from "next/navigation";
import { z } from "zod";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Badge } from "@usalyt/ui/badge";
import { Card } from "@usalyt/ui/card";
import { Separator } from "@usalyt/ui/separator";
import { api, CommerceError, errorMessage } from "../../lib/api";
import { requireSubject } from "../../lib/auth";
import {
  money,
  orderSchema,
  statusLabels,
  type Order,
} from "../../lib/contracts";
import { AlertHeading } from "../shell/alert-heading";
import { ButtonLink } from "../shell/button-link";
import { RefreshOrders } from "./refresh";

const explanation: Record<Order["status"], string> = {
  PAYMENT_PROCESSING:
    "El pedido se ha creado. Este entorno no procesa pagos reales.",
  PAID_PENDING_FULFILLMENT:
    "El pago está registrado; la preparación sigue pendiente.",
  CONFIRMED: "El pedido está confirmado.",
  OUT_OF_STOCK_COMPENSATED:
    "No hay stock. El pedido figura como compensado.",
};

const statusBadgeVariant: Record<
  Order["status"],
  "outline" | "cobalt" | "pulse-green" | "coral-red"
> = {
  PAYMENT_PROCESSING: "outline",
  PAID_PENDING_FULFILLMENT: "cobalt",
  CONFIRMED: "pulse-green",
  OUT_OF_STOCK_COMPENSATED: "coral-red",
};

const statusStepIndex: Record<Order["status"], number> = {
  PAYMENT_PROCESSING: 0,
  PAID_PENDING_FULFILLMENT: 1,
  CONFIRMED: 2,
  OUT_OF_STOCK_COMPENSATED: 2,
};

function OrderProgress({ status }: { status: Order["status"] }) {
  const current = statusStepIndex[status];
  const finalLabel =
    status === "OUT_OF_STOCK_COMPENSATED"
      ? "Compensado sin stock"
      : "Confirmado";
  const steps = ["Pago en proceso", "Pendiente de preparación", finalLabel];

  return (
    <ol
      aria-label="Progreso del pedido"
      className="m-0 grid list-none grid-cols-1 gap-2 p-0 sm:grid-cols-3"
    >
      {steps.map((label, index) => {
        const reached = index <= current;
        const compensated =
          index === 2 && status === "OUT_OF_STOCK_COMPENSATED";
        return (
          <li
            key={label}
            className={
              compensated
                ? "rounded-lg border border-coral-red/40 bg-coral-red/10 px-3 py-2 font-mono text-[11px] font-medium text-coral-red-foreground"
                : reached
                  ? "rounded-lg border border-border bg-secondary px-3 py-2 font-mono text-[11px] font-medium text-foreground"
                  : "rounded-lg border border-border/60 bg-background px-3 py-2 font-mono text-[11px] text-muted-foreground"
            }
          >
            {index + 1}. {label}
          </li>
        );
      })}
    </ol>
  );
}

export async function Orders({ id }: { id?: string }) {
  const subject = await requireSubject(id ? `/orders/${encodeURIComponent(id)}` : "/orders");
  const liveCheckout = process.env.STRIPE_CHECKOUT_ENABLED === "1";
  let orders: Order[];
  try {
    orders = id
      ? [await api(`/v1/orders/${encodeURIComponent(id)}`, orderSchema, { subject })]
      : await api("/v1/orders", z.array(orderSchema).max(20), { subject });
  } catch (error) {
    if (id && error instanceof CommerceError && error.code === "not_found") {
      notFound();
    }
    return (
      <Alert variant="destructive" role="alert">
        <AlertHeading>No pudimos consultar tus pedidos</AlertHeading>
        <AlertDescription>{errorMessage(error)}</AlertDescription>
      </Alert>
    );
  }

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="space-y-2">
          <p className="m-0 font-mono text-xs tracking-[0.12em] text-muted-foreground uppercase">
            Tu cuenta
          </p>
          <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground sm:text-4xl">
            {id ? "Seguimiento de pedido" : "Mis pedidos"}
          </h1>
          <p className="m-0 text-sm text-muted-foreground">
            {liveCheckout
              ? "Estados sincronizados en tiempo real con Go y el ERP Tecnosmart."
              : "Estados informados por Go. Los datos de demostración no acreditan cobros reales."}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <ButtonLink
            href="/wishlists"
            prefetch={false}
            variant="outline"
            size="sm"
            className="rounded-full font-mono text-xs uppercase"
          >
            Mis listas
          </ButtonLink>
          <ButtonLink
            href="/waitlist"
            prefetch={false}
            variant="outline"
            size="sm"
            className="rounded-full font-mono text-xs uppercase"
          >
            Lista de espera
          </ButtonLink>
          <RefreshOrders />
        </div>
      </div>

      {orders.length === 0 ? (
        <div className="rounded-[20px] border border-dashed border-hairline-strong bg-card px-6 py-16 text-center">
          <h2 className="m-0 text-xl font-semibold text-foreground">
            Aún no tienes pedidos
          </h2>
          <p className="mx-auto mt-2 mb-6 max-w-md text-sm text-muted-foreground">
            Cuando crees un pedido de prueba desde el carrito podrás seguir sus
            estados aquí.
          </p>
          <ButtonLink href="/" variant="pill" size="lg">
            Explorar catálogo
          </ButtonLink>
        </div>
      ) : (
        <ul className="m-0 grid list-none gap-5 p-0">
          {orders.map((order) => (
            <li key={order.id}>
              <Card
                variant="default"
                className="space-y-5 rounded-[20px] p-6 shadow-(--shadow-subtle-2)"
              >
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0 space-y-1">
                    <h2 className="m-0 font-mono text-sm font-semibold break-all text-foreground sm:text-base">
                      <Link
                        href={`/orders/${encodeURIComponent(order.id)}`}
                        className="inline-flex min-h-7 items-center text-foreground no-underline hover:text-primary"
                      >
                        Pedido {order.id}
                      </Link>
                    </h2>
                    <output className="block text-sm text-muted-foreground">
                      {liveCheckout && order.status === "PAYMENT_PROCESSING"
                        ? "El pedido fue creado y espera la confirmación del pago en Stripe."
                        : explanation[order.status]}
                    </output>
                  </div>

                  <Badge variant={statusBadgeVariant[order.status]}>
                    {statusLabels[order.status]}
                  </Badge>
                </div>

                <OrderProgress status={order.status} />

                {id && (
                  <>
                    <Separator />
                    <ul className="m-0 list-none divide-y divide-border p-0">
                      {order.items.map((item) => (
                        <li
                          key={item.sku}
                          className="flex flex-wrap items-center justify-between gap-2 py-2.5 text-sm"
                        >
                          <span className="font-medium text-foreground">
                            {item.name}
                          </span>
                          <span className="font-mono text-xs text-muted-foreground tabular-nums">
                            {item.quantity} × {money(item.unitPriceCents)}
                          </span>
                        </li>
                      ))}
                    </ul>

                    {order.status === "CONFIRMED" && order.items.length > 0 && (
                      <section
                        aria-label="Garantía directa y soporte RMA"
                        className="space-y-3 rounded-2xl border border-border bg-secondary/45 p-4"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <h3 className="m-0 text-sm font-semibold text-foreground">
                            Garantía directa y referencia RMA (12 meses)
                          </h3>
                          <Badge variant="pulse-green" className="font-mono text-[11px]">
                            Cobertura activa
                          </Badge>
                        </div>
                        <p className="m-0 text-xs text-muted-foreground">
                          Presenta esta referencia en nuestro taller de Guayaquil o
                          al coordinar soporte técnico por correo.
                        </p>
                        <ul className="m-0 list-none space-y-2 p-0">
                          {order.items.map((item) => {
                            const rmaRef = `RMA-${order.id.slice(0, 8).toUpperCase()}-${item.sku}`;
                            return (
                              <li
                                key={`rma-${item.sku}`}
                                className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border bg-card px-3 py-2 text-xs"
                              >
                                <span className="font-medium text-foreground">
                                  {item.name} · 12 meses
                                </span>
                                <span className="font-mono font-semibold text-foreground">
                                  {rmaRef}
                                </span>
                              </li>
                            );
                          })}
                        </ul>
                      </section>
                    )}
                  </>
                )}

                <div className="flex items-baseline justify-between gap-4 border-t border-border pt-4">
                  <span className="text-sm text-muted-foreground">Total</span>
                  <strong className="font-mono text-xl font-semibold text-foreground tabular-nums">
                    {money(order.totalCents)}
                  </strong>
                </div>
              </Card>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
