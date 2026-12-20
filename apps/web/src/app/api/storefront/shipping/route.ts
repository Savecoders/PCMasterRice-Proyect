import { NextResponse } from 'next/server';
import { api } from '../../../../lib/api';
import { shippingEstimateSchema, shippingZoneSchema } from '../../../../lib/contracts';

export const dynamic = 'force-dynamic';

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const rawZone = searchParams.get('zone') ?? 'guayaquil_pickup';
  const parsedZone = shippingZoneSchema.safeParse(rawZone);
  if (!parsedZone.success) {
    return NextResponse.json(
      { error: 'invalid_request' },
      { status: 400, headers: { 'Cache-Control': 'no-store' } }
    );
  }
  const rawSubtotal = searchParams.get('subtotalCents') ?? '0';
  if (!/^\d{1,9}$/.test(rawSubtotal) || Number(rawSubtotal) > 100_000_000) {
    return NextResponse.json(
      { error: 'invalid_request' },
      { status: 400, headers: { 'Cache-Control': 'no-store' } }
    );
  }
  const params = new URLSearchParams({
    zone: parsedZone.data,
    subtotalCents: rawSubtotal,
  });
  try {
    const data = await api(
      `/v1/shipping/estimate?${params.toString()}`,
      shippingEstimateSchema
    );
    return NextResponse.json(data, { headers: { 'Cache-Control': 'no-store' } });
  } catch {
    return NextResponse.json(
      { error: 'unavailable' },
      { status: 503, headers: { 'Cache-Control': 'no-store' } }
    );
  }
}
