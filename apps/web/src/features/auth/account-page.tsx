import "server-only";
import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { currentSubject } from "../../lib/auth";
import { accountHref, isLocalAuthAlias, type AccountIntent } from "../../lib/auth-navigation";
import { isLocalAuthAuthority, localAuthConfig } from "../../lib/demo-auth-config";
import { socialAuthConfig, socialMode } from "../../lib/social-auth-config";
import type { SocialProvider } from "../../lib/social-providers";
import { SignIn } from "./sign-in";

export type AccountQuery = { next?: string | string[]; social?: string | string[] };

function accountConfiguration(): { origin: string; providers: SocialProvider[] } | null {
  try {
    if (socialMode()) {
      const { origin, enabled } = socialAuthConfig();
      return { origin, providers: enabled };
    }
    return { origin: localAuthConfig(process.env).origin, providers: [] };
  } catch {
    return null;
  }
}

export async function AccountPage({
  intent,
  query,
}: {
  intent: AccountIntent;
  query: AccountQuery;
}) {
  const config = accountConfiguration();
  const requestHeaders = new Headers(await headers());
  const error = query.social === "error";
  const href = accountHref(intent, query.next, error);
  if (config && isLocalAuthAlias(requestHeaders.get("host"), config.origin)) {
    redirect(new URL(href, config.origin).href);
  }
  const active =
    config &&
    isLocalAuthAuthority(new Request(config.origin, { headers: requestHeaders }), config.origin)
      ? config
      : null;
  return (
    <SignIn
      key={intent}
      intent={intent}
      next={query.next}
      enabledProviders={active?.providers ?? []}
      signedIn={active ? Boolean(await currentSubject()) : false}
      socialError={error}
    />
  );
}
