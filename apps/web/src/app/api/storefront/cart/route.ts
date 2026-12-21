import { NextResponse } from "next/server";
import { z } from "zod";
import { api, CommerceError } from "../../../../lib/api";
import { currentSubject } from "../../../../lib/auth";
import { cartSchema } from "../../../../lib/contracts";
import { isLocalAuthAuthority, localAuthConfig } from "../../../../lib/demo-auth-config";

export const dynamic = "force-dynamic";

const jsonQuantitySchema = z.strictObject({
  sku: z.string().regex(/^[A-Z0-9-]{1,40}$/),
  quantity: z.number().int().min(0).max(10),
});

function isAllowedSameOrigin(request: Request, mutation: boolean): boolean {
  try {
    const { origin: expectedOrigin } = localAuthConfig(process.env);
    if (!isLocalAuthAuthority(request, expectedOrigin)) return false;
    const fetchSite = request.headers.get("sec-fetch-site");
    if (fetchSite && fetchSite !== "same-origin" && fetchSite !== "none") {
      return false;
    }
    const origin = request.headers.get("origin");
    if (mutation) {
      return origin === expectedOrigin;
    }
    return origin === null || origin === expectedOrigin;
  } catch {
    return false;
  }
}

export async function GET(request: Request) {
  if (!isAllowedSameOrigin(request, false)) {
    return NextResponse.json(
      { error: "invalid_request" },
      { status: 403, headers: { "Cache-Control": "no-store" } },
    );
  }
  const subject = await currentSubject();
  if (!subject) {
    return NextResponse.json(
      { authenticated: false, cart: null },
      { headers: { "Cache-Control": "no-store" } },
    );
  }
  try {
    const cart = await api("/v1/cart", cartSchema, { subject });
    return NextResponse.json(
      { authenticated: true, cart },
      { headers: { "Cache-Control": "no-store" } },
    );
  } catch {
    return NextResponse.json(
      { error: "unavailable" },
      { status: 503, headers: { "Cache-Control": "no-store" } },
    );
  }
}

export async function PUT(request: Request) {
  if (!isAllowedSameOrigin(request, true)) {
    return NextResponse.json(
      { error: "invalid_request" },
      { status: 403, headers: { "Cache-Control": "no-store" } },
    );
  }
  const subject = await currentSubject();
  if (!subject) {
    return NextResponse.json(
      { error: "unauthorized" },
      { status: 401, headers: { "Cache-Control": "no-store" } },
    );
  }
  const contentType = request.headers.get("content-type") ?? "";
  if (!contentType.toLowerCase().includes("application/json")) {
    return NextResponse.json(
      { error: "invalid_request" },
      { status: 400, headers: { "Cache-Control": "no-store" } },
    );
  }
  let body: unknown;
  try {
    const raw = await request.text();
    if (raw.length === 0 || raw.length > 512) {
      return NextResponse.json(
        { error: "invalid_request" },
        { status: 400, headers: { "Cache-Control": "no-store" } },
      );
    }
    body = JSON.parse(raw);
  } catch {
    return NextResponse.json(
      { error: "invalid_request" },
      { status: 400, headers: { "Cache-Control": "no-store" } },
    );
  }
  const parsed = jsonQuantitySchema.safeParse(body);
  if (!parsed.success) {
    return NextResponse.json(
      { error: "invalid_request" },
      { status: 400, headers: { "Cache-Control": "no-store" } },
    );
  }
  try {
    const cart = await api(`/v1/cart/${encodeURIComponent(parsed.data.sku)}`, cartSchema, {
      subject,
      method: "PUT",
      body: { quantity: parsed.data.quantity },
    });
    return NextResponse.json(
      { authenticated: true, cart },
      { headers: { "Cache-Control": "no-store" } },
    );
  } catch (error) {
    let status = 503;
    if (error instanceof CommerceError) {
      if (error.code === "stale_cart") status = 409;
      else if (error.code === "invalid_request") status = 400;
      else if (error.code === "not_found") status = 404;
    }
    return NextResponse.json(
      { error: error instanceof CommerceError ? error.code : "unavailable" },
      { status, headers: { "Cache-Control": "no-store" } },
    );
  }
}
