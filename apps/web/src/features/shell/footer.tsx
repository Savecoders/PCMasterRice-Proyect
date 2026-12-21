import Link from "next/link";
import { Separator } from "@usalyt/ui/separator";
import { ArrowUpIcon } from "./icons";

const guarantees = [
  {
    title: "Garantía de hasta 1 año",
    detail: "Cobertura directa en componentes de hardware.",
  },
  {
    title: "Envíos a nivel nacional",
    detail: "Despacho coordinado desde Guayaquil a todo Ecuador.",
  },
  {
    title: "Stock verificado",
    detail: "Disponibilidad y precios verificados en tiempo real en USD.",
  },
  {
    title: "Soporte y ensamblaje",
    detail: "Asesoría técnica y armado profesional de equipos.",
  },
];

export function SiteFooter() {
  const liveCheckout = process.env.STRIPE_CHECKOUT_ENABLED === "1";
  return (
    <footer className="mt-20 border-t border-border bg-secondary/45">
      <div className="mx-auto max-w-[1360px] px-4 py-12 sm:px-6 lg:px-10">
        <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
          {guarantees.map((item) => (
            <div key={item.title} className="space-y-1">
              <p className="m-0 text-sm font-semibold text-foreground">
                {item.title}
              </p>
              <p className="m-0 text-xs leading-relaxed text-muted-foreground">
                {item.detail}
              </p>
            </div>
          ))}
        </div>

        <Separator className="my-10" />

        <div className="grid grid-cols-1 gap-10 md:grid-cols-2 lg:grid-cols-4">
          <div className="space-y-3">
            <span className="inline-block text-lg font-bold tracking-[-0.04em] text-foreground">
              pcmasterpiece
            </span>
            <p className="m-0 max-w-xs text-sm leading-relaxed text-muted-foreground">
              Componentes de hardware, periféricos y ensamblaje de computadoras
              con visibilidad de stock en tiempo real.
            </p>
          </div>

          <div>
            <h2 className="m-0 font-mono text-xs font-semibold tracking-[0.12em] text-muted-foreground uppercase">
              Catálogo
            </h2>
            <ul className="mt-3 list-none space-y-2 p-0 text-sm">
              <li>
                <Link
                  href="/?category=Tarjetas+gr%C3%A1ficas#catalogo"
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Tarjetas gráficas
                </Link>
              </li>
              <li>
                <Link
                  href="/?category=Procesadores#catalogo"
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Procesadores
                </Link>
              </li>
              <li>
                <Link
                  href="/?category=Memorias#catalogo"
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Memorias DDR5
                </Link>
              </li>
              <li>
                <Link
                  href="/?category=Almacenamiento#catalogo"
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Almacenamiento NVMe
                </Link>
              </li>
            </ul>
          </div>

          <div>
            <h2 className="m-0 font-mono text-xs font-semibold tracking-[0.12em] text-muted-foreground uppercase">
              Cuenta y pedidos
            </h2>
            <ul className="mt-3 list-none space-y-2 p-0 text-sm">
              <li>
                <Link
                  href="/cart"
                  prefetch={false}
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Mi carrito
                </Link>
              </li>
              <li>
                <Link
                  href="/orders"
                  prefetch={false}
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Seguimiento de pedidos
                </Link>
              </li>
              <li>
                <Link
                  href="/waitlist"
                  prefetch={false}
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Lista de espera
                </Link>
              </li>
              <li>
                <Link
                  href="/wishlists"
                  prefetch={false}
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Mis listas guardadas
                </Link>
              </li>
              <li>
                <Link
                  href="/sign-in"
                  prefetch={false}
                  className="inline-flex min-h-8 items-center text-muted-foreground no-underline transition-colors hover:text-foreground"
                >
                  Iniciar sesión
                </Link>
              </li>
            </ul>
          </div>

          <div>
            <h2 className="m-0 font-mono text-xs font-semibold tracking-[0.12em] text-muted-foreground uppercase">
              Operación local
            </h2>
            <p className="mt-3 mb-2 text-sm text-muted-foreground">
              Guayaquil, Ecuador · Envíos nacionales
            </p>
            <p className="m-0 text-xs leading-relaxed text-muted-foreground">
              {liveCheckout
                ? "PcMasterPiece · Stock sincronizado en vivo con Tecnosmart ERP y facturación SRI Ecuador."
                : "PcMasterPiece · Entorno local de demostración sin pagos ni reservas reales."}
            </p>
            <Link
              href="/#catalogo"
              className="mt-4 inline-flex min-h-8 items-center gap-1.5 text-sm font-medium text-foreground underline underline-offset-4 hover:text-primary"
            >
              <span>Volver al catálogo</span>
              <ArrowUpIcon className="h-3.5 w-3.5" />
            </Link>
          </div>
        </div>
      </div>
    </footer>
  );
}
