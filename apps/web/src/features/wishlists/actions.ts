"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { z } from "zod";
import { requireSubject } from "../../lib/auth";
import { isAuthReturnPath } from "../../lib/auth-navigation";
import { api, errorMessage } from "../../lib/api";
import { cartSchema, waitlistRemovalSchema, wishlistSchema } from "../../lib/contracts";

export type WishlistActionResult = { ok: boolean; message: string };

const uuidSchema = z
  .string()
  .regex(/^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$/);
const skuSchema = z.string().regex(/^[A-Z0-9-]{1,40}$/);
const bundleCodeSchema = z.string().regex(/^BUNDLE-[A-Z0-9-]{1,32}$/);
const nameSchema = z.string().trim().min(1).max(60);

export async function createWishlist(
  _previous: WishlistActionResult,
  form: FormData,
): Promise<WishlistActionResult> {
  const subject = await requireSubject("/wishlists");
  const name = nameSchema.safeParse(form.get("name"));
  if (!name.success) {
    return { ok: false, message: "Escribe un nombre de entre 1 y 60 caracteres." };
  }
  try {
    await api("/v1/wishlists", wishlistSchema, {
      subject,
      method: "POST",
      body: { name: name.data },
    });
    revalidatePath("/wishlists");
    return { ok: true, message: `Lista «${name.data}» creada.` };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}

export async function deleteWishlist(
  _previous: WishlistActionResult,
  form: FormData,
): Promise<WishlistActionResult> {
  const subject = await requireSubject("/wishlists");
  const id = uuidSchema.safeParse(form.get("wishlistId"));
  if (!id.success) return { ok: false, message: "Lista inválida." };
  try {
    await api(`/v1/wishlists/${encodeURIComponent(id.data)}`, waitlistRemovalSchema, {
      subject,
      method: "DELETE",
    });
    revalidatePath("/wishlists");
    return { ok: true, message: "Lista eliminada." };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}

export async function saveSkuToWishlist(
  _previous: WishlistActionResult,
  form: FormData,
): Promise<WishlistActionResult> {
  const sku = skuSchema.safeParse(form.get("sku"));
  if (!sku.success) return { ok: false, message: "Código de producto inválido." };
  const productPath = `/products/${encodeURIComponent(sku.data)}`;
  const subject = await requireSubject(productPath);

  const rawExistingId = form.get("wishlistId");
  const rawNewName = form.get("newName");
  let targetId: string | null = null;
  let targetName = "";

  if (typeof rawNewName === "string" && rawNewName.trim().length > 0) {
    const parsedName = nameSchema.safeParse(rawNewName);
    if (!parsedName.success) {
      return {
        ok: false,
        message: "El nombre de la nueva lista debe tener entre 1 y 60 caracteres.",
      };
    }
    try {
      const created = await api("/v1/wishlists", wishlistSchema, {
        subject,
        method: "POST",
        body: { name: parsedName.data },
      });
      targetId = created.id;
      targetName = created.name;
    } catch (error) {
      return { ok: false, message: errorMessage(error) };
    }
  } else {
    const parsedId = uuidSchema.safeParse(rawExistingId);
    if (!parsedId.success) {
      return {
        ok: false,
        message: "Elige una lista existente o escribe un nombre para crear una nueva.",
      };
    }
    targetId = parsedId.data;
  }

  try {
    const updated = await api(
      `/v1/wishlists/${encodeURIComponent(targetId)}/items/${encodeURIComponent(sku.data)}`,
      wishlistSchema,
      { subject, method: "PUT" },
    );
    revalidatePath(productPath);
    revalidatePath("/wishlists");
    return {
      ok: true,
      message: `Guardado en «${targetName || updated.name}».`,
    };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}

export async function removeWishlistItem(
  _previous: WishlistActionResult,
  form: FormData,
): Promise<WishlistActionResult> {
  const subject = await requireSubject("/wishlists");
  const id = uuidSchema.safeParse(form.get("wishlistId"));
  const sku = skuSchema.safeParse(form.get("sku"));
  if (!id.success || !sku.success) {
    return { ok: false, message: "Datos de lista inválidos." };
  }
  try {
    await api(
      `/v1/wishlists/${encodeURIComponent(id.data)}/items/${encodeURIComponent(sku.data)}`,
      waitlistRemovalSchema,
      { subject, method: "DELETE" },
    );
    revalidatePath("/wishlists");
    revalidatePath(`/products/${encodeURIComponent(sku.data)}`);
    return { ok: true, message: "Producto quitado de la lista." };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}

export async function addWishlistToCart(
  _previous: WishlistActionResult,
  form: FormData,
): Promise<WishlistActionResult> {
  const subject = await requireSubject("/wishlists");
  const id = uuidSchema.safeParse(form.get("wishlistId"));
  if (!id.success) return { ok: false, message: "Lista inválida." };
  try {
    await api(`/v1/wishlists/${encodeURIComponent(id.data)}/cart`, cartSchema, {
      subject,
      method: "POST",
    });
    revalidatePath("/cart");
    revalidatePath("/checkout");
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
  redirect("/cart");
}

export async function addBundleToCart(
  _previous: WishlistActionResult,
  form: FormData,
): Promise<WishlistActionResult> {
  const code = bundleCodeSchema.safeParse(form.get("code"));
  const rawNext = form.get("next");
  const nextPath = isAuthReturnPath(rawNext) ? rawNext : "/cart";
  const subject = await requireSubject(nextPath);
  if (!code.success) return { ok: false, message: "Combo inválido." };
  try {
    await api(`/v1/bundles/${encodeURIComponent(code.data)}/cart`, cartSchema, {
      subject,
      method: "POST",
    });
    revalidatePath("/cart");
    revalidatePath("/checkout");
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
  redirect("/cart");
}
