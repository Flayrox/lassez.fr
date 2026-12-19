import type { APIRoute } from 'astro';
import { getSiteSettings } from '@/lib/settings';

export const GET: APIRoute = async () => {
  const settings = await getSiteSettings();
  return new Response(
    JSON.stringify({
      ok: true,
      engine: 'astro-7-ssr',
      mode: settings.mode,
      timestamp: new Date().toISOString(),
    }),
    {
      status: 200,
      headers: {
        'Content-Type': 'application/json; charset=utf-8',
        'Cache-Control': 'no-store',
      },
    }
  );
};
