import type { APIRoute } from 'astro';
import { getPublicCategories } from '@/lib/qoe';

export const GET: APIRoute = async () => {
  const docs = await getPublicCategories();
  return new Response(
    JSON.stringify({
      docs,
      totalDocs: docs.length,
    }),
    {
      status: 200,
      headers: {
        'Content-Type': 'application/json; charset=utf-8',
        'Cache-Control': 'public, s-maxage=60, stale-while-revalidate=300',
      },
    }
  );
};
