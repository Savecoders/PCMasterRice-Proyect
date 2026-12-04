"use client";

import Link from "next/link";
import type { ComponentProps, ReactNode } from "react";
import { buttonVariants, type ButtonProps } from "@usalyt/ui/button";

export interface ButtonLinkProps {
  href: string;
  variant?: ButtonProps["variant"];
  size?: ButtonProps["size"];
  className?: string;
  prefetch?: ComponentProps<typeof Link>["prefetch"];
  onClick?: () => void;
  children: ReactNode;
}

export function ButtonLink({
  href,
  variant,
  size,
  className,
  prefetch,
  onClick,
  children,
}: ButtonLinkProps) {
  const classes = buttonVariants({ variant, size, className });
  if (href.startsWith("#")) {
    return (
      <a href={href} onClick={onClick} className={classes}>
        {children}
      </a>
    );
  }
  return (
    <Link href={href} prefetch={prefetch} onClick={onClick} className={classes}>
      {children}
    </Link>
  );
}
