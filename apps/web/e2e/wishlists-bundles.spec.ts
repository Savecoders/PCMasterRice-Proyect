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

test("saves products to named wishlists, adds server-priced bundles to cart, and passes WCAG checks", async ({
  page,
}) => {
  // PDP renders server-priced AM5 bundle on CPU-7600.
  await page.goto("/products/CPU-7600");
  await expect(page.getByText("Kit base AM5 (CPU + Placa + 32 GB DDR5)")).toBeVisible();
  await expect(page.getByText("$453,15", { exact: true })).toBeVisible();

  // Sign in and save CPU-7600 into a new named wishlist right from the PDP.
  await signIn(
    page,
    "demo-shopper",
    process.env.COMMERCE_DEMO_BUYER_PASSWORD,
    "/products/CPU-7600",
  );
  await page.getByLabel("Nombre de tu lista").fill("Setup escritorio 2026");
  await page.getByRole("button", { name: "Guardar en lista" }).click();
  await expect(page.getByText("Guardado en «Setup escritorio 2026».")).toBeVisible();

  // Visit /wishlists, verify persistence + WCAG on desktop & mobile, add to cart, and delete list.
  await page.goto("/wishlists");
  await expect(page.getByRole("heading", { name: "Mis listas guardadas" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Setup escritorio 2026" })).toBeVisible();
  await expect(page.getByText("AMD Ryzen 5 7600", { exact: true }).first()).toBeVisible();
  await scanWcag(page, "Desktop wishlists");

  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
  ).toBeTruthy();
  await scanWcag(page, "Mobile wishlists");

  await page.setViewportSize({ width: 1440, height: 900 });
  await page
    .getByRole("button", {
      name: /Agregar disponibles al carrito \(1\) desde Setup escritorio 2026/,
    })
    .click();
  await expect(page).toHaveURL(/\/cart$/);
  await expect(page.getByText("AMD Ryzen 5 7600", { exact: true }).first()).toBeVisible();

  // Add server-priced wireless desk bundle right from /cart.
  await page
    .getByRole("button", { name: /Agregar combo al carrito: Pack escritorio inalámbrico/ })
    .click();
  await expect(page.getByText("HyperX Cloud III Wireless", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("Corsair K65 Plus Wireless", { exact: true }).first()).toBeVisible();

  // Clean up created wishlist.
  await page.goto("/wishlists");
  await page.getByRole("button", { name: "Eliminar lista Setup escritorio 2026" }).click();
  await expect(page.getByText("Aún no creaste ninguna lista")).toBeVisible();
});
