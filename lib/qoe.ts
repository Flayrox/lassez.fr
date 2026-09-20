/**
 * Client qoe.fi — API Créateurs (CMS headless).
 *
 * Doc : https://docs.qoe.fi (§2 API Créateurs) — auth `Bearer qoe_live_*`.
 * Une clé = une publication : l'API résout la publication depuis la clé,
 * pas besoin de `publicationId` en lecture.
 *
 * Enveloppe Hono : `{ data: [...], pagination: { total, page, limit, pages } }`
 * (le client officiel déplie `json.data !== undefined ? json.data : json`).
 * Erreurs : `{ "error": "…" }` avec 400/401/403/404/429/500.
 * Rate limit : 600 req/min/user côté protégé — on reste loin de ça.
 */

const BASE_URL = (process.env.QOE_API_URL || 'https://api.qoe.fi').replace(/\/+$/, '');
const API_KEY = process.env.QOE_API_KEY || '';

export class QoeApiError extends Error {
    constructor(
        message: string,
        public readonly status: number,
        public readonly endpoint: string,
    ) {
        super(`[qoe.fi ${status}] ${endpoint}: ${message}`);
        this.name = 'QoeApiError';
    }
}

type QoeEnvelope<T> = { data: T; pagination?: { total: number; page: number; limit: number; pages: number } };

async function qoeFetch<T>(endpoint: string, init?: RequestInit): Promise<T> {
    if (!API_KEY) throw new QoeApiError('QOE_API_KEY manquante', 0, endpoint);

    const res = await fetch(`${BASE_URL}${endpoint}`, {
        ...init,
        headers: {
            Authorization: `Bearer ${API_KEY}`,
            'Content-Type': 'application/json',
            ...init?.headers,
        },
        // Cache Next.js côté serveur (data cache), réutilisable entre requêtes.
        next: { revalidate: 120, tags: ['qoe'] },
    });

    if (!res.ok) {
        let message = res.statusText;
        try {
            const body = await res.json();
            if (body?.error) message = body.error;
        } catch {
            /* corps non-JSON */
        }
        throw new QoeApiError(message, res.status, endpoint);
    }

    const json = await res.json();
    return json as T;
}

// ─── Types distants (contrat créateur) ────────────────────────────────

export interface QoeCategory {
    id: string;
    name: string;
    slug: string;
    description: string | null;
    parentId: string | null;
    articlesCount?: number;
}

export interface QoeArticle {
    id: string;
    title: string;
    slug: string;
    contentHtml: string;
    imageUrl?: string | null;
    isTruncated: boolean;
    visibility: 'PUBLIC' | 'MEMBERS_ONLY' | 'PAID_SUBSCRIBERS' | 'TIER_SPECIFIC';
    readingTime: number | null;
    isPremium: boolean;
    createdAt: string;
    updatedAt: string;
    category: { id: string; name: string; slug: string; description: string | null } | null;
    paywallMeta?: {
        visibility: string;
        teaserParagraphsCount: number;
        totalLengthBytes: number;
        previewLengthBytes: number;
        requiredTierId: string | null;
    } | null;
}

export interface QoeListResult<T> {
    data: T[];
    pagination: { total: number; page: number; limit: number; pages: number };
}

// ─── Endpoints ────────────────────────────────────────────────────────

/** GET /v1/articles — contrat créateur paginé (contenu tronqué au paywall). */
export async function qoeListArticles(opts: {
    page?: number;
    limit?: number;
    category?: string;
    published?: boolean;
} = {}): Promise<QoeListResult<QoeArticle>> {
    const params = new URLSearchParams();
    params.set('page', String(Math.max(1, opts.page ?? 1)));
    params.set('limit', String(Math.min(100, Math.max(1, opts.limit ?? 10))));
    if (opts.category) params.set('category', opts.category);
    params.set('published', String(opts.published ?? true));

    const data = await qoeFetch<QoeListResult<QoeArticle>>(`/v1/articles?${params.toString()}`);
    return {
        data: data?.data ?? [],
        pagination: data?.pagination ?? { total: 0, page: 1, limit: 10, pages: 0 },
    };
}

/** GET /v1/articles/by-id/{id} — lecture éditeur (contenu complet). */
export async function qoeGetArticleById(id: string): Promise<QoeArticle> {
    const res = await qoeFetch<{ data: QoeArticle } | QoeArticle>(`/v1/articles/by-id/${encodeURIComponent(id)}`);
    return ('data' in res && res.data) ? res.data : (res as QoeArticle);
}

/** GET /v1/articles/{slug} — mode créateur (clé API -> CreatorItem enveloppé). */
export async function qoeGetArticleBySlug(slug: string): Promise<QoeArticle> {
    const res = await qoeFetch<{ data: QoeArticle } | QoeArticle>(`/v1/articles/${encodeURIComponent(slug)}`);
    return ('data' in res && res.data) ? res.data : (res as QoeArticle);
}

/** GET /v1/categories — catégories de la publication liée à la clé. */
export async function qoeListCategories(): Promise<QoeCategory[]> {
    const res = await qoeFetch<{ data: QoeCategory[] } | QoeCategory[]>('/v1/categories');
    return Array.isArray(res) ? res : (res?.data ?? []);
}
