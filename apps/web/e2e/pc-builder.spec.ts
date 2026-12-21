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

test("detects incompatibilities, swaps out-of-stock alternatives, and adds a valid build to cart", async ({
  page,
}) => {
  await page.goto(
    "/builder?cpu=CPU-7600&motherboard=MB-B760M&ram=RAM-32G&gpu=GPU-4070&psu=PSU-450",
  );

  await expect(page.getByRole("heading", { name: "Armador guiado de PC" })).toBeVisible();
  await expect(page.getByText("Socket incompatible", { exact: true })).toBeVisible();
  await expect(page.getByText("Memoria DDR incompatible", { exact: true })).toBeVisible();
  await expect(page.getByText("Fuente insuficiente", { exact: true })).toBeVisible();
  await expect(page.getByText("Sin stock inmediato", { exact: true })).toBeVisible();

  const submitBtn = page.getByRole("button", { name: "Agregar armado al carrito" });
  await expect(submitBtn).toBeDisabled();
  await scanWcag(page, "Incompatible builder desktop");

  // Resolve socket/DDR, PSU wattage, and out-of-stock GPU using 1-click Go alternative buttons.
  await page
    .getByRole("button", { name: /Cambiar a MSI PRO B650M-A WiFi/ })
    .first()
    .click();
  await expect(page).toHaveURL(/motherboard=MB-B650M/);
  await expect(page.getByText("Socket incompatible", { exact: true })).toHaveCount(0);
  await expect(page.getByText("Memoria DDR incompatible", { exact: true })).toHaveCount(0);

  await page
    .getByRole("button", { name: /Cambiar a Seasonic Focus GX-650/ })
    .first()
    .click();
  await expect(page).toHaveURL(/psu=PSU-650/);
  await expect(page.getByText("Fuente insuficiente", { exact: true })).toHaveCount(0);

  await page
    .getByRole("button", { name: /Cambiar a ASUS Dual GeForce RTX 4060/ })
    .first()
    .click();
  await expect(page).toHaveURL(/gpu=GPU-4060/);
  await expect(page.getByText("Sin stock inmediato", { exact: true })).toHaveCount(0);

  // Add storage and case to complete the 7-part AM5 build.
  await page.getByRole("button", { name: "Seleccionar Samsung 990 EVO 1 TB" }).click();
  await expect(page).toHaveURL(/storage=SSD-1TB/);
  await page.getByRole("button", { name: "Seleccionar Corsair 4000D Airflow" }).click();
  await expect(page).toHaveURL(/case=CASE-4000D/);

  await expect(page.getByTestId("builder-total")).toContainText("1.098,00");
  await expect(submitBtn).toBeEnabled();
  await scanWcag(page, "Compatible builder desktop");

  // Submitting while signed out must preserve the exact build URL across sign-in.
  const expectedBuildPath =
    "/builder?cpu=CPU-7600&motherboard=MB-B650M&ram=RAM-32G&gpu=GPU-4060&storage=SSD-1TB&psu=PSU-650&case=CASE-4000D";
  await submitBtn.click();
  await expect(page).toHaveURL(
    (url) => url.pathname === "/sign-in" && url.searchParams.get("next") === expectedBuildPath,
  );

  // Sign in with the preserved return URL and add the entire validated build to Redis cart in one step.
  await signIn(page, "demo-shopper", process.env.COMMERCE_DEMO_BUYER_PASSWORD, expectedBuildPath);
  await expect(page).toHaveURL(expectedBuildPath);
  await page.getByRole("button", { name: "Agregar armado al carrito" }).click();
  await expect(page).toHaveURL(/\/cart$/);
  await expect(page.getByText("MSI PRO B650M-A WiFi", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("Corsair 4000D Airflow", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("Seasonic Focus GX-650", { exact: true }).first()).toBeVisible();

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(expectedBuildPath);
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
  ).toBeTruthy();
  await scanWcag(page, "Mobile builder");
});
