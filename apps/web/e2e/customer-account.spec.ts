import { expect, test } from "@playwright/test";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");

test("shows email and password without a configured social provider", async ({ page }) => {
  await page.goto("/sign-in?next=%2Forders");
  await expect(page.getByLabel("Correo electrónico", { exact: true })).toBeVisible();
  await expect(page.getByLabel("Contraseña", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Iniciar sesión", exact: true })).toBeVisible();
  await expect(page.getByText(/perfil de prueba|demo-shopper|demo-other/i)).toHaveCount(0);
  await page.getByRole("link", { name: "Crear cuenta" }).click();
  await expect(page.getByLabel("Nombre", { exact: true })).toBeVisible();
  await expect(page.getByLabel("Correo electrónico", { exact: true })).toBeVisible();
  await expect(page.getByLabel("Contraseña", { exact: true })).toBeVisible();
});

test("registers and signs back in to the same customer cart", async ({ page }) => {
  const email = `customer-${crypto.randomUUID()}@example.invalid`;
  const password = `pw-${crypto.randomUUID()}`;
  await page.goto("/register?next=%2Fproducts%2FGPU-4060");
  await page.getByLabel("Nombre", { exact: true }).fill("Cliente");
  await page.getByLabel("Correo electrónico", { exact: true }).fill(email);
  await page.getByLabel("Contraseña", { exact: true }).fill(password);
  const registration = page.waitForResponse(
    (response) => new URL(response.url()).pathname === "/api/auth/sign-up/email",
  );
  await page.getByRole("button", { name: "Crear cuenta", exact: true }).click();
  const response = await registration;
  expect(response.ok()).toBe(true);
  await expect(page).toHaveURL(/\/products\/GPU-4060$/);
  const publicSession = await page.request.get("/api/auth/get-session");
  expect(await publicSession.json()).toEqual({
    session: { expiresAt: expect.any(String) },
    user: { name: "Cliente" },
  });
  await page.getByRole("button", { name: "Agregar al carrito" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Carrito actualizado." })).toBeVisible();
  await page.goto("/cart");
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true }).first()).toBeVisible();
  await page.goto("/sign-in");
  await page.getByRole("button", { name: "Cerrar sesión" }).click();
  await expect(page.getByRole("heading", { name: "Iniciar sesión" })).toBeVisible();
  await page.goto("/cart");
  await expect(page).toHaveURL(/\/sign-in\?next=%2Fcart$/);
  await page.getByLabel("Correo electrónico", { exact: true }).fill(email);
  await page.getByLabel("Contraseña", { exact: true }).fill("incorrect-password");
  await page.getByRole("button", { name: "Iniciar sesión", exact: true }).click();
  await expect(page.getByText("El correo o la contraseña no son correctos.")).toBeVisible();
  await page.getByLabel("Contraseña", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Iniciar sesión", exact: true }).click();
  await expect(page).toHaveURL(/\/cart$/);
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true }).first()).toBeVisible();
});

test("rejects invalid registration attempts without issuing a session", async ({
  request,
  baseURL,
}) => {
  const fields = {
    name: "Cliente",
    email: "customer@example.invalid",
    password: crypto.randomUUID(),
  };
  for (const entry of [
    { origin: "http://outside.invalid", data: fields, status: 403 },
    { origin: baseURL!, data: { ...fields, email: "demo-shopper@example.invalid" }, status: 400 },
    { origin: baseURL!, data: { ...fields, callbackURL: "https://outside.invalid/" }, status: 400 },
  ]) {
    const response = await request.post("/api/auth/sign-up/email", {
      data: entry.data,
      headers: { Origin: entry.origin },
    });
    expect(response.status()).toBe(entry.status);
    expect(response.headers()["set-cookie"]).toBeUndefined();
  }
  expect(await (await request.get("/api/auth/get-session")).json()).toBeNull();
});
