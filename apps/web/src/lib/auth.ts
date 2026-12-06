import 'server-only';
import { betterAuth } from 'better-auth';
import { memoryAdapter } from 'better-auth/adapters/memory';
import { headers } from 'next/headers';
import { redirect } from 'next/navigation';
import { demoConfig } from './demo-auth-config';
import { demoAccounts, demoAccountForEmail } from './demo-accounts';
import { getSocialAuth } from './social-auth';
import { socialMode, socialSubjectForEmail } from './social-auth-config';

async function initializeDemo(config: ReturnType<typeof demoConfig>) {
  // Only this private demo process owns these tables. Never use commerce storage.
  const tables = { user: [], session: [], account: [], verification: [] };
  const options = {
    baseURL: config.origin,
    basePath: '/api/auth',
    secret: config.secret,
    database: memoryAdapter(tables),
    trustedOrigins: [config.origin],
    telemetry: { enabled: false },
    logger: { disabled: true },
    session: { expiresIn: 3600, updateAge: 3600, cookieCache: { enabled: false } },
    rateLimit: { enabled: true, window: 10, max: 20, customRules: { '/sign-in/email': { window: 10, max: 10 } } },
    emailAndPassword: { enabled: true, autoSignIn: false, minPasswordLength: 24, maxPasswordLength: 256 },
  };
  // This instance is never exposed as a handler. Only the two fixed identities
  // can be created, and their synthetic emails are verified by this bootstrap.
  const bootstrap = betterAuth({
    ...options,
    databaseHooks: { user: { create: { before: async user => ({ data: { ...user, emailVerified: true } }) } } },
  });
  for (const account of demoAccounts) {
    await bootstrap.api.signUpEmail({ body: {
      email: account.email,
      name: account.subject,
      password: account.subject === 'demo-shopper' ? config.buyer : config.other,
    } });
  }
  return betterAuth({ ...options, emailAndPassword: { ...options.emailAndPassword, disableSignUp: true } });
}

type DemoAuth = Awaited<ReturnType<typeof initializeDemo>>;
const shared = globalThis as typeof globalThis & {
  __commerceDemoAuth?: { config: ReturnType<typeof demoConfig>; promise: Promise<DemoAuth> };
};

/** Lazy, process-shared initialization across route and server component bundles. */
export function getDemoAuth(): Promise<DemoAuth> {
  const config = demoConfig();
  if (!shared.__commerceDemoAuth) {
    shared.__commerceDemoAuth = { config, promise: initializeDemo(config) };
  }
  const initial = shared.__commerceDemoAuth.config;
  if (Object.keys(config).some(key => config[key as keyof typeof config] !== initial[key as keyof typeof initial])) throw new Error('Demo configuration changed');
  return shared.__commerceDemoAuth.promise;
}

export async function requireSubject() {
  try {
    if (socialMode()) {
      const session = await getSocialAuth().api.getSession({ headers: await headers() });
      const owner = session && socialSubjectForEmail(session.user.email);
      if (owner) return owner;
    } else {
      const auth = await getDemoAuth();
      const session = await auth.api.getSession({ headers: await headers() });
      const account = session && demoAccountForEmail(session.user.email, session.user.emailVerified);
      if (account) return account.subject;
    }
  } catch { /* Fail closed without logging credentials or session material. */ }
  redirect('/sign-in');
}

export function validateAuthConfiguration() { return demoConfig(); }
