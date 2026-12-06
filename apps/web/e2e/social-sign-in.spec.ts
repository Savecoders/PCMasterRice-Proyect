import { expect, test } from "@playwright/test";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");

test("shows usable demo access and an honest path to customer registration", async ({ page }) => {
  await page.goto("/sign-in");
  await expect(page.getByRole("heading", { name: "Acceso de prueba" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "Perfil de prueba" })).toBeVisible();
  await expect(page.getByRole("button", { name: /Continuar con (Google|GitHub)|Cerrar sesión/ })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Iniciar sesión", exact: true })).toBeEnabled();
  await page.getByRole("link", { name: "Crear cuenta" }).click();
  await expect(page).toHaveURL(/\/register$/);
  await expect(page.getByRole("heading", { name: "Crear cuenta" })).toBeVisible();
  await expect(page.getByText("El registro de clientes no está disponible en este entorno de prueba.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Ir al acceso de prueba" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "Perfil de prueba" })).toHaveCount(0);
});

test("returns shoppers to the requested page and only offers sign-out with a session", async ({ page }) => {
  await page.goto("/products/GPU-4060");
  await page.getByRole("button", { name: "Agregar al carrito" }).click();
  await expect(page).toHaveURL(url => url.pathname === "/sign-in" && url.searchParams.get("next") === "/products/GPU-4060");

  for (const next of ["/cart", "/checkout", "/orders/10000000-0000-4000-8000-000000000001", "/orders"]) {
    await page.goto(next);
    await expect(page).toHaveURL(url => url.pathname === "/sign-in" && url.searchParams.get("next") === next);
  }
  const password = process.env.COMMERCE_DEMO_BUYER_PASSWORD;
  if (!password) throw new Error("Use the disposable demo credentials from the runner.");
  await page.getByRole("combobox", { name: "Perfil de prueba" }).selectOption("demo-shopper");
  await page.getByLabel("Clave de prueba").fill(password);
  await page.getByRole("button", { name: "Iniciar sesión", exact: true }).click();
  await expect(page).toHaveURL(/\/orders$/);
  await expect(page.getByRole("heading", { name: "Mis pedidos" })).toBeVisible();
  await page.goto("/sign-in");
  await expect(page.getByRole("button", { name: "Cerrar sesión" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "Perfil de prueba" })).toHaveCount(0);
});

test("sends the browser to the configured auth origin without losing the destination", async ({ page, baseURL }) => {
  if (!baseURL) throw new Error("Use the disposable storefront runner.");
  const canonical = new URL("/sign-in?next=%2Forders", baseURL);
  const alias = new URL(canonical);
  alias.hostname = "localhost";
  await page.goto(alias.href);
  await expect(page).toHaveURL(canonical.href);
  await expect(page.getByRole("combobox", { name: "Perfil de prueba" })).toBeVisible();
});
