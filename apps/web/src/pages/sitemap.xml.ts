import type { APIRoute } from 'astro';
import { getPublicCategories, getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { filterPublicCategories } from '@/lib/site-helpers';

export const GET: APIRoute = async () => {
  const siteUrl = 'https://lassez.fr';
  const [categories, postsRes] = await Promise.all([
    getPublicCategories(),
    getPublicPosts({ limit: 100 }),
  ]);

  const staticPaths = [
    '/',
    '/enquetes',
    '/elections',
    '/elections/municipales-2026',
    '/podcasts',
    '/comprendre',
    '/soutenir',
    '/a-propos',
    '/mentions-legales',
    '/plan-du-site',
  ];

  const categoryUrls = filterPublicCategories(categories).map(
    (c) => `  <url><loc>${siteUrl}/${c.slug}</loc><changefreq>daily</changefreq></url>`
  );

  const staticUrls = staticPaths.map(
    (p) => `  <url><loc>${siteUrl}${p}</loc><changefreq>daily</changefreq></url>`
  );

  const postUrls = postsRes.docs.map((p) => {
    const lastmod = new Date(p.updatedAt || p.publishedAt || p.createdAt)
      .toISOString()
      .slice(0, 10);
    return `  <url><loc>${siteUrl}${getArticleUrl(p)}</loc><lastmod>${lastmod}</lastmod><changefreq>weekly</changefreq></url>`;
  });

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${[...staticUrls, ...categoryUrls, ...postUrls].join('\n')}
</urlset>`;

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/xml; charset=utf-8',
      'Cache-Control': 'public, s-maxage=300, stale-while-revalidate=900',
    },
  });
};
