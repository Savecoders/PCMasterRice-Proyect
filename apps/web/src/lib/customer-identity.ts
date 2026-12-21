import { demoAccountForEmail } from "./demo-accounts.ts";
import {
  socialIdentityDomain,
  socialSubjectForEmail,
  type SocialProvider,
} from "./social-providers.ts";

export const customerSubjectPattern =
  /^customer-[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/;

export function reservedCredentialEmail(value: string) {
  const email = value.trim().toLowerCase();
  return email.endsWith(socialIdentityDomain) || !!demoAccountForEmail(email, true);
}

export function customerSubject(
  user: { id: string; email: string },
  enabled: readonly SocialProvider[] = [],
) {
  const social = socialSubjectForEmail(user.email);
  if (social)
    return enabled.some((provider) => social.startsWith(`social-${provider}-`)) ? social : null;
  const account = `customer-${user.id}`;
  return !reservedCredentialEmail(user.email) && customerSubjectPattern.test(account)
    ? account
    : null;
}
