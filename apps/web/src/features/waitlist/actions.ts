'use server';

import { revalidatePath } from 'next/cache';
import { z } from 'zod';
import { requireSubject } from '../../lib/auth';
import { isAuthReturnPath } from '../../lib/auth-navigation';
import { api, errorMessage } from '../../lib/api';
import {
  waitlistRemovalSchema,
  waitlistSubscriptionSchema,
  type WaitlistSubscription,
} from '../../lib/contracts';

export type WaitlistActionResult = {
  ok: boolean;
  message: string;
  subscription: WaitlistSubscription | null;
};

const skuSchema = z.string().regex(/^[A-Z0-9-]{1,40}$/);

function parseSku(raw: FormDataEntryValue | null): string | null {
  const parsed = skuSchema.safeParse(raw);
  return parsed.success ? parsed.data : null;
}

export async function joinWaitlist(
  _previous: WaitlistActionResult,
  form: FormData
): Promise<WaitlistActionResult> {
  const sku = parseSku(form.get('sku'));
  if (!sku) {
    return {
      ok: false,
      message: 'Código de producto inválido.',
      subscription: null,
    };
  }
  const subject = await requireSubject(`/products/${encodeURIComponent(sku)}`);
  try {
    const subscription = await api(
      `/v1/waitlist/${encodeURIComponent(sku)}`,
      waitlistSubscriptionSchema,
      { subject, method: 'PUT' }
    );
    revalidatePath(`/products/${encodeURIComponent(sku)}`);
    revalidatePath('/waitlist');
    return {
      ok: true,
      message: `Te anotamos en la lista de espera FIFO (turno #${subscription.position} de ${subscription.queueLength}).`,
      subscription,
    };
  } catch (error) {
    return {
      ok: false,
      message: errorMessage(error),
      subscription: null,
    };
  }
}

export async function leaveWaitlist(
  _previous: WaitlistActionResult,
  form: FormData
): Promise<WaitlistActionResult> {
  const sku = parseSku(form.get('sku'));
  if (!sku) {
    return {
      ok: false,
      message: 'Código de producto inválido.',
      subscription: null,
    };
  }
  const rawNext = form.get('next');
  const nextPath = isAuthReturnPath(rawNext) ? rawNext : '/waitlist';
  const subject = await requireSubject(nextPath);
  try {
    await api(
      `/v1/waitlist/${encodeURIComponent(sku)}`,
      waitlistRemovalSchema,
      { subject, method: 'DELETE' }
    );
    revalidatePath(`/products/${encodeURIComponent(sku)}`);
    revalidatePath('/waitlist');
    return {
      ok: true,
      message: 'Saliste de la lista de espera de este producto.',
      subscription: null,
    };
  } catch (error) {
    return {
      ok: false,
      message: errorMessage(error),
      subscription: null,
    };
  }
}

export async function toggleWaitlist(
  previous: WaitlistActionResult,
  form: FormData
): Promise<WaitlistActionResult> {
  const intent = form.get('intent');
  if (intent === 'leave') {
    const res = await leaveWaitlist(previous, form);
    return res.ok ? res : { ...res, subscription: previous.subscription };
  }
  return joinWaitlist(previous, form);
}
