import type { ReactNode } from "react";

type HeadingTag = "p" | "h2" | "h3" | "h4";

/**
 * Semantic alert title matching @usalyt/ui AlertTitle styling without emitting
 * a hardcoded <h5> that skips heading levels for screen readers.
 */
export function AlertHeading({
  as: Tag = "p",
  className = "",
  children,
}: {
  as?: HeadingTag;
  className?: string;
  children: ReactNode;
}) {
  return (
    <Tag
      data-slot="alert-title"
      className={`m-0 mb-1.5 text-sm font-semibold leading-none tracking-tight text-balance ${className}`.trim()}
    >
      {children}
    </Tag>
  );
}
