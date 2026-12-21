import test from "node:test";
import assert from "node:assert/strict";
import { loopbackURL, strongSecret } from "./security.ts";

test("service URLs are exact loopback HTTP origins, never credential-bearing or remote", () => {
  for (const value of [
    "https://127.0.0.1:3000",
    "http://example.com",
    "http://127.0.0.1.evil.test",
    "http://user:pass@localhost:3000",
    "http://localhost:3000/path",
    "http://localhost:3000/?x=1",
    "http://localhost:3000/#x",
  ]) {
    assert.throws(() => loopbackURL(value));
  }
  assert.equal(loopbackURL("http://127.0.0.1:3000").origin, "http://127.0.0.1:3000");
  assert.equal(loopbackURL("http://localhost:8080").origin, "http://localhost:8080");
});

test("secrets reject missing, short and placeholder configuration", () => {
  for (const value of [undefined, "", "short", "change-me".repeat(6), "a".repeat(40)])
    assert.throws(() => strongSecret(value));
  assert.equal(
    strongSecret("test-only-7Gf!3Ks9Qz2N6v8W4x0P1m5R"),
    "test-only-7Gf!3Ks9Qz2N6v8W4x0P1m5R",
  );
});
