import { Skeleton } from "@usalyt/ui/skeleton";

export default function Loading() {
  return (
    <div className="space-y-8" aria-busy="true">
      <div className="space-y-2">
        <p className="m-0 font-mono text-xs tracking-[0.12em] text-muted-foreground uppercase">
          PCMASTERPIECE / CARGANDO
        </p>
        <output className="block text-sm text-muted-foreground">
          Preparando catálogo y existencias…
        </output>
      </div>

      <Skeleton className="h-[260px] w-full rounded-[24px]" />

      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 6 }).map((_, index) => (
          <div
            key={index}
            className="space-y-3 rounded-[18px] border border-border bg-card p-5"
          >
            <Skeleton className="h-44 w-full rounded-xl" />
            <Skeleton className="h-4 w-28" />
            <Skeleton className="h-6 w-3/4" />
            <Skeleton className="h-4 w-full" />
          </div>
        ))}
      </div>
    </div>
  );
}
