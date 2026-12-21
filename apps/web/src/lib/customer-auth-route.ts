import "server-only";
import { z } from "zod";
import { isAllowedAuthRequest, isAllowedOAuthCallback, localAuthConfig } from "./demo-auth-config";
import { sendCustomerAuth } from "./customer-auth";
import { publicSocialProviders, socialSignInBody } from "./social-auth-config";
import { customerSubject, reservedCredentialEmail } from "./customer-identity";
import { authReturnPath, isAuthReturnPath } from "./auth-navigation";

const credentialFields = {
  email: z
    .email()
    .max(254)
    .refine((email) => !reservedCredentialEmail(email)),
  password: z.string().min(1).max(128),
  callbackURL: z.string().refine(isAuthReturnPath).optional(),
};
const signInBody = z.strictObject({ ...credentialFields, rememberMe: z.boolean().optional() });
const signUpBody = z.strictObject({
  ...credentialFields,
  password: credentialFields.password.min(12),
  name: z.string().trim().min(1).max(100),
});

function failure(status: number, error: string) {
  return Response.json({ error }, { status, headers: { "Cache-Control": "no-store" } });
}

async function readBody(request: Request) {
  if (
    !request.headers
      .get("content-type")
      ?.split(";")[0]
      .trim()
      .match(/^application\/json$/i)
  ) {
    throw new Error("Expected JSON");
  }
  const reader = request.body?.getReader();
  if (!reader) throw new Error("Missing request body");
  const chunks: Uint8Array[] = [];
  let length = 0;
  for (;;) {
    const next = await reader.read();
    if (next.done) break;
    length += next.value.byteLength;
    if (length > 4096) {
      await reader.cancel();
      throw new Error("Request body too large");
    }
    chunks.push(next.value);
  }
  return JSON.parse(Buffer.concat(chunks).toString("utf8")) as unknown;
}

export async function handleCustomerAuth(request: Request) {
  const path = new URL(request.url).pathname;
  const session = request.method === "GET" && path === "/api/auth/get-session";
  const post = request.method === "POST";
  const signIn = post && path === "/api/auth/sign-in/email";
  const signUp = post && path === "/api/auth/sign-up/email";
  const social = post && path === "/api/auth/sign-in/social";
  const stop = post && path === "/api/auth/sign-out";
  const enabled = publicSocialProviders();
  const callback =
    request.method === "GET" &&
    enabled.some((provider) => path === `/api/auth/callback/${provider}`);
  if (!session && !signIn && !signUp && !social && !stop && !callback)
    return failure(404, "not_found");

  try {
    const { origin } = localAuthConfig(process.env);
    if (!(callback ? isAllowedOAuthCallback : isAllowedAuthRequest)(request, origin))
      return failure(403, "forbidden");
    let body: string | undefined;
    let next = authReturnPath(undefined);
    if (signIn || signUp || social) {
      let raw: unknown;
      try {
        raw = await readBody(request);
      } catch {
        return failure(400, "invalid_request");
      }
      if (social) {
        if (!socialSignInBody(raw, enabled)) return failure(400, "invalid_request");
        body = JSON.stringify(raw);
      } else {
        const parsed = (signUp ? signUpBody : signInBody).safeParse(raw);
        if (!parsed.success) return failure(400, "invalid_request");
        next = authReturnPath(parsed.data.callbackURL);
        body = JSON.stringify(parsed.data);
      }
    }
    const response = await sendCustomerAuth(request, origin, body);
    if (!response.ok || (!session && !signUp && !signIn)) return response;
    const data = await response.json();
    if (data !== null && !customerSubject(data.user, enabled)) return failure(401, "unauthorized");
    const safe =
      data === null
        ? null
        : session
          ? { session: { expiresAt: data.session.expiresAt }, user: { name: data.user.name } }
          : { redirect: false, url: next, user: { name: data.user.name } };
    return new Response(JSON.stringify(safe), {
      status: response.status,
      headers: response.headers,
    });
  } catch {
    return failure(503, "unavailable");
  }
}
