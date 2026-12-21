import {
  constants,
  closeSync,
  fstatSync,
  lstatSync,
  mkdirSync,
  mkdtempSync,
  openSync,
  unlinkSync,
  rmdirSync,
} from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { DatabaseSync } from "node:sqlite";
import { betterAuth } from "better-auth";
import { getMigrations } from "better-auth/db/migration";
import { toNodeHandler } from "better-auth/node";
import { localAuthConfig } from "../src/lib/demo-auth-config.ts";
import { socialAuthConfig, socialEmail, socialMode } from "../src/lib/social-auth-config.ts";

function openPrivateDatabase(path: string) {
  const directory = dirname(path);
  mkdirSync(directory, { recursive: true, mode: 0o700 });
  const parent = lstatSync(directory);
  if (!parent.isDirectory() || (parent.mode & 0o077) !== 0 || parent.uid !== process.getuid?.()) {
    throw new Error("The local authentication directory must be private");
  }
  const handle = openSync(path, constants.O_RDWR | constants.O_CREAT | constants.O_NOFOLLOW, 0o600);
  try {
    const file = fstatSync(handle);
    if (
      !file.isFile() ||
      (file.mode & 0o077) !== 0 ||
      file.uid !== parent.uid ||
      file.nlink !== 1
    ) {
      throw new Error("The local authentication database must be private");
    }
  } finally {
    closeSync(handle);
  }
  return new DatabaseSync(path);
}

export async function startCustomerAuth(
  databasePath: string,
  env: Readonly<Record<string, string | undefined>> = process.env,
) {
  const { origin, secret } = localAuthConfig(env);
  const host = new URL(origin).host;
  const { google, linkedin, facebook } = socialMode(env) ? socialAuthConfig(env).credentials : {};
  const database = openPrivateDatabase(databasePath);
  const socketDir = mkdtempSync(join(tmpdir(), "pcm-auth-"));
  const socketPath = join(socketDir, "auth.sock");
  try {
    const auth = betterAuth({
      baseURL: origin,
      basePath: "/api/auth",
      secret,
      database,
      trustedOrigins: [origin],
      advanced: { cookiePrefix: "pcmasterpiece-customer", database: { generateId: "uuid" } },
      account: { accountLinking: { enabled: false }, encryptOAuthTokens: true },
      emailAndPassword: { enabled: true, minPasswordLength: 12, maxPasswordLength: 128 },
      session: { expiresIn: 3600, updateAge: 3600, cookieCache: { enabled: false } },
      logger: { disabled: true },
      telemetry: { enabled: false },
      rateLimit: {
        enabled: true,
        window: 10,
        max: 30,
        customRules: {
          "/sign-in/email": { window: 10, max: 10 },
          "/sign-up/email": { window: 60, max: 10 },
        },
      },
      socialProviders: {
        google: google && {
          ...google,
          mapProfileToUser: (profile) => ({
            email: socialEmail("google", profile.sub),
            name: "Google",
            image: undefined,
          }),
        },
        linkedin: linkedin && {
          ...linkedin,
          mapProfileToUser: (profile) => ({
            email: socialEmail("linkedin", profile.sub),
            name: "LinkedIn",
            image: undefined,
          }),
        },
        facebook: facebook && {
          ...facebook,
          mapProfileToUser: (profile) => ({
            email: socialEmail("facebook", "sub" in profile ? profile.sub : profile.id),
            name: "Facebook",
            image: undefined,
          }),
        },
      },
    });
    const migrations = await getMigrations(auth.options);
    await migrations.runMigrations();
    const handle = toNodeHandler(auth);
    const server = createServer((req, res) => {
      // The socket is private to the local OS account. Use the canonical
      // authority rather than forwarding metadata from the browser.
      if (req.headers.host !== host) {
        res.writeHead(403).end();
        return;
      }
      void handle(req, res).catch(() => {
        if (res.headersSent) res.destroy();
        else res.writeHead(503).end();
      });
    });
    await new Promise<void>((resolve, reject) => {
      server.once("error", reject);
      server.listen(socketPath, () => {
        server.removeListener("error", reject);
        resolve();
      });
    });
    return {
      socketPath,
      async stop() {
        await new Promise<void>((resolve, reject) => {
          server.close((error) => (error ? reject(error) : resolve()));
          server.closeAllConnections();
        });
        database.close();
        rmdirSync(socketDir); // Node removes the bound socket on close.
      },
    };
  } catch (error) {
    database.close();
    try {
      unlinkSync(socketPath);
    } catch {
      /* Listen may not have created the socket. */
    }
    rmdirSync(socketDir);
    throw error;
  }
}
