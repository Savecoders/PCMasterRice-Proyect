"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { requireSubject } from "../../lib/auth";
import { isAuthReturnPath } from "../../lib/auth-navigation";
import { api, errorMessage } from "../../lib/api";
import { builderBatchSlotsSchema, cartSchema } from "../../lib/contracts";

export type BuilderActionResult = { message: string; ok: boolean };

function sanitizeBuilderNext(raw: FormDataEntryValue | null): string {
  if (isAuthReturnPath(raw) && raw.startsWith("/builder")) {
    return raw;
  }
  return "/builder";
}

export async function addBuildToCart(
  _previous: BuilderActionResult,
  form: FormData,
): Promise<BuilderActionResult> {
  const nextPath = sanitizeBuilderNext(form.get("next"));
  const subject = await requireSubject(nextPath);

  const rawSlots = form.get("slots");
  if (typeof rawSlots !== "string") {
    return { ok: false, message: "Selecciona al menos un componente antes de agregar al carrito." };
  }

  let parsedJson: unknown;
  try {
    parsedJson = JSON.parse(rawSlots);
  } catch {
    return { ok: false, message: "No pudimos leer la configuración seleccionada." };
  }

  const parsed = builderBatchSlotsSchema.safeParse(parsedJson);
  if (!parsed.success) {
    return { ok: false, message: "Selecciona al menos un componente válido para continuar." };
  }
  const slots = Object.fromEntries(
    Object.entries(parsed.data).filter(
      (entry): entry is [string, string] => typeof entry[1] === "string",
    ),
  );
  if (Object.keys(slots).length === 0) {
    return { ok: false, message: "Selecciona al menos un componente válido para continuar." };
  }

  try {
    await api("/v1/cart/batch", cartSchema, {
      subject,
      method: "POST",
      body: { slots },
    });
    revalidatePath("/cart");
    revalidatePath("/checkout");
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }

  redirect("/cart");
}
