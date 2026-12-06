import { SignIn } from '../../features/auth/sign-in';
import { publicSocialProviders, socialMode } from '../../lib/social-auth-config';
export const dynamic = 'force-dynamic';
export default async function Page({ searchParams }: { searchParams: Promise<{ social?: string | string[] }> }) {
  return <SignIn enabledProviders={publicSocialProviders()} socialOnly={socialMode()} socialError={(await searchParams).social === 'error'} />;
}
