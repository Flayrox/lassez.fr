/**
 * Couche données / provider de contenu — branché sur l'API qoe.fi (CMS headless).
 *
 * Point d'accès unique du front pour le contenu (posts, catégories…).
 * Les routes et pages consomment `getContentClient()` (même forme que l'ancien
 * client CMS, pour ne rien casser). Implémentation : `lib/qoe.ts`.
 *
 * Mapping :
 *   - collection `posts`      -> GET /v1/articles (contrat créateur paginé)
 *   - collection `categories` -> GET /v1/categories
 *   - `revelations` / `tags`  -> vide (pas encore d'équivalent qoe.fi)
 */
import type { Post, Category, Tag, Setting, NavItem } from './types';
import {
    qoeListArticles,
    qoeGetArticleBySlug,
    qoeListCategories,
    QoeApiError,
    type QoeCategory,
} from './qoe';

export type Where = Record<string, any>;

export type FindArgs = {
    collection: string;
    where?: Record<string, any>;
    limit?: number;
    page?: number;
    depth?: number;
    sort?: string;
    draft?: boolean;
    overrideAccess?: boolean;
    id?: string | number;
};

const emptyFindResult = () => ({
    docs: [] as any[],
    totalDocs: 0,
    totalPages: 0,
    page: 1,
    limit: 10,
    hasPrevPage: false,
    hasNextPage: false,
    prevPage: null,
    nextPage: null,
});

// Cache in-process pour les catégories (évite les requêtes redondantes)
let cachedCategories: { data: QoeCategory[]; expiresAt: number } | null = null;
async function getCachedCategories(): Promise<QoeCategory[]> {
    const now = Date.now();
    if (cachedCategories && cachedCategories.expiresAt > now) {
        return cachedCategories.data;
    }
    try {
        const cats = await qoeListCategories();
        cachedCategories = { data: cats, expiresAt: now + 60_000 };
        return cats;
    } catch {
        return cachedCategories?.data ?? [];
    }
}

// ─── Mapping qoe.fi -> types front ────────────────────────────────────

function htmlToExcerpt(html: string, max = 220): string {
    const text = html
        .replace(/<[^>]*>/g, ' ')
        .replace(/&nbsp;/g, ' ')
        .replace(/&amp;/g, '&')
        .replace(/&quot;/g, '"')
        .replace(/\s+/g, ' ')
        .trim();
    return text.length > max ? `${text.slice(0, max).trimEnd()}…` : text;
}

function mapCategory(cat: { id: string; name: string; slug: string; description: string | null } | null): Category | null {
    if (!cat) return null;
    return {
        id: cat.id,
        name: cat.name,
        slug: cat.slug,
        description: cat.description ?? null,
        updatedAt: '',
        createdAt: '',
    };
}

/** CreatorItem qoe.fi -> Post front (interface `lib/types.ts`). */
function mapArticle(a: any): Post {
    return {
        id: a.id,
        title: a.title,
        slug: a.slug,
        excerpt: a.contentHtml ? htmlToExcerpt(a.contentHtml) : null,
        content: null,
        content_html: a.contentHtml ?? null,
        categories: mapCategory(a.category) ? [mapCategory(a.category)!] : [],
        tags: null,
        author: null,
        featuredImage: a.imageUrl ? {
            id: 'img-' + a.id,
            url: a.imageUrl,
            alt: a.title,
            updatedAt: a.updatedAt ?? '',
            createdAt: a.createdAt ?? '',
        } : null,
        publishedAt: a.createdAt ?? null,
        updatedAt: a.updatedAt ?? a.createdAt ?? '',
        createdAt: a.createdAt ?? '',
        _status: 'published',
        meta: null,
        // champs extra qoe.fi (consommables via `(post as any)`)
        ...(a.isPremium !== undefined && {
            isPremium: a.isPremium,
            visibility: a.visibility,
            readingTime: a.readingTime,
            isTruncated: a.isTruncated,
            paywallMeta: a.paywallMeta ?? null,
        }),
    } as unknown as Post;
}

// ─── Implémentation provider ──────────────────────────────────────────

export async function find(args: FindArgs) {
    const { collection } = args;

    // ── Articles ──
    if (collection === 'posts') {
        try {
            const slug = args.where?.slug?.equals;
            const search = args.where?.title?.contains;
            const catFilter = args.where?.categories?.equals;

            // 1. Recherche par slug -> endpoint dédié (contenu de l'article)
            if (slug) {
                try {
                    const article = await qoeGetArticleBySlug(String(slug));
                    const docs = [mapArticle(article)];
                    return { ...emptyFindResult(), docs, totalDocs: 1, totalPages: 1, limit: 1 };
                } catch (err) {
                    if (err instanceof QoeApiError && err.status === 404) {
                        return emptyFindResult();
                    }
                    throw err;
                }
            }

            // Résolution catégorie : UUID -> slug & support des sous-catégories
            let categoryParam: string | undefined = undefined;
            if (catFilter) {
                const rawFilter = String(catFilter).trim();
                const allCats = await getCachedCategories();
                const matchedCat = allCats.find(c => c.id === rawFilter || c.slug.toLowerCase() === rawFilter.toLowerCase());
                if (matchedCat) {
                    categoryParam = matchedCat.slug;
                } else {
                    categoryParam = rawFilter;
                }
            }

            // 2. Liste paginée
            const limit = Math.min(100, Math.max(1, args.limit ?? 10));
            const page = Math.max(1, args.page ?? 1);
            let res = await qoeListArticles({ page, limit, category: categoryParam });

            // Fallback si la catégorie mère 'enquetes' n'a pas d'articles directs mais chapeaute les sous-catégories
            if (res.pagination.total === 0 && categoryParam === 'enquetes') {
                const fallbackRes = await qoeListArticles({ page, limit });
                if (fallbackRes.pagination.total > 0) {
                    res = fallbackRes;
                }
            }

            let docs = res.data.map(mapArticle);

            // Filtres non supportés par l'API -> post-filtre
            if (search) {
                const needle = String(search).toLowerCase();
                docs = docs.filter((p) => p.title?.toLowerCase().includes(needle));
            }

            return {
                docs,
                totalDocs: res.pagination.total,
                totalPages: res.pagination.pages,
                page: res.pagination.page,
                limit: res.pagination.limit,
                hasPrevPage: res.pagination.page > 1,
                hasNextPage: res.pagination.page < res.pagination.pages,
                prevPage: res.pagination.page > 1 ? res.pagination.page - 1 : null,
                nextPage: res.pagination.page < res.pagination.pages ? res.pagination.page + 1 : null,
            };
        } catch (err) {
            console.error('[provider/qoe] find(posts) failed:', err instanceof Error ? err.message : err);
            return emptyFindResult();
        }
    }

    // ── Catégories ──
    if (collection === 'categories') {
        try {
            const cats = await qoeListCategories();

            const slug = args.where?.slug?.equals;
            const search = args.where?.name?.contains;

            let docs: Category[] = cats.map((c) => ({
                id: c.id,
                name: c.name,
                slug: c.slug,
                description: c.description ?? null,
                updatedAt: '',
                createdAt: '',
            }));

            if (slug) docs = docs.filter((c) => c.slug === String(slug));
            if (search) {
                const needle = String(search).toLowerCase();
                docs = docs.filter((c) => c.name?.toLowerCase().includes(needle));
            }

            const total = docs.length;
            const limit = Math.min(100, Math.max(1, args.limit ?? 100));
            const page = Math.max(1, args.page ?? 1);
            const pages = Math.ceil(total / limit);

            // Tri (sortOrder non supporté par qoe.fi -> alphabétique par défaut)
            const desc = args.sort?.startsWith('-');
            const field = (args.sort?.replace(/^-/, '') || 'name');
            docs = [...docs].sort((a: any, b: any) => {
                const va = field === 'sortOrder' ? a.name : a[field] ?? a.name;
                const vb = field === 'sortOrder' ? b.name : b[field] ?? b.name;
                return String(va).localeCompare(String(vb)) * (desc ? -1 : 1);
            });

            return {
                docs: docs.slice((page - 1) * limit, page * limit),
                totalDocs: total,
                totalPages: pages,
                page,
                limit,
                hasPrevPage: page > 1,
                hasNextPage: page < pages,
                prevPage: page > 1 ? page - 1 : null,
                nextPage: page < pages ? page + 1 : null,
            };
        } catch (err) {
            console.error('[provider/qoe] find(categories) failed:', err instanceof Error ? err.message : err);
            return emptyFindResult();
        }
    }

    // Collections sans équivalent qoe.fi pour l'instant
    return emptyFindResult();
}

export async function findGlobal(_args: { slug: string }) {
    return {} as any;
}

export async function findByID(_args: any) {
    return null;
}

// Client de contenu exposé aux routes/pages — même forme que l'ancien client CMS.
export const getContentClient = async () => ({
    find,
    findGlobal,
    findByID,
    count: async (_args: any) => ({ totalDocs: 0 }),
    update: async (_args: any) => ({}),
    delete: async (_args: any) => ({}),
});

// Helpers front
export async function getPosts(): Promise<Post[]> {
    const res = await find({ collection: 'posts', limit: 20, sort: '-publishedAt' });
    return res.docs as Post[];
}
export async function getCategories(): Promise<Category[]> {
    const res = await find({ collection: 'categories', limit: 100 });
    return res.docs as Category[];
}
export async function getTags(): Promise<Tag[]> {
    return [];
}
export async function getSettingsData(): Promise<Setting | null> {
    return null;
}

// Nav fallback — navigation par défaut tant que le provider n'est pas branché.
export async function getNavItems(all: boolean = false): Promise<NavItem[]> {
    const fallback: NavItem[] = [
        { slug: 'la-une', label: 'La Une', path: '/', enabled: true, badge: null, sort_order: 0 },
        { slug: 'enquetes', label: 'Enquêtes', path: '/enquetes', enabled: true, badge: null, sort_order: 1 },
        { slug: 'revelations', label: 'Flux Révélation', path: '/revelations', enabled: true, badge: null, sort_order: 2 },
        { slug: 'investigation', label: 'Investigation', path: '/investigation', enabled: true, badge: null, sort_order: 3 },
        { slug: 'comprendre', label: 'Comprendre', path: '/comprendre', enabled: true, badge: null, sort_order: 4 },
        { slug: 'elections', label: 'Élections', path: '/elections', enabled: true, badge: 'LIVE', sort_order: 5 },
        { slug: 'soutenir', label: 'Soutenir', path: '/soutenir', enabled: true, badge: null, sort_order: 6 },
    ];
    return all ? fallback : fallback.filter(i => i.enabled);
}
