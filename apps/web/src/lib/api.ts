import "server-only";
import { SignJWT } from "jose";
import { z } from "zod";
import { loopbackURL, strongSecret } from "./security";
import { subjectSchema, type Subject } from "./contracts";
export class CommerceError extends Error {
  constructor(public readonly code: string) {
    super(code);
  }
}
async function credential(subject: Subject) {
  subjectSchema.parse(subject);
  const secret = strongSecret(process.env.COMMERCE_API_SECRET);
  if (secret === process.env.BETTER_AUTH_SECRET) throw new CommerceError("unavailable");
  const now = Math.floor(Date.now() / 1000);
  return new SignJWT({})
    .setProtectedHeader({ alg: "HS256" })
    .setIssuer("pcmasterpiece-web")
    .setAudience("pcmasterpiece-api")
    .setSubject(subject)
    .setIssuedAt(now)
    .setExpirationTime(now + 60)
    .sign(new TextEncoder().encode(secret));
}
export async function api<T>(
  path: string,
  schema: z.ZodType<T>,
  options: { subject?: Subject; method?: "PUT" | "POST" | "DELETE"; body?: unknown } = {},
): Promise<T> {
  try {
    const base = loopbackURL(process.env.COMMERCE_API_URL ?? "");
    const url = new URL(path, base);
    if (url.origin !== base.origin || !url.pathname.startsWith("/v1/"))
      throw new CommerceError("invalid_request");
    const headers: Record<string, string> = { Accept: "application/json" };
    if (options.subject) headers.Authorization = `Bearer ${await credential(options.subject)}`;
    if (options.body) headers["Content-Type"] = "application/json";
    const response = await fetch(url, {
      headers,
      method: options.method ?? "GET",
      body: options.body ? JSON.stringify(options.body) : undefined,
      signal: AbortSignal.timeout(5000),
      redirect: "error",
      ...(options.subject || options.method
        ? { cache: "no-store" as const }
        : { next: { revalidate: 30 } }),
    });
    if (!response.ok) {
      const error = z
        .strictObject({
          error: z.enum([
            "invalid_request",
            "unauthorized",
            "not_found",
            "stale_cart",
            "incompatible_build",
            "already_in_stock",
            "waitlist_limit",
            "duplicate_name",
            "wishlist_limit",
            "unverified_purchase",
            "already_reviewed",
            "question_limit",
            "unavailable",
          ]),
        })
        .safeParse(await response.json());
      throw new CommerceError(error.success ? error.data.error : "unavailable");
    }
    const result = schema.safeParse(await response.json());
    if (!result.success) throw new CommerceError("unavailable");
    return result.data;
  } catch (error) {
    if (error instanceof CommerceError) throw error;
    throw new CommerceError("unavailable");
  }
}
export function errorMessage(error: unknown): string {
  if (error instanceof CommerceError) {
    if (error.code === "already_in_stock")
      return "Este producto ya tiene stock disponible. Puedes agregarlo directamente al carrito.";
    if (error.code === "waitlist_limit")
      return "Alcanzaste el límite de 20 avisos activos en tu lista de espera.";
    if (error.code === "duplicate_name") return "Ya tienes una lista guardada con ese nombre.";
    if (error.code === "wishlist_limit")
      return "Alcanzaste el límite permitido de listas o productos guardados.";
    if (error.code === "unverified_purchase")
      return "Solo puedes publicar una reseña si tienes un pedido confirmado de este producto.";
    if (error.code === "already_reviewed")
      return "Ya publicaste una reseña verificada para este producto.";
    if (error.code === "question_limit")
      return "Alcanzaste el límite de preguntas para este producto.";
    if (error.code === "incompatible_build")
      return "La configuración tiene incompatibilidades técnicas. Corrige los errores antes de agregarla al carrito.";
    if (error.code === "stale_cart")
      return "El carrito cambió o algún componente no tiene stock disponible. Revisa la selección antes de continuar.";
    if (error.code === "unauthorized") return "Inicia sesión para continuar.";
    if (error.code === "not_found") return "No encontramos este recurso.";
    if (error.code === "invalid_request") return "Revisa los datos y la disponibilidad.";
  }
  return "No pudimos conectar con la tienda. Inténtalo de nuevo.";
}
