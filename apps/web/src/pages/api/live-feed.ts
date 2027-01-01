import type { APIRoute } from 'astro';
import { getLiveFeedPage } from '@/lib/liveFeed';

export const GET: APIRoute = async ({ url }) => {
  const rawLimit = Number(url.searchParams.get('limit') ?? '20');
  const rawOffset = Number(url.searchParams.get('offset') ?? '0');

  const limit = Number.isFinite(rawLimit)
    ? Math.min(60, Math.max(1, Math.floor(rawLimit)))
    : 20;
  const offset = Number.isFinite(rawOffset)
    ? Math.min(1000, Math.max(0, Math.floor(rawOffset)))
    : 0;

  const rawSort = url.searchParams.get('sort')?.toLowerCase();
  const sort: 'recent' | 'important' =
    rawSort === 'important' ? 'important' : 'recent';

  const rawType = url.searchParams.get('type')?.toLowerCase();
  const type: 'all' | 'alerte' | 'flash' | 'analyse' =
    rawType === 'alerte'
      ? 'alerte'
      : rawType === 'flash'
        ? 'flash'
        : rawType === 'analyse'
          ? 'analyse'
          : 'all';

  const rawDays = Number(url.searchParams.get('days') ?? '0');
  const days: 7 | 14 | 30 | undefined =
    rawDays === 7 || rawDays === 14 || rawDays === 30 ? rawDays : undefined;

  const rawQuery = url.searchParams.get('q')?.trim();
  const q = rawQuery ? rawQuery.slice(0, 120) : undefined;

  const rawDossier = url.searchParams.get('dossier')?.trim();
  const dossier = rawDossier ? rawDossier.slice(0, 48) : undefined;

  const page = await getLiveFeedPage(limit, { offset, sort, type, days, q, dossier });

  return new Response(JSON.stringify(page), {
    status: 200,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': q
        ? 'no-store'
        : 'public, s-maxage=20, stale-while-revalidate=90',
    },
  });
};
