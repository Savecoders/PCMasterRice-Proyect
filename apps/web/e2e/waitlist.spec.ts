import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { signInFixture as signIn } from "./fixture-session";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");

async function scanWcag(page: Page, label: string) {
  const results = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(results.violations, `${label} WCAG 2.2 AA violations`).toEqual([]);
}

test("enforces FIFO waitlist ordering across accounts, preserves sign-in return, and passes WCAG checks", async ({
  page,
  browser,
  baseURL,
}) => {
  // Unauthenticated waitlist click redirects to /sign-in with exact PDP return path.
  await page.goto("/products/GPU-4070");
  await page.getByRole("button", { name: "Avísame cuando vuelva" }).click();
  await expect(page).toHaveURL(
    (url) => url.pathname === "/sign-in" && url.searchParams.get("next") === "/products/GPU-4070",
  );

  // First buyer signs in and joins FIFO queue as #1 of 1.
  await signIn(
    page,
    "demo-shopper",
    process.env.COMMERCE_DEMO_BUYER_PASSWORD,
    "/products/GPU-4070",
  );
  await page.getByRole("button", { name: "Avísame cuando vuelva" }).click();
  await expect(page.getByText("Turno #1 de 1", { exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByText("Turno #1 de 1", { exact: true })).toBeVisible();
  await scanWcag(page, "Out-of-stock PDP enrolled in waitlist");

  // Second isolated account joins same SKU as #2 of 2 (strict FIFO).
  const otherContext = await browser.newContext({ baseURL });
  try {
    const otherPage = await otherContext.newPage();
    await signIn(
      otherPage,
      "demo-other",
      process.env.COMMERCE_DEMO_OTHER_PASSWORD,
      "/products/GPU-4070",
    );
    await otherPage.getByRole("button", { name: "Avísame cuando vuelva" }).click();
    await expect(otherPage.getByText("Turno #2 de 2", { exact: true })).toBeVisible();

    // First buyer visits /waitlist, checks desktop + mobile WCAG, and leaves the queue.
    await page.goto("/waitlist");
    await expect(page.getByRole("heading", { name: "Lista de espera FIFO" })).toBeVisible();
    await expect(
      page.getByText("Gigabyte GeForce RTX 4070", { exact: true }).first(),
    ).toBeVisible();
    await expect(page.getByText("Turno #1 de 2", { exact: true })).toBeVisible();
    await scanWcag(page, "Desktop waitlist page");

    await page.setViewportSize({ width: 390, height: 844 });
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBeTruthy();
    await scanWcag(page, "Mobile waitlist page");

    await page
      .getByRole("button", { name: /Salir de la lista de Gigabyte GeForce RTX 4070/ })
      .click();
    await expect(page.getByText("No tienes avisos activos por ahora")).toBeVisible();

    // Second buyer is automatically promoted to FIFO #1 of 1.
    await otherPage.reload();
    await expect(otherPage.getByText("Turno #1 de 1", { exact: true })).toBeVisible();

    // Clean up second buyer's subscription.
    await otherPage
      .getByRole("button", { name: /Salir de la lista de espera de Gigabyte GeForce RTX 4070/ })
      .click();
    await expect(otherPage.getByRole("button", { name: "Avísame cuando vuelva" })).toBeVisible();
  } finally {
    await otherContext.close();
  }
});
