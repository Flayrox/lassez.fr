import type { APIRoute } from 'astro';
import { getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { stripHtml } from '@/lib/site-helpers';

function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

export const GET: APIRoute = async () => {
  const { docs } = await getPublicPosts({ limit: 30 });
  const siteUrl = 'https://lassez.fr';

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>L'Assez</title>
    <link>${siteUrl}</link>
    <description>Enquêtes, récits documentés et décryptages indépendants. L'avenir est antifasciste.</description>
    <language>fr-fr</language>
    <lastBuildDate>${new Date().toUTCString()}</lastBuildDate>
${docs
  .map((post) => {
    const link = `${siteUrl}${getArticleUrl(post)}`;
    const desc = stripHtml(post.excerpt || '');
    const pubDate = new Date(post.publishedAt || post.createdAt).toUTCString();
    return `    <item>
      <title>${escapeXml(post.title)}</title>
      <link>${escapeXml(link)}</link>
      <guid isPermaLink="true">${escapeXml(link)}</guid>
      <pubDate>${pubDate}</pubDate>
      <description>${escapeXml(desc)}</description>
    </item>`;
  })
  .join('\n')}
  </channel>
</rss>`;

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/rss+xml; charset=utf-8',
      'Cache-Control': 'public, s-maxage=120, stale-while-revalidate=600',
    },
  });
};
