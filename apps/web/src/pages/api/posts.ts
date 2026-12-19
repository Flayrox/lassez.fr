import type { APIRoute } from 'astro';
import { getPublicPosts } from '@/lib/qoe';

export const GET: APIRoute = async ({ url }) => {
  const page = Math.max(1, Number(url.searchParams.get('page') || '1'));
  const limit = Math.min(
    100,
    Math.max(1, Number(url.searchParams.get('limit') || '10'))
  );
  const category = url.searchParams.get('categories') || undefined;
  const search = url.searchParams.get('search') || undefined;

  const result = await getPublicPosts({ page, limit, category, search });

  return new Response(JSON.stringify(result), {
    status: 200,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'public, s-maxage=45, stale-while-revalidate=180',
    },
  });
};
