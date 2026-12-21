import Image from "next/image";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { AspectRatio } from "@usalyt/ui/aspect-ratio";
import { Card } from "@usalyt/ui/card";
import { Separator } from "@usalyt/ui/separator";
import { api, CommerceError, errorMessage } from "../../lib/api";
import { currentSubject } from "../../lib/auth";
import {
  bundleListSchema,
  formatSpecLabel,
  money,
  productCommunitySchema,
  productSchema,
  shippingEstimateSchema,
  waitlistSubscriptionSchema,
  wishlistListSchema,
  type Bundle,
  type ProductCommunity,
  type ShippingEstimate,
  type WaitlistSubscription,
  type Wishlist,
} from "../../lib/contracts";
import { CartForm } from "../cart/forms";
import { ProductCommunitySection } from "../reviews/community-section";
import { ShippingEstimator } from "../shipping/shipping-estimator";
import { AlertHeading } from "../shell/alert-heading";
import { ProductWaitlistPanel } from "../waitlist/waitlist-panel";
import { BundleShelf, SaveToWishlistPanel } from "../wishlists/components";
import { Availability, formatRestockDate } from "./catalog";
import { CompareToggleButton } from "./compare-client";
import { productVisual } from "./media";

export async function ProductDetail({ sku }: { sku: string }) {
  let product;
  try {
    product = await api(
      `/v1/catalog/${encodeURIComponent(sku)}`,
      productSchema
    );
  } catch (error) {
    if (error instanceof CommerceError && error.code === "not_found") {
      notFound();
    }
    return (
      <Alert variant="destructive" role="alert">
        <AlertHeading>No pudimos cargar este producto</AlertHeading>
        <AlertDescription>{errorMessage(error)}</AlertDescription>
      </Alert>
    );
  }

  const subject = await currentSubject();
  let waitlistSubscription: WaitlistSubscription | null = null;
  let userWishlists: Wishlist[] = [];
  let relatedBundles: Bundle[] = [];
  let shippingEstimate: ShippingEstimate | null = null;
  let community: ProductCommunity = {
    sku: product.sku,
    reviewCount: 0,
    averageRating: null,
    viewerCanReview: false,
    viewerHasReviewed: false,
    reviews: [],
    questions: [],
  };

  try {
    const res = await api(
      `/v1/bundles?sku=${encodeURIComponent(product.sku)}`,
      bundleListSchema
    );
    relatedBundles = res.items;
  } catch {
    relatedBundles = [];
  }

  try {
    shippingEstimate = await api(
      `/v1/shipping/estimate?zone=guayaquil_pickup&subtotalCents=${product.priceCents}`,
      shippingEstimateSchema
    );
  } catch {
    shippingEstimate = null;
  }

  try {
    community = await api(
      `/v1/catalog/${encodeURIComponent(product.sku)}/community`,
      productCommunitySchema,
      subject ? { subject } : undefined
    );
  } catch {
    // Keep empty verified community fallback when Go community endpoint is unavailable.
  }

  if (subject) {
    try {
      const wlRes = await api("/v1/wishlists", wishlistListSchema, { subject });
      userWishlists = wlRes.items;
    } catch {
      userWishlists = [];
    }
    if (product.availableQty === 0) {
      try {
        waitlistSubscription = await api(
          `/v1/waitlist/${encodeURIComponent(product.sku)}`,
          waitlistSubscriptionSchema,
          { subject }
        );
      } catch {
        waitlistSubscription = null;
      }
    }
  }

  const visual = productVisual(product.sku, product.category, product.name);
  const specs = [
    { label: "SKU", value: product.sku, sub: "Código maestro" },
    { label: "MARCA", value: product.brand || "PcMasterPiece", sub: product.category },
    {
      label: "DISPONIBILIDAD",
      value:
        product.availableQty > 0
          ? `${product.availableQty} uds.`
          : "Sin stock",
      sub: product.availableQty > 0 ? "Despacho inmediato" : "Agotado en bodega",
    },
    {
      label: "REPOSICIÓN",
      value: product.restockEta ? formatRestockDate(product.restockEta) : "En stock",
      sub: product.restockEta ? "Fecha estimada" : "Sin espera",
    },
    { label: "GARANTÍA", value: "1 año", sub: "Soporte PcMasterPiece" },
  ];
  const technicalSpecs = Object.entries(product.specs).sort(([a], [b]) =>
    formatSpecLabel(a).localeCompare(formatSpecLabel(b), "es")
  );

  return (
    <div className="space-y-10">
      <nav
        aria-label="Ruta de navegación"
        className="flex flex-wrap items-center gap-2 font-mono text-xs text-muted-foreground"
      >
        <Link href="/" className="inline-flex min-h-8 items-center text-foreground no-underline hover:text-primary">
          ← Catálogo
        </Link>
        <span aria-hidden="true">/</span>
        <Link
          href={`/?category=${encodeURIComponent(product.category)}#catalogo`}
          className="inline-flex min-h-8 items-center text-muted-foreground no-underline hover:text-foreground"
        >
          {product.category}
        </Link>
        <span aria-hidden="true">/</span>
        <span className="text-foreground">{product.sku}</span>
      </nav>

      <div className="grid grid-cols-1 items-start gap-10 lg:grid-cols-[1.08fr_0.92fr] lg:gap-12">
        <Card
          variant="subtle"
          className="relative overflow-hidden rounded-[22px] p-0"
        >
          <div
            className="bg-graphite-dots pointer-events-none absolute inset-0 opacity-40"
            aria-hidden="true"
          />
          <AspectRatio ratio={4 / 3}>
            <Image
              src={visual.src}
              alt={visual.alt}
              fill
              priority
              sizes="(max-width: 1024px) 100vw, 680px"
              className="object-contain p-6 sm:p-10"
            />
          </AspectRatio>
          <span className="absolute right-4 bottom-4 rounded-full border border-border bg-card/90 px-3 py-1 font-mono text-[11px] text-muted-foreground">
            {product.sku}
          </span>
        </Card>

        <section className="space-y-6">
          <div className="space-y-3">
            <p className="m-0 font-mono text-xs tracking-[0.12em] text-muted-foreground uppercase">
              {product.category} · {product.sku}
            </p>
            <h1 className="m-0 text-3xl leading-[1.08] font-semibold tracking-[-0.035em] text-foreground sm:text-4xl">
              {product.name}
            </h1>
            <p className="m-0 max-w-[54ch] text-base leading-relaxed text-muted-foreground">
              {product.description}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            <Availability product={product} />
            <CompareToggleButton sku={product.sku} name={product.name} />
          </div>

          <div className="rounded-[18px] border border-border bg-card p-6 shadow-(--shadow-subtle-2)">
            <p className="m-0 font-mono text-xs tracking-[0.1em] text-muted-foreground uppercase">
              Precio unitario (USD)
            </p>
            <p className="mt-1 mb-0 font-mono text-3xl font-semibold tracking-[-0.03em] text-foreground tabular-nums">
              {money(product.priceCents)}
            </p>

            <Separator className="my-5" />

            {product.availableQty > 0 ? (
              <CartForm sku={product.sku} add />
            ) : (
              <>
                <Alert variant="warning">
                  <AlertHeading>Sin disponibilidad inmediata</AlertHeading>
                  <AlertDescription>
                    Este producto no está disponible por ahora.
                    {product.restockEta && (
                      <>
                        {" "}
                        Reposición estimada:{" "}
                        <strong>{formatRestockDate(product.restockEta)}</strong>.
                      </>
                    )}
                  </AlertDescription>
                </Alert>
                <ProductWaitlistPanel
                  sku={product.sku}
                  productName={product.name}
                  initialSubscription={waitlistSubscription}
                  signedIn={Boolean(subject)}
                />
              </>
            )}

            <p className="mt-4 mb-0 text-xs text-muted-foreground">
              El precio y la disponibilidad se verifican en Go al crear el
              pedido.
            </p>
          </div>

          <SaveToWishlistPanel
            sku={product.sku}
            wishlists={userWishlists}
            signedIn={Boolean(subject)}
          />

          {shippingEstimate && (
            <ShippingEstimator
              initialEstimate={shippingEstimate}
              subtotalCents={product.priceCents}
            />
          )}

          {product.alternatives.length > 0 && (
            <Card variant="subtle" className="rounded-[18px] p-5">
              <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.12em] text-muted-foreground uppercase">
                Alternativas compatibles recomendadas
              </p>
              <p className="mt-1 mb-4 text-sm text-muted-foreground">
                Opciones de la misma línea disponibles para continuar tu compra
                sin esperar reposición.
              </p>
              <ul className="m-0 flex list-none flex-wrap gap-2.5 p-0">
                {product.alternatives.map((altSku) => (
                  <li key={altSku} className="flex flex-wrap items-center gap-2">
                    <Link
                      href={`/products/${encodeURIComponent(altSku)}`}
                      className="inline-flex items-center gap-2 rounded-full border border-border bg-card px-4 py-2 font-mono text-xs font-semibold text-foreground no-underline transition-colors hover:border-hairline-strong hover:text-primary"
                    >
                      <span>{altSku}</span>
                      <span aria-hidden="true">→</span>
                    </Link>
                    <Link
                      href={`/compare?skus=${encodeURIComponent(`${product.sku},${altSku}`)}`}
                      className="inline-flex items-center rounded-full px-3 py-2 text-xs font-medium text-muted-foreground underline underline-offset-4 hover:text-foreground"
                    >
                      Comparar lado a lado
                    </Link>
                  </li>
                ))}
              </ul>
            </Card>
          )}
        </section>
      </div>

      <section
        aria-label="Especificaciones técnicas"
        className="overflow-hidden rounded-[18px] border border-border bg-card shadow-(--shadow-subtle-2)"
      >
        <div className="grid grid-cols-1 lg:grid-cols-[210px_repeat(5,1fr)]">
          <div className="flex flex-col justify-center bg-inverse-canvas px-6 py-5 text-inverse-ink">
            <span className="font-mono text-[11px] tracking-[0.16em] text-signal-orange uppercase">
              Ficha hardware
            </span>
            <h2 className="mt-1 mb-0 text-sm font-semibold tracking-[0.06em] text-inverse-ink uppercase">
              Especificaciones técnicas
            </h2>
          </div>

          {specs.map((spec) => (
            <div
              key={spec.label}
              className="border-t border-border px-5 py-4 lg:border-t-0 lg:border-l"
            >
              <p className="m-0 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
                {spec.label}
              </p>
              <p className="mt-1.5 mb-0 font-mono text-sm font-semibold text-foreground tabular-nums">
                {spec.value}
              </p>
              <p className="mt-0.5 mb-0 text-xs text-muted-foreground">
                {spec.sub}
              </p>
            </div>
          ))}
        </div>

        {technicalSpecs.length > 0 && (
          <dl className="m-0 grid grid-cols-1 border-t border-border sm:grid-cols-2 lg:grid-cols-3">
            {technicalSpecs.map(([key, value]) => (
              <div
                key={key}
                className="border-b border-border px-6 py-4 sm:odd:border-r lg:border-r lg:nth-[3n]:border-r-0"
              >
                <dt className="font-mono text-[11px] font-medium tracking-[0.08em] text-muted-foreground uppercase">
                  {formatSpecLabel(key)}
                </dt>
                <dd className="mt-1 mb-0 text-sm font-medium text-foreground">
                  {value}
                </dd>
              </div>
            ))}
          </dl>
        )}
      </section>

      <BundleShelf
        bundles={relatedBundles}
        heading="Ahorra llevándolo en combo"
        nextPath={`/products/${encodeURIComponent(product.sku)}`}
      />

      <ProductCommunitySection
        community={community}
        signedIn={Boolean(subject)}
      />
    </div>
  );
}
