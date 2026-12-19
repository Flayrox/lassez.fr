import type { Category, Post } from './types';

const LABEL_MAP: Record<string, string> = {
  societe: 'Société',
  education: 'Éducation',
  enquetes: 'Enquêtes',
  economie: 'Économie',
  ecologie: 'Écologie',
  politique: 'Politique',
  culture: 'Culture',
  revelations: 'Révélations',
  comprendre: 'Comprendre',
  podcasts: 'Podcasts',
};

export function formatCategoryLabel(slugOrName?: string | null, fallbackName?: string | null): string {
  const slug = String(slugOrName || '').trim().toLowerCase();
  if (slug && LABEL_MAP[slug]) return LABEL_MAP[slug];
  if (fallbackName && fallbackName.trim()) return fallbackName.trim();
  if (!slug) return 'Dossier';
  return slug.charAt(0).toUpperCase() + slug.slice(1).replace(/-/g, ' ');
}

export function filterPublicCategories(categories: Category[]): Category[] {
  return categories.filter((c) => {
    const slug = String(c.slug || '').trim().toLowerCase();
    return Boolean(slug) && slug !== 'uncategorized' && slug !== 'non-classe';
  });
}

export function getPrimaryCategory(post: Post): { name: string; slug: string } | null {
  const cats = Array.isArray(post.categories) ? post.categories : [];
  const first = cats.find((c): c is Category => typeof c === 'object' && c !== null && 'slug' in c);
  if (!first) return null;
  if (first.slug === 'uncategorized') return null;
  return {
    slug: first.slug,
    name: formatCategoryLabel(first.slug, first.name),
  };
}

export function formatFrenchDate(iso?: string | null): string {
  if (!iso) return 'Récemment';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return 'Récemment';
  try {
    return new Intl.DateTimeFormat('fr-FR', {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    }).format(date);
  } catch {
    return 'Récemment';
  }
}

export function formatFrenchShortDate(iso?: string | null): string {
  if (!iso) return '';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  try {
    return new Intl.DateTimeFormat('fr-FR', {
      day: 'numeric',
      month: 'short',
    }).format(date);
  } catch {
    return '';
  }
}

export function getPostImageUrl(post: Post, fallback = '/da-preview/img/ministry-duotone.jpg'): string {
  if (typeof post.featuredImage === 'object' && post.featuredImage?.url) {
    return post.featuredImage.url;
  }
  return fallback;
}

export function getPostAuthorName(post: Post): string {
  if (typeof post.author === 'object' && post.author?.name) {
    return post.author.name;
  }
  return 'La rédaction';
}

export function stripHtml(raw?: string | null): string {
  if (!raw) return '';
  return raw
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/\s+/g, ' ')
    .trim();
}
