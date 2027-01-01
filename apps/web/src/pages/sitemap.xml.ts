import type { APIRoute } from 'astro';
import { getPublicCategories, getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { getElectionOverview, getElectionsRegistry } from '@/lib/elections';
import { buildDeptHref } from '@/lib/electionGeo';
import { getLiveFeedPage } from '@/lib/liveFeed';
import { buildWireItemHref } from '@/lib/liveFeedFormat';
import { WIRE_DOSSIERS } from '@/lib/wireDossiers';
import { getDiscoveredPublicPages } from '@/lib/siteRoutes';
import { filterPublicCategories } from '@/lib/site-helpers';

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
  const [categories, postsRes, elections, livePage] = await Promise.all([
    getPublicCategories(),
    getPublicPosts({ limit: 100 }),
    getElectionsRegistry(),
    getLiveFeedPage(50, { sort: 'recent' }),
  ]);

  const seen = new Set<string>();
  const entries: string[] = [];

  const addUrl = (loc: string, lastmod?: string | null) => {
    if (seen.has(loc)) return;
    seen.add(loc);
    const modTag = lastmod ? `<lastmod>${lastmod}</lastmod>` : '';
    entries.push(
      `  <url><loc>${escapeXml(loc)}</loc>${modTag}</url>`
    );
  };

  const publicPages = getDiscoveredPublicPages();
  for (const page of publicPages) {
    if (page.inSitemap) {
      addUrl(`${siteUrl}${page.href}`);
    }
  }
  addUrl(`${siteUrl}/elections/presidentielle-2027`);

  for (const dossier of WIRE_DOSSIERS) {
    addUrl(`${siteUrl}/en-continu/dossier/${encodeURIComponent(dossier.slug)}`);
  }

  for (const e of elections) {
    if (e.displayed && e.inSitemap) {
      addUrl(`${siteUrl}/elections/${e.slug}`);
      const overview = await getElectionOverview(e.slug);
      if (overview?.available) {
        const mod = toSafeDateOnly(overview.lastSync);
        for (const ds of overview.departmentStats) {
          addUrl(`${siteUrl}${buildDeptHref(e.slug, ds.code)}`, mod);
        }
      }
    }
  }

  for (const c of filterPublicCategories(categories)) {
    addUrl(`${siteUrl}/${c.slug}`);
  }

  for (const p of postsRes.docs) {
    const lastmod = toSafeDateOnly(p.updatedAt || p.publishedAt || p.createdAt);
    addUrl(`${siteUrl}${getArticleUrl(p)}`, lastmod);
  }

  for (const it of livePage.items) {
    const lastmod = toSafeDateOnly(it.publishedAt);
    addUrl(`${siteUrl}${buildWireItemHref(it.id, it.title)}`, lastmod);
  }

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${entries.join('\n')}
</urlset>`;

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/xml; charset=utf-8',
      'Cache-Control': 'public, s-maxage=300, stale-while-revalidate=900',
    },
  });
};
