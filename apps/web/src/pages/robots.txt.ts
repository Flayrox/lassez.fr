import type { APIRoute } from 'astro';

export const GET: APIRoute = () => {
  const body = `User-agent: *
Allow: /
Disallow: /search
Disallow: /api/
Disallow: /maintenance
Disallow: /404

Sitemap: https://lassez.fr/sitemap.xml
Sitemap: https://lassez.fr/news-sitemap.xml

# Index éditorial pour moteurs de réponse et lecteurs automatisés
# https://lassez.fr/llms.txt
# https://lassez.fr/llms-full.txt
`;

  return new Response(body, {
    status: 200,
    headers: {
      'Content-Type': 'text/plain; charset=utf-8',
      'Cache-Control': 'public, s-maxage=3600',
    },
  });
};
