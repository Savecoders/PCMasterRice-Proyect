import assert from "node:assert/strict";
import test from "node:test";
import {
  accountHref,
  authReturnPath,
  isAuthReturnPath,
  isLocalAuthAlias,
} from "./auth-navigation.ts";

test("auth returns only to catalog details, builder configs, and known account routes", () => {
  for (const path of [
    "/cart",
    "/checkout",
    "/orders",
    "/waitlist",
    "/wishlists",
    "/orders/10000000-0000-4000-8000-000000000001",
    "/products/GPU-4070",
    "/builder",
    "/builder?cpu=CPU-7600&motherboard=MB-B650M&case=CASE-4000D",
  ]) {
    assert.equal(isAuthReturnPath(path), true);
    assert.equal(authReturnPath(path), path);
  }
  for (const path of [
    "https://example.invalid",
    "//example.invalid",
    "/register",
    "/cart?next=/orders",
    "/products/..",
    "/products/%2F",
    "/builder?",
    "/builder?next=/orders",
    "/builder?cpu=CPU-7600&cpu=CPU-7600",
    "/builder?cpu=bad%2Fsku",
    "/builder?cpu=CPU-7600#top",
    "/builder?cpu=lower",
  ]) {
    assert.equal(isAuthReturnPath(path), false);
    assert.equal(authReturnPath(path), "/cart");
  }
  assert.equal(accountHref("register", "/orders", true), "/register?next=%2Forders&social=error");
  assert.equal(
    accountHref("sign-in", "/builder?cpu=CPU-7600"),
    "/sign-in?next=%2Fbuilder%3Fcpu%3DCPU-7600",
  );
});

test("only literal local aliases of the same configured service redirect", () => {
  const origin = "http://127.0.0.1:3000";
  assert.equal(isLocalAuthAlias("localhost:3000", origin), true);
  assert.equal(isLocalAuthAlias("[::1]:3000", origin), true);
  assert.equal(isLocalAuthAlias("127.0.0.1:3000", origin), false);
  assert.equal(isLocalAuthAlias("localhost:5000", origin), false);
  assert.equal(isLocalAuthAlias("localhost.example.invalid:3000", origin), false);
});
