"use client";

import type { ReactNode } from "react";
import { usePathname } from "next/navigation";
import { CompareTray } from "../catalog/compare-client";

const AUTH_ROUTES = new Set(["/sign-in", "/register"]);

export function AppShell({
  header,
  footer,
  children,
}: {
  header: ReactNode;
  footer: ReactNode;
  children: ReactNode;
}) {
  const pathname = usePathname();
  const isAuthRoute = AUTH_ROUTES.has(pathname);

  if (isAuthRoute) {
    return (
      <main
        id="main"
        className="flex min-h-dvh w-full flex-1 flex-col bg-(--surface-auth-canvas)"
      >
        {children}
      </main>
    );
  }

  return (
    <>
      {header}
      <main
        id="main"
        className="mx-auto w-full max-w-[1360px] flex-1 px-4 pt-5 pb-12 sm:px-6 lg:px-10 lg:pt-6 lg:pb-16"
      >
        {children}
      </main>
      {footer}
      <CompareTray />
    </>
  );
}
