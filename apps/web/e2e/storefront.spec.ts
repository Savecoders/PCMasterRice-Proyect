import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { requestFixtureSignIn, signInFixture as signIn } from "./fixture-session";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");
const confirmedOrder = "/orders/10000000-0000-4000-8000-000000000001";
const rejectedOrder = "/orders/10000000-0000-4000-8000-000000000002";
const paidOrder = "/orders/10000000-0000-4000-8000-000000000003";

async function scanWcag(page: Page, screen: string) {
  const result = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect
    .soft(
      result.violations.map((v) => ({ id: v.id, nodes: v.nodes.map((n) => n.target) })),
      screen,
    )
    .toEqual([]);
}

test("browses Go data, persists the cart, creates an unpaid order and isolates accounts", async ({
  page,
  browser,
  baseURL,
}) => {
  const browserErrors: string[] = [];
  page.on("pageerror", (error) => browserErrors.push(error.message));
  page.on("console", (msg) => {
    if (msg.type() === "error" && /hydrat/i.test(msg.text())) {
      browserErrors.push(msg.text());
    }
  });
  await page.goto("/");
  await page
    .getByRole("link", { name: /ASUS Dual GeForce RTX 4060/i })
    .or(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true }))
    .first()
    .waitFor();
  const search = page
    .getByRole("searchbox")
    .or(page.getByRole("textbox", { name: /buscar/i }))
    .first();
  await search.fill("Ryzen");
  await page.getByRole("button", { name: "Buscar", exact: true }).click();
  await expect(page).toHaveURL(/q=Ryzen/);
  await expect(page.getByText("AMD Ryzen 5 7600", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true })).toHaveCount(0);
  await page.goto("/products/GPU-4070");
  await expect(page.getByRole("heading", { name: /Gigabyte GeForce RTX 4070/i })).toBeVisible();
  await expect(
    page
      .locator("main")
      .getByText(/reposición/i)
      .first(),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /GPU-4060|ASUS Dual GeForce RTX 4060/i }).first(),
  ).toHaveAttribute("href", /\/products\/GPU-4060/);

  await signIn(page, "demo-shopper", process.env.COMMERCE_DEMO_BUYER_PASSWORD);
  await page.goto("/products/GPU-4060");
  await page.getByRole("button", { name: "Agregar al carrito" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Carrito actualizado." })).toBeVisible();
  await page.goto("/cart");
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true }).first()).toBeVisible();
  await page.reload();
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true }).first()).toBeVisible();
  await scanWcag(page, "Nonempty cart");
  await page.goto("/checkout");
  const placeOrder = page.getByRole("button", { name: "Crear pedido de prueba" });
  await expect(placeOrder).toBeEnabled();
  await scanWcag(page, "Demo checkout");
  await placeOrder.click();
  await expect(page).toHaveURL(/\/orders\/[\da-f-]+$/);
  const created = new URL(page.url()).pathname;
  await expect(
    page.getByText(/procesando.*pago|pago.*pendiente|pago en proceso/i).first(),
  ).toBeVisible();
  await page.reload();
  await expect(page.getByText("ASUS Dual GeForce RTX 4060", { exact: true }).first()).toBeVisible();
  await page.goto(paidOrder);
  await expect(page.getByRole("heading", { name: "Seguimiento de pedido" })).toBeVisible();
  await expect(page.getByText("Pagado · pendiente de preparación", { exact: true })).toBeVisible();
  await expect(
    page.getByText("El pago está registrado; la preparación sigue pendiente.", { exact: true }),
  ).toBeVisible();
  await scanWcag(page, "Paid order tracking");
  await page.goto(confirmedOrder);
  await expect(page.getByText(/confirmado/i).first()).toBeVisible();
  await page.goto(rejectedOrder);
  await expect(page.getByText(/compensad[oa]|sin stock/i).first()).toBeVisible();

  const isolated = await browser.newContext({ baseURL });
  try {
    const other = await isolated.newPage();
    await signIn(other, "demo-other", process.env.COMMERCE_DEMO_OTHER_PASSWORD);
    await other.goto(created);
    await expect(other.getByText("ASUS Dual GeForce RTX 4060", { exact: true })).toHaveCount(0);
    await expect(other.getByText(/pedido [\da-f-]+/i)).toHaveCount(0);
    const session = await other.request.get("/api/auth/get-session");
    expect(session.status()).toBe(200);
    expect(session.headers()["cache-control"]).toContain("no-store");
    const publicSession = await session.text();
    expect(/"(?:token|accessToken|apiCredential|signingSecret)"\s*:/.test(publicSession)).toBe(
      false,
    );
  } finally {
    await isolated.close();
  }
  expect(browserErrors).toEqual([]);
});

test("rejects public enrollment and revokes local demo sessions on sign-out", async ({ page }) => {
  const enrollment = await page.request.post("/api/auth/sign-up/email", {
    data: {
      name: "Test",
      email: "not-enrolled@example.invalid",
      password: "not-used-for-a-demo-account",
    },
  });
  expect(enrollment.status()).toBe(404);
  expect(await enrollment.json()).toEqual({ error: "not_found" });
  expect(enrollment.headers()["set-cookie"]).toBeUndefined();

  await page.goto("/cart");
  await expect(page).toHaveURL(/\/sign-in\/?(?:\?|$)/);
  const denied = await requestFixtureSignIn(
    page,
    "demo-shopper",
    "not-the-configured-demo-password",
  );
  expect(denied.status()).toBe(401);
  expect(denied.headers()["set-cookie"]).toBeUndefined();
  await page.goto("/cart");
  await expect(page).toHaveURL(/\/sign-in\/?(?:\?|$)/);

  await signIn(page, "demo-shopper", process.env.COMMERCE_DEMO_BUYER_PASSWORD);
  await expect(page).toHaveURL(/\/cart$/);
  await page.goto("/sign-in");
  await page.getByRole("button", { name: "Cerrar sesión" }).click();
  await expect(page.getByRole("heading", { name: "Iniciar sesión" })).toBeVisible();
  const sessionPath = "/api/auth/get-session";
  await expect
    .poll(async () => {
      const response = await page.request.get(sessionPath);
      return response.ok() && (await response.json()) === null;
    })
    .toBe(true);
  await page.goto("/cart");
  await expect(page).toHaveURL(/\/sign-in\/?(?:\?|$)/);
});

test("catalog reflows on a narrow viewport and passes automated WCAG checks", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  await expect(page.getByRole("main")).toBeVisible();
  await expect(page.getByRole("button", { name: "Buscar", exact: true })).toBeVisible();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
  ).toBeTruthy();
  await scanWcag(page, "Narrow catalog");
  const menu = page.getByRole("button", { name: "Menú" });
  await menu.click();
  await expect(menu).toHaveAttribute("aria-expanded", "true");
  const metrics = await page.waitForFunction(
    () => {
      const { vitalLCP, vitalCLS, vitalINP } = document.documentElement.dataset;
      const lcpMs = Number(vitalLCP || NaN);
      const cls = Number(vitalCLS || NaN);
      const inpMs = Number(vitalINP || NaN);
      return Number.isFinite(lcpMs) &&
        lcpMs > 0 &&
        Number.isFinite(cls) &&
        cls >= 0 &&
        Number.isFinite(inpMs) &&
        inpMs >= 0
        ? { lcpMs, cls, inpMs }
        : null;
    },
    undefined,
    { timeout: 10_000 },
  );
  console.log(
    "Local catalog vitals (Chromium, 390x844, menu click):",
    JSON.stringify(await metrics.jsonValue()),
  );
  await metrics.dispose();
});
