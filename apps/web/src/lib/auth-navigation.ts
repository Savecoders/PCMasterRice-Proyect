export type AccountIntent = "sign-in" | "register";

const orderDetail = /^\/orders\/[A-Fa-f0-9]{8}(?:-[A-Fa-f0-9]{4}){3}-[A-Fa-f0-9]{12}$/;
const productDetail = /^\/products\/[A-Za-z0-9][A-Za-z0-9._-]{0,127}$/;
const localHost = /^(?:localhost|127\.0\.0\.1|\[::1\])(?::([0-9]{1,5}))?$/;
const builderSlotNames = new Set([
  "cpu",
  "motherboard",
  "ram",
  "gpu",
  "storage",
  "psu",
  "case",
  "monitor",
  "audio",
  "peripheral",
]);
const builderSku = /^[A-Z0-9-]{1,40}$/;

function isBuilderReturnPath(value: string): boolean {
  if (value === "/builder") return true;
  if (!value.startsWith("/builder?") || value.length > 512) return false;
  const query = value.slice("/builder?".length);
  if (!query || query.includes("#") || query.includes("%")) return false;
  const seen = new Set<string>();
  for (const pair of query.split("&")) {
    const eq = pair.indexOf("=");
    if (eq <= 0 || pair.indexOf("=", eq + 1) !== -1) return false;
    const key = pair.slice(0, eq);
    const val = pair.slice(eq + 1);
    if (!builderSlotNames.has(key) || seen.has(key) || !builderSku.test(val)) {
      return false;
    }
    seen.add(key);
  }
  return seen.size > 0;
}

export function isAuthReturnPath(value: unknown): value is string {
  return (
    typeof value === "string" &&
    (value === "/cart" ||
      value === "/checkout" ||
      value === "/orders" ||
      value === "/waitlist" ||
      value === "/wishlists" ||
      orderDetail.test(value) ||
      productDetail.test(value) ||
      isBuilderReturnPath(value))
  );
}

export function authReturnPath(value: unknown): string {
  return isAuthReturnPath(value) ? value : "/cart";
}

export function accountHref(intent: AccountIntent, next?: unknown, socialError = false): string {
  const params = new URLSearchParams();
  if (isAuthReturnPath(next)) params.set("next", next);
  if (socialError) params.set("social", "error");
  return `/${intent}${params.size ? `?${params}` : ""}`;
}

// Only equivalent loopback aliases may be redirected to the configured
// origin. Auth endpoints still require the exact configured authority.
export function isLocalAuthAlias(host: string | null, origin: string): boolean {
  const alias = host && localHost.exec(host);
  const canonical = new URL(origin);
  return Boolean(
    alias &&
    canonical.protocol === "http:" &&
    localHost.test(canonical.host) &&
    host !== canonical.host &&
    (alias[1] ?? "80") === (canonical.port || "80"),
  );
}
