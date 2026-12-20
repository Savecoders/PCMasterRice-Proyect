'use server';

import { revalidatePath } from 'next/cache';
import { z } from 'zod';
import { requireSubject } from '../../lib/auth';
import { api, errorMessage } from '../../lib/api';
import { productQuestionSchema, productReviewSchema } from '../../lib/contracts';

export type CommunityActionResult = { ok: boolean; message: string };

const skuSchema = z.string().regex(/^[A-Z0-9-]{1,40}$/);
const reviewInputSchema = z.strictObject({
  sku: skuSchema,
  rating: z.coerce.number().int().min(1).max(5),
  title: z.string().trim().min(1).max(120),
  body: z.string().trim().min(1).max(1000),
});
const questionInputSchema = z.strictObject({
  sku: skuSchema,
  question: z.string().trim().min(5).max(500),
});

export async function submitProductReview(
  _previous: CommunityActionResult,
  form: FormData
): Promise<CommunityActionResult> {
  const parsed = reviewInputSchema.safeParse({
    sku: form.get('sku'),
    rating: form.get('rating'),
    title: form.get('title'),
    body: form.get('body'),
  });
  if (!parsed.success) {
    return {
      ok: false,
      message: 'Completa una calificación (1 a 5), un título y tu comentario.',
    };
  }
  const productPath = `/products/${encodeURIComponent(parsed.data.sku)}`;
  const subject = await requireSubject(productPath);
  try {
    await api(
      `/v1/catalog/${encodeURIComponent(parsed.data.sku)}/reviews`,
      productReviewSchema,
      {
        subject,
        method: 'POST',
        body: {
          rating: parsed.data.rating,
          title: parsed.data.title,
          body: parsed.data.body,
        },
      }
    );
    revalidatePath(productPath);
    return { ok: true, message: 'Tu reseña verificada fue publicada.' };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}

export async function submitProductQuestion(
  _previous: CommunityActionResult,
  form: FormData
): Promise<CommunityActionResult> {
  const parsed = questionInputSchema.safeParse({
    sku: form.get('sku'),
    question: form.get('question'),
  });
  if (!parsed.success) {
    return {
      ok: false,
      message: 'Escribe una pregunta de entre 5 y 500 caracteres.',
    };
  }
  const productPath = `/products/${encodeURIComponent(parsed.data.sku)}`;
  const subject = await requireSubject(productPath);
  try {
    await api(
      `/v1/catalog/${encodeURIComponent(parsed.data.sku)}/questions`,
      productQuestionSchema,
      {
        subject,
        method: 'POST',
        body: { question: parsed.data.question },
      }
    );
    revalidatePath(productPath);
    return { ok: true, message: 'Tu pregunta fue registrada.' };
  } catch (error) {
    return { ok: false, message: errorMessage(error) };
  }
}
