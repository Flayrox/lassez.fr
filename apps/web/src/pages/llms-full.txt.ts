import type { APIRoute } from 'astro';
import { getPublicPosts } from '@/lib/qoe';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { formatFrenchDate, stripHtml } from '@/lib/site-helpers';

export const GET: APIRoute = async () => {
  const { docs } = await getPublicPosts({ limit: 30 });

  const sections = docs.map((p) => {
    const url = `https://lassez.fr${getArticleUrl(p)}`;
    const date = formatFrenchDate(p.publishedAt || p.createdAt);
    const cat = p.categories[0]?.name || 'Dossier';
    const summary = stripHtml(p.excerpt || '');
    return `### ${p.title}
- URL : ${url}
- Rubrique : ${cat}
- Date : ${date}
- Résumé : ${summary}
`;
  });

  const md = `# L'Assez — Index complet (llms-full.txt)

> Média indépendant français. 0 % milliardaire, 0 % publicité, 100 % lecteurs.
> Devise : L'avenir est antifasciste.
> Attribution obligatoire : titre, nom du média (L'Assez), date et lien canonique.

## Articles récents (${docs.length})

${sections.join('\n')}
`;

  return new Response(md, {
    status: 200,
    headers: {
      'Content-Type': 'text/plain; charset=utf-8',
      'Cache-Control': 'public, s-maxage=300, stale-while-revalidate=900',
    },
  });
};
