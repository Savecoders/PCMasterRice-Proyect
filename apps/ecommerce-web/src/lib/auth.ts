import 'server-only';
import { createHash, timingSafeEqual } from 'node:crypto';
import type { NextAuthOptions } from 'next-auth';
import CredentialsProvider from 'next-auth/providers/credentials';
import { getServerSession } from 'next-auth';
import { redirect } from 'next/navigation';
import { loopbackURL, strongSecret } from './security';
import { subjectSchema } from './contracts';

function demoConfig() {
  if (process.env.COMMERCE_DEMO !== '1') throw new Error('Demo disabled');
  loopbackURL(process.env.NEXTAUTH_URL ?? '');
  const secret = strongSecret(process.env.NEXTAUTH_SECRET);
  if (secret === process.env.COMMERCE_API_SECRET) throw new Error('Secrets must be separate');
  const buyer = process.env.COMMERCE_DEMO_BUYER_PASSWORD;
  const other = process.env.COMMERCE_DEMO_OTHER_PASSWORD;
  if (!buyer || !other || buyer.length < 24 || other.length < 24 || buyer === other || /change.?me|password|default|example/i.test(buyer + other)) throw new Error('Invalid demo credentials');
  return { buyer, other };
}
const digest = (value: string) => createHash('sha256').update(value).digest();
export const authOptions: NextAuthOptions = {
  session: { strategy: 'jwt', maxAge: 3600 },
  pages: { signIn: '/sign-in' },
  providers: [CredentialsProvider({ name: 'Demo local', credentials: { username: { label: 'Cuenta', type: 'text' }, password: { label: 'Clave', type: 'password' } }, async authorize(credentials) {
    try {
      const config = demoConfig();
      const subject = subjectSchema.safeParse(credentials?.username);
      const expected = subject.success && subject.data === 'demo-other' ? config.other : config.buyer;
      const matches = timingSafeEqual(digest(credentials?.password ?? ''), digest(expected));
      if (!subject.success || !matches) return null;
      return { id: subject.data, name: subject.data };
    } catch { return null; }
  } })],
  callbacks: {
    async jwt({ token, user }) { if (user) token.sub = user.id; return token; },
    async session({ session, token }) { session.subject = subjectSchema.parse(token.sub); return session; },
    async redirect({ url, baseUrl }) { const base = loopbackURL(process.env.NEXTAUTH_URL ?? ''); if (base.origin !== new URL(baseUrl).origin) return base.origin; const target = new URL(url, base); return target.origin === base.origin ? target.href : base.origin; },
  },
};
export async function requireSubject() {
  try { demoConfig(); } catch { redirect('/sign-in'); }
  const session = await getServerSession(authOptions);
  const subject = subjectSchema.safeParse(session?.subject);
  if (!subject.success) redirect('/sign-in');
  return subject.data;
}
export function validateAuthConfiguration() { demoConfig(); }
