export const socialProviders = ['google', 'linkedin', 'facebook'] as const;
export type SocialProvider = (typeof socialProviders)[number];

export const socialSubjectPattern = /^social-(google|linkedin|facebook)-[a-f0-9]{64}$/;
export const socialIdentityDomain = '@social.storefront.invalid';

export function socialSubjectForEmail(email: string) {
  if (!email.endsWith(socialIdentityDomain)) return null;
  const subject = email.slice(0, -socialIdentityDomain.length);
  return socialSubjectPattern.test(subject) ? subject : null;
}
