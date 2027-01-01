import type { APIRoute } from 'astro';
import { suggestElectionCommunes } from '@/lib/elections';

export const GET: APIRoute = async ({ url }) => {
  const slug = (url.searchParams.get('slug') || 'municipales-2026').trim().toLowerCase();
  if (!/^[a-z0-9-]{3,40}$/.test(slug)) {
    return new Response(JSON.stringify({ items: [] }), {
      status: 400,
      headers: {
        'Content-Type': 'application/json; charset=utf-8',
        'Cache-Control': 'no-store',
      },
    });
  }

  const q = (url.searchParams.get('q') || '').trim().slice(0, 60);
  if (!q) {
    return new Response(JSON.stringify({ slug, items: [] }), {
      status: 200,
      headers: {
        'Content-Type': 'application/json; charset=utf-8',
        'Cache-Control': 'public, s-maxage=300',
      },
    });
  }

  const rawDept = (url.searchParams.get('dept') || '').trim().toUpperCase();
  const dept = /^(?:[0-9]{2,3}|2[AB])$/.test(rawDept) ? rawDept : undefined;
  const rawLimit = Number(url.searchParams.get('limit') || '10');
  const limit = Number.isFinite(rawLimit) ? Math.min(20, Math.max(1, Math.floor(rawLimit))) : 10;

  const items = await suggestElectionCommunes(slug, q, dept, limit);

  return new Response(JSON.stringify({ slug, items }), {
    status: 200,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'public, s-maxage=300, stale-while-revalidate=3600',
    },
  });
};
