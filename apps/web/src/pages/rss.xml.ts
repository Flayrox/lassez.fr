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

function toSafeUtcDate(raw?: string | null): string | null {
  if (!raw) return null;
  const date = new Date(raw);
  if (Number.isNaN(date.getTime())) return null;
  return date.toUTCString();
}

export const GET: APIRoute = async () => {
  const { docs } = await getPublicPosts({ limit: 30 });
  const siteUrl = 'https://lassez.fr';
  const feedUrl = `${siteUrl}/rss.xml`;

  const items = docs
    .map((post) => {
      const link = `${siteUrl}${getArticleUrl(post)}`;
      const desc = stripHtml(post.excerpt || '');
      const pubDate = toSafeUtcDate(post.publishedAt || post.createdAt);
      const pubTag = pubDate ? `\n      <pubDate>${escapeXml(pubDate)}</pubDate>` : '';
      return `    <item>
      <title>${escapeXml(post.title)}</title>
      <link>${escapeXml(link)}</link>
      <guid isPermaLink="true">${escapeXml(link)}</guid>${pubTag}
      <description>${escapeXml(desc)}</description>
    </item>`;
    })
    .join('\n');

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>L&apos;Assez</title>
    <link>${escapeXml(siteUrl)}</link>
    <atom:link href="${escapeXml(feedUrl)}" rel="self" type="application/rss+xml" />
    <atom:link rel="hub" href="https://pubsubhubbub.appspot.com/" />
    <description>Enquêtes, reportages et analyses indépendantes. L&apos;avenir est antifasciste.</description>
    <language>fr-fr</language>
    <lastBuildDate>${escapeXml(new Date().toUTCString())}</lastBuildDate>
${items}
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
