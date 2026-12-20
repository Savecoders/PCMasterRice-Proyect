"use client";

import { useActionState, useState } from "react";
import Link from "next/link";
import { Alert, AlertDescription } from "@usalyt/ui/alert";
import { Badge } from "@usalyt/ui/badge";
import { Button } from "@usalyt/ui/button";
import { Card } from "@usalyt/ui/card";
import { Input } from "@usalyt/ui/input";
import { Label } from "@usalyt/ui/label";
import { Rating } from "@usalyt/ui/rating";
import { Textarea } from "@usalyt/ui/textarea";
import type { ProductCommunity } from "../../lib/contracts";
import {
  submitProductQuestion,
  submitProductReview,
  type CommunityActionResult,
} from "./actions";

const initial: CommunityActionResult = { ok: false, message: "" };

export function ProductCommunitySection({
  community,
  signedIn,
}: {
  community: ProductCommunity;
  signedIn: boolean;
}) {
  const [rating, setRating] = useState(5);
  const [reviewState, reviewAction, postingReview] = useActionState(
    submitProductReview,
    initial
  );
  const [questionState, questionAction, postingQuestion] = useActionState(
    submitProductQuestion,
    initial
  );

  const productPath = `/products/${encodeURIComponent(community.sku)}`;

  return (
    <section
      aria-labelledby="community-heading"
      className="grid grid-cols-1 gap-8 lg:grid-cols-2"
    >
      <Card className="space-y-5 rounded-[20px] border border-border bg-card p-6 shadow-(--shadow-subtle-2)">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.12em] text-muted-foreground uppercase">
              Opiniones verificadas
            </p>
            <h2
              id="community-heading"
              className="mt-1 mb-0 text-xl font-semibold tracking-[-0.025em] text-foreground"
            >
              Reseñas de compradores
            </h2>
          </div>

          {community.reviewCount > 0 && community.averageRating !== null && (
            <div className="flex items-center gap-2">
              <Rating
                value={Math.round(community.averageRating)}
                readOnly
                aria-label={`Calificación promedio ${community.averageRating} de 5`}
              />
              <span className="font-mono text-sm font-semibold text-foreground tabular-nums">
                {community.averageRating.toFixed(1)} ({community.reviewCount})
              </span>
            </div>
          )}
        </div>

        {community.reviews.length === 0 ? (
          <p className="m-0 rounded-2xl border border-dashed border-border bg-secondary/40 px-4 py-5 text-sm text-muted-foreground">
            Aún no hay reseñas verificadas para este producto. Solo se muestran
            opiniones ligadas a pedidos confirmados.
          </p>
        ) : (
          <ul className="m-0 list-none space-y-4 p-0">
            {community.reviews.map((rev) => (
              <li
                key={rev.id}
                className="space-y-2 rounded-2xl border border-border bg-secondary/35 p-4"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <Rating
                    value={rev.rating}
                    readOnly
                    aria-label={`${rev.rating} de 5 estrellas`}
                  />
                  <Badge variant="pulse-green" className="font-mono text-[11px]">
                    Compra verificada
                  </Badge>
                </div>
                <h3 className="m-0 text-base font-semibold text-foreground">
                  {rev.title}
                </h3>
                <p className="m-0 text-sm leading-relaxed text-muted-foreground">
                  {rev.body}
                </p>
              </li>
            ))}
          </ul>
        )}

        {community.viewerCanReview && !reviewState.ok ? (
          <form
            action={reviewAction}
            className="space-y-3 border-t border-border pt-4"
          >
            <input type="hidden" name="sku" value={community.sku} />
            <input type="hidden" name="rating" value={rating} />
            <p className="m-0 text-sm font-semibold text-foreground">
              Publicar reseña de compra confirmada
            </p>
            <div className="flex items-center gap-3">
              <span className="font-mono text-xs text-muted-foreground uppercase">
                Puntuación
              </span>
              <Rating
                value={rating}
                onChange={setRating}
                aria-label="Seleccionar calificación de 1 a 5"
              />
              <span className="font-mono text-xs font-semibold tabular-nums">
                {rating}/5
              </span>
            </div>
            <div className="space-y-1">
              <Label htmlFor="review-title" className="text-xs">
                Título
              </Label>
              <Input
                id="review-title"
                name="title"
                maxLength={120}
                required
                placeholder="Resumen breve de tu experiencia"
                className="rounded-xl bg-background"
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="review-body" className="text-xs">
                Comentario
              </Label>
              <Textarea
                id="review-body"
                name="body"
                maxLength={1000}
                rows={3}
                required
                placeholder="Rendimiento, temperaturas, compatibilidad o calidad de armado"
                className="rounded-xl bg-background"
              />
            </div>
            <Button
              type="submit"
              variant="pill"
              size="md"
              disabled={postingReview}
              className="rounded-full font-mono text-xs uppercase"
            >
              {postingReview ? "Publicando..." : "Publicar reseña verificada"}
            </Button>
          </form>
        ) : community.viewerHasReviewed ? (
          <p className="m-0 border-t border-border pt-3 text-xs text-muted-foreground">
            Ya registraste tu reseña verificada para este producto.
          </p>
        ) : signedIn ? (
          <p className="m-0 border-t border-border pt-3 text-xs text-muted-foreground">
            Las reseñas se habilitan automáticamente cuando tienes un pedido
            confirmado que incluye este SKU.
          </p>
        ) : (
          <p className="m-0 border-t border-border pt-3 text-xs text-muted-foreground">
            <Link
              href={`/sign-in?next=${encodeURIComponent(productPath)}`}
              prefetch={false}
              className="font-semibold text-foreground underline underline-offset-4"
            >
              Inicia sesión
            </Link>{" "}
            si compraste este producto para dejar una reseña verificada.
          </p>
        )}

        {reviewState.message && (
          <output aria-live="polite" className="block">
            <Alert
              variant={reviewState.ok ? "default" : "destructive"}
              className="rounded-xl py-2"
            >
              <AlertDescription className="text-xs">
                {reviewState.message}
              </AlertDescription>
            </Alert>
          </output>
        )}
      </Card>

      <Card className="space-y-5 rounded-[20px] border border-border bg-card p-6 shadow-(--shadow-subtle-2)">
        <div>
          <p className="m-0 font-mono text-[11px] font-semibold tracking-[0.12em] text-muted-foreground uppercase">
            Soporte técnico
          </p>
          <h2 className="mt-1 mb-0 text-xl font-semibold tracking-[-0.025em] text-foreground">
            Preguntas sobre el producto
          </h2>
        </div>

        {community.questions.length === 0 ? (
          <p className="m-0 rounded-2xl border border-dashed border-border bg-secondary/40 px-4 py-5 text-sm text-muted-foreground">
            Todavía no hay preguntas registradas para esta referencia.
          </p>
        ) : (
          <ul className="m-0 list-none space-y-3 p-0">
            {community.questions.map((q) => (
              <li
                key={q.id}
                className="space-y-1.5 rounded-2xl border border-border bg-secondary/35 p-4"
              >
                <p className="m-0 text-sm font-medium text-foreground">
                  {q.question}
                </p>
                <p className="m-0 text-xs text-muted-foreground">
                  {q.answer ?? "Pendiente de respuesta del equipo técnico."}
                </p>
              </li>
            ))}
          </ul>
        )}

        {signedIn ? (
          <form
            action={questionAction}
            className="space-y-3 border-t border-border pt-4"
          >
            <input type="hidden" name="sku" value={community.sku} />
            <div className="space-y-1">
              <Label htmlFor="product-question" className="text-xs">
                Haz una pregunta técnica
              </Label>
              <Textarea
                id="product-question"
                name="question"
                minLength={5}
                maxLength={500}
                rows={2}
                required
                placeholder="Ej. ¿Incluye pasta térmica o cables SATA?"
                className="rounded-xl bg-background"
              />
            </div>
            <Button
              type="submit"
              variant="outline"
              size="sm"
              disabled={postingQuestion}
              className="rounded-full font-mono text-xs uppercase"
            >
              {postingQuestion ? "Enviando..." : "Enviar pregunta"}
            </Button>
          </form>
        ) : (
          <p className="m-0 border-t border-border pt-3 text-xs text-muted-foreground">
            <Link
              href={`/sign-in?next=${encodeURIComponent(productPath)}`}
              prefetch={false}
              className="font-semibold text-foreground underline underline-offset-4"
            >
              Inicia sesión
            </Link>{" "}
            para enviar una pregunta técnica sobre este producto.
          </p>
        )}

        {questionState.message && (
          <output aria-live="polite" className="block">
            <Alert
              variant={questionState.ok ? "default" : "destructive"}
              className="rounded-xl py-2"
            >
              <AlertDescription className="text-xs">
                {questionState.message}
              </AlertDescription>
            </Alert>
          </output>
        )}
      </Card>
    </section>
  );
}
