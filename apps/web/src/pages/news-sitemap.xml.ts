import type { APIRoute } from 'astro';
import { getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';

function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

export const GET: APIRoute = async () => {
  const siteUrl = 'https://lassez.fr';
  const cutoff = Date.now() - 48 * 3600 * 1000;
  const { docs } = await getPublicPosts({ limit: 40 });
  const recent = docs.filter((p) => {
    const ts = new Date(p.publishedAt || p.createdAt).getTime();
    return Number.isFinite(ts) && ts >= cutoff;
  });

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:news="http://www.google.com/schemas/sitemap-news/0.9">
${recent
  .map((p) => {
    const iso = new Date(p.publishedAt || p.createdAt).toISOString();
    return `  <url>
    <loc>${escapeXml(`${siteUrl}${getArticleUrl(p)}`)}</loc>
    <news:news>
      <news:publication>
        <news:name>L'Assez</news:name>
        <news:language>fr</news:language>
      </news:publication>
      <news:publication_date>${iso}</news:publication_date>
      <news:title>${escapeXml(p.title)}</news:title>
    </news:news>
  </url>`;
  })
  .join('\n')}
</urlset>`;

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/xml; charset=utf-8',
      'Cache-Control': 'public, s-maxage=120, stale-while-revalidate=300',
    },
  });
};
