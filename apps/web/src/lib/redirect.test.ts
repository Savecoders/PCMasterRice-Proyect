import assert from "node:assert/strict";
import test from "node:test";
import { isAllowedCheckoutRedirect } from "./redirect.ts";

test("isAllowedCheckoutRedirect allows hosted https Stripe Checkout URLs", () => {
  assert.equal(
    isAllowedCheckoutRedirect(
      "https://checkout.stripe.com/c/pay/cs_live_123",
      "https://tecnosmart.ec",
    ),
    true,
  );
});

test("isAllowedCheckoutRedirect allows exact same-origin storefront URLs", () => {
  assert.equal(
    isAllowedCheckoutRedirect("https://tecnosmart.ec/orders/abc", "https://tecnosmart.ec"),
    true,
  );
  assert.equal(
    isAllowedCheckoutRedirect("http://127.0.0.1:3000/orders/abc", "http://127.0.0.1:3000"),
    true,
  );
});

test("isAllowedCheckoutRedirect rejects origin-prefix spoofing, non-https Stripe, javascript, and foreign hosts", () => {
  assert.equal(
    isAllowedCheckoutRedirect("https://tecnosmart.ec.evil.com/phish", "https://tecnosmart.ec"),
    false,
  );
  assert.equal(
    isAllowedCheckoutRedirect("http://checkout.stripe.com/c/pay/cs_123", "https://tecnosmart.ec"),
    false,
  );
  assert.equal(isAllowedCheckoutRedirect("javascript:alert(1)", "https://tecnosmart.ec"), false);
  assert.equal(
    isAllowedCheckoutRedirect("https://evil.example/checkout", "https://tecnosmart.ec"),
    false,
  );
});
