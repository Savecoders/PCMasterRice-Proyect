import { AccountPage, type AccountQuery } from '../../features/auth/account-page';

export const dynamic = 'force-dynamic';

export default async function Page({ searchParams }: { searchParams: Promise<AccountQuery> }) {
  return <AccountPage intent="register" query={await searchParams} />;
}
