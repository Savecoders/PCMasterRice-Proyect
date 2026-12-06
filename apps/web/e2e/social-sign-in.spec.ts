import { expect, test } from "@playwright/test";

test.skip(!process.env.STOREFRONT_TEST_URL, "Use the disposable storefront runner.");

test("shows social sign-in options separately from demo access", async ({ page }) => {
  await page.goto("/sign-in");
  const social = page.getByRole("group", { name: "Ingreso con redes sociales" });
  await expect(social.getByRole("button", { name: "Continuar con Google" })).toBeDisabled();
  await expect(social.getByRole("button", { name: "Continuar con GitHub" })).toBeDisabled();
  await expect(social.getByText("El acceso con redes sociales no está configurado en este entorno.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Iniciar sesión", exact: true })).toBeEnabled();
});
