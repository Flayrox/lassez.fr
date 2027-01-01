import type { APIRoute } from 'astro';

export const GET: APIRoute = () => {
  const body = `# Politique d'indexation L'Assez — récupération/citation autorisées, entraînement IA refusé (TDM opt-out UE)
User-agent: *
Content-Signal: search=yes, ai-input=yes, ai-train=no
Allow: /
Disallow: /search
Disallow: /api/
Disallow: /maintenance
Disallow: /404
Disallow: /kit
Disallow: /*?utm_
Disallow: /*?fbclid=

# Moteurs de recherche & agents de citation / récupération en temps réel
User-agent: Googlebot
Allow: /

User-agent: Googlebot-News
Allow: /

User-agent: Bingbot
Allow: /

User-agent: OAI-SearchBot
Allow: /

User-agent: ChatGPT-User
Allow: /

User-agent: Claude-SearchBot
Allow: /

User-agent: Claude-User
Allow: /

User-agent: PerplexityBot
Allow: /

User-agent: Perplexity-User
Allow: /

User-agent: MistralAI-Index
Allow: /

User-agent: MistralAI-User
Allow: /

User-agent: Meta-WebIndexer
Allow: /

User-agent: Applebot
Allow: /

# Robots d'entraînement IA (opt-out explicite)
User-agent: GPTBot
Disallow: /

User-agent: ClaudeBot
Disallow: /

User-agent: Google-Extended
Disallow: /

User-agent: Applebot-Extended
Disallow: /

User-agent: CCBot
Disallow: /

User-agent: Meta-ExternalAgent
Disallow: /

User-agent: MistralAI-Training
Disallow: /

User-agent: Amazonbot
Disallow: /

User-agent: Bytespider
Disallow: /

Sitemap: https://lassez.fr/sitemap.xml
Sitemap: https://lassez.fr/news-sitemap.xml
Sitemap: https://lassez.fr/sitemap-elections.xml
`;

  return new Response(body, {
    status: 200,
    headers: {
      'Content-Type': 'text/plain; charset=utf-8',
      'Cache-Control': 'public, s-maxage=3600',
    },
  });
};
