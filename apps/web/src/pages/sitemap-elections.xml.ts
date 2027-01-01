import type { APIRoute } from 'astro';
import { getElectionOverview, getElectionsRegistry } from '@/lib/elections';
import { getDepartmentByCode } from '@/lib/electionGeo';

function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

function toSafeDateOnly(raw?: string | null): string | null {
  if (!raw) return null;
  const date = new Date(raw);
  if (Number.isNaN(date.getTime())) return null;
  return date.toISOString().slice(0, 10);
}

export const GET: APIRoute = async () => {
  const siteUrl = 'https://lassez.fr';
  const elections = await getElectionsRegistry();
  const entries: string[] = [];

  for (const e of elections) {
    if (!e.displayed || !e.inSitemap) continue;
    const overview = await getElectionOverview(e.slug);
    if (!overview || !overview.available) continue;
    const lastmod = toSafeDateOnly(overview.lastSync);
    const modTag = lastmod ? `<lastmod>${lastmod}</lastmod>` : '';
    for (const ds of overview.departmentStats) {
      const dept = getDepartmentByCode(ds.code);
      if (!dept) continue;
      const loc = `${siteUrl}/sitemap-elections/${e.slug}/${dept.slug}.xml`;
      entries.push(`  <sitemap><loc>${escapeXml(loc)}</loc>${modTag}</sitemap>`);
    }
  }

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${entries.join('\n')}
</sitemapindex>`;

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/xml; charset=utf-8',
      'Cache-Control': 'public, s-maxage=3600, stale-while-revalidate=86400',
    },
  });
};
