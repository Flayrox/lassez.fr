import { getEnv } from './env';
import type { LiveFeedItem } from './liveFeedFormat';
import { formatCategoryLabel, stripHtml } from './site-helpers';
import { getWireDossierBySlug } from './wireDossiers';

export {
  formatFrenchWireTime,
  formatRelativeFrenchTime,
  type LiveFeedItem,
} from './liveFeedFormat';

export interface LiveFeedPageResult {
  items: LiveFeedItem[];
  count: number;
  total: number;
  offset: number;
  limit: number;
  hasMore: boolean;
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
  'LFI', 'NPA', 'RN', 'PS', 'LR', 'PCF', 'EELV', 'NFP', 'UE', 'ONU', 'OTAN', 'OMS',
  'UNICEF', 'UNRWA', 'CPI', 'CIJ', 'BHV', 'LBD', 'CRS', 'BRAV', 'BAC', 'IGPN',
  'DGSE', 'DGSI', 'CIA', 'NSA', 'FBI', 'LDH', 'RSF', 'AFP', 'RFI', 'BBC', 'CNN',
  'NYT', 'BFMTV', 'CNEWS', 'C8', 'BFM', 'TF1', 'CAC', 'SMIC', 'TVA', 'CSG', 'ISF',
  'PIB', 'PDG', 'CEO', 'RSA', 'APL', 'CAF', 'IVG', 'PMA', 'GPA', 'ZFE', 'ZAD',
  'QPC', 'RGPD', 'LCEN', 'SNCF', 'RATP', 'EDF', 'USA', 'US', 'UK', 'IA', 'JLM',
  'CG', 'CGT', 'CFDT', 'FO', 'SUD', 'FSU', 'UNSA', 'UNEF', 'MEDEF', 'INSEE', 'SAMU',
  'CHU', 'EHPAD', 'OQTF', 'TGV', 'TER', 'PME', 'PMI', 'TPE', 'JO', 'G7', 'G20',
  'BRICS', 'FMI', 'BCE', 'ONG', 'QOE', 'NED', 'CIGB', 'ELAM', 'GUD',
  'SNC', 'BAP', 'FN', 'UMP', 'MODEM', 'EPR', 'PAC', 'IDF', 'GIGN', 'RAID',
  'F35', 'STOP', 'BAC', 'IVG',
]);

const PROPER_NOUNS: Record<string, string> = {
  // Pays, villes, régions
  france: 'France',
  paris: 'Paris',
  marseille: 'Marseille',
  lyon: 'Lyon',
  toulouse: 'Toulouse',
  bordeaux: 'Bordeaux',
  nantes: 'Nantes',
  lille: 'Lille',
  strasbourg: 'Strasbourg',
  rennes: 'Rennes',
  nice: 'Nice',
  caen: 'Caen',
  brest: 'Brest',
  rouen: 'Rouen',
  montpellier: 'Montpellier',
  grenoble: 'Grenoble',
  cuba: 'Cuba',
  havane: 'Havane',
  gaza: 'Gaza',
  palestine: 'Palestine',
  cisjordanie: 'Cisjordanie',
  rafah: 'Rafah',
  israël: 'Israël',
  israel: 'Israël',
  liban: 'Liban',
  beyrouth: 'Beyrouth',
  iran: 'Iran',
  téhéran: 'Téhéran',
  teheran: 'Téhéran',
  syrie: 'Syrie',
  yémen: 'Yémen',
  irak: 'Irak',
  ukraine: 'Ukraine',
  russie: 'Russie',
  moscou: 'Moscou',
  kiev: 'Kiev',
  chine: 'Chine',
  pékin: 'Pékin',
  taïwan: 'Taïwan',
  washington: 'Washington',
  amérique: 'Amérique',
  europe: 'Europe',
  bruxelles: 'Bruxelles',
  allemagne: 'Allemagne',
  berlin: 'Berlin',
  espagne: 'Espagne',
  madrid: 'Madrid',
  italie: 'Italie',
  rome: 'Rome',
  londres: 'Londres',
  angola: 'Angola',
  venezuela: 'Venezuela',
  caracas: 'Caracas',
  brésil: 'Brésil',
  mexique: 'Mexique',
  afrique: 'Afrique',
  soudan: 'Soudan',
  congo: 'Congo',
  algérie: 'Algérie',
  maroc: 'Maroc',
  tunisie: 'Tunisie',
  corse: 'Corse',
  guadeloupe: 'Guadeloupe',
  martinique: 'Martinique',
  mayotte: 'Mayotte',
  kanaky: 'Kanaky',
  // Personnalités, institutions, médias
  macron: 'Macron',
  attal: 'Attal',
  bayrou: 'Bayrou',
  barnier: 'Barnier',
  lecornu: 'Lecornu',
  retailleau: 'Retailleau',
  darmanin: 'Darmanin',
  borne: 'Borne',
  castex: 'Castex',
  philippe: 'Philippe',
  mélenchon: 'Mélenchon',
  melenchon: 'Mélenchon',
  bompard: 'Bompard',
  panot: 'Panot',
  ruffin: 'Ruffin',
  tondelier: 'Tondelier',
  faure: 'Faure',
  roussel: 'Roussel',
  glucksmann: 'Glucksmann',
  arthaud: 'Arthaud',
  poutou: 'Poutou',
  bardella: 'Bardella',
  zemmour: 'Zemmour',
  ciotti: 'Ciotti',
  wauquiez: 'Wauquiez',
  pécresse: 'Pécresse',
  lisnard: 'Lisnard',
  morano: 'Morano',
  trump: 'Trump',
  biden: 'Biden',
  vance: 'Vance',
  musk: 'Musk',
  rubio: 'Rubio',
  netanyahu: 'Netanyahu',
  nétanyahou: 'Nétanyahou',
  poutine: 'Poutine',
  zelensky: 'Zelensky',
  lula: 'Lula',
  maduro: 'Maduro',
  bolloré: 'Bolloré',
  arnault: 'Arnault',
  saadé: 'Saadé',
  niel: 'Niel',
  élysée: 'Élysée',
  elysee: 'Élysée',
  matignon: 'Matignon',
  assemblée: 'Assemblée',
  sénat: 'Sénat',
  bercy: 'Bercy',
  beauvau: 'Beauvau',
  libération: 'Libération',
  mediapart: 'Mediapart',
  frontières: 'Frontières',
  datapolice: 'DataPolice',
  tours: 'Tours',
  baumettes: 'Baumettes',
  guterres: 'Guterres',
  raúl: 'Raúl',
  castro: 'Castro',
  villepin: 'Villepin',
  epstein: 'Epstein',
  clermont: 'Clermont',
  ferrand: 'Ferrand',
  wellness: 'WellNess',
  keziah: 'Keziah',
  nuissier: 'Nuissier',
  chatillon: 'Chatillon',
  loustau: 'Loustau',
  maël: 'Maël',
  balzac: 'Balzac',
  imperator: 'Imperator',
  état: 'État',
  états: 'États',
};

const MULTI_WORD_PROPER_NOUNS: Array<[RegExp, string]> = [
  [/(?<![\p{L}])états-unis(?![\p{L}])/giu, 'États-Unis'],
  [/(?<![\p{L}])etats-unis(?![\p{L}])/giu, 'États-Unis'],
  [/(?<![\p{L}])royaume-uni(?![\p{L}])/giu, 'Royaume-Uni'],
  [/(?<![\p{L}])nouvelle-calédonie(?![\p{L}])/giu, 'Nouvelle-Calédonie'],
  [/(?<![\p{L}])clermont-ferrand(?![\p{L}])/giu, 'Clermont-Ferrand'],
  [/(?<![\p{L}])marine le pen(?![\p{L}])/giu, 'Marine Le Pen'],
  [/(?<![\p{L}])le pen(?![\p{L}])/giu, 'Le Pen'],
  [/(?<![\p{L}])la havane(?![\p{L}])/giu, 'La Havane'],
  [/(?<![\p{L}])le figaro(?![\p{L}])/giu, 'Le Figaro'],
  [/(?<![\p{L}])le monde(?![\p{L}])/giu, 'Le Monde'],
  [/(?<![\p{L}])new york(?![\p{L}])/giu, 'New York'],
  [/(?<![\p{L}])quai d['’]orsay(?![\p{L}])/giu, 'Quai d’Orsay'],
  [/(?<![\p{L}])europe 1(?![\p{L}])/giu, 'Europe 1'],
  [/(?<![\p{L}])france inter(?![\p{L}])/giu, 'France Inter'],
  [/(?<![\p{L}])france 2(?![\p{L}])/giu, 'France 2'],
  [/(?<![\p{L}])front national(?![\p{L}])/giu, 'Front national'],
  [/(?<![\p{L}])rassemblement national(?![\p{L}])/giu, 'Rassemblement national'],
  [/(?<![\p{L}])la france insoumise(?![\p{L}])/giu, 'La France insoumise'],
  [/(?<![\p{L}])wellness sport club(?![\p{L}])/giu, 'WellNess Sport Club'],
  [/(?<![\p{L}])l['’]assez(?![\p{L}])/giu, 'L’Assez'],
  [/(?<![\p{L}])cnews(?![\p{L}])/giu, 'CNews'],
];

const IGNORE_CONTEXT_WORDS = new Set([
  'le', 'la', 'les', 'un', 'une', 'des', 'du', 'de', 'au', 'aux', 'et', 'en',
  'dans', 'sur', 'pour', 'par', 'avec', 'sans', 'sous', 'chez', 'vers', 'contre',
  'entre', 'mais', 'ou', 'donc', 'or', 'ni', 'car', 'que', 'qui', 'quoi', 'dont',
  'ce', 'cet', 'cette', 'ces', 'son', 'sa', 'ses', 'leur', 'leurs', 'nous', 'vous',
  'ils', 'elles', 'plus', 'moins', 'très', 'tout', 'tous', 'toute', 'toutes',
  'après', 'avant', 'depuis', 'selon', 'face', 'alors', 'encore', 'déjà', 'aussi',
  'comme', 'être', 'avoir', 'fait', 'faites', 'sont', 'ont', 'été', 'sera', 'est',
  'pas', 'ne', 'se', 'si', 'où', 'd', 'l', 'c', 's', 'n', 'm', 't', 'j', 'qu',
  'alerte', 'flash', 'info', 'urgente', 'urgent', 'breaking',
]);

function extractContextCasingMap(contextText: string): Map<string, string> {
  const map = new Map<string, string>();
  if (!contextText) return map;

  // Acronymes tout en majuscules (2 à 6 lettres) présents dans le corps uniquement
  // (et jamais utilisés en minuscules dans ce même texte, pour éviter les mots d'emphase).
  const acronymMatches = contextText.matchAll(/\b([A-Z]{2,6})\b/g);
  for (const m of acronymMatches) {
    const word = m[1];
    if (!word) continue;
    const key = word.toLocaleLowerCase('fr-FR');
    if (IGNORE_CONTEXT_WORDS.has(key)) continue;
    if (KEEP_ACRONYMS.has(word)) {
      map.set(key, word);
      continue;
    }
    const lowerUsed = new RegExp(`(?<![\\p{L}])${key}(?![\\p{L}])`, 'u').test(
      contextText
    );
    if (!lowerUsed && !map.has(key)) map.set(key, word);
  }

  // Noms propres capitalisés en milieu de phrase uniquement
  const midSentencePattern =
    /(?<=[\p{Ll}0-9](?:[\s,'’\-;:]))([\p{Lu}][\p{L}]{1,})/gu;
  const properMatches = contextText.matchAll(midSentencePattern);
  for (const m of properMatches) {
    const word = m[1];
    if (!word) continue;
    const key = word.toLocaleLowerCase('fr-FR');
    if (IGNORE_CONTEXT_WORDS.has(key)) continue;
    // Ignore les mots entièrement en majuscules (titres répétés / emphase)
    if (word === word.toLocaleUpperCase('fr-FR')) continue;
    if (!map.has(key)) map.set(key, word);
  }

  return map;
}

function isMostlyUpper(text: string): boolean {
  const letters = text.match(/\p{L}/gu);
  if (!letters || letters.length < 8) return false;
  const uppers = text.match(/\p{Lu}/gu);
  return (uppers?.length ?? 0) / letters.length >= 0.65;
}

function hasShoutingWords(text: string): boolean {
  const tokens = text.match(/[\p{L}]{2,}/gu) ?? [];
  let count = 0;
  for (const tok of tokens) {
    if (tok.length < 3) continue;
    const up = tok.toLocaleUpperCase('fr-FR');
    if (tok === up && !KEEP_ACRONYMS.has(up)) {
      count++;
      if (count >= 1) return true;
    }
  }
  return false;
}

function toSentenceCaseLine(
  line: string,
  contextMap?: Map<string, string>,
  softenEmphasisWords = false
): string {
  const trimmed = line.trim();
  const needsSoften =
    isMostlyUpper(trimmed) || (softenEmphasisWords && hasShoutingWords(trimmed));
  if (!trimmed || !needsSoften) return line;

  // Préserve les mots mixtes déjà correctement capitalisés dans le titre lui-même (ex: DataPolice, WellNess, États-Unis)
  const localMixedMap = new Map<string, string>();
  const mixedTokens = trimmed.match(/[\p{L}]{2,}/gu) ?? [];
  for (const tok of mixedTokens) {
    const isAllUpper = tok === tok.toLocaleUpperCase('fr-FR');
    const isAllLower = tok === tok.toLocaleLowerCase('fr-FR');
    if (!isAllUpper && !isAllLower) {
      // Garde les CamelCase (DataPolice) et noms capitalisés non-initiaux
      const hasInnerUpper = /\p{Lu}/u.test(tok.slice(1));
      if (hasInnerUpper || !IGNORE_CONTEXT_WORDS.has(tok.toLocaleLowerCase('fr-FR'))) {
        const key = tok.toLocaleLowerCase('fr-FR');
        if (!localMixedMap.has(key)) localMixedMap.set(key, tok);
      }
    }
  }

  let cased = trimmed.toLocaleLowerCase('fr-FR');

  // Restaure les mots unitaires (avec gestion des apostrophes : l'angola -> l'Angola)
  cased = cased.replace(/(^|[\s«"'’(—–\-:,;.!?/])([\p{L}0-9]+)(?=$|[\s»"'’)—–\-:,;.!?/])/gu, (
    _full,
    prefix: string,
    word: string
  ) => {
    const lower = word.toLocaleLowerCase('fr-FR');
    const up = word.toUpperCase();
    if (KEEP_ACRONYMS.has(up)) return prefix + up;
    if (PROPER_NOUNS[lower]) return prefix + PROPER_NOUNS[lower];
    const fromContext = contextMap?.get(lower);
    if (fromContext) return prefix + fromContext;
    const fromLocal = localMixedMap.get(lower);
    if (fromLocal && !IGNORE_CONTEXT_WORDS.has(lower)) {
      if (/\p{Lu}/u.test(fromLocal.slice(1))) return prefix + fromLocal;
    }
    return prefix + word;
  });

  // Restaure les expressions multi-mots connues (Unicode-safe, priorité finale)
  for (const [pattern, replacement] of MULTI_WORD_PROPER_NOUNS) {
    cased = cased.replace(pattern, replacement);
  }

  // Capitalise la toute première lettre et juste après une fin de phrase ou ": "
  cased = cased.replace(/(^|(?:[.!?]|:)\s+)(\p{L})/gu, (_m, prefix: string, ch: string) => {
    return prefix + ch.toLocaleUpperCase('fr-FR');
  });

  // Assure la majuscule sur la toute première lettre du titre
  cased = cased.replace(/^(\p{L})/u, (ch) => ch.toLocaleUpperCase('fr-FR'));

  return cased;
}

function softenAllCaps(
  text: string,
  contextText = '',
  softenEmphasisWords = false
): string {
  const contextMap = extractContextCasingMap(contextText);
  return text
    .split('\n')
    .map((line) => toSentenceCaseLine(line, contextMap, softenEmphasisWords))
    .join('\n');
}

function normalizeForComparison(text: string): string {
  return text
    .toLocaleLowerCase('fr-FR')
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[^\p{L}\p{N}\s]+/gu, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

function matchesLeadingTitle(candidate: string, titleNorm: string): boolean {
  const candNorm = normalizeForComparison(candidate);
  if (!candNorm || !titleNorm) return false;
  if (candNorm === titleNorm) return true;
  if (
    candNorm.length > 12 &&
    Math.abs(candNorm.length - titleNorm.length) <= 15 &&
    (titleNorm.startsWith(candNorm) || candNorm.startsWith(titleNorm))
  ) {
    return true;
  }
  return false;
}

function deduplicateLeadingTitle(title: string, summary: string): string {
  if (!summary || !title) return summary;
  const titleNorm = normalizeForComparison(title);
  if (!titleNorm) return summary;

  const paragraphs = summary
    .split(/\n{2,}/)
    .map((p) => p.trim())
    .filter(Boolean);

  if (paragraphs.length === 0) return '';

  const firstPara = paragraphs[0];
  if (matchesLeadingTitle(firstPara, titleNorm)) {
    return paragraphs.slice(1).join('\n\n').trim();
  }

  if (firstPara.includes('\n')) {
    const lines = firstPara.split('\n');
    if (matchesLeadingTitle(lines[0], titleNorm)) {
      const restFirst = lines.slice(1).join('\n').trim();
      const nextParas = restFirst ? [restFirst, ...paragraphs.slice(1)] : paragraphs.slice(1);
      return nextParas.join('\n\n').trim();
    }
  }

  return paragraphs.join('\n\n').trim();
}

function cleanWireTitle(raw: string, contextText = ''): string {
  return softenAllCaps(
    stripEditorialEmojis(stripHtml(raw))
      .replace(/^[\s|:\-–—]+/, '')
      .replace(/\s+/g, ' ')
      .trim(),
    contextText,
    true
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
  const stripped = stripEditorialEmojis(withoutTags)
    // Retire les préfixes réseaux sociaux redondants avec le label éditorial du site
    .replace(/^(?:ALERTE\s+(?:INFO|G[ÉE]N[ÉE]RALE)\s*!?\s*[:|\-–—]?\s*)+/i, '')
    .replace(/^(?:FLASH(?:\s+INFO)?\s*[|:\-–—]\s*)+/i, '')
    .replace(/^(?:INFO\s*[:|\-–—]\s*)+/i, '')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
  return softenAllCaps(stripped, stripped);
}

function normalizeLiveItem(raw: unknown, index: number): LiveFeedItem | null {
  if (!raw || typeof raw !== 'object') return null;
  const row = raw as Record<string, unknown>;

  const rawSummary =
    row.summary ?? row.body ?? row.excerpt ?? row.content ?? row.description ?? '';
  const summaryText = typeof rawSummary === 'string' ? rawSummary : '';
  const cleanedBody = cleanWireBody(summaryText);

  const rawTitle =
    row.title ?? row.headline ?? row.subject ?? row.label ?? '';
  const plainRawTitle = stripEditorialEmojis(
    stripHtml(typeof rawTitle === 'string' ? rawTitle : '')
  )
    .replace(/^[\s|:\-–—]+/, '')
    .replace(/\s+/g, ' ')
    .trim();
  if (!plainRawTitle) return null;

  // Déduplique le titre en tête du corps AVANT d'extraire la casse des noms propres
  // afin qu'un titre ALERTE répété ne réintroduise pas ses mots en MAJUSCULES.
  const summary = deduplicateLeadingTitle(plainRawTitle, cleanedBody);
  const title = cleanWireTitle(plainRawTitle, summary);
  if (!title) return null;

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
      ? cleanWireTitle(row.parentTitle, cleanedBody)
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
  offset?: number;
  q?: string;
  dossier?: string;
}

export async function getLiveFeedPage(
  limit = 20,
  opts: LiveFeedOptions = {}
): Promise<LiveFeedPageResult> {
  const safeLimit = Math.max(1, Math.min(60, Math.floor(limit)));
  const safeOffset =
    typeof opts.offset === 'number' && Number.isFinite(opts.offset) && opts.offset > 0
      ? Math.floor(opts.offset)
      : 0;
  const baseUrl = resolveDaemonBaseUrl();
  const params = new URLSearchParams({
    limit: String(safeLimit),
    offset: String(safeOffset),
  });
  if (opts.sort === 'important') {
    params.set('sort', 'important');
    if (opts.days) params.set('days', String(opts.days));
  }
  if (opts.type === 'alerte' || opts.type === 'flash' || opts.type === 'analyse') {
    params.set('type', opts.type);
  }
  const cleanQuery = typeof opts.q === 'string' ? opts.q.trim().slice(0, 120) : '';
  if (cleanQuery) {
    params.set('q', cleanQuery);
  }
  const activeDossier = getWireDossierBySlug(opts.dossier);
  if (activeDossier) {
    params.set('any', activeDossier.terms.join(','));
  }
  const endpoint = `${baseUrl}/api/site/live-feed?${params.toString()}`;

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);

  try {
    const res = await fetch(endpoint, {
      signal: controller.signal,
      headers: { Accept: 'application/json' },
    });
    if (!res.ok) {
      return {
        items: [],
        count: 0,
        total: 0,
        offset: safeOffset,
        limit: safeLimit,
        hasMore: false,
      };
    }

    const payload: unknown = await res.json();
    let list: unknown[] = [];
    let total: number | undefined;
    let hasMore: boolean | undefined;

    if (Array.isArray(payload)) {
      list = payload;
    } else if (payload && typeof payload === 'object') {
      const obj = payload as Record<string, unknown>;
      if (Array.isArray(obj.items)) list = obj.items;
      else if (Array.isArray(obj.signals)) list = obj.signals;
      else if (Array.isArray(obj.docs)) list = obj.docs;
      else if (Array.isArray(obj.data)) list = obj.data;

      if (typeof obj.total === 'number' && Number.isFinite(obj.total)) {
        total = Math.max(0, Math.floor(obj.total));
      }
      if (typeof obj.hasMore === 'boolean') {
        hasMore = obj.hasMore;
      }
    }

    const items = list
      .map((entry, idx) => normalizeLiveItem(entry, idx))
      .filter((entry): entry is LiveFeedItem => entry !== null)
      .slice(0, safeLimit);

    const resolvedTotal = total ?? safeOffset + items.length;
    const resolvedHasMore = hasMore ?? safeOffset + items.length < resolvedTotal;

    return {
      items,
      count: items.length,
      total: resolvedTotal,
      offset: safeOffset,
      limit: safeLimit,
      hasMore: resolvedHasMore,
    };
  } catch {
    return {
      items: [],
      count: 0,
      total: 0,
      offset: safeOffset,
      limit: safeLimit,
      hasMore: false,
    };
  } finally {
    clearTimeout(timeout);
  }
}

export async function getLiveFeed(
  limit = 6,
  opts: LiveFeedOptions = {}
): Promise<LiveFeedItem[]> {
  const page = await getLiveFeedPage(limit, opts);
  return page.items;
}

export async function getLiveFeedItemById(id: string): Promise<LiveFeedItem | null> {
  const cleanId = String(id || '').trim();
  if (!/^\d{1,12}$/.test(cleanId)) {
    return null;
  }
  const baseUrl = resolveDaemonBaseUrl();
  const endpoint = `${baseUrl}/api/site/live-feed/${encodeURIComponent(cleanId)}`;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);

  try {
    const res = await fetch(endpoint, {
      signal: controller.signal,
      headers: { Accept: 'application/json' },
    });
    if (!res.ok) {
      return null;
    }
    const payload: unknown = await res.json();
    const rawItem =
      payload && typeof payload === 'object' && 'item' in payload
        ? (payload as Record<string, unknown>).item
        : payload;
    return normalizeLiveItem(rawItem, 0);
  } catch {
    return null;
  } finally {
    clearTimeout(timeout);
  }
}
