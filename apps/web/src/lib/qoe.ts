import fs from 'node:fs';
import fsp from 'node:fs/promises';
import path from 'node:path';
import { getEnv } from './env';
import type { Category, LatestActuItem, Post, QoeBillingTier, QoePublisher } from './types';
import { getArticleUrl } from './getArticleUrl';
import { stripHtml } from './site-helpers';

export class QoeApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
    public readonly endpoint: string
  ) {
    super(`[qoe.fi ${status}] ${endpoint}: ${message}`);
    this.name = 'QoeApiError';
  }
}

interface QoeCategoryRaw {
  id: string;
  name: string;
  slug: string;
  description: string | null;
}

interface QoeArticleRaw {
  id: string;
  title: string;
  slug: string;
  contentHtml: string;
  imageUrl?: string | null;
  isTruncated?: boolean;
  visibility?: string;
  isPremium?: boolean;
  createdAt: string;
  updatedAt: string;
  category: QoeCategoryRaw | null;
}

interface QoeListResponse<T> {
  data: T[];
  pagination: { total: number; page: number; limit: number; pages: number };
}

type CacheEntry<T> = { value: T; expiresAt: number };
const cache = new Map<string, CacheEntry<unknown>>();
const SNAPSHOT_FILE = path.resolve(process.cwd(), '.cache', 'qoe-snapshot.json');
let snapshotLoaded = false;
let snapshotWriteTimer: ReturnType<typeof setTimeout> | null = null;

function ensureSnapshotLoaded() {
  if (snapshotLoaded) return;
  snapshotLoaded = true;
  try {
    const raw = fs.readFileSync(SNAPSHOT_FILE, 'utf8');
    const parsed = JSON.parse(raw) as Record<string, CacheEntry<unknown>>;
    if (parsed && typeof parsed === 'object') {
      for (const [k, v] of Object.entries(parsed)) {
        if (v && typeof v === 'object' && 'value' in v && !cache.has(k)) {
          // Restored entries start expired so live fetch is preferred,
          // while remaining available as stale fallback during outages.
          cache.set(k, { value: v.value, expiresAt: 0 });
        }
      }
    }
  } catch {
    // Snapshot inexistant ou illisible : démarrage à froid normal.
  }
}

function scheduleSnapshotPersist() {
  if (snapshotWriteTimer) return;
  snapshotWriteTimer = setTimeout(() => {
    snapshotWriteTimer = null;
    void (async () => {
      try {
        const snapshot: Record<string, CacheEntry<unknown>> = {};
        for (const [k, v] of cache.entries()) {
          if (k === 'categories' || k.startsWith('posts:1:') || k.startsWith('post:')) {
            snapshot[k] = v;
          }
        }
        await fsp.mkdir(path.dirname(SNAPSHOT_FILE), { recursive: true });
        const tmp = `${SNAPSHOT_FILE}.tmp`;
        await fsp.writeFile(tmp, JSON.stringify(snapshot), 'utf8');
        await fsp.rename(tmp, SNAPSHOT_FILE);
      } catch {
        // Miroir best-effort : ne jamais bloquer le rendu SSR.
      }
    })();
  }, 500);
}

function getCached<T>(key: string): T | null {
  ensureSnapshotLoaded();
  const entry = cache.get(key) as CacheEntry<T> | undefined;
  if (!entry) return null;
  if (Date.now() > entry.expiresAt) return null;
  return entry.value;
}

function getStale<T>(key: string): T | null {
  ensureSnapshotLoaded();
  const entry = cache.get(key) as CacheEntry<T> | undefined;
  return entry ? entry.value : null;
}

function setCached<T>(key: string, value: T, ttlMs: number) {
  cache.set(key, { value, expiresAt: Date.now() + ttlMs });
  if (key === 'categories' || key.startsWith('posts:1:') || key.startsWith('post:')) {
    scheduleSnapshotPersist();
  }
}

async function qoeFetch<T>(endpoint: string): Promise<T> {
  const baseUrl = getEnv('QOE_API_URL', 'https://api.qoe.fi').replace(/\/+$/, '');
  const apiKey = getEnv('QOE_API_KEY', '');
  if (!apiKey) {
    throw new QoeApiError('QOE_API_KEY manquante', 0, endpoint);
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 5000);

  try {
    const res = await fetch(`${baseUrl}${endpoint}`, {
      headers: {
        Authorization: `Bearer ${apiKey}`,
        'Content-Type': 'application/json',
      },
      signal: controller.signal,
    });

    if (!res.ok) {
      let message = res.statusText;
      try {
        const body = await res.json();
        if (body?.error) message = body.error;
      } catch {
        // corps non JSON
      }
      throw new QoeApiError(message, res.status, endpoint);
    }

    return (await res.json()) as T;
  } finally {
    clearTimeout(timeout);
  }
}

function htmlToExcerpt(html: string, max = 220): string {
  const text = stripHtml(html);
  return text.length > max ? `${text.slice(0, max).trimEnd()}…` : text;
}

function mapCategory(raw: QoeCategoryRaw | null): Category | null {
  if (!raw) return null;
  return {
    id: raw.id,
    name: raw.name,
    slug: raw.slug,
    description: raw.description ?? null,
  };
}

function mapArticle(raw: QoeArticleRaw): Post {
  const cat = mapCategory(raw.category);
  return {
    id: raw.id,
    title: raw.title,
    slug: raw.slug,
    excerpt: raw.contentHtml ? htmlToExcerpt(raw.contentHtml) : null,
    content_html: raw.contentHtml ?? null,
    categories: cat ? [cat] : [],
    author: null,
    featuredImage: raw.imageUrl
      ? {
          id: `img-${raw.id}`,
          url: raw.imageUrl,
          alt: raw.title,
        }
      : null,
    publishedAt: raw.createdAt ?? null,
    updatedAt: raw.updatedAt ?? raw.createdAt ?? '',
    createdAt: raw.createdAt ?? '',
    isPremium: raw.isPremium,
    visibility: raw.visibility,
    isTruncated: raw.isTruncated,
  };
}

export async function getPublicCategories(): Promise<Category[]> {
  const key = 'categories';
  const fresh = getCached<Category[]>(key);
  if (fresh) return fresh;

  try {
    const json = await qoeFetch<{ data?: QoeCategoryRaw[] } | QoeCategoryRaw[]>(
      '/v1/categories'
    );
    const list = Array.isArray(json) ? json : json?.data ?? [];
    const mapped = list.map((c) => ({
      id: c.id,
      name: c.name,
      slug: c.slug,
      description: c.description ?? null,
    }));
    setCached(key, mapped, 60_000);
    return mapped;
  } catch (err) {
    console.error('[qoe] getPublicCategories failed:', (err as Error).message);
    return getStale<Category[]>(key) ?? [];
  }
}

export async function getPublicPosts(opts: {
  page?: number;
  limit?: number;
  category?: string;
  search?: string;
} = {}): Promise<{
  docs: Post[];
  totalDocs: number;
  totalPages: number;
  page: number;
  limit: number;
}> {
  const page = Math.max(1, opts.page ?? 1);
  const limit = Math.min(100, Math.max(1, opts.limit ?? 12));
  const category = opts.category?.trim() || undefined;
  const search = opts.search?.trim() || undefined;

  let resolvedCat = category;
  if (category) {
    const cats = await getPublicCategories();
    const matched = cats.find(
      (c) =>
        c.id === category || c.slug.toLowerCase() === category.toLowerCase()
    );
    if (matched) resolvedCat = matched.slug;
  }

  const key = `posts:${page}:${limit}:${resolvedCat ?? 'all'}`;
  let baseResult = getCached<{
    docs: Post[];
    totalDocs: number;
    totalPages: number;
    page: number;
    limit: number;
  }>(key);

  if (!baseResult) {
    try {
      const params = new URLSearchParams({
        page: String(page),
        limit: String(limit),
        published: 'true',
      });
      if (resolvedCat) params.set('category', resolvedCat);

      let json = await qoeFetch<QoeListResponse<QoeArticleRaw>>(
        `/v1/articles?${params.toString()}`
      );

      if ((json.pagination?.total ?? 0) === 0 && resolvedCat === 'enquetes') {
        const fallbackParams = new URLSearchParams({
          page: String(page),
          limit: String(limit),
          published: 'true',
        });
        json = await qoeFetch<QoeListResponse<QoeArticleRaw>>(
          `/v1/articles?${fallbackParams.toString()}`
        );
      }

      const docs = (json.data ?? []).map(mapArticle);
      baseResult = {
        docs,
        totalDocs: json.pagination?.total ?? docs.length,
        totalPages: json.pagination?.pages ?? 1,
        page: json.pagination?.page ?? page,
        limit: json.pagination?.limit ?? limit,
      };
      setCached(key, baseResult, 45_000);
    } catch (err) {
      console.error('[qoe] getPublicPosts failed:', (err as Error).message);
      baseResult = getStale(key) ?? {
        docs: [],
        totalDocs: 0,
        totalPages: 0,
        page,
        limit,
      };
    }
  }

  if (search) {
    const needle = search.toLowerCase();
    const filtered = baseResult.docs.filter((p) => {
      const haystack = `${p.title} ${p.excerpt ?? ''} ${
        p.categories[0]?.name ?? ''
      }`.toLowerCase();
      return haystack.includes(needle);
    });
    return {
      ...baseResult,
      docs: filtered,
      totalDocs: filtered.length,
      totalPages: 1,
    };
  }

  return baseResult;
}

export async function getPublicPostBySlug(slug: string): Promise<Post | null> {
  const clean = slug.trim();
  if (!clean) return null;

  const key = `post:${clean}`;
  const fresh = getCached<Post | null>(key);
  if (fresh !== null) return fresh;

  try {
    const json = await qoeFetch<{ data?: QoeArticleRaw } | QoeArticleRaw>(
      `/v1/articles/${encodeURIComponent(clean)}`
    );
    const raw =
      json && typeof json === 'object' && 'data' in json && json.data
        ? json.data
        : (json as QoeArticleRaw);
    if (!raw?.slug) return null;
    const mapped = mapArticle(raw);
    setCached(key, mapped, 60_000);
    return mapped;
  } catch (err) {
    if (err instanceof QoeApiError && err.status === 404) {
      return null;
    }
    console.error('[qoe] getPublicPostBySlug failed:', (err as Error).message);
    return getStale<Post>(key) ?? null;
  }
}

export async function getRelatedPosts(post: Post, limit = 3): Promise<Post[]> {
  const catSlug = post.categories?.[0]?.slug;
  const res = await getPublicPosts({
    category: catSlug && catSlug !== 'uncategorized' ? catSlug : undefined,
    limit: limit + 2,
  });
  return res.docs
    .filter((p) => p.id !== post.id)
    .slice(0, limit);
}

export async function getLatestActus(limit = 4): Promise<LatestActuItem[]> {
  const res = await getPublicPosts({ limit });
  return res.docs.map((p) => ({
    title: p.title,
    href: getArticleUrl(p),
  }));
}

export async function getQoePublisher(): Promise<QoePublisher | null> {
  const key = 'publisher';
  const fresh = getCached<QoePublisher>(key);
  if (fresh) return fresh;

  try {
    const json = await qoeFetch<{ data?: Partial<QoePublisher> } | Partial<QoePublisher>>(
      '/v1/creator/publisher'
    );
    const raw =
      json && typeof json === 'object' && 'data' in json && json.data
        ? json.data
        : (json as Partial<QoePublisher>);
    if (!raw?.id) return null;
    const mapped: QoePublisher = {
      id: raw.id,
      name: raw.name || "L'Assez",
      slug: raw.slug || 'assez',
      subdomain: raw.subdomain || raw.slug || 'assez',
      supportUrl: raw.supportUrl ?? null,
      logoUrl: raw.logoUrl ?? null,
    };
    setCached(key, mapped, 5 * 60_000);
    return mapped;
  } catch (err) {
    console.error('[qoe] getQoePublisher failed:', (err as Error).message);
    return getStale<QoePublisher>(key) ?? null;
  }
}

export async function getQoeBillingTiers(publisherId?: string): Promise<QoeBillingTier[]> {
  const resolvedId = publisherId?.trim() || (await getQoePublisher())?.id || '';
  if (!resolvedId) return [];

  const key = `tiers:${resolvedId}`;
  const fresh = getCached<QoeBillingTier[]>(key);
  if (fresh) return fresh;

  const baseUrl = getEnv('QOE_API_URL', 'https://api.qoe.fi').replace(/\/+$/, '');
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 5000);
  try {
    const res = await fetch(
      `${baseUrl}/v1/billing/tiers?publisherId=${encodeURIComponent(resolvedId)}`,
      { signal: controller.signal }
    );
    if (!res.ok) throw new QoeApiError(res.statusText, res.status, '/v1/billing/tiers');
    const json = (await res.json()) as { tiers?: QoeBillingTier[]; data?: { tiers?: QoeBillingTier[] } };
    const rawList = Array.isArray(json.tiers)
      ? json.tiers
      : Array.isArray(json.data?.tiers)
        ? json.data.tiers
        : [];
    const mapped: QoeBillingTier[] = rawList
      .filter((t) => t && typeof t.id === 'string' && typeof t.name === 'string')
      .map((t) => ({
        id: t.id,
        name: t.name,
        description: t.description ?? null,
        monthlyPriceCents: Number(t.monthlyPriceCents ?? 0),
        yearlyPriceCents:
          t.yearlyPriceCents !== null && t.yearlyPriceCents !== undefined
            ? Number(t.yearlyPriceCents)
            : null,
        currency: t.currency || 'eur',
        features: Array.isArray(t.features) ? t.features.map(String) : undefined,
      }));
    setCached(key, mapped, 2 * 60_000);
    return mapped;
  } catch (err) {
    console.error('[qoe] getQoeBillingTiers failed:', (err as Error).message);
    return getStale<QoeBillingTier[]>(key) ?? [];
  } finally {
    clearTimeout(timeout);
  }
}

export async function subscribeQoeNewsletter(email: string): Promise<{ ok: true }> {
  const baseUrl = getEnv('QOE_API_URL', 'https://api.qoe.fi').replace(/\/+$/, '');
  const apiKey = getEnv('QOE_API_KEY', '');
  const endpoint = '/v1/creator/subscribers';
  if (!apiKey) {
    throw new QoeApiError('QOE_API_KEY manquante', 503, endpoint);
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 5000);
  try {
    const res = await fetch(`${baseUrl}${endpoint}`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${apiKey}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ email }),
      signal: controller.signal,
    });
    if (!res.ok) {
      let message = res.statusText;
      try {
        const body = await res.json();
        if (body?.error) message = String(body.error);
      } catch {
        // corps non JSON
      }
      throw new QoeApiError(message, res.status, endpoint);
    }
    return { ok: true };
  } finally {
    clearTimeout(timeout);
  }
}
