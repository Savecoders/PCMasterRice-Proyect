import { getDemoAuth, validateAuthConfiguration } from "../../../../lib/auth";
import { demoAccountForEmail } from "../../../../lib/demo-accounts";
import { isAllowedAuthRequest, testFixtureAuthEnabled } from "../../../../lib/demo-auth-config";
import { handleCustomerAuth } from "../../../../lib/customer-auth-route";
import { authReturnPath, isAuthReturnPath } from "../../../../lib/auth-navigation";
export const runtime = "nodejs";
export const dynamic = "force-dynamic";

function failure(status: number, error: string) {
  return Response.json({ error }, { status, headers: { "Cache-Control": "no-store" } });
}

async function guarded(request: Request) {
  if (!testFixtureAuthEnabled()) return handleCustomerAuth(request);
  const url = new URL(request.url);
  const supported =
    (request.method === "GET" && url.pathname === "/api/auth/get-session") ||
    (request.method === "POST" &&
      ["/api/auth/sign-in/email", "/api/auth/sign-out"].includes(url.pathname));
  if (!supported) return failure(404, "not_found");
  try {
    const config = validateAuthConfiguration();
    if (!isAllowedAuthRequest(request, config.origin)) return failure(403, "forbidden");
    let next = "/cart";
    if (url.pathname === "/api/auth/sign-in/email") {
      let body: unknown;
      try {
        body = await request.clone().json();
      } catch {
        return failure(400, "invalid_request");
      }
      if (!body || typeof body !== "object" || Array.isArray(body))
        return failure(400, "invalid_request");
      // Only known storefront destinations are allowed; there are no arbitrary redirects.
      const input = body as Record<string, unknown>;
      if (
        Object.keys(input).some(
          (key) => !["email", "password", "callbackURL", "rememberMe"].includes(key),
        ) ||
        (input.callbackURL !== undefined && !isAuthReturnPath(input.callbackURL))
      )
        return failure(400, "invalid_request");
      next = authReturnPath(input.callbackURL);
    }
    const auth = await getDemoAuth();
    const response = await auth.handler(request);
    response.headers.set("Cache-Control", "no-store");
    if (!response.ok || url.pathname === "/api/auth/sign-out") return response;
    // Keep cookies intact, but never expose bearer session/sign-in tokens in JSON.
    const data = await response.json();
    let safe: unknown = null;
    if (data !== null) {
      const account = data.user && demoAccountForEmail(data.user.email, data.user.emailVerified);
      if (!account) return failure(401, "unauthorized");
      safe =
        url.pathname === "/api/auth/get-session"
          ? { session: { expiresAt: data.session.expiresAt }, user: { name: account.subject } }
          : { redirect: false, url: next, user: { name: account.subject } };
    }
    // Reuse the original Headers, including every Set-Cookie; clear any stale Content-Length.
    response.headers.delete("content-length");
    return new Response(JSON.stringify(safe), {
      status: response.status,
      headers: response.headers,
    });
  } catch {
    return failure(503, "unavailable");
  }
}
export {
  guarded as GET,
  guarded as POST,
  guarded as PUT,
  guarded as PATCH,
  guarded as DELETE,
  guarded as OPTIONS,
  guarded as HEAD,
};
