import { createHash } from 'node:crypto';
import { localAuthConfig } from './demo-auth-config.ts';
import { socialProviders, socialSubjectPattern, type SocialProvider } from './social-providers.ts';
import { accountHref, authReturnPath, isAuthReturnPath } from './auth-navigation.ts';

type Environment = Readonly<Record<string, string | undefined>>;
type ProviderCredentials = { clientId: string; clientSecret: string };
const identityDomain = '@social.storefront.invalid';

export function socialMode(env: Environment = process.env) {
  return env.COMMERCE_AUTH_MODE === 'social';
}

export function socialAuthConfig(env: Environment = process.env) {
  if (!socialMode(env)) throw new Error('Social sign-in disabled');
  const auth = localAuthConfig(env);
  const credentials: Partial<Record<SocialProvider, ProviderCredentials>> = {};
  const enabled = socialProviders.filter((provider) => {
    const prefix = provider.toUpperCase();
    const clientId = env[`${prefix}_CLIENT_ID`]?.trim();
    const clientSecret = env[`${prefix}_CLIENT_SECRET`]?.trim();
    if (!clientId || !clientSecret) return false;
    credentials[provider] = { clientId, clientSecret };
    return true;
  });
  return { ...auth, credentials, enabled };
}

export function publicSocialProviders(env: Environment = process.env): SocialProvider[] {
  try { return socialAuthConfig(env).enabled; } catch { return []; }
}

// Better Auth supplies the verified provider profile on the callback. Retain
// a provider-specific identity, not the provider's (possibly mutable) email.
export function socialEmail(provider: SocialProvider, accountID: string | number) {
  const id = typeof accountID === 'number' && Number.isSafeInteger(accountID) && accountID > 0
    ? String(accountID)
    : accountID;
  if (typeof id !== 'string' || !/^[!-~]{1,255}$/.test(id)) throw new Error('Invalid social identity');
  const digest = createHash('sha256').update(id).digest('hex');
  return `social-${provider}-${digest}${identityDomain}`;
}

export function socialSubjectForEmail(email: string) {
  if (!email.endsWith(identityDomain)) return null;
  const subject = email.slice(0, -identityDomain.length);
  return socialSubjectPattern.test(subject) ? subject : null;
}

export function socialSignInBody(body: unknown, enabled: readonly SocialProvider[]): boolean {
  if (!body || typeof body !== 'object' || Array.isArray(body)) return false;
  const input = body as Record<string, unknown>;
  const target = input.callbackURL;
  return !Object.keys(input).some(key => !['provider', 'callbackURL', 'errorCallbackURL'].includes(key))
    && enabled.some(provider => provider === input.provider)
    && (target === undefined || isAuthReturnPath(target))
    && (input.errorCallbackURL === undefined
      || (['sign-in', 'register'] as const).some(intent =>
        input.errorCallbackURL === accountHref(intent, target, true)
        || (authReturnPath(target) === '/cart' && input.errorCallbackURL === accountHref(intent, undefined, true))));
}
