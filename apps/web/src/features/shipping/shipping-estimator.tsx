"use client";

import { useEffect, useRef, useState } from "react";
import { Badge } from "@usalyt/ui/badge";
import { Card } from "@usalyt/ui/card";
import { Label } from "@usalyt/ui/label";
import {
  money,
  type ShippingEstimate,
  type ShippingZone,
} from "../../lib/contracts";

export function ShippingEstimator({
  initialEstimate,
  subtotalCents,
}: {
  initialEstimate: ShippingEstimate;
  subtotalCents: number;
}) {
  const [data, setData] = useState<ShippingEstimate>(initialEstimate);
  const [zone, setZone] = useState<ShippingZone>(initialEstimate.estimate.zone);
  const [loading, setLoading] = useState(false);
  const lastQuoted = useRef({
    zone: initialEstimate.estimate.zone,
    subtotalCents,
  });

  useEffect(() => {
    if (
      lastQuoted.current.zone === zone &&
      lastQuoted.current.subtotalCents === subtotalCents
    ) {
      return;
    }
    const controller = new AbortController();
    const params = new URLSearchParams({
      zone,
      subtotalCents: String(subtotalCents),
    });
    void fetch(`/api/storefront/shipping?${params.toString()}`, {
      signal: controller.signal,
      cache: "no-store",
    })
      .then(async (res) => {
        if (!res.ok) return;
        const next = (await res.json()) as ShippingEstimate;
        lastQuoted.current = { zone, subtotalCents };
        setData(next);
      })
      .catch(() => {
        // Ignore aborted or transient fetch failures; retain previous valid quote.
      });
    return () => controller.abort();
  }, [zone, subtotalCents]);

  const handleChange = async (nextZone: ShippingZone) => {
    setZone(nextZone);
    setLoading(true);
    try {
      const params = new URLSearchParams({
        zone: nextZone,
        subtotalCents: String(subtotalCents),
      });
      const res = await fetch(`/api/storefront/shipping?${params.toString()}`, {
        cache: "no-store",
      });
      if (res.ok) {
        const next = (await res.json()) as ShippingEstimate;
        lastQuoted.current = { zone: nextZone, subtotalCents };
        setData(next);
      }
    } finally {
      setLoading(false);
    }
  };

  const { estimate, zones } = data;

  return (
    <Card variant="subtle" className="space-y-4 rounded-[18px] p-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.12em] text-muted-foreground uppercase">
          Entrega y garantía · Ecuador
        </p>
        <Badge variant="pulse-green" className="font-mono text-[11px]">
          Garantía {estimate.warrantyMonths} meses
        </Badge>
      </div>

      <div className="space-y-1.5">
        <Label
          htmlFor={`shipping-zone-${subtotalCents}`}
          className="text-xs font-medium text-muted-foreground"
        >
          Destino o modalidad de entrega
        </Label>
        <select
          id={`shipping-zone-${subtotalCents}`}
          value={zone}
          disabled={loading}
          onChange={(e) => void handleChange(e.target.value as ShippingZone)}
          className="h-10 w-full rounded-full border border-input bg-background px-4 text-sm text-foreground"
        >
          {zones.map((item) => (
            <option key={item.zone} value={item.zone}>
              {item.label}
            </option>
          ))}
        </select>
      </div>

      <div
        aria-live="polite"
        className="grid grid-cols-1 gap-3 rounded-xl border border-border bg-card p-3.5 sm:grid-cols-2"
      >
        <div>
          <p className="m-0 font-mono text-[11px] text-muted-foreground uppercase">
            Costo referencial
          </p>
          <p className="mt-1 mb-0 font-mono text-base font-semibold text-foreground tabular-nums">
            {estimate.costCents === 0 ? "Gratis" : money(estimate.costCents)}
          </p>
          {estimate.freeShippingApplied && (
            <p className="mt-0.5 mb-0 text-[11px] text-muted-foreground">
              Envío bonificado por superar {money(estimate.freeAboveCents)}.
            </p>
          )}
        </div>
        <div>
          <p className="m-0 font-mono text-[11px] text-muted-foreground uppercase">
            Tiempo estimado
          </p>
          <p className="mt-1 mb-0 text-sm font-medium text-foreground">
            {estimate.etaLabel}
          </p>
        </div>
      </div>

      <p className="m-0 text-xs leading-relaxed text-muted-foreground">
        {estimate.warrantySummary} Tarifas referenciales calculadas por Go.
      </p>
    </Card>
  );
}
