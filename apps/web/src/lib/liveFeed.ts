import { getEnv } from './env';
import { formatCategoryLabel, stripHtml } from './site-helpers';

export interface LiveFeedItem {
  id: string;
  title: string;
  summary: string;
  category: string;
  publishedAt: string;
  sourceCount: number;
  sourceName?: string;
  url?: string;
  parentId?: string;
  parentTitle?: string;
}

const REQUEST_TIMEOUT_MS = 2500;
const DEFAULT_DAEMON_URL = 'http://127.0.0.1:4406';

function resolveDaemonBaseUrl(): string {
  const settingsUrl = getEnv('LASSEZ_SETTINGS_URL', '').trim();
  if (settingsUrl) {
    try {
      return new URL(settingsUrl).origin;
    } catch {
      // Fallback below
    }
  }
  const daemonUrl = getEnv('DAEMON_API_URL', '').trim().replace(/\/+$/, '');
  if (daemonUrl) {
    try {
      return new URL(daemonUrl).origin;
    } catch {
      // Fallback below
    }
  }
  return DEFAULT_DAEMON_URL;
}

function isSafeHttpUrl(raw: unknown): string | undefined {
  if (typeof raw !== 'string') return undefined;
  const clean = raw.trim();
  if (!clean) return undefined;
  try {
    const parsed = new URL(clean);
    if (parsed.protocol === 'https:' || parsed.protocol === 'http:') {
      return parsed.toString();
    }
    return undefined;
  } catch {
    return undefined;
  }
}

function stripEditorialEmojis(input: string): string {
  return input
    .replace(/\p{Extended_Pictographic}/gu, '')
    .replace(/[\u{1F1E6}-\u{1F1FF}]/gu, '')
    .replace(/[\uFE0E\uFE0F\u200D]/g, '')
    .replace(/[ \t]{2,}/g, ' ')
    .replace(/ *\n */g, '\n')
    .trim();
}

const KEEP_ACRONYMS = new Set([
  'LFI', 'NPA', 'RN', 'PS', 'LR', 'PCF', 'EELV', 'UE', 'ONU', 'OTAN', 'OMS',
  'CRS', 'BAC', 'IGPN', 'DGSE', 'DGSI', 'LDH', 'RSF', 'AFP', 'CAC', 'SMIC',
  'TVA', 'ISF', 'RSA', 'IVG', 'PMA', 'GPA', 'ZFE', 'ZAD', 'QPC', 'RGPD',
  'LCEN', 'SNCF', 'RATP', 'EDF', 'BFM', 'CNEWS', 'TF1', 'USA', 'UK', 'IA',
  'CG', 'CGT', 'CFDT', 'FO', 'FSU', 'UNEF', 'MEDEF', 'INSEE', 'SAMU', 'CHU',
]);

function isMostlyUpper(text: string): boolean {
  const letters = text.match(/\p{L}/gu);
  if (!letters || letters.length < 6) return false;
  const uppers = text.match(/\p{Lu}/gu);
  return (uppers?.length ?? 0) / letters.length >= 0.65;
}

function toSentenceCaseLine(line: string): string {
  if (!isMostlyUpper(line)) return line;
  const lower = line.toLocaleLowerCase('fr-FR');
  // Capitalise la première lettre et juste après ": "
  let cased = lower.replace(/(^|:\s+)(\p{L})/gu, (_m, prefix: string, ch: string) => {
    return prefix + ch.toLocaleUpperCase('fr-FR');
  });
  // Restaure les acronymes connus en majuscules
  cased = cased.replace(/\b[\p{L}0-9]{2,6}\b/gu, (word) => {
    const up = word.toUpperCase();
    return KEEP_ACRONYMS.has(up) ? up : word;
  });
  return cased;
}

function softenAllCaps(text: string): string {
  return text
    .split('\n')
    .map((line) => toSentenceCaseLine(line))
    .join('\n');
}

function cleanWireTitle(raw: string): string {
  return softenAllCaps(
    stripEditorialEmojis(stripHtml(raw))
      .replace(/^[\s|:\-–—]+/, '')
      .replace(/\s+/g, ' ')
      .trim()
  );
}

function cleanWireBody(raw: string): string {
  const withoutTags = raw
    .replace(/<\s*br\s*\/?>/gi, '\n')
    .replace(/<\/\s*p\s*>/gi, '\n\n')
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&quot;/g, '"')
    .replace(/&#39;|&apos;/g, "'");
  return softenAllCaps(
    stripEditorialEmojis(withoutTags)
      // Retire les préfixes réseaux sociaux redondants avec le label éditorial du site
      .replace(/^(?:ALERTE\s+(?:INFO|G[ÉE]N[ÉE]RALE)\s*!?\s*[:|\-–—]?\s*)+/i, '')
      .replace(/^(?:FLASH(?:\s+INFO)?\s*[|:\-–—]\s*)+/i, '')
      .replace(/^(?:INFO\s*[:|\-–—]\s*)+/i, '')
      .replace(/\n{3,}/g, '\n\n')
      .trim()
  );
}

function normalizeLiveItem(raw: unknown, index: number): LiveFeedItem | null {
  if (!raw || typeof raw !== 'object') return null;
  const row = raw as Record<string, unknown>;

  const rawTitle =
    row.title ?? row.headline ?? row.subject ?? row.label ?? '';
  const title = cleanWireTitle(typeof rawTitle === 'string' ? rawTitle : '');
  if (!title) return null;

  const rawSummary =
    row.summary ?? row.body ?? row.excerpt ?? row.content ?? row.description ?? '';
  const summary = cleanWireBody(typeof rawSummary === 'string' ? rawSummary : '');

  const rawCategory =
    row.category ?? row.taxonomy ?? row.topic ?? row.rubrique ?? row.section ?? row.tag ?? '';
  const category = formatCategoryLabel(
    typeof rawCategory === 'string' ? rawCategory : '',
    typeof rawCategory === 'string' && rawCategory.trim() ? rawCategory.trim() : 'En continu'
  );

  const rawPublished =
    row.publishedAt ??
    row.published_at ??
    row.createdAt ??
    row.created_at ??
    row.updatedAt ??
    row.updated_at ??
    row.timestamp ??
    '';
  const publishedAt = typeof rawPublished === 'string' ? rawPublished : '';

  const rawSourceCount =
    row.sourceCount ?? row.source_count ?? row.sources_count ?? row.cluster_size;
  let sourceCount = 1;
  if (typeof rawSourceCount === 'number' && Number.isFinite(rawSourceCount) && rawSourceCount > 0) {
    sourceCount = Math.floor(rawSourceCount);
  } else if (Array.isArray(row.sources) && row.sources.length > 0) {
    sourceCount = row.sources.length;
  }

  const rawSourceName = row.sourceName ?? row.source_name ?? row.source ?? '';
  const sourceName =
    typeof rawSourceName === 'string' && rawSourceName.trim()
      ? rawSourceName.trim()
      : undefined;

  const url = isSafeHttpUrl(row.url ?? row.link ?? row.sourceUrl ?? row.source_url);
  const id = String(row.id ?? row.signal_id ?? row.slug ?? `signal-${index}`);
  const rawParentId = row.parentId ?? row.parent_id ?? row.parent_signal_id;
  const parentId =
    rawParentId !== undefined && rawParentId !== null && String(rawParentId).trim() !== ''
      ? String(rawParentId).trim()
      : undefined;
  const parentTitle =
    typeof row.parentTitle === 'string' && row.parentTitle.trim()
      ? cleanWireTitle(row.parentTitle)
      : undefined;

  return {
    id,
    title,
    summary,
    category,
    publishedAt,
    sourceCount,
    sourceName,
    url,
    parentId,
    parentTitle,
  };
}

export interface LiveFeedOptions {
  sort?: 'recent' | 'important';
  type?: 'all' | 'alerte' | 'flash' | 'analyse';
  days?: 7 | 14 | 30;
}

export async function getLiveFeed(limit = 6, opts: LiveFeedOptions = {}): Promise<LiveFeedItem[]> {
  const safeLimit = Math.max(1, Math.min(100, Math.floor(limit)));
  const baseUrl = resolveDaemonBaseUrl();
  const params = new URLSearchParams({ limit: String(safeLimit) });
  if (opts.sort === 'important') {
    params.set('sort', 'important');
    if (opts.days) params.set('days', String(opts.days));
  }
  if (opts.type === 'alerte' || opts.type === 'flash' || opts.type === 'analyse') {
    params.set('type', opts.type);
  }
  const endpoint = `${baseUrl}/api/site/live-feed?${params.toString()}`;

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);

  try {
    const res = await fetch(endpoint, {
      signal: controller.signal,
      headers: { Accept: 'application/json' },
    });
    if (!res.ok) return [];

    const payload: unknown = await res.json();
    let list: unknown[] = [];
    if (Array.isArray(payload)) {
      list = payload;
    } else if (payload && typeof payload === 'object') {
      const obj = payload as Record<string, unknown>;
      if (Array.isArray(obj.items)) list = obj.items;
      else if (Array.isArray(obj.signals)) list = obj.signals;
      else if (Array.isArray(obj.docs)) list = obj.docs;
      else if (Array.isArray(obj.data)) list = obj.data;
    }

    return list
      .map((entry, idx) => normalizeLiveItem(entry, idx))
      .filter((entry): entry is LiveFeedItem => entry !== null)
      .slice(0, safeLimit);
  } catch {
    return [];
  } finally {
    clearTimeout(timeout);
  }
}

export function formatRelativeFrenchTime(iso?: string | null): string {
  if (!iso) return 'À l’instant';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';

  const diffMs = Date.now() - date.getTime();
  const diffMin = Math.floor(diffMs / 60_000);

  if (diffMin < 1) return 'À l’instant';
  if (diffMin < 60) return `Il y a ${diffMin} min`;

  const diffHours = Math.floor(diffMin / 60);
  if (diffHours < 24) return `Il y a ${diffHours} h`;

  try {
    return new Intl.DateTimeFormat('fr-FR', {
      day: 'numeric',
      month: 'short',
    }).format(date);
  } catch {
    return '';
  }
}

export function formatFrenchWireTime(iso?: string | null): string {
  if (!iso) return '';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  try {
    return new Intl.DateTimeFormat('fr-FR', {
      day: 'numeric',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
    }).format(date);
  } catch {
    return '';
  }
}
