/** Public fixture aliases, not real addresses or user-provided commerce subjects. */
export const demoAccounts = [
  { subject: "demo-shopper", email: "demo-shopper@example.invalid" },
  { subject: "demo-other", email: "demo-other@example.invalid" },
] as const;

export function demoAccountForEmail(email: string, emailVerified: boolean) {
  return emailVerified ? demoAccounts.find((account) => account.email === email) : undefined;
}
