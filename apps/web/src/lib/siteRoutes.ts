export type SiteRouteGroup = 'principal' | 'transparence';

export interface DiscoveredPage {
  href: string;
  label: string;
  desc: string;
  group: SiteRouteGroup;
  inSitemap: boolean;
  order: number;
}

const EXCLUDED_SLUGS = new Set([
  '404',
  'maintenance',
  'kit',
]);

const NON_SITEMAP_SLUGS = new Set([
  'search',
  'comprendre',
  'podcasts',
]);

const PAGE_META: Record<string, { label: string; desc: string; group: SiteRouteGroup; order: number }> = {
  index: { label: 'À la une', desc: 'Les dernières enquêtes et dossiers du moment.', group: 'principal', order: 1 },
  'en-continu': { label: 'En continu', desc: 'Dépêches et faits marquants classés par récence ou gravité.', group: 'principal', order: 2 },
  enquetes: { label: 'Toutes les enquêtes', desc: 'Archive chronologique de nos publications.', group: 'principal', order: 3 },
  elections: { label: 'Élections', desc: 'Campagnes, scrutins et suivis électoraux.', group: 'principal', order: 4 },
  podcasts: { label: 'Podcasts', desc: 'Formats audio et entretiens.', group: 'principal', order: 5 },
  comprendre: { label: 'Comprendre', desc: 'Repères et fiches thématiques.', group: 'principal', order: 6 },
  soutenir: { label: 'Soutenir L’Assez', desc: 'Réseaux, dépêche et entraide.', group: 'principal', order: 7 },
  search: { label: 'Recherche', desc: 'Trouver un article ou un sujet.', group: 'principal', order: 8 },
  'a-propos': { label: 'À propos', desc: 'Ligne éditoriale et organisation du média.', group: 'transparence', order: 10 },
  'charte-editoriale': { label: 'Charte éditoriale', desc: 'Engagements et principes déontologiques.', group: 'transparence', order: 11 },
  'politique-corrections': { label: 'Corrections', desc: 'Comment nous signalons et rectifions une erreur.', group: 'transparence', order: 12 },
  'methodologie-verification': { label: 'Vérification', desc: 'Recoupement des sources et méthode de travail.', group: 'transparence', order: 13 },
  'financement-independance': { label: 'Financement', desc: 'Modèle économique et absence de publicité.', group: 'transparence', order: 14 },
  'mentions-legales': { label: 'Mentions légales', desc: 'Informations LCEN, hébergement et RGPD.', group: 'transparence', order: 15 },
  'plan-du-site': { label: 'Plan du site', desc: 'Index complet généré automatiquement.', group: 'transparence', order: 16 },
};

const pageModules = import.meta.glob('../pages/*.astro');

function humanizeSlug(slug: string): string {
  return slug
    .split('-')
    .filter(Boolean)
    .map((part, idx) => (idx === 0 ? part.charAt(0).toUpperCase() + part.slice(1) : part))
    .join(' ');
}

/**
 * Découvre automatiquement toutes les pages publiques `.astro` dans `src/pages/`.
 * Toute nouvelle page ajoutée apparaît aussitôt dans /plan-du-site et /sitemap.xml
 * sans liste dupliquée à maintenir.
 */
export function getDiscoveredPublicPages(options?: {
  hasEnquetesCategory?: boolean;
}): DiscoveredPage[] {
  const hasEnquetesCategory = Boolean(options?.hasEnquetesCategory);
  const pages: DiscoveredPage[] = [];

  for (const filePath of Object.keys(pageModules)) {
    const match = filePath.match(/\/([^/]+)\.astro$/);
    if (!match) continue;
    const slug = match[1];
    if (slug.startsWith('[') || EXCLUDED_SLUGS.has(slug)) continue;
    if (slug === 'enquetes' && hasEnquetesCategory) continue;

    const meta = PAGE_META[slug];
    const href = slug === 'index' ? '/' : `/${slug}`;
    pages.push({
      href,
      label: meta?.label ?? humanizeSlug(slug),
      desc: meta?.desc ?? 'Page éditoriale de L’Assez.',
      group: meta?.group ?? 'principal',
      inSitemap: !NON_SITEMAP_SLUGS.has(slug),
      order: meta?.order ?? 50,
    });
  }

  return pages.sort((a, b) => a.order - b.order || a.label.localeCompare(b.label, 'fr'));
}
