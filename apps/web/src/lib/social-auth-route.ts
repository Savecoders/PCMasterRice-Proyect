import 'server-only';
import { isAllowedAuthRequest, isAllowedOAuthCallback } from './demo-auth-config';
import { getSocialAuth } from './social-auth';
import { socialAuthConfig, socialSignInBody, socialSubjectForEmail } from './social-auth-config';

function failure(status: number, error: string) {
  return Response.json({ error }, { status, headers: { 'Cache-Control': 'no-store' } });
}

export async function handleSocialAuth(request: Request) {
  const path = new URL(request.url).pathname;
  const session = request.method === 'GET' && path === '/api/auth/get-session';
  const start = request.method === 'POST' && path === '/api/auth/sign-in/social';
  const stop = request.method === 'POST' && path === '/api/auth/sign-out';
  try {
    const config = socialAuthConfig();
    const callback = request.method === 'GET'
      && config.enabled.some(provider => path === `/api/auth/callback/${provider}`);
    if (!session && !start && !stop && !callback) return failure(404, 'not_found');
    if (!(callback ? isAllowedOAuthCallback : isAllowedAuthRequest)(request, config.origin)) {
      return failure(403, 'forbidden');
    }
    if (start) {
      let body: unknown;
      try { body = await request.clone().json(); } catch { return failure(400, 'invalid_request'); }
      if (!socialSignInBody(body, config.enabled)) return failure(400, 'invalid_request');
    }
    const response = await getSocialAuth().handler(request);
    response.headers.set('Cache-Control', 'no-store');
    if (!response.ok || !session) return response;
    const data = await response.json();
    if (data !== null && !socialSubjectForEmail(data.user.email)) return failure(401, 'unauthorized');
    const safe = data === null ? null : {
      session: { expiresAt: data.session.expiresAt }, user: { name: data.user.name },
    };
    response.headers.delete('content-length');
    return new Response(JSON.stringify(safe), { status: response.status, headers: response.headers });
  } catch { return failure(503, 'unavailable'); }
}
