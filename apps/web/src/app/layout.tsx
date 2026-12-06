import type { Metadata } from "next";
import Link from "next/link";
import { AppShell } from "../features/shell/app-shell";
import { Navigation, Vitals } from "../features/shell/client";
import { SiteFooter } from "../features/shell/footer";
import "@usalyt/ui/styles.css";
import "./globals.css";

export const metadata: Metadata = {
  title: {
    default: "PcMasterPiece | Hardware y ensamblaje de precisión",
    template: "%s | PcMasterPiece",
  },
  description:
    "Hardware de precisión, componentes PC y ensamblaje profesional en Guayaquil con stock verificado en USD.",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  const header = (
    <header className="sticky top-0 z-40 border-b border-border/70 bg-(--surface-paper)/95 backdrop-blur-md">
      <div className="mx-auto grid h-[68px] max-w-[1360px] grid-cols-[auto_1fr_auto] items-center gap-4 px-4 sm:px-6 lg:px-10">
        <Link
          className="inline-flex items-center text-[1.25rem] font-bold tracking-[-0.04em] text-foreground no-underline transition-opacity duration-150 hover:opacity-80"
          href="/"
        >
          pcmasterpiece
        </Link>

        <Navigation />
      </div>
    </header>
  );

  return (
    <html lang="es" data-theme="light" data-scroll-behavior="smooth">
      <body className="flex min-h-dvh flex-col bg-(--surface-paper) text-foreground antialiased">
        <a className="skip-link" href="#main">
          Saltar al contenido
        </a>

        <AppShell header={header} footer={<SiteFooter />}>
          {children}
        </AppShell>

        <Vitals />
      </body>
    </html>
  );
}
