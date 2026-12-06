import "server-only";
import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { currentSubject, validateAuthConfiguration } from "../../lib/auth";
import { accountHref, isLocalAuthAlias, type AccountIntent } from "../../lib/auth-navigation";
import { isLocalAuthAuthority } from "../../lib/demo-auth-config";
import { socialAuthConfig, socialMode } from "../../lib/social-auth-config";
import type { SocialProvider } from "../../lib/social-providers";
import { SignIn } from "./sign-in";

export type AccountQuery = { next?: string | string[]; social?: string | string[] };

function accountConfiguration(): { origin: string; demo: boolean; providers: SocialProvider[] } | null {
  try {
    if (socialMode()) {
      const { origin, enabled } = socialAuthConfig();
      return { origin, demo: false, providers: enabled };
    }
    return { origin: validateAuthConfiguration().origin, demo: true, providers: [] };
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
  const active = config && isLocalAuthAuthority(new Request(config.origin, { headers: requestHeaders }), config.origin) ? config : null;
  return (
    <SignIn
      key={intent}
      intent={intent}
      next={query.next}
      enabledProviders={active?.providers ?? []}
      demoAvailable={active?.demo ?? false}
      signedIn={active ? Boolean(await currentSubject()) : false}
      socialError={error}
    />
  );
}
