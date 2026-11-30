import NextAuth from 'next-auth';
import { authOptions, validateAuthConfiguration } from '../../../../lib/auth';
export const runtime = 'nodejs';
const handler = NextAuth(authOptions);
async function guarded(request: Request, context: { params: Promise<{ nextauth: string[] }> }) {
  try { validateAuthConfiguration(); } catch { return Response.json({ error: 'unavailable' }, { status: 503 }); }
  return handler(request, { params: await context.params });
}
export { guarded as GET, guarded as POST };
