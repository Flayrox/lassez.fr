import type { APIRoute } from 'astro';
import { getLiveFeedPage } from '@/lib/liveFeed';

function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

function toSafeUtcDate(raw?: string | null): string | null {
  if (!raw) return null;
  const date = new Date(raw);
  if (Number.isNaN(date.getTime())) return null;
  return date.toUTCString();
}

export const GET: APIRoute = async () => {
  const { items: wireItems } = await getLiveFeedPage(50, { sort: 'recent' });
  const siteUrl = 'https://lassez.fr';
  const feedUrl = `${siteUrl}/en-continu.xml`;

  const itemsXml = wireItems
    .map((item) => {
      const link = `${siteUrl}/en-continu/${encodeURIComponent(item.id)}`;
      const pubDate = toSafeUtcDate(item.publishedAt);
      const pubTag = pubDate ? `\n      <pubDate>${escapeXml(pubDate)}</pubDate>` : '';
      const catTag = item.category
        ? `\n      <category>${escapeXml(item.category)}</category>`
        : '';
      return `    <item>
      <title>${escapeXml(item.title)}</title>
      <link>${escapeXml(link)}</link>
      <guid isPermaLink="true">${escapeXml(link)}</guid>${catTag}${pubTag}
      <description>${escapeXml(item.summary || item.title)}</description>
    </item>`;
    })
    .join('\n');

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>L&apos;Assez — En continu</title>
    <link>${escapeXml(`${siteUrl}/en-continu`)}</link>
    <atom:link href="${escapeXml(feedUrl)}" rel="self" type="application/rss+xml" />
    <description>Dépêches, alertes et analyses suivies en continu par la rédaction de L&apos;Assez.</description>
    <language>fr-fr</language>
    <lastBuildDate>${escapeXml(new Date().toUTCString())}</lastBuildDate>
${itemsXml}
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
