import type { APIRoute } from 'astro';
import { getElectionDepartmentSlugs } from '@/lib/elections';
import { buildCommuneHref, buildDeptHref, getDepartmentBySlug } from '@/lib/electionGeo';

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

export const GET: APIRoute = async ({ params }) => {
  const slug = String(params.slug || '').trim().toLowerCase();
  const deptParam = String(params.dept || '').trim().toLowerCase();

  if (!/^[a-z0-9-]{3,40}$/.test(slug)) {
    return new Response('Not found', { status: 404 });
  }
  const dept = getDepartmentBySlug(deptParam);
  if (!dept || deptParam !== dept.slug) {
    return new Response('Not found', { status: 404 });
  }

  const payload = await getElectionDepartmentSlugs(slug, dept.code);
  if (!payload || !Array.isArray(payload.communes) || payload.communes.length === 0) {
    return new Response('Not found', { status: 404 });
  }

  const siteUrl = 'https://lassez.fr';
  const lastmod = toSafeDateOnly(payload.lastSync);
  const modTag = lastmod ? `<lastmod>${lastmod}</lastmod>` : '';

  const lines: string[] = [];
  lines.push(`  <url><loc>${escapeXml(`${siteUrl}${buildDeptHref(slug, dept.code)}`)}</loc>${modTag}</url>`);
  for (const c of payload.communes) {
    const loc = `${siteUrl}${buildCommuneHref(slug, dept.code, c.ville, c.insee5)}`;
    lines.push(`  <url><loc>${escapeXml(loc)}</loc>${modTag}</url>`);
  }

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${lines.join('\n')}
</urlset>`;

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/xml; charset=utf-8',
      'Cache-Control': 'public, s-maxage=86400, stale-while-revalidate=604800',
    },
  });
};
