"use server";
import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { requireSubject } from "../../lib/auth";
import { api, errorMessage } from "../../lib/api";
import { isAllowedCheckoutRedirect } from "../../lib/redirect";
import {
  billingDocTypeSchema,
  cartSchema,
  checkoutSchema,
  orderSchema,
  quantitySchema,
  stripeSessionSchema,
} from "../../lib/contracts";
export type ActionResult = { message: string; ok: boolean };
export async function updateCart(_previous: ActionResult, form: FormData): Promise<ActionResult> {
  const subject = await requireSubject(form.get("next") ?? "/cart");
  const parsed = quantitySchema.safeParse({ sku: form.get("sku"), quantity: form.get("quantity") });
  if (!parsed.success) return { ok: false, message: "Indica una cantidad entera entre 0 y 10." };
  try {
    await api(`/v1/cart/${encodeURIComponent(parsed.data.sku)}`, cartSchema, {
      subject,
      method: "PUT",
      body: { quantity: parsed.data.quantity },
    });
    revalidatePath("/cart");
    revalidatePath("/checkout");
    return {
      ok: true,
      message:
        parsed.data.quantity === 0 ? "Producto eliminado del carrito." : "Carrito actualizado.",
    };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}
export async function createOrder(_previous: ActionResult, form: FormData): Promise<ActionResult> {
  const subject = await requireSubject("/checkout");
  const parsed = checkoutSchema.safeParse({
    revision: form.get("revision"),
    expectedTotalCents: form.get("expectedTotalCents"),
  });
  if (!parsed.success) return { ok: false, message: "Revisa el carrito antes de crear el pedido." };
  const billingParsed = billingDocTypeSchema.safeParse(
    form.get("billingDocType") ?? "CONSUMIDOR_FINAL",
  );
  const billingDocType = billingParsed.success ? billingParsed.data : "CONSUMIDOR_FINAL";
  let destination = "";
  try {
    const order = await api("/v1/orders", orderSchema, {
      subject,
      method: "POST",
      body: parsed.data,
    });
    destination = `/orders/${encodeURIComponent(order.id)}`;
    if (process.env.STRIPE_CHECKOUT_ENABLED === "1") {
      const origin = process.env.BETTER_AUTH_URL ?? "http://127.0.0.1:3000";
      const session = await api(
        `/v1/orders/${encodeURIComponent(order.id)}/stripe-session`,
        stripeSessionSchema,
        {
          subject,
          method: "POST",
          body: {
            billingDocType,
            successUrl: `${origin}${destination}`,
            cancelUrl: `${origin}/checkout`,
          },
        },
      );
      if (isAllowedCheckoutRedirect(session.checkoutUrl, origin)) {
        destination = session.checkoutUrl;
      }
    }
    revalidatePath("/cart");
    revalidatePath("/orders");
    revalidatePath("/checkout");
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
  redirect(destination);
}
