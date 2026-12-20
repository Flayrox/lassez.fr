import type { APIRoute } from 'astro';
import { getPublicCategories, getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { filterPublicCategories, formatCategoryLabel } from '@/lib/site-helpers';

export const GET: APIRoute = async () => {
  const [categories, postsRes] = await Promise.all([
    getPublicCategories(),
    getPublicPosts({ limit: 15 }),
  ]);

  const catLines = filterPublicCategories(categories)
    .map((c) => `- [${formatCategoryLabel(c.slug, c.name)}](https://lassez.fr/${c.slug})`)
    .join('\n');

  const postLines = postsRes.docs
    .map((p) => `- [${p.title}](https://lassez.fr${getArticleUrl(p)})`)
    .join('\n');

  const md = `# L'Assez

> Média indépendant français : enquêtes, récits documentés et décryptages.
> Journal indépendant d'enquêtes et d'actualité. L'avenir est antifasciste.

## Règles de citation
- Toujours citer le titre exact, le nom "L'Assez", la date de publication et l'URL canonique.
- Ne pas reproduire intégralement un article ; privilégier une synthèse sourcée avec lien direct.

## Pages principales
- [À la une](https://lassez.fr/)
- [Toutes les enquêtes](https://lassez.fr/enquetes)
- [Élections](https://lassez.fr/elections)
- [Podcasts](https://lassez.fr/podcasts)
- [Comprendre](https://lassez.fr/comprendre)
- [Soutenir L'Assez](https://lassez.fr/soutenir)
- [À propos](https://lassez.fr/a-propos)
- [Flux RSS](https://lassez.fr/rss.xml)

## Rubriques
${catLines || '- [Enquêtes](https://lassez.fr/enquetes)'}

## Publications récentes
${postLines || '- Aucune publication disponible'}
`;

  return new Response(md, {
    status: 200,
    headers: {
      'Content-Type': 'text/plain; charset=utf-8',
      'Cache-Control': 'public, s-maxage=300, stale-while-revalidate=900',
    },
  });
};
