import type { Post } from './types';

export function resolveCanonicalArticlePath(
  slug: string,
  categorySlug?: string | null
): string {
  const cleanSlug = String(slug || '').trim();
  if (!cleanSlug) return '/';

  const cleanCategorySlug = String(categorySlug || '').trim().toLowerCase();
  if (!cleanCategorySlug || cleanCategorySlug === 'uncategorized') {
    return `/article/${cleanSlug}`;
  }
  return `/${cleanCategorySlug}/${cleanSlug}`;
}

export function getArticleUrl(post: Post): string {
  const cat = post.categories?.[0];
  return resolveCanonicalArticlePath(post.slug, cat?.slug ?? null);
}
