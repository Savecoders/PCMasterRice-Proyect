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

test("supports Cmd+K search, Ecuador shipping estimator, verified reviews/Q&A, warranty RMA, and slide-over cart drawer", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });

  // 1. Instant Cmd+K search powered by Go catalog API.
  await page.goto("/");
  await page.getByRole("button", { name: /Buscar rápido/ }).click();
  const searchInput = page.getByPlaceholder(
    "Buscar por SKU, marca, modelo o categoría..."
  );
  await expect(searchInput).toBeVisible();
  await searchInput.fill("HyperX");
  const cloudResult = page
    .getByRole("option")
    .filter({ hasText: "HyperX Cloud III Wireless" })
    .first();
  await expect(cloudResult).toBeVisible();
  await expect(cloudResult).toContainText("$149,00");
  await cloudResult.click();
  await expect(page).toHaveURL(/\/products\/AUD-CLOUD3$/);

  // 2. Ecuador shipping & warranty estimator on PDP (>= $300 free vs < $300 paid).
  await page.goto("/products/GPU-4060");
  await expect(page.getByText("Entrega y garantía · Ecuador")).toBeVisible();
  await expect(page.getByText("Garantía 12 meses")).toBeVisible();
  await page
    .getByLabel("Destino o modalidad de entrega")
    .selectOption("quito_cuenca");
  await expect(
    page.getByText("Envío bonificado por superar $300,00.")
  ).toBeVisible();

  await page.goto("/products/RAM-32G");
  await page
    .getByLabel("Destino o modalidad de entrega")
    .selectOption("guayaquil_urban");
  await expect(page.getByText("$4,00", { exact: true })).toBeVisible();

  // 3. Verified-purchase-only review gate: unpurchased GPU-4060 hides review form;
  //    CONFIRMED order RAM-32G allows one verified review + product Q&A.
  await signIn(
    page,
    "demo-shopper",
    process.env.COMMERCE_DEMO_BUYER_PASSWORD,
    "/products/GPU-4060"
  );
  await expect(
    page.getByRole("button", { name: "Publicar reseña verificada" })
  ).toHaveCount(0);
  await expect(
    page.getByText(
      "Las reseñas se habilitan automáticamente cuando tienes un pedido confirmado que incluye este SKU."
    )
  ).toBeVisible();

  await page.goto("/products/RAM-32G");
  await expect(
    page.getByText("Aún no hay reseñas verificadas para este producto.")
  ).toBeVisible();
  await page.getByLabel("Título").fill("Estable con EXPO 5600");
  await page
    .getByLabel("Comentario")
    .fill("Arrancó en el primer encendido con perfil EXPO.\nTemperaturas estables bajo carga.");
  await page.getByRole("button", { name: "Publicar reseña verificada" }).click();
  await expect(page.getByText("Tu reseña verificada fue publicada.")).toBeVisible();

  await page
    .getByLabel("Haz una pregunta técnica")
    .fill("¿Funciona estable en placas Micro-ATX AM5?\nUso dos módulos en dual channel.");
  await page.getByRole("button", { name: "Enviar pregunta" }).click();
  await expect(page.getByText("Tu pregunta fue registrada.")).toBeVisible();

  await page.reload();
  await expect(page.getByText("Compra verificada")).toBeVisible();
  await expect(page.getByText("Estable con EXPO 5600")).toBeVisible();
  await expect(page.getByText("5.0 (1)")).toBeVisible();
  await expect(
    page.getByText("¿Funciona estable en placas Micro-ATX AM5? Uso dos módulos en dual channel.")
  ).toBeVisible();
  await scanWcag(page, "Desktop PDP with shipping and verified reviews");

  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth
    )
  ).toBeTruthy();
  await scanWcag(page, "Mobile PDP with shipping and verified reviews");

  // 4. CONFIRMED order displays direct 12-month warranty and RMA reference.
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/orders/10000000-0000-4000-8000-000000000001");
  await expect(
    page.getByText("Garantía directa y referencia RMA (12 meses)")
  ).toBeVisible();
  await expect(page.getByText("RMA-10000000-RAM-32G")).toBeVisible();
  await scanWcag(page, "Desktop confirmed order warranty");

  // 5. Slide-over CartDrawer updates Go-priced cart live + /cart shipping estimator.
  await page.goto("/products/RAM-32G");
  await page.getByRole("button", { name: "Agregar al carrito" }).click();
  await expect(
    page.getByRole("status").filter({ hasText: "Carrito actualizado." })
  ).toBeVisible();

  await page.getByRole("button", { name: "Abrir carrito rápido" }).click();
  const drawer = page.getByRole("dialog");
  await expect(drawer).toBeVisible();
  await expect(drawer.getByRole("link", { name: "Kingston Fury Beast 32 GB" })).toBeVisible();
  await expect(drawer.getByText("$89,00").first()).toBeVisible();

  await drawer
    .getByRole("button", {
      name: "Aumentar cantidad de Kingston Fury Beast 32 GB",
    })
    .click();
  await expect(drawer.getByText("$178,00").first()).toBeVisible();
  await scanWcag(page, "Desktop slide-over cart drawer");

  await drawer.getByRole("link", { name: "Ver carrito" }).click();
  await expect(page).toHaveURL(/\/cart$/);
  await expect(page.getByText("Entrega y garantía · Ecuador")).toBeVisible();

  // Select paid Guayaquil urban shipping on /cart ($178 -> $4.00), then cross $300 via CartDrawer
  // and verify ShippingEstimator updates live to free shipping without changing the dropdown.
  await page
    .getByLabel("Destino o modalidad de entrega")
    .selectOption("guayaquil_urban");
  await expect(page.getByText("$4,00", { exact: true })).toBeVisible();

  await page.getByRole("button", { name: "Abrir carrito rápido" }).click();
  const incBtn = drawer.getByRole("button", {
    name: "Aumentar cantidad de Kingston Fury Beast 32 GB",
  });
  await incBtn.click();
  await expect(drawer.getByText("$267,00").first()).toBeVisible();
  await incBtn.click();
  await expect(drawer.getByText("$356,00").first()).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(
    page.getByText("Envío bonificado por superar $300,00.")
  ).toBeVisible();

  // Remove RAM-32G from the slide-over drawer so subsequent E2E specs start clean.
  await page.getByRole("button", { name: "Abrir carrito rápido" }).click();
  await drawer
    .getByRole("button", {
      name: "Quitar Kingston Fury Beast 32 GB del carrito",
    })
    .click();
  await expect(drawer.getByText("Tu carrito está vacío por ahora.")).toBeVisible();
});
