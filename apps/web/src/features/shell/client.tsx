"use client";

import { Fragment, useEffect } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { create } from "zustand";
import { onCLS, onLCP, onINP, type Metric } from "web-vitals";
import { Button } from "@usalyt/ui/button";
import { CartIcon, UserIcon } from "./icons";

const useMenu = create<{ open: boolean; toggle: () => void; close: () => void }>(
  (set) => ({
    open: false,
    toggle: () => set((state) => ({ open: !state.open })),
    close: () => set({ open: false }),
  })
);

const navItems = [
  { href: "/#catalogo", match: "/", label: "CATÁLOGO", prefetch: undefined },
  { href: "/#categorias", match: "", label: "CATEGORÍAS", prefetch: undefined },
  { href: "/compare", match: "/compare", label: "COMPARAR", prefetch: undefined },
  { href: "/builder", match: "/builder", label: "ARMADOR PC", prefetch: undefined },
  { href: "/orders", match: "/orders", label: "MIS PEDIDOS", prefetch: false as const },
];

export function Navigation() {
  const { open, toggle, close } = useMenu();
  const pathname = usePathname();

  useEffect(() => {
    close();
  }, [pathname, close]);

  return (
    <>
      <nav
        aria-label="Principal"
        className="hidden items-center justify-center gap-4 md:flex lg:gap-6"
      >
        {navItems.map((item, index) => {
          const active =
            item.match === "/"
              ? pathname === "/" || pathname.startsWith("/products/")
              : item.match !== "" && pathname.startsWith(item.match);
          return (
            <Fragment key={item.href}>
              {index > 0 && (
                <span
                  aria-hidden="true"
                  className="h-1 w-1 rounded-full bg-hairline-graphite"
                />
              )}
              <Link
                href={item.href}
                prefetch={item.prefetch}
                aria-current={active ? "page" : undefined}
                className={
                  active
                    ? "font-mono text-[11px] font-semibold tracking-[0.1em] text-foreground underline decoration-primary decoration-2 underline-offset-8 uppercase"
                    : "font-mono text-[11px] font-medium tracking-[0.1em] text-muted-foreground no-underline transition-colors duration-150 hover:text-foreground uppercase"
                }
              >
                {item.label}
              </Link>
            </Fragment>
          );
        })}
      </nav>

      <div className="col-start-3 flex items-center justify-end gap-2">
        <div className="hidden items-center gap-2 md:flex">
          <Link
            href="/sign-in"
            prefetch={false}
            title="Perfil y acceso"
            className="bento-cta inline-flex h-[38px] w-[38px] items-center justify-center rounded-full border border-foreground/25 bg-(--surface-paper) text-foreground no-underline hover:border-foreground hover:bg-secondary"
          >
            <UserIcon className="h-[17px] w-[17px]" />
            <span className="sr-only">Perfil y acceso</span>
          </Link>
          <Link
            href="/cart"
            prefetch={false}
            title="Carrito"
            className="bento-cta inline-flex h-[38px] w-[38px] items-center justify-center rounded-full bg-(--surface-bento-charcoal) text-(--surface-paper) no-underline hover:bg-foreground"
          >
            <CartIcon className="h-[17px] w-[17px]" />
            <span className="sr-only">Carrito</span>
          </Link>
        </div>

        <Button
          type="button"
          variant="outline"
          size="sm"
          className="rounded-full border-foreground/25 bg-(--surface-paper) px-4 font-mono text-[11px] tracking-[0.08em] uppercase md:hidden"
          aria-expanded={open}
          aria-controls="store-navigation-mobile"
          onClick={toggle}
        >
          Menú
        </Button>
      </div>

      {open && (
        <div
          id="store-navigation-mobile"
          className="fixed inset-x-0 top-[68px] z-50 border-b border-border bg-(--surface-paper) px-4 py-5 shadow-md md:hidden"
        >
          <nav
            aria-label="Navegación móvil"
            className="mx-auto flex max-w-[1360px] flex-col gap-1.5"
          >
            <Link
              href="/#catalogo"
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Catálogo
            </Link>
            <Link
              href="/#categorias"
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Categorías
            </Link>
            <Link
              href="/compare"
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Comparar
            </Link>
            <Link
              href="/builder"
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Armador PC
            </Link>
            <Link
              href="/orders"
              prefetch={false}
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Mis pedidos
            </Link>
            <Link
              href="/waitlist"
              prefetch={false}
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Lista de espera
            </Link>
            <Link
              href="/wishlists"
              prefetch={false}
              onClick={close}
              className="rounded-lg px-3 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-foreground no-underline uppercase hover:bg-secondary"
            >
              Mis listas
            </Link>
            <div className="mt-2 grid grid-cols-2 gap-2.5 border-t border-border pt-3">
              <Link
                href="/sign-in"
                prefetch={false}
                onClick={close}
                className="inline-flex h-10 items-center justify-center gap-2 rounded-full border border-foreground/25 bg-(--surface-paper) font-mono text-[11px] font-medium tracking-[0.08em] text-foreground no-underline uppercase"
              >
                <UserIcon className="h-3.5 w-3.5" />
                <span>Mi cuenta</span>
              </Link>
              <Link
                href="/cart"
                prefetch={false}
                onClick={close}
                className="inline-flex h-10 items-center justify-center gap-2 rounded-full bg-(--surface-bento-charcoal) font-mono text-[11px] font-medium tracking-[0.08em] text-(--surface-paper) no-underline uppercase"
              >
                <CartIcon className="h-3.5 w-3.5" />
                <span>Carrito</span>
              </Link>
            </div>
          </nav>
        </div>
      )}
    </>
  );
}

export function Vitals() {
  useEffect(() => {
    const record = (metric: Metric) => {
      document.documentElement.dataset[`vital${metric.name}`] = String(
        Math.round(metric.value * 1000) / 1000
      );
    };
    onLCP(record, { reportAllChanges: true });
    onCLS(record, { reportAllChanges: true });
    onINP(record, { reportAllChanges: true });
  }, []);
  return null;
}
