import assert from "node:assert/strict";
import { test } from "node:test";
import { demoConfig, isAllowedAuthRequest } from "./demo-auth-config.ts";
import { demoAccounts, demoAccountForEmail } from "./demo-accounts.ts";

const valid = () => ({
  COMMERCE_DEMO: "1",
  BETTER_AUTH_URL: "http://127.0.0.1:3100",
  BETTER_AUTH_SECRET: "aB3!cD4@eF5#gH6$iJ7%kL8^mN9&oP0*",
  COMMERCE_API_SECRET: "zY9!xW8@vU7#tS6$rQ5%pO4^nM3&lK2*",
  COMMERCE_DEMO_BUYER_PASSWORD: "Buyer-7!local-ONLY-39$xQ2z",
  COMMERCE_DEMO_OTHER_PASSWORD: "Other-8!local-ONLY-42$wR3y",
});

test("accepts explicit demo configuration and preserves the two passwords", () => {
  const env = valid();
  const before = { ...env };
  const config = demoConfig(env);
  assert.equal(config.origin, env.BETTER_AUTH_URL);
  assert.equal(config.buyer, env.COMMERCE_DEMO_BUYER_PASSWORD);
  assert.equal(config.other, env.COMMERCE_DEMO_OTHER_PASSWORD);
  assert.equal(config.secret, env.BETTER_AUTH_SECRET);
  assert.deepEqual(env, before);
});

test("rejects missing opt-in, URL, credentials, and either secret without mutating input", () => {
  for (const key of Object.keys(valid())) {
    const env: Record<string, string> = valid();
    delete env[key];
    const before = { ...env };
    assert.throws(() => demoConfig(env), Error, key);
    assert.deepEqual(env, before);
  }
});

test("accepts only literal HTTP loopback origins", () => {
  for (const host of ["localhost", "127.0.0.1", "[::1]"]) {
    assert.equal(
      demoConfig({ ...valid(), BETTER_AUTH_URL: `http://${host}:3100/` }).origin,
      `http://${host}:3100`,
    );
  }
  for (const url of [
    "https://localhost:3100",
    "http://example.org",
    "http://127.1:3100",
    "http://2130706433:3100",
    "http://0x7f000001:3100",
    "http://LOCALHOST:3100",
    "http://localhost:3100/auth",
    "http://user@localhost:3100",
    "http://localhost:3100?x=1",
    "http://localhost:3100#x",
    " http://localhost:3100",
  ]) {
    assert.throws(() => demoConfig({ ...valid(), BETTER_AUTH_URL: url }), Error, url);
  }
});

test("requires distinct strong auth and API secrets", () => {
  assert.throws(() => demoConfig({ ...valid(), COMMERCE_API_SECRET: valid().BETTER_AUTH_SECRET }));
  for (const key of ["BETTER_AUTH_SECRET", "COMMERCE_API_SECRET"]) {
    for (const value of ["short", "x".repeat(64), "placeholder-AbCdEf0123456789!abcdefgh"]) {
      assert.throws(() => demoConfig({ ...valid(), [key]: value }));
    }
  }
});

test("only verified fixed fixture emails resolve to the existing subjects", () => {
  assert.equal(demoAccounts.length, 2);
  for (const subject of ["demo-shopper", "demo-other"]) {
    assert.equal(demoAccountForEmail(`${subject}@example.invalid`, true)?.subject, subject);
    assert.equal(demoAccountForEmail(`${subject}@example.invalid`, false), undefined);
  }
  for (const email of [
    "attacker@example.invalid",
    "demo-shopper",
    "demo-other",
    "DEMO-SHOPPER@example.invalid",
  ]) {
    assert.equal(demoAccountForEmail(email, true), undefined);
  }
});

test("requires distinct non-placeholder passwords within 24–256 UTF-8 bytes", () => {
  for (const key of ["COMMERCE_DEMO_BUYER_PASSWORD", "COMMERCE_DEMO_OTHER_PASSWORD"]) {
    for (const value of [
      "aB7!".repeat(5),
      "aB7!".repeat(65),
      "é".repeat(129),
      "password-AbCdEf0123456789!",
      "change-me-AbCdEf0123456789!",
      "default-AbCdEf0123456789!xx",
      "example-AbCdEf0123456789!xx",
      "placeholder-AbCdEf0123456789!",
    ]) {
      assert.throws(() => demoConfig({ ...valid(), [key]: value }), Error, key);
    }
    for (const value of [
      "aB7!cD8@eF9#gH0$iJ1%kL2^",
      "aB7!".repeat(64),
      "x".repeat(32),
      "éA7!".repeat(51),
    ]) {
      assert.doesNotThrow(() => demoConfig({ ...valid(), [key]: value }));
    }
  }
  assert.throws(() =>
    demoConfig({ ...valid(), COMMERCE_DEMO_OTHER_PASSWORD: valid().COMMERCE_DEMO_BUYER_PASSWORD }),
  );
  assert.throws(() => demoConfig({ ...valid(), COMMERCE_DEMO: "true" }));
});

test("auth request guard validates Host and Origin even when Next.js normalizes request.url to localhost", () => {
  const origin = "http://127.0.0.1:3100";
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://localhost:3100/api/auth/get-session", {
        headers: {
          host: "127.0.0.1:3100",
          "x-forwarded-host": "127.0.0.1:3100",
          "x-forwarded-proto": "http",
        },
      }),
      origin,
    ),
    true,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://localhost:3100/api/auth/sign-in/email", {
        method: "POST",
        headers: {
          host: "127.0.0.1:3100",
          "x-forwarded-host": "127.0.0.1:3100",
          "x-forwarded-proto": "http",
          origin,
        },
      }),
      origin,
    ),
    true,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://localhost:3100/api/auth/get-session", {
        headers: { host: "localhost:3100" },
      }),
      origin,
    ),
    false,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://127.0.0.1:3100/api/auth/sign-in/email", {
        method: "POST",
        headers: { host: "127.0.0.1:3100" },
      }),
      origin,
    ),
    false,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://127.0.0.1:3100/api/auth/sign-in/email", {
        method: "POST",
        headers: { host: "127.0.0.1:3100", origin: "http://evil.test" },
      }),
      origin,
    ),
    false,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://127.0.0.1:3100/api/auth/get-session", {
        headers: { host: "127.0.0.1:3100", "sec-fetch-site": "cross-site" },
      }),
      origin,
    ),
    false,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://127.0.0.1:3100/api/auth/get-session", {
        headers: { host: "127.0.0.1:3100", "x-forwarded-host": "evil.test" },
      }),
      origin,
    ),
    false,
  );
  assert.equal(
    isAllowedAuthRequest(
      new Request("http://127.0.0.1:3100/api/auth/get-session", {
        headers: { host: "127.0.0.1:3100", "x-forwarded-proto": "https" },
      }),
      origin,
    ),
    false,
  );
});
