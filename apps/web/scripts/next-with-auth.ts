import { spawn } from "node:child_process";
import { existsSync } from "node:fs";
import { resolve } from "node:path";
import { testFixtureAuthEnabled } from "../src/lib/demo-auth-config.ts";
import { startCustomerAuth } from "./customer-auth.ts";

const [, , command, ...args] = process.argv;
if (command !== "dev" && command !== "start") throw new Error("Expected dev or start");

async function main() {
  // Load the same local runtime file used by Next without printing any values.
  if (existsSync(".env.local")) process.loadEnvFile(".env.local");
  const auth =
    process.env.COMMERCE_DEMO === "1" && !testFixtureAuthEnabled()
      ? await startCustomerAuth(
          resolve(process.env.STOREFRONT_AUTH_DB || ".local/customer-auth/store.sqlite"),
        )
      : undefined;
  try {
    const child = spawn(
      process.execPath,
      [resolve("node_modules/next/dist/bin/next"), command, "--hostname", "127.0.0.1", ...args],
      {
        stdio: "inherit",
        env: { ...process.env, STOREFRONT_AUTH_SOCKET: auth?.socketPath ?? "" },
      },
    );
    const stop = () => {
      child.kill("SIGTERM");
    };
    process.once("SIGTERM", stop);
    process.once("SIGINT", stop);
    try {
      process.exitCode = await new Promise<number>((resolve, reject) => {
        child.once("error", reject);
        child.once("exit", (code, signal) =>
          resolve(code ?? (signal === "SIGINT" || signal === "SIGTERM" ? 0 : 1)),
        );
      });
    } finally {
      process.removeListener("SIGTERM", stop);
      process.removeListener("SIGINT", stop);
    }
  } finally {
    await auth?.stop();
  }
}

main().catch(() => {
  // Better Auth options and storage errors can include confidential details.
  console.error(
    "Could not start the storefront. Check the local auth configuration and database permissions.",
  );
  process.exitCode = 1;
});
