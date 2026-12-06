import 'server-only';
import { betterAuth } from 'better-auth';
import { memoryAdapter } from 'better-auth/adapters/memory';
import { socialAuthConfig, socialEmail } from './social-auth-config';

function initializeSocial(config: ReturnType<typeof socialAuthConfig>) {
  const { google, github } = config.credentials;
  return betterAuth({
    baseURL: config.origin,
    basePath: '/api/auth',
    secret: config.secret,
    trustedOrigins: [config.origin],
    database: memoryAdapter({ user: [], session: [], account: [], verification: [] }),
    advanced: { cookiePrefix: 'pcmasterpiece-social' },
    account: { accountLinking: { enabled: false } },
    telemetry: { enabled: false },
    logger: { disabled: true },
    session: { expiresIn: 3600, updateAge: 3600, cookieCache: { enabled: false } },
    rateLimit: { enabled: true, window: 10, max: 20 },
    socialProviders: {
      google: google && {
        ...google,
        mapProfileToUser: (profile) => ({
          email: socialEmail('google', profile.sub), name: 'Google', image: undefined,
        }),
      },
      github: github && {
        ...github,
        mapProfileToUser: (profile) => ({
          email: socialEmail('github', profile.id), name: 'GitHub', image: undefined,
        }),
      },
    },
  });
}

const shared = globalThis as typeof globalThis & {
  __commerceSocialAuth?: ReturnType<typeof initializeSocial>;
};

export function getSocialAuth() {
  return shared.__commerceSocialAuth ??= initializeSocial(socialAuthConfig());
}
