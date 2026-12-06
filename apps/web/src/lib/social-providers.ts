export const socialProviders = ['google', 'github'] as const;
export type SocialProvider = (typeof socialProviders)[number];

export const socialSubjectPattern = /^social-(google|github)-[a-f0-9]{64}$/;
