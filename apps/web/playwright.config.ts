import { defineConfig, devices } from "@playwright/test";

const rawUrl = process.env.STOREFRONT_TEST_URL;
if (rawUrl) {
  const url = new URL(rawUrl);
  if (
    url.protocol !== "http:" ||
    url.hostname !== "127.0.0.1" ||
    !url.port ||
    url.username ||
    url.password ||
    url.pathname !== "/" ||
    url.search ||
    url.hash
  ) {
    throw new Error("STOREFRONT_TEST_URL must point to the disposable loopback server.");
  }
}

export default defineConfig({
  testDir: "./e2e",
  timeout: 45_000,
  expect: { timeout: 8_000 },
  retries: 0,
  workers: 1,
  reporter: "list",
  use: {
    ...devices["Desktop Chrome"],
    baseURL: rawUrl,
    trace: "off",
    screenshot: "off",
    video: "off",
  },
});
