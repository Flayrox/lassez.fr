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

export interface ElectionCandidateLite {
  candidat: string;
  nuance?: string;
  pct: number;
  voix: number;
}

export interface ElectionCityCard {
  ville: string;
  codeDepartement: string;
  codeInsee: string;
  insee5: string;
  codesPostaux?: string[];
  maxTour: number;
  totalVoix: number;
  topCandidates: ElectionCandidateLite[];
}

export interface ElectionDeptStat {
  code: string;
  communes: number;
  tour2Communes: number;
  nuancedVotes?: number;
  dominantBlock?: string;
  leftPct?: number;
  lfiPct?: number;
  centerPct?: number;
  rightPct?: number;
  farRightPct?: number;
}

export interface ElectionBlockStat {
  key: string;
  label: string;
  communes: number;
  votes: number;
  pctVotes: number;
}

export interface ElectionBlockSummary {
  nuancedCommunes: number;
  nuancedVotesT1: number;
  blocks: ElectionBlockStat[];
}

export interface ElectionOverview {
  slug: string;
  label: string;
  available: boolean;
  communes: number;
  departments: number;
  tour2Communes: number;
  totalRows: number;
  lastSync?: string;
  blockSummary?: ElectionBlockSummary;
  topCities: ElectionCityCard[];
  departmentStats: ElectionDeptStat[];
}

export interface ElectionCommuneSummaryRow {
  ville: string;
  codeDepartement: string;
  codeInsee: string;
  insee5: string;
  codesPostaux?: string[];
  maxTour: number;
  totalVoix: number;
  winner: ElectionCandidateLite;
}

export interface ElectionDepartmentPayload {
  slug: string;
  label: string;
  dept: string;
  communesCount: number;
  tour2Count: number;
  lastSync?: string;
  letters: string[];
  topCities: ElectionCityCard[];
  totalFiltered: number;
  page: number;
  limit: number;
  totalPages: number;
  communes: ElectionCommuneSummaryRow[];
}

export interface ElectionDeptSlugsPayload {
  slug: string;
  dept: string;
  lastSync?: string;
  communes: Array<{ ville: string; codeInsee: string; insee5: string }>;
}

export interface ElectionRoundCandidate {
  rank: number;
  candidat: string;
  nuance?: string;
  pct: number;
  voix: number;
  statut?: string;
  isWinner: boolean;
}

export interface ElectionRoundDetail {
  tour: number;
  totalVoix: number;
  candidates: ElectionRoundCandidate[];
}

export interface ElectionCommuneLink {
  ville: string;
  codeDepartement: string;
  codeInsee: string;
  insee5: string;
}

export interface ElectionCommuneDetail {
  slug: string;
  label: string;
  ville: string;
  codeDepartement: string;
  codeInsee: string;
  insee5: string;
  codesPostaux?: string[];
  maxTour: number;
  lastSync?: string;
  rounds: ElectionRoundDetail[];
  deptTopCities: ElectionCommuneSummaryRow[];
  neighborCommunes: ElectionCommuneLink[];
}

export interface ElectionSuggestItem {
  ville: string;
  codeDepartement: string;
  codeInsee: string;
  insee5: string;
  codesPostaux?: string[];
  maxTour: number;
  totalVoix: number;
  winnerPct: number;
  winnerName: string;
  winnerNuance?: string;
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

async function fetchJsonWithTimeout<T>(url: string, timeoutMs = 4000): Promise<T | null> {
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

export async function getElectionOverview(slug: string): Promise<ElectionOverview | null> {
  const safe = slug.trim().toLowerCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe)) return null;
  const base = getDaemonBaseUrl();
  return fetchJsonWithTimeout<ElectionOverview>(`${base}/api/elections/${encodeURIComponent(safe)}/overview`);
}

export async function getElectionDepartment(
  slug: string,
  deptCode: string,
  opts?: { q?: string; letter?: string; page?: number; limit?: number }
): Promise<ElectionDepartmentPayload | null> {
  const safe = slug.trim().toLowerCase();
  const dept = deptCode.trim().toUpperCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe) || !/^(?:[0-9]{2,3}|2[AB])$/.test(dept)) return null;
  const base = getDaemonBaseUrl();
  const qs = new URLSearchParams();
  if (opts?.q) qs.set('q', opts.q);
  if (opts?.letter) qs.set('letter', opts.letter);
  if (opts?.page && opts.page > 0) qs.set('page', String(opts.page));
  if (opts?.limit && opts.limit > 0) qs.set('limit', String(Math.min(200, opts.limit)));
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  return fetchJsonWithTimeout<ElectionDepartmentPayload>(
    `${base}/api/elections/${encodeURIComponent(safe)}/departments/${encodeURIComponent(dept)}${suffix}`
  );
}

export async function getElectionDepartmentSlugs(
  slug: string,
  deptCode: string
): Promise<ElectionDeptSlugsPayload | null> {
  const safe = slug.trim().toLowerCase();
  const dept = deptCode.trim().toUpperCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe) || !/^(?:[0-9]{2,3}|2[AB])$/.test(dept)) return null;
  const base = getDaemonBaseUrl();
  return fetchJsonWithTimeout<ElectionDeptSlugsPayload>(
    `${base}/api/elections/${encodeURIComponent(safe)}/departments/${encodeURIComponent(dept)}/slugs`,
    8000
  );
}

export async function getElectionCommune(
  slug: string,
  insee5: string
): Promise<ElectionCommuneDetail | null> {
  const safe = slug.trim().toLowerCase();
  const code = insee5.trim().toUpperCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe) || !/^[A-Z0-9]{4,10}$/.test(code)) return null;
  const base = getDaemonBaseUrl();
  return fetchJsonWithTimeout<ElectionCommuneDetail>(
    `${base}/api/elections/${encodeURIComponent(safe)}/communes/${encodeURIComponent(code)}`
  );
}

export async function suggestElectionCommunes(
  slug: string,
  q: string,
  dept?: string,
  limit = 10
): Promise<ElectionSuggestItem[]> {
  const safe = slug.trim().toLowerCase();
  if (!/^[a-z0-9-]{3,40}$/.test(safe) || !q.trim()) return [];
  const base = getDaemonBaseUrl();
  const qs = new URLSearchParams({ q: q.trim().slice(0, 60), limit: String(Math.min(20, Math.max(1, limit))) });
  if (dept && /^(?:[0-9]{2,3}|2[AB])$/i.test(dept.trim())) {
    qs.set('dept', dept.trim().toUpperCase());
  }
  const data = await fetchJsonWithTimeout<{ items?: ElectionSuggestItem[] }>(
    `${base}/api/elections/${encodeURIComponent(safe)}/suggest?${qs.toString()}`
  );
  return Array.isArray(data?.items) ? data.items : [];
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
