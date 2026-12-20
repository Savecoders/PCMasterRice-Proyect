import { NextResponse } from 'next/server';
import { api, CommerceError } from '../../../../lib/api';
import { catalogSchema } from '../../../../lib/contracts';

export const dynamic = 'force-dynamic';

export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const raw = (searchParams.get('q') ?? '').trim().slice(0, 80);
  const clean = Array.from(raw)
    .filter((ch) => {
      const code = ch.charCodeAt(0);
      return code >= 32 && code !== 127 && (code < 128 || code > 159);
    })
    .join('')
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 8)
    .join(' ');
  const params = new URLSearchParams({ page: '1' });
  if (clean) params.set('q', clean);

  try {
    const listing = await api(`/v1/catalog?${params.toString()}`, catalogSchema);
    return NextResponse.json(
      { items: listing.items.slice(0, 8) },
      { headers: { 'Cache-Control': 'no-store' } }
    );
  } catch (error) {
    const isBad =
      error instanceof CommerceError && error.code === 'invalid_request';
    return NextResponse.json(
      { error: isBad ? 'invalid_request' : 'unavailable', items: [] },
      { status: isBad ? 400 : 503, headers: { 'Cache-Control': 'no-store' } }
    );
  }
}
