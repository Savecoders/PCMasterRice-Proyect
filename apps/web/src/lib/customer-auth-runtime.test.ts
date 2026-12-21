import assert from "node:assert/strict";
import { randomBytes } from "node:crypto";
import { mkdtemp, rm } from "node:fs/promises";
import { request } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { startCustomerAuth } from "../../scripts/customer-auth.ts";
import { customerSubject, reservedCredentialEmail } from "./customer-identity.ts";

const origin = "http://127.0.0.1:39000";
const env = {
  COMMERCE_DEMO: "1",
  BETTER_AUTH_URL: origin,
  BETTER_AUTH_SECRET: randomBytes(32).toString("hex"),
  COMMERCE_API_SECRET: randomBytes(32).toString("hex"),
};

function authRequest(socketPath: string, path: string, body?: object, cookie?: string) {
  const headers: Record<string, string> = {
    host: new URL(origin).host,
    origin,
    "x-forwarded-for": "127.0.0.1",
  };
  const json = body === undefined ? undefined : JSON.stringify(body);
  if (json)
    Object.assign(headers, {
      "content-type": "application/json",
      "content-length": String(Buffer.byteLength(json)),
    });
  if (cookie) headers.cookie = cookie;
  return new Promise<{ status?: number; data: unknown; cookie: string }>((resolve, reject) => {
    const req = request(
      {
        socketPath,
        path: "/api/auth" + path,
        method: body ? "POST" : "GET",
        headers,
        agent: false,
        signal: AbortSignal.timeout(5000),
      },
      (res) => {
        let content = "";
        res.setEncoding("utf8");
        res.on("data", (chunk) => {
          content += chunk;
        });
        res.on("error", reject);
        res.on("end", () => {
          try {
            resolve({
              status: res.statusCode,
              data: content ? JSON.parse(content) : null,
              cookie:
                res.headers["set-cookie"]?.map((value) => value.split(";")[0]).join("; ") ?? "",
            });
          } catch (error) {
            reject(error);
          }
        });
      },
    );
    req.on("error", reject);
    req.end(json);
  });
}

test("customer identity and session survive an auth runtime restart", async () => {
  const directory = await mkdtemp(join(tmpdir(), "pcm-auth-test-"));
  const path = join(directory, "test.sqlite");
  const credentials = {
    email: "customer@example.invalid",
    password: randomBytes(24).toString("hex"),
  };
  let runtime: Awaited<ReturnType<typeof startCustomerAuth>> | undefined;
  try {
    runtime = await startCustomerAuth(path, env);
    const registered = await authRequest(runtime.socketPath, "/sign-up/email", {
      ...credentials,
      name: "Customer",
    });
    assert.equal(registered.status, 200);
    assert.ok(registered.cookie);
    assert.ok(registered.data && typeof registered.data === "object" && "user" in registered.data);
    const identity = registered.data.user as { id: string; email: string };
    assert.match(customerSubject(identity) ?? "", /^customer-/);
    await runtime.stop();
    runtime = undefined;

    runtime = await startCustomerAuth(path, env);
    const session = await authRequest(
      runtime.socketPath,
      "/get-session",
      undefined,
      registered.cookie,
    );
    assert.equal(session.status, 200);
    assert.ok(session.data && typeof session.data === "object" && "user" in session.data);
    assert.equal((session.data.user as typeof identity).id, identity.id);
    const signedOut = await authRequest(runtime.socketPath, "/sign-out", {}, registered.cookie);
    assert.equal(signedOut.status, 200);
    assert.equal(
      (await authRequest(runtime.socketPath, "/get-session", undefined, registered.cookie)).data,
      null,
    );
    const signedIn = await authRequest(runtime.socketPath, "/sign-in/email", credentials);
    assert.equal(signedIn.status, 200);
    assert.ok(signedIn.data && typeof signedIn.data === "object" && "user" in signedIn.data);
    assert.equal((signedIn.data.user as typeof identity).id, identity.id);
  } finally {
    await runtime?.stop();
    await rm(directory, { recursive: true, force: true });
  }
});

test("fixture and provider aliases are not normal credential emails", () => {
  assert.equal(reservedCredentialEmail("DEMO-shopper@example.invalid"), true);
  assert.equal(reservedCredentialEmail("not-assignable@social.storefront.invalid"), true);
  assert.equal(reservedCredentialEmail("customer@example.invalid"), false);
});

test("provider sessions only resolve while their provider is enabled", () => {
  const owner = "social-linkedin-" + "a".repeat(64);
  const identity = { id: "unused", email: owner + "@social.storefront.invalid" };
  assert.equal(customerSubject(identity), null);
  assert.equal(customerSubject(identity, ["google"]), null);
  assert.equal(customerSubject(identity, ["linkedin"]), owner);
});
