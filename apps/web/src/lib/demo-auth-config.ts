import { loopbackURL, strongSecret } from "./security.ts";

type DemoEnvironment = Readonly<Record<string, string | undefined>>;

export function testFixtureAuthEnabled(env: DemoEnvironment = process.env): boolean {
  return (
    env.COMMERCE_DEMO === "1" && env.STOREFRONT_TEST_FIXTURES === "1" && !env.COMMERCE_AUTH_MODE
  );
}

export function localAuthConfig(env: DemoEnvironment) {
  if (env.COMMERCE_DEMO !== "1") throw new Error("Demo disabled");
  const value = env.BETTER_AUTH_URL ?? "";
  // Check literal spelling before URL parsing can normalize non-loopback-looking IPs.
  if (!/^http:\/\/(?:localhost|127\.0\.0\.1|\[::1\])(?::[0-9]+)?\/?$/.test(value))
    throw new Error("Invalid local service configuration");
  const origin = loopbackURL(value).origin;
  const secret = strongSecret(env.BETTER_AUTH_SECRET);
  if (secret === strongSecret(env.COMMERCE_API_SECRET)) throw new Error("Secrets must be separate");
  return { origin, secret };
}

/** Runtime-only demo configuration; never seed accounts during module evaluation. */
export function demoConfig(env: DemoEnvironment = process.env) {
  const { origin, secret } = localAuthConfig(env);
  const buyer = env.COMMERCE_DEMO_BUYER_PASSWORD;
  const other = env.COMMERCE_DEMO_OTHER_PASSWORD;
  const validPassword = (password: string | undefined): password is string =>
    Boolean(
      password &&
      Buffer.byteLength(password) >= 24 &&
      Buffer.byteLength(password) <= 256 &&
      !/change.?me|password|default|example|placeholder|your.?secret/i.test(password),
    );
  if (!validPassword(buyer) || !validPassword(other) || buyer === other)
    throw new Error("Invalid demo credentials");
  return { origin, secret, buyer, other };
}

// Next.js may normalize request.url to localhost and mirror Host into x-forwarded-*.
export function isLocalAuthAuthority(request: Request, expectedOrigin: string): boolean {
  const url = new URL(request.url);
  const expectedHost = new URL(expectedOrigin).host;
  const host = request.headers.get("host");
  const forwardedHost = request.headers.get("x-forwarded-host");
  const forwardedProto = request.headers.get("x-forwarded-proto");
  const validAuthority = host !== null ? host === expectedHost : url.origin === expectedOrigin;
  return (
    validAuthority &&
    (forwardedHost === null || forwardedHost === expectedHost) &&
    (forwardedProto === null || forwardedProto === "http")
  );
}

export function isAllowedAuthRequest(request: Request, expectedOrigin: string): boolean {
  const origin = request.headers.get("origin");
  return (
    isLocalAuthAuthority(request, expectedOrigin) &&
    (origin === null || origin === expectedOrigin) &&
    (request.method !== "POST" || origin === expectedOrigin) &&
    request.headers.get("sec-fetch-site") !== "cross-site"
  );
}

// The caller checks the provider-specific callback path. Better Auth verifies OAuth state.
export function isAllowedOAuthCallback(request: Request, expectedOrigin: string): boolean {
  return request.method === "GET" && isLocalAuthAuthority(request, expectedOrigin);
}
