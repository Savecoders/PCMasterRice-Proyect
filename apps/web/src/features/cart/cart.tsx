import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Card } from "@usalyt/ui/card";
import { Separator } from "@usalyt/ui/separator";
import { api, errorMessage } from "../../lib/api";
import { requireSubject } from "../../lib/auth";
import {
  bundleListSchema,
  cartSchema,
  money,
  shippingEstimateSchema,
  type Bundle,
  type Cart,
  type ShippingEstimate,
} from "../../lib/contracts";
import { ShippingEstimator } from "../shipping/shipping-estimator";
import { AlertHeading } from "../shell/alert-heading";
import { ButtonLink } from "../shell/button-link";
import { BundleShelf } from "../wishlists/components";
import { CartForm, CheckoutForm } from "./forms";

export function CartLines({
  cart,
  editable = false,
}: {
  cart: Cart;
  editable?: boolean;
}) {
  return (
    <div className="space-y-5">
      <ul className="m-0 list-none divide-y divide-border p-0">
        {cart.items.map((item) => (
          <li
            key={item.sku}
            className="flex flex-col gap-3 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
          >
            <div className="min-w-0 space-y-1">
              <p className="m-0 font-mono text-[11px] tracking-[0.08em] text-muted-foreground uppercase">
                {item.sku}
              </p>
              <Link
                href={`/products/${encodeURIComponent(item.sku)}`}
                className="inline-flex min-h-7 items-center text-base font-semibold text-foreground no-underline hover:text-primary"
              >
                {item.name}
              </Link>
              <p className="m-0 font-mono text-sm text-muted-foreground tabular-nums">
                {item.quantity} × {money(item.unitPriceCents)}
              </p>
            </div>
            {editable && (
              <CartForm
                sku={item.sku}
                productName={item.name}
                quantity={item.quantity}
              />
            )}
          </li>
        ))}
      </ul>

      <Separator />

      <div className="flex items-baseline justify-between gap-4">
        <div>
          <p className="m-0 text-sm font-medium text-foreground">Total</p>
          <p className="m-0 font-mono text-[11px] text-muted-foreground">
            USD · Importe calculado por Go
          </p>
        </div>
        <strong className="font-mono text-2xl font-semibold text-foreground tabular-nums">
          {money(cart.totalCents)}
        </strong>
      </div>
    </div>
  );
}

export async function CartView({ checkout = false }: { checkout?: boolean }) {
  const subject = await requireSubject(checkout ? "/checkout" : "/cart");
  const liveCheckout = process.env.STRIPE_CHECKOUT_ENABLED === "1";
  let cart;
  try {
    cart = await api("/v1/cart", cartSchema, { subject });
  } catch (error) {
    return (
      <Alert variant="destructive" role="alert">
        <AlertHeading>Error al cargar tu carrito</AlertHeading>
        <AlertDescription>{errorMessage(error)}</AlertDescription>
      </Alert>
    );
  }

  let suggestedBundles: Bundle[] = [];
  let shippingEstimate: ShippingEstimate | null = null;
  if (!checkout) {
    try {
      const res = await api("/v1/bundles", bundleListSchema);
      suggestedBundles = res.items;
    } catch {
      suggestedBundles = [];
    }
    if (cart.items.length > 0) {
      try {
        shippingEstimate = await api(
          `/v1/shipping/estimate?zone=guayaquil_pickup&subtotalCents=${cart.totalCents}`,
          shippingEstimateSchema
        );
      } catch {
        shippingEstimate = null;
      }
    }
  }

  return (
    <div className="space-y-8">
      <div className="space-y-2">
        <p className="m-0 font-mono text-xs tracking-[0.12em] text-muted-foreground uppercase">
          Tu selección
        </p>
        <h1 className="m-0 text-3xl font-semibold tracking-[-0.035em] text-foreground sm:text-4xl">
          {checkout ? "Revisa tu pedido" : "Carrito"}
        </h1>
      </div>

      {cart.items.length === 0 ? (
        <div className="rounded-[20px] border border-dashed border-hairline-strong bg-card px-6 py-16 text-center">
          <h2 className="m-0 text-xl font-semibold text-foreground">
            Tu carrito está vacío
          </h2>
          <p className="mx-auto mt-2 mb-6 max-w-md text-sm text-muted-foreground">
            Agrega tarjetas gráficas, procesadores o almacenamiento desde el
            catálogo para iniciar tu pedido.
          </p>
          <ButtonLink href="/" variant="pill" size="lg">
            Explorar catálogo
          </ButtonLink>
        </div>
      ) : (
        <div className="grid grid-cols-1 items-start gap-8 lg:grid-cols-[1.55fr_1fr]">
          <Card
            variant="default"
            className="rounded-[20px] p-6 shadow-(--shadow-subtle-2) sm:p-7"
          >
            <CartLines cart={cart} editable={!checkout} />
          </Card>

          <aside className="space-y-5">
            <Card
              variant="instrument"
              className="space-y-5 rounded-[20px] p-6 sm:p-7"
            >
              <h2 className="m-0 text-xl font-semibold text-foreground">
                {checkout
                  ? liveCheckout
                    ? "Finalizar compra"
                    : "Pedido de prueba"
                  : "Todo listo para revisar"}
              </h2>

              {liveCheckout ? (
                <Alert variant="info">
                  <AlertHeading>Pago protegido y reserva real en ERP</AlertHeading>
                  <AlertDescription>
                    El total y el stock se validan en Go antes de iniciar el pago con Stripe.
                    {checkout &&
                      " Al confirmarse el webhook, el ERP Tecnosmart reserva las unidades en tiempo real."}
                  </AlertDescription>
                </Alert>
              ) : (
                <Alert variant="info">
                  <AlertHeading>Entorno local de demostración</AlertHeading>
                  <AlertDescription>
                    No se realiza ningún cobro ni se reserva inventario real.
                    {checkout &&
                      " El pedido comienza en «Pago en proceso» y no confirma un pago real."}
                  </AlertDescription>
                </Alert>
              )}

              {checkout ? (
                <div className="space-y-4">
                  <CheckoutForm cart={cart} liveCheckout={liveCheckout} />
                  <Link
                    href="/cart"
                    className="inline-flex min-h-8 items-center text-sm font-medium text-muted-foreground underline underline-offset-4 hover:text-foreground"
                  >
                    ← Volver al carrito
                  </Link>
                </div>
              ) : (
                <ButtonLink href="/checkout" variant="pill" size="lg" className="w-full">
                  Revisar pedido
                </ButtonLink>
              )}
            </Card>

            {!checkout && shippingEstimate && (
              <ShippingEstimator
                initialEstimate={shippingEstimate}
                subtotalCents={cart.totalCents}
              />
            )}
          </aside>
        </div>
      )}

      {!checkout && (
        <BundleShelf
          bundles={suggestedBundles}
          heading="Completa tu setup con combos calculados en Go"
          nextPath="/cart"
        />
      )}
    </div>
  );
}
