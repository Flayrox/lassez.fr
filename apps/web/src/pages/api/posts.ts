import type { APIRoute } from 'astro';
import { getPublicPosts, isValidCategoryParam } from '@/lib/qoe';

export const GET: APIRoute = async ({ url }) => {
  const rawPage = Number(url.searchParams.get('page') ?? '1');
  const rawLimit = Number(url.searchParams.get('limit') ?? '12');

  const page = Number.isFinite(rawPage)
    ? Math.min(500, Math.max(1, Math.floor(rawPage)))
    : 1;
  const limit = Number.isFinite(rawLimit)
    ? Math.min(100, Math.max(1, Math.floor(rawLimit)))
    : 12;

  const rawCategory = url.searchParams.get('categories')?.trim() || undefined;
  if (rawCategory && !isValidCategoryParam(rawCategory)) {
    return new Response(
      JSON.stringify({ error: 'Paramètre de rubrique invalide.' }),
      {
        status: 400,
        headers: {
          'Content-Type': 'application/json; charset=utf-8',
          'Cache-Control': 'no-store',
        },
      }
    );
  }

  const rawSearch = url.searchParams.get('search')?.trim();
  const search = rawSearch ? rawSearch.slice(0, 120) : undefined;

  const result = await getPublicPosts({ page, limit, category: rawCategory, search });

  return new Response(JSON.stringify(result), {
    status: 200,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'public, s-maxage=45, stale-while-revalidate=180',
    },
  });
};
