"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Badge } from "@usalyt/ui/badge";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@usalyt/ui/command";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@usalyt/ui/dialog";
import { Kbd } from "@usalyt/ui/kbd";
import { money, type Product } from "../../lib/contracts";

export function CommandSearch() {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Product[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setOpen((prev) => !prev);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  useEffect(() => {
    if (!open) return;
    const controller = new AbortController();
    const timer = setTimeout(async () => {
      setLoading(true);
      try {
        const params = new URLSearchParams();
        if (query.trim()) params.set("q", query.trim());
        const res = await fetch(`/api/storefront/search?${params.toString()}`, {
          signal: controller.signal,
          cache: "no-store",
        });
        if (!res.ok) {
          setResults([]);
          return;
        }
        const data = (await res.json()) as { items?: Product[] };
        setResults(Array.isArray(data.items) ? data.items : []);
      } catch {
        if (!controller.signal.aborted) setResults([]);
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }, 140);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [open, query]);

  const navigate = (href: string) => {
    setOpen(false);
    router.push(href);
  };

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-keyshortcuts="Control+K Meta+K"
        className="bento-cta inline-flex h-[38px] cursor-pointer items-center gap-2 rounded-full border border-foreground/20 bg-(--surface-paper) px-3 font-mono text-[11px] font-medium text-muted-foreground transition-colors hover:border-foreground hover:text-foreground"
      >
        <span>Buscar</span>
        <span className="sr-only"> rápido</span>
        <Kbd className="hidden sm:inline-flex">⌘K</Kbd>
      </button>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent
          closeLabel="Cerrar búsqueda rápida"
          className="max-w-xl overflow-hidden rounded-[22px] p-0"
        >
          <DialogHeader className="sr-only">
            <DialogTitle>Búsqueda rápida del catálogo</DialogTitle>
            <DialogDescription>
              Filtra componentes, headsets, periféricos y monitores servidos
              desde Go.
            </DialogDescription>
          </DialogHeader>

          <Command shouldFilter={false} label="Búsqueda instantánea">
            <CommandInput
              value={query}
              onValueChange={setQuery}
              placeholder="Buscar por SKU, marca, modelo o categoría..."
            />
            <CommandList className="max-h-[380px]">
              <CommandEmpty>
                {loading
                  ? "Consultando catálogo en Go..."
                  : "No encontramos productos para esa búsqueda."}
              </CommandEmpty>

              {results.length > 0 && (
                <CommandGroup heading="Productos en catálogo">
                  {results.map((product) => (
                    <CommandItem
                      key={product.sku}
                      value={`${product.sku} ${product.name}`}
                      onSelect={() =>
                        navigate(`/products/${encodeURIComponent(product.sku)}`)
                      }
                      className="flex cursor-pointer items-center justify-between gap-3 py-2.5"
                    >
                      <div className="min-w-0">
                        <p className="m-0 truncate text-sm font-medium text-foreground">
                          {product.name}
                        </p>
                        <p className="m-0 font-mono text-[11px] text-muted-foreground uppercase">
                          {product.brand || "PcMasterPiece"} · {product.category}{" "}
                          · {product.sku}
                        </p>
                      </div>
                      <div className="flex shrink-0 items-center gap-2">
                        <Badge
                          variant={
                            product.availableQty > 0
                              ? "pulse-green"
                              : "signal-teal"
                          }
                          className="font-mono text-[11px] tabular-nums"
                        >
                          {product.availableQty > 0
                            ? `${product.availableQty} uds.`
                            : "Sin stock"}
                        </Badge>
                        <span className="font-mono text-xs font-semibold text-foreground tabular-nums">
                          {money(product.priceCents)}
                        </span>
                      </div>
                    </CommandItem>
                  ))}
                </CommandGroup>
              )}

              <CommandGroup heading="Accesos rápidos">
                <CommandItem
                  value="armador-pc"
                  onSelect={() => navigate("/builder")}
                  className="cursor-pointer"
                >
                  Armador guiado de PC (/builder)
                </CommandItem>
                <CommandItem
                  value="comparador-tecnico"
                  onSelect={() => navigate("/compare")}
                  className="cursor-pointer"
                >
                  Comparador técnico (/compare)
                </CommandItem>
                <CommandItem
                  value="listas-guardadas"
                  onSelect={() => navigate("/wishlists")}
                  className="cursor-pointer"
                >
                  Mis listas guardadas (/wishlists)
                </CommandItem>
              </CommandGroup>
            </CommandList>
          </Command>
        </DialogContent>
      </Dialog>
    </>
  );
}
