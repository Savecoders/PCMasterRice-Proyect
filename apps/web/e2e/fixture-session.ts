import { expect, type Page } from "@playwright/test";
import { demoAccounts } from "../src/lib/demo-accounts";

type FixtureAccount = (typeof demoAccounts)[number]["subject"];

export async function requestFixtureSignIn(
  page: Page,
  account: FixtureAccount,
  password: string,
  next = "/cart",
) {
  const origin = process.env.STOREFRONT_TEST_URL;
  const identity = demoAccounts.find((candidate) => candidate.subject === account);
  if (!origin || !identity) throw new Error("Use the disposable storefront runner.");
  return page.request.post("/api/auth/sign-in/email", {
    headers: { Origin: new URL(origin).origin },
    data: { email: identity.email, password, callbackURL: next },
  });
}

export async function signInFixture(
  page: Page,
  account: FixtureAccount,
  password: string | undefined,
  next = "/cart",
) {
  if (!password) throw new Error("Use the disposable storefront credentials.");
  const response = await requestFixtureSignIn(page, account, password, next);
  expect(response.status()).toBe(200);
  const session = await response.json();
  expect(session).toEqual({ redirect: false, url: next, user: { name: account } });
  await page.goto(next);
}
