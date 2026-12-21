"use client";

import { useState, type FormEvent, type ReactNode } from "react";
import Image from "next/image";
import Link from "next/link";
import { createAuthClient } from "better-auth/react";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Button } from "@usalyt/ui/button";
import { Checkbox } from "@usalyt/ui/checkbox";
import { Input } from "@usalyt/ui/input";
import { Label } from "@usalyt/ui/label";
import { Separator } from "@usalyt/ui/separator";
import { accountHref, authReturnPath, type AccountIntent } from "../../lib/auth-navigation";
import { socialProviders, type SocialProvider } from "../../lib/social-providers";
import {
  BrandLockup,
  BrandMonolith,
  FacebookIcon,
  GoogleIcon,
  LinkedInIcon,
  LockIcon,
  MailIcon,
  UserFieldIcon,
} from "./brand-logo";

const authClient = createAuthClient();
const socialFailure = "No pudimos completar el acceso con ese proveedor. Inténtalo de nuevo.";

const providerMeta: Record<SocialProvider, { label: string; icon: ReactNode }> = {
  google: { label: "Google", icon: <GoogleIcon className="size-5" /> },
  linkedin: { label: "LinkedIn", icon: <LinkedInIcon className="size-[19px]" /> },
  facebook: { label: "Facebook", icon: <FacebookIcon className="size-[22px]" /> },
};

const showcaseThumbs = [
  { src: "/images/gpu-4060.jpg", alt: "Tarjeta gráfica" },
  { src: "/images/cpu-7600.jpg", alt: "Procesador" },
  { src: "/images/ram-32g.jpg", alt: "Memoria DDR5" },
] as const;

export function SignIn({
  intent,
  next,
  enabledProviders,
  signedIn,
  socialError,
}: {
  intent: AccountIntent;
  next?: string | string[];
  enabledProviders: readonly SocialProvider[];
  signedIn: boolean;
  socialError: boolean;
}) {
  const [message, setMessage] = useState(socialError ? socialFailure : "");
  const [pending, setPending] = useState<SocialProvider | "email" | "sign-out" | null>(null);
  const [remember, setRemember] = useState(false);

  const registering = intent === "register";
  const returnTo = authReturnPath(next);
  const enabledSet = new Set<SocialProvider>(enabledProviders);
  const allSocialEnabled = socialProviders.every((provider) => enabledSet.has(provider));
  const title = signedIn ? "Tu cuenta" : registering ? "Crear cuenta" : "Iniciar sesión";

  async function submitEmail(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const fields = new FormData(event.currentTarget);
    const email = String(fields.get("email") ?? "").trim();
    const password = String(fields.get("password") ?? "");
    setPending("email");
    setMessage("");
    try {
      const result = registering
        ? await authClient.signUp.email({
            name: String(fields.get("name") ?? "").trim(),
            email,
            password,
            callbackURL: returnTo,
          })
        : await authClient.signIn.email({
            email,
            password,
            callbackURL: returnTo,
            rememberMe: remember,
          });
      if (!result.error) {
        window.location.assign(returnTo);
        return;
      }
      setMessage(
        result.error.status === 429
          ? "Demasiados intentos. Espera un momento y vuelve a intentarlo."
          : !registering && result.error.status === 401
            ? "El correo o la contraseña no son correctos."
            : registering && result.error.status === 422
              ? "No pudimos crear la cuenta. Si ya tienes una, inicia sesión."
              : "No pudimos completar el acceso. Revisa los datos e inténtalo de nuevo.",
      );
    } catch {
      setMessage("No pudimos conectar con el servicio de acceso. Inténtalo de nuevo.");
    } finally {
      setPending(null);
    }
  }

  async function signInSocial(provider: SocialProvider) {
    if (!enabledSet.has(provider) || pending) return;
    setPending(provider);
    setMessage("");
    try {
      const result = await authClient.signIn.social({
        provider,
        callbackURL: returnTo,
        errorCallbackURL: accountHref(intent, next, true),
      });
      if (result.error) setMessage(socialFailure);
    } catch {
      setMessage(socialFailure);
    } finally {
      setPending(null);
    }
  }

  async function signOut() {
    if (pending) return;
    setPending("sign-out");
    setMessage("");
    try {
      const result = await authClient.signOut();
      if (!result.error) window.location.assign(accountHref("sign-in"));
      else setMessage("No pudimos cerrar la sesión. Inténtalo de nuevo.");
    } catch {
      setMessage("No pudimos cerrar la sesión. Inténtalo de nuevo.");
    } finally {
      setPending(null);
    }
  }

  return (
    <section
      className="mx-auto flex min-h-dvh w-full max-w-[1280px] items-center px-4 py-6 sm:px-8 lg:px-10 lg:py-8"
      aria-labelledby="account-title"
    >
      <div className="grid w-full items-stretch gap-8 md:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)] lg:gap-12">
        <div className="mx-auto flex w-full max-w-[390px] flex-col justify-center gap-6 py-4 sm:px-2 lg:py-8">
          <div className="space-y-5">
            <Link
              href="/"
              aria-label="PcMasterPiece — Volver al catálogo"
              className="inline-flex rounded-lg no-underline transition-opacity duration-150 hover:opacity-80"
            >
              <BrandLockup />
            </Link>

            <div className="space-y-1.5">
              <h1
                id="account-title"
                className="m-0 text-3xl leading-tight font-semibold tracking-[-0.03em] text-foreground sm:text-4xl"
              >
                {title}
              </h1>
              {signedIn && (
                <p className="m-0 text-sm leading-relaxed text-[#4a4945]">
                  Tu sesión de PcMasterPiece está activa en este navegador.
                </p>
              )}
            </div>
          </div>

          {signedIn ? (
            <div className="flex flex-col gap-4">
              <Link
                href={returnTo}
                className="inline-flex min-h-11 w-full items-center justify-center rounded-xl bg-[#141415] px-5 text-sm font-medium text-white no-underline transition-colors duration-150 hover:bg-[#262629]"
              >
                Continuar a la tienda
              </Link>
              <Button
                type="button"
                variant="outline"
                size="lg"
                className="min-h-11 w-full rounded-xl bg-(--surface-paper)"
                loading={pending === "sign-out"}
                loadingLabel="Cerrando sesión"
                disabled={pending !== null}
                onClick={signOut}
              >
                {pending === "sign-out" ? "Cerrando sesión…" : "Cerrar sesión"}
              </Button>
            </div>
          ) : (
            <>
              <form
                method="post"
                onSubmit={submitEmail}
                className="grid gap-4"
                aria-busy={pending === "email"}
              >
                {registering && (
                  <div className="grid gap-1.5">
                    <Label htmlFor="account-name" className="text-sm font-medium text-foreground">
                      Nombre
                    </Label>
                    <div className="relative">
                      <span className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-[#4a4945]">
                        <UserFieldIcon className="size-[17px]" />
                      </span>
                      <Input
                        id="account-name"
                        name="name"
                        autoComplete="name"
                        required
                        maxLength={100}
                        inputSize="lg"
                        placeholder="Tu nombre completo"
                        className="h-11 rounded-xl border-border/80 bg-(--surface-paper) pl-10 text-sm shadow-[0_1px_2px_rgba(18,18,19,0.03)] placeholder:text-[#5c5b55]"
                      />
                    </div>
                  </div>
                )}

                <div className="grid gap-1.5">
                  <Label htmlFor="account-email" className="text-sm font-medium text-foreground">
                    Correo electrónico
                  </Label>
                  <div className="relative">
                    <span className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-[#4a4945]">
                      <MailIcon className="size-[17px]" />
                    </span>
                    <Input
                      id="account-email"
                      name="email"
                      type="email"
                      autoComplete={registering ? "email" : "username"}
                      required
                      maxLength={254}
                      inputSize="lg"
                      placeholder="nombre@correo.com"
                      className="h-11 rounded-xl border-border/80 bg-(--surface-paper) pl-10 text-sm shadow-[0_1px_2px_rgba(18,18,19,0.03)] placeholder:text-[#5c5b55]"
                    />
                  </div>
                </div>

                <div className="grid gap-1.5">
                  <Label htmlFor="account-password" className="text-sm font-medium text-foreground">
                    Contraseña
                  </Label>
                  <div className="relative">
                    <span className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-[#4a4945]">
                      <LockIcon className="size-[17px]" />
                    </span>
                    <Input
                      id="account-password"
                      name="password"
                      type="password"
                      autoComplete={registering ? "new-password" : "current-password"}
                      required
                      minLength={registering ? 12 : undefined}
                      maxLength={128}
                      inputSize="lg"
                      placeholder="••••••••••••"
                      aria-describedby={registering ? "password-hint" : undefined}
                      className="h-11 rounded-xl border-border/80 bg-(--surface-paper) pl-10 text-sm shadow-[0_1px_2px_rgba(18,18,19,0.03)] placeholder:text-[#5c5b55]"
                    />
                  </div>
                  {registering && (
                    <p id="password-hint" className="m-0 text-xs text-[#4a4945]">
                      Usa al menos 12 caracteres.
                    </p>
                  )}
                </div>

                {!registering && (
                  <div className="flex items-center gap-2.5 pt-0.5">
                    <Checkbox
                      id="account-remember"
                      name="remember"
                      checked={remember}
                      onCheckedChange={(checked) => setRemember(Boolean(checked))}
                      className="border-[#5c5b55] bg-(--surface-paper) data-[checked]:border-[#141415] data-[checked]:bg-[#141415] data-[checked]:text-white"
                    />
                    <Label
                      htmlFor="account-remember"
                      className="cursor-pointer text-sm font-normal text-[#3c3b37]"
                    >
                      Mantener mi sesión
                    </Label>
                  </div>
                )}

                <Button
                  type="submit"
                  size="lg"
                  loading={pending === "email"}
                  loadingLabel={registering ? "Creando cuenta" : "Iniciando sesión"}
                  disabled={pending !== null}
                  className="mt-1 min-h-11 w-full rounded-xl bg-[#141415] text-sm font-medium text-white hover:bg-[#262629] active:bg-[#0b0b0d]"
                >
                  {pending === "email"
                    ? registering
                      ? "Creando cuenta…"
                      : "Iniciando sesión…"
                    : title}
                </Button>
              </form>

              <nav aria-label="Opciones de cuenta" className="grid gap-1.5 text-sm">
                <p className="m-0 text-[#4a4945]">
                  {registering ? (
                    <>
                      ¿Ya tienes una cuenta?{" "}
                      <Link
                        href={accountHref("sign-in", next)}
                        className="font-semibold text-foreground underline decoration-foreground/35 underline-offset-4 transition-colors hover:decoration-foreground"
                      >
                        Iniciar sesión
                      </Link>
                    </>
                  ) : (
                    <>
                      ¿No tienes una cuenta?{" "}
                      <Link
                        href={accountHref("register", next)}
                        className="font-semibold text-foreground underline decoration-foreground/35 underline-offset-4 transition-colors hover:decoration-foreground"
                      >
                        Crear cuenta
                      </Link>
                    </>
                  )}
                </p>
                <p className="m-0">
                  <Link
                    href="/"
                    className="font-medium text-foreground underline decoration-foreground/35 underline-offset-4 transition-colors hover:decoration-foreground"
                  >
                    Ver catálogo
                  </Link>
                </p>
              </nav>

              <div className="space-y-3 pt-1">
                <div className="flex items-center gap-3">
                  <Separator className="flex-1" />
                  <span className="text-xs font-medium text-[#4a4945]">
                    {registering ? "O regístrate con" : "O continúa con"}
                  </span>
                  <Separator className="flex-1" />
                </div>

                <fieldset className="m-0 border-0 p-0">
                  <legend className="sr-only">
                    {registering ? "Registro con redes sociales" : "Ingreso con redes sociales"}
                  </legend>
                  <div className="flex items-center gap-3.5">
                    {socialProviders.map((provider) => {
                      const isEnabled = enabledSet.has(provider);
                      const actionLabel = `${registering ? "Crear cuenta con" : "Continuar con"} ${providerMeta[provider].label}`;
                      return (
                        <Button
                          key={provider}
                          type="button"
                          variant="outline"
                          size="icon"
                          aria-label={actionLabel}
                          aria-describedby={!isEnabled ? "social-auth-status" : undefined}
                          title={
                            isEnabled
                              ? actionLabel
                              : `${providerMeta[provider].label} disponible al configurar credenciales OAuth`
                          }
                          loading={pending === provider}
                          loadingLabel={`Conectando con ${providerMeta[provider].label}`}
                          disabled={!isEnabled || pending !== null}
                          onClick={() => signInSocial(provider)}
                          className="size-12 rounded-full border-border/80 bg-(--surface-paper) shadow-[0_1px_2px_rgba(18,18,19,0.04)] hover:border-foreground/30 hover:bg-(--surface-paper) disabled:cursor-not-allowed disabled:opacity-100"
                        >
                          <span className={isEnabled ? "inline-flex" : "inline-flex opacity-70"}>
                            {providerMeta[provider].icon}
                          </span>
                        </Button>
                      );
                    })}
                  </div>
                </fieldset>

                {!allSocialEnabled && (
                  <p id="social-auth-status" className="m-0 text-xs leading-relaxed text-[#4a4945]">
                    Acceso con Google, LinkedIn y Facebook disponible al configurar credenciales
                    OAuth locales.
                  </p>
                )}
              </div>
            </>
          )}

          <div aria-live="polite" className="empty:hidden">
            {message && (
              <Alert variant="destructive" className="rounded-xl">
                <AlertDescription>{message}</AlertDescription>
              </Alert>
            )}
          </div>
        </div>

        <aside
          aria-label="Resumen de PcMasterPiece"
          className="relative hidden min-h-[600px] flex-col justify-between overflow-hidden rounded-[28px] bg-(--surface-auth-obsidian) p-9 text-white md:flex lg:min-h-[660px] lg:p-11"
        >
          {/* Subtle full-bleed diagonal Gunmetal Graphite light slashes */}
          <svg
            viewBox="0 0 600 720"
            preserveAspectRatio="none"
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 h-full w-full"
          >
            <defs>
              <linearGradient
                id="pcm-beam-main"
                x1="600"
                y1="0"
                x2="240"
                y2="380"
                gradientUnits="userSpaceOnUse"
              >
                <stop offset="0%" stopColor="#5d5d5f" stopOpacity="0.45" />
                <stop offset="55%" stopColor="#272729" stopOpacity="0.18" />
                <stop offset="100%" stopColor="#0b0b0d" stopOpacity="0" />
              </linearGradient>
              <linearGradient
                id="pcm-beam-hairline"
                x1="600"
                y1="420"
                x2="430"
                y2="610"
                gradientUnits="userSpaceOnUse"
              >
                <stop offset="0%" stopColor="#5d5d5f" stopOpacity="0.5" />
                <stop offset="100%" stopColor="#0b0b0d" stopOpacity="0" />
              </linearGradient>
            </defs>
            <polygon points="560,0 600,0 600,48 280,390 250,362" fill="url(#pcm-beam-main)" />
            <line
              x1="600"
              y1="428"
              x2="452"
              y2="590"
              stroke="url(#pcm-beam-hairline)"
              strokeWidth="1.25"
            />
          </svg>

          <div className="relative z-10 flex flex-1 items-center justify-center py-4">
            <BrandMonolith className="h-auto w-[195px] lg:w-[230px]" />
          </div>

          <div className="relative z-10 space-y-6">
            <div className="space-y-3">
              <h2 className="m-0 text-3xl leading-tight font-semibold tracking-[-0.03em] text-white lg:text-4xl">
                {registering ? "Tu próximo equipo, a tu ritmo." : "Bienvenido a PcMasterPiece"}
              </h2>
              <p className="m-0 max-w-[44ch] text-sm leading-relaxed text-[#c9c7bf]">
                Hardware de precisión y ensamblaje en Guayaquil con stock verificado en tiempo real
                y precios en USD calculados directamente en servidor.
              </p>
              <p className="m-0 text-sm font-medium text-[#e7e5df]">
                Carrito persistente y seguimiento transparente de cada pedido.
              </p>
            </div>

            {/* Sculpted recessed charcoal showcase card with curved top-right notch */}
            <div className="relative overflow-hidden">
              <svg
                viewBox="0 0 460 168"
                preserveAspectRatio="none"
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 h-full w-full"
              >
                <path
                  d="M 22 0 H 352 Q 374 0 374 22 V 28 Q 374 50 396 50 H 438 Q 460 50 460 72 V 146 Q 460 168 438 168 H 22 Q 0 168 0 146 V 22 Q 0 0 22 0 Z"
                  fill="#272729"
                />
              </svg>

              <div className="relative z-10 flex flex-col justify-between gap-5 px-6 py-6 lg:px-7 lg:py-7">
                <p className="m-0 max-w-[23ch] text-lg leading-snug font-semibold tracking-[-0.02em] text-white">
                  Stock real y alternativas compatibles sin sorpresas
                </p>

                <div className="flex items-end justify-between gap-4">
                  <p className="m-0 max-w-[28ch] text-xs leading-relaxed text-[#cfcdc5]">
                    Revisa disponibilidad por SKU, fechas estimadas de reposición y el estado exacto
                    de tu compra desde un solo lugar.
                  </p>

                  <div className="flex shrink-0 items-center -space-x-2">
                    {showcaseThumbs.map((item) => (
                      <span
                        key={item.src}
                        className="relative inline-block size-8 overflow-hidden rounded-full ring-2 ring-[#272729]"
                      >
                        <Image
                          src={item.src}
                          alt={item.alt}
                          fill
                          sizes="32px"
                          className="object-cover"
                        />
                      </span>
                    ))}
                    <span className="relative inline-flex size-8 items-center justify-center rounded-full bg-[#141415] text-xs font-semibold text-white tabular-nums ring-2 ring-[#272729]">
                      +3
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
