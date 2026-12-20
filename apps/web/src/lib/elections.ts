export interface ElectionEntry {
  slug: string;
  label: string;
  displayed: boolean;
  inSitemap: boolean;
  isTarget: boolean;
  fileExists: boolean;
  fileSizeKb: number;
  communes: number;
  departments: number;
}

export interface ElectionResultRow {
  ville: string;
  codeDepartement?: string;
  codeInsee?: string;
  tour: number;
  candidat: string;
  nuance?: string;
  pct: number;
  voix: number;
  statut?: string;
}

export interface ElectionSummary {
  slug: string;
  label: string;
  displayed: boolean;
  inSitemap: boolean;
  isTarget: boolean;
  available: boolean;
  reason?: string;
  communes: number;
  departments: number;
  totalRows?: number;
  lastSync?: string;
  sample: ElectionResultRow[];
}

function getDaemonBaseUrl(): string {
  const fromSettings = (
    process.env.LASSEZ_SETTINGS_URL ||
    import.meta.env.LASSEZ_SETTINGS_URL ||
    ''
  ).trim();
  if (fromSettings) {
    try {
      const u = new URL(fromSettings);
      return u.origin;
    } catch {
      // ignore invalid URL
    }
  }
  const apiBase = (
    process.env.DAEMON_API_URL ||
    import.meta.env.DAEMON_API_URL ||
    'http://127.0.0.1:4406'
  ).trim();
  return apiBase.replace(/\/+$/, '');
}

async function fetchJsonWithTimeout<T>(url: string, timeoutMs = 2500): Promise<T | null> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const res = await fetch(url, {
      headers: { Accept: 'application/json' },
      signal: controller.signal,
    });
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  } finally {
    clearTimeout(timer);
  }
}

export function formatElectionLabel(slug: string): string {
  const map: Record<string, string> = {
    municipales: 'Municipales',
    presidentielle: 'Présidentielle',
    presidentielles: 'Présidentielles',
    legislatives: 'Législatives',
    europeennes: 'Européennes',
    regionales: 'Régionales',
    departementales: 'Départementales',
    cantonales: 'Cantonales',
    referendums: 'Référendums',
  };
  return slug
    .split('-')
    .filter(Boolean)
    .map((part) => {
      const lower = part.toLowerCase();
      if (map[lower]) return map[lower];
      if (/^\d{4}$/.test(part)) return part;
      return lower.charAt(0).toUpperCase() + lower.slice(1);
    })
    .join(' ');
}

export async function getElectionsRegistry(): Promise<ElectionEntry[]> {
  const base = getDaemonBaseUrl();
  const data = await fetchJsonWithTimeout<{ elections?: ElectionEntry[] }>(`${base}/api/elections`);
  if (!data || !Array.isArray(data.elections)) return [];
  return data.elections;
}

export async function getElectionSummary(slug: string): Promise<ElectionSummary | null> {
  const safe = slug.trim().toLowerCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe)) return null;
  const base = getDaemonBaseUrl();
  return fetchJsonWithTimeout<ElectionSummary>(`${base}/api/elections/${encodeURIComponent(safe)}/summary`);
}

export async function searchElectionResults(
  slug: string,
  params: { q?: string; dept?: string; tour?: number; limit?: number }
): Promise<ElectionResultRow[]> {
  const safe = slug.trim().toLowerCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe)) return [];
  const base = getDaemonBaseUrl();
  const qs = new URLSearchParams();
  if (params.q) qs.set('q', params.q);
  if (params.dept) qs.set('dept', params.dept);
  if (params.tour && params.tour > 0) qs.set('tour', String(params.tour));
  qs.set('limit', String(Math.min(200, Math.max(1, params.limit ?? 80))));
  const data = await fetchJsonWithTimeout<{ items?: ElectionResultRow[] }>(
    `${base}/api/elections/${encodeURIComponent(safe)}/results?${qs.toString()}`
  );
  return Array.isArray(data?.items) ? data.items : [];
}
