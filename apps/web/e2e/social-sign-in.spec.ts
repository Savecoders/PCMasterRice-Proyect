import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { signInFixture } from "./fixture-session";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");

async function scanAuthWcag(page: Page, label: string) {
  const results = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(results.violations, `${label} WCAG 2.2 AA violations`).toEqual([]);
}

test("shows distraction-free auth chrome, social CTAs, and passes WCAG checks", async ({
  page,
}) => {
  await page.goto("/sign-in");
  await expect(page.getByRole("heading", { name: "Iniciar sesión" })).toBeVisible();
  await expect(page.getByRole("banner")).toHaveCount(0);
  await expect(page.getByRole("contentinfo")).toHaveCount(0);
  await expect(
    page.getByText(/acceso de prueba|perfil de prueba|demo-shopper|demo-other/i),
  ).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Cerrar sesión" })).toHaveCount(0);
  for (const provider of ["Google", "LinkedIn", "Facebook"]) {
    const button = page.getByRole("button", { name: `Continuar con ${provider}` });
    await expect(button).toBeVisible();
    await expect(button).toBeDisabled();
  }
  await scanAuthWcag(page, "Desktop sign-in");

  await page.getByRole("link", { name: "Crear cuenta" }).click();
  await expect(page).toHaveURL(/\/register$/);
  await expect(page.getByRole("heading", { name: "Crear cuenta" })).toBeVisible();
  await expect(page.getByRole("banner")).toHaveCount(0);
  await expect(page.getByRole("contentinfo")).toHaveCount(0);
  await expect(page.getByLabel("Correo electrónico", { exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "Ver catálogo" })).toBeVisible();
  await expect(
    page.getByText(/acceso de prueba|perfil de prueba|demo-shopper|demo-other/i),
  ).toHaveCount(0);
  for (const provider of ["Google", "LinkedIn", "Facebook"]) {
    const button = page.getByRole("button", { name: `Crear cuenta con ${provider}` });
    await expect(button).toBeVisible();
    await expect(button).toBeDisabled();
  }
  await scanAuthWcag(page, "Desktop register");

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/sign-in");
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
  ).toBeTruthy();
  await scanAuthWcag(page, "Mobile sign-in");
});

test("returns shoppers to the requested page and only offers sign-out with a session", async ({
  page,
}) => {
  await page.goto("/products/GPU-4060");
  await page.getByRole("button", { name: "Agregar al carrito" }).click();
  await expect(page).toHaveURL(
    (url) => url.pathname === "/sign-in" && url.searchParams.get("next") === "/products/GPU-4060",
  );

  for (const next of [
    "/cart",
    "/checkout",
    "/orders/10000000-0000-4000-8000-000000000001",
    "/orders",
  ]) {
    await page.goto(next);
    await expect(page).toHaveURL(
      (url) => url.pathname === "/sign-in" && url.searchParams.get("next") === next,
    );
  }
  await signInFixture(page, "demo-shopper", process.env.COMMERCE_DEMO_BUYER_PASSWORD, "/orders");
  await expect(page).toHaveURL(/\/orders$/);
  await expect(page.getByRole("heading", { name: "Mis pedidos" })).toBeVisible();
  await page.goto("/sign-in");
  await expect(page.getByRole("button", { name: "Cerrar sesión" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Tu cuenta" })).toBeVisible();
});

test("sends the browser to the configured auth origin without losing the destination", async ({
  page,
  baseURL,
}) => {
  if (!baseURL) throw new Error("Use the disposable storefront runner.");
  const canonical = new URL("/sign-in?next=%2Forders", baseURL);
  const alias = new URL(canonical);
  alias.hostname = "localhost";
  await page.goto(alias.href);
  await expect(page).toHaveURL(canonical.href);
  await expect(page.getByRole("heading", { name: "Iniciar sesión" })).toBeVisible();
});
