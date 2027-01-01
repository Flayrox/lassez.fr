import type { APIRoute } from 'astro';
import { getLiveFeedPage } from '@/lib/liveFeed';
import { buildWireItemHref } from '@/lib/liveFeedFormat';
import { getWireDossierBySlug } from '@/lib/wireDossiers';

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

export const GET: APIRoute = async ({ url }) => {
  const activeDossier = getWireDossierBySlug(url.searchParams.get('dossier'));
  const { items: wireItems } = await getLiveFeedPage(50, {
    sort: 'recent',
    dossier: activeDossier?.slug,
  });
  const siteUrl = 'https://lassez.fr';
  const channelLink = activeDossier
    ? `${siteUrl}/en-continu/dossier/${encodeURIComponent(activeDossier.slug)}`
    : `${siteUrl}/en-continu`;
  const feedUrl = activeDossier
    ? `${siteUrl}/en-continu.xml?dossier=${encodeURIComponent(activeDossier.slug)}`
    : `${siteUrl}/en-continu.xml`;
  const channelTitle = activeDossier
    ? `L'Assez — Dossier ${activeDossier.label}`
    : "L'Assez — En continu";
  const channelDescription = activeDossier
    ? activeDossier.description
    : "Dépêches, alertes et analyses suivies en continu par la rédaction de L'Assez.";

  const itemsXml = wireItems
    .map((item) => {
      const link = `${siteUrl}${buildWireItemHref(item.id, item.title)}`;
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
    <title>${escapeXml(channelTitle)}</title>
    <link>${escapeXml(channelLink)}</link>
    <atom:link href="${escapeXml(feedUrl)}" rel="self" type="application/rss+xml" />
    <description>${escapeXml(channelDescription)}</description>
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
