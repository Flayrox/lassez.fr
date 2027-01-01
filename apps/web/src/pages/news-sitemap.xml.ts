import type { APIRoute } from 'astro';
import { getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { getLiveFeedPage } from '@/lib/liveFeed';
import { buildWireItemHref } from '@/lib/liveFeedFormat';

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
  const [{ docs }, livePage] = await Promise.all([
    getPublicPosts({ limit: 40 }),
    getLiveFeedPage(50, { sort: 'recent' }),
  ]);

  type NewsEntry = { loc: string; title: string; iso: string; ts: number };
  const seen = new Set<string>();
  const entries: NewsEntry[] = [];

  const pushEntry = (path: string, title: string, rawDate?: string | null) => {
    const ts = new Date(rawDate || '').getTime();
    if (!Number.isFinite(ts) || ts < cutoff) return;
    const loc = `${siteUrl}${path}`;
    if (seen.has(loc)) return;
    seen.add(loc);
    entries.push({ loc, title, iso: new Date(ts).toISOString(), ts });
  };

  for (const p of docs) {
    pushEntry(getArticleUrl(p), p.title, p.publishedAt || p.createdAt);
  }
  for (const it of livePage.items) {
    pushEntry(buildWireItemHref(it.id, it.title), it.title, it.publishedAt);
  }

  entries.sort((a, b) => b.ts - a.ts);

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:news="http://www.google.com/schemas/sitemap-news/0.9">
${entries
  .map(
    (entry) => `  <url>
    <loc>${escapeXml(entry.loc)}</loc>
    <news:news>
      <news:publication>
        <news:name>L'Assez</news:name>
        <news:language>fr</news:language>
      </news:publication>
      <news:publication_date>${entry.iso}</news:publication_date>
      <news:title>${escapeXml(entry.title)}</news:title>
    </news:news>
  </url>`
  )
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
