import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");

async function scanWcag(page: Page, label: string) {
  const results = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(results.violations, `${label} WCAG 2.2 AA violations`).toEqual([]);
}

test("filters by brand, sort, and price range and renders structured PDP specs", async ({
  page,
}) => {
  await page.goto("/?brand=HyperX&sort=price_asc&minUsd=100&maxUsd=200#catalogo");
  await expect(page.getByText("HyperX Cloud III Wireless", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true })).toHaveCount(0);
  await scanWcag(page, "Filtered catalog");

  await page.getByRole("link", { name: "HyperX Cloud III Wireless" }).first().click();
  await expect(page).toHaveURL(/\/products\/AUD-CLOUD3$/);
  await expect(page.getByRole("heading", { name: /HyperX Cloud III Wireless/i })).toBeVisible();
  await expect(page.getByText("53 mm dinámicos en ángulo", { exact: true })).toBeVisible();
  await expect(page.getByText("Hasta 120 horas", { exact: true })).toBeVisible();
  await scanWcag(page, "Headset PDP");
});

test("builds a side-by-side comparison via the tray and highlights differences", async ({
  page,
}) => {
  await page.goto("/?category=Audio+y+headsets#catalogo");
  const compareButtons = page.getByRole("button", { name: "Comparar", exact: true });
  await expect(compareButtons).toHaveCount(2);
  await compareButtons.first().click();
  await compareButtons.first().click();
  await expect(page.getByRole("button", { name: "En comparador ✓" })).toHaveCount(2);

  const tray = page.getByRole("complementary", { name: "Bandeja de comparación" });
  await expect(tray).toBeVisible();
  await expect(tray).toContainText("Comparar (2/4)");
  await tray.getByRole("link", { name: /Ver tabla/ }).click();

  await expect(page).toHaveURL(/\/compare\?skus=AUD-CLOUD3%2CAUD-WH720/);
  await expect(page.getByRole("heading", { name: "Comparador técnico" })).toBeVisible();
  await expect(page.getByText("53 mm dinámicos en ángulo")).toBeVisible();
  await expect(page.getByText("Cancelación activa (procesador V1)")).toBeVisible();
  await scanWcag(page, "Desktop compare table");

  await page.getByRole("checkbox", { name: "Solo diferencias" }).click();
  await expect(page.getByText("53 mm dinámicos en ángulo", { exact: true })).toBeVisible();

  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
  ).toBeTruthy();
  await scanWcag(page, "Mobile compare table");

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/compare?skus=GPU-4060,GPU-4070");
  await expect(page.getByText("Ada Lovelace").first()).toBeVisible();
  await page.getByRole("checkbox", { name: "Solo diferencias" }).click();
  await expect(page.getByText("Ada Lovelace")).toHaveCount(0);
  await expect(page.getByText("8 GB GDDR6", { exact: true })).toBeVisible();
});
