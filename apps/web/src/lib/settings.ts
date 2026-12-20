import { getEnv } from './env';
import type {
  ElectionsConfig,
  HeaderNavItem,
  SiteSettings,
  SocialLink,
  SupportConfig,
} from './types';

export const DEFAULT_SOCIALS: SocialLink[] = [
  {
    id: 'qoefi',
    label: 'qoe.fi',
    handle: 'assez.qoe.fi',
    url: 'https://assez.qoe.fi',
    enabled: true,
    description: 'Nos enquêtes complètes, notes de lecture et la dépêche par e-mail.',
  },
  {
    id: 'instagram',
    label: 'Instagram',
    handle: '',
    url: '',
    enabled: true,
    description: 'Nos décryptages en carrousels visuels et coulisses de la rédaction.',
  },
  {
    id: 'bluesky',
    label: 'Bluesky',
    handle: '',
    url: '',
    enabled: true,
    description: 'Nos fils d’actu, alertes et sources directes au fil de la journée.',
  },
  {
    id: 'x',
    label: 'X',
    handle: '',
    url: '',
    enabled: true,
    description: 'Suivre nos publications et réactions en temps réel.',
  },
];

export const DEFAULT_SUPPORT_CONFIG: SupportConfig = {
  mode: 'communaute',
  eyebrow: 'Rejoindre L’Assez',
  headline: 'Un journal indépendant, ça se porte ensemble.',
  intro:
    'Les abonnements ouvrent bientôt. En attendant, vous pouvez nous suivre sur les réseaux, vous inscrire à la newsletter ou partager nos articles.',
  showHomeSupportCard: true,
  showSocials: true,
  showNewsletter: true,
  showShareBlock: true,
  showBudget: false,
  showFaq: true,
};

export const DEFAULT_ELECTIONS_CONFIG: ElectionsConfig = {
  enabled: true,
  title: 'Élections & Municipales',
  subtitle: 'Suivi des campagnes, résultats locaux et décryptages électoraux.',
  keywords: [
    'municipales',
    'élection',
    'élections',
    'scrutin',
    'maire',
    'mairie',
    'législatives',
    'présidentielle',
  ],
  pinnedSlugs: [],
  featuredLinks: [],
};

function isSafeHttpUrl(raw: string): boolean {
  const clean = raw.trim().toLowerCase();
  return clean.startsWith('https://') || clean.startsWith('http://');
}

function isSafeNavHref(raw: string): boolean {
  const clean = raw.trim();
  if (!clean) return false;
  if (clean.startsWith('/') && !clean.startsWith('//')) return true;
  return isSafeHttpUrl(clean);
}

export interface LegalConfig {
  siteName: string;
  domain: string;
  legalForm: string;
  registrationNumber: string;
  publicationDirector: string;
  editorialEmail: string;
  hostName: string;
  hostAddress: string;
  hostPhone: string;
  rgpdEmail: string;
  extraNotice: string;
}

export type ResolvedSiteSettings = SiteSettings & {
  legal: LegalConfig;
};

export const DEFAULT_LEGAL_CONFIG: LegalConfig = {
  siteName: 'L’Assez',
  domain: 'lassez.fr',
  legalForm: '',
  registrationNumber: '',
  publicationDirector: '',
  editorialEmail: 'redaction@lassez.fr',
  hostName: '',
  hostAddress: '',
  hostPhone: '',
  rgpdEmail: 'redaction@lassez.fr',
  extraNotice: '',
};

function normalizeEmail(raw: unknown, fallback: string): string {
  const clean = typeof raw === 'string' ? raw.trim() : '';
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(clean) ? clean : fallback;
}

function normalizeText(raw: unknown, fallback = ''): string {
  return typeof raw === 'string' ? raw.trim() : fallback;
}

function normalizeLegalConfig(raw: unknown): LegalConfig {
  if (!raw || typeof raw !== 'object') return DEFAULT_LEGAL_CONFIG;
  const obj = raw as Record<string, unknown>;
  const editorialEmail = normalizeEmail(
    obj.editorialEmail,
    DEFAULT_LEGAL_CONFIG.editorialEmail
  );
  return {
    siteName: normalizeText(obj.siteName) || DEFAULT_LEGAL_CONFIG.siteName,
    domain: normalizeText(obj.domain) || DEFAULT_LEGAL_CONFIG.domain,
    legalForm: normalizeText(obj.legalForm),
    registrationNumber: normalizeText(obj.registrationNumber),
    publicationDirector: normalizeText(obj.publicationDirector),
    editorialEmail,
    hostName: normalizeText(obj.hostName),
    hostAddress: normalizeText(obj.hostAddress),
    hostPhone: normalizeText(obj.hostPhone),
    rgpdEmail: normalizeEmail(obj.rgpdEmail, editorialEmail),
    extraNotice: normalizeText(obj.extraNotice),
  };
}

const DEFAULT_SETTINGS: ResolvedSiteSettings = {
  mode: 'normal',
  message:
    'Une opération de maintenance est en cours sur nos serveurs. Le site reviendra rapidement.',
  windowLabel: 'Reprise estimée prochainement',
  disabledServices: [],
  disabledCategories: [],
  featuredSlugs: [],
  featuredCategorySlug: '',
  headerNav: [],
  elections: DEFAULT_ELECTIONS_CONFIG,
  banner: null,
  socials: DEFAULT_SOCIALS,
  support: DEFAULT_SUPPORT_CONFIG,
  legal: DEFAULT_LEGAL_CONFIG,
};

let cachedSettings: { value: ResolvedSiteSettings; expiresAt: number } | null = null;

function resolveSettingsUrl(): string {
  const explicit = getEnv('LASSEZ_SETTINGS_URL', '').trim();
  if (explicit) return explicit;
  const studioUrl = getEnv('STUDIO_API_URL', '').trim().replace(/\/+$/, '');
  if (studioUrl && !studioUrl.includes('studio.lassez.fr')) {
    return `${studioUrl}/api/site/settings`;
  }
  return '';
}

export async function getSiteSettings(): Promise<ResolvedSiteSettings> {
  const envMode = getEnv('LASSEZ_MAINTENANCE_MODE', '').trim().toLowerCase();
  if (
    envMode === 'maintenance' ||
    envMode === 'incident' ||
    envMode === 'degrade'
  ) {
    return {
      ...DEFAULT_SETTINGS,
      mode: envMode,
    };
  }

  if (cachedSettings && Date.now() < cachedSettings.expiresAt) {
    return cachedSettings.value;
  }

  const settingsUrl = resolveSettingsUrl();
  if (!settingsUrl) {
    return DEFAULT_SETTINGS;
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 1200);
  try {
    const res = await fetch(settingsUrl, { signal: controller.signal });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = (await res.json()) as Partial<ResolvedSiteSettings>;
    const value: ResolvedSiteSettings = {
      mode:
        data.mode === 'maintenance' ||
        data.mode === 'incident' ||
        data.mode === 'degrade'
          ? data.mode
          : 'normal',
      message: data.message || DEFAULT_SETTINGS.message,
      windowLabel: data.windowLabel || DEFAULT_SETTINGS.windowLabel,
      disabledServices: Array.isArray(data.disabledServices)
        ? data.disabledServices.map((s) => String(s).toLowerCase())
        : [],
      disabledCategories: Array.isArray(data.disabledCategories)
        ? data.disabledCategories.map((s) => String(s).toLowerCase())
        : [],
      featuredSlugs: Array.isArray(data.featuredSlugs)
        ? data.featuredSlugs.map((s) => String(s).trim()).filter(Boolean).slice(0, 3)
        : [],
      featuredCategorySlug: data.featuredCategorySlug
        ? String(data.featuredCategorySlug).trim().toLowerCase()
        : '',
      headerNav: Array.isArray(data.headerNav)
        ? data.headerNav
            .filter((item) => item && typeof item.label === 'string' && item.label.trim() !== '')
            .map((item): HeaderNavItem => {
              const rawHref = String(item.href ?? '').trim();
              return {
                id: String(item.id || item.label).toLowerCase().trim(),
                label: String(item.label).trim(),
                href: isSafeNavHref(rawHref) ? rawHref : '/',
                enabled: item.enabled !== false,
                highlighted: Boolean(item.highlighted),
                badge: item.badge ? String(item.badge).trim() : '',
              };
            })
        : [],
      elections:
        data.elections && typeof data.elections === 'object'
          ? {
              enabled: data.elections.enabled !== false,
              title: String(data.elections.title || DEFAULT_ELECTIONS_CONFIG.title).trim(),
              subtitle: String(
                data.elections.subtitle || DEFAULT_ELECTIONS_CONFIG.subtitle
              ).trim(),
              keywords: Array.isArray(data.elections.keywords)
                ? data.elections.keywords.map((k) => String(k).trim().toLowerCase()).filter(Boolean)
                : DEFAULT_ELECTIONS_CONFIG.keywords,
              pinnedSlugs: Array.isArray(data.elections.pinnedSlugs)
                ? data.elections.pinnedSlugs.map((s) => String(s).trim().toLowerCase()).filter(Boolean)
                : [],
              featuredLinks: Array.isArray(data.elections.featuredLinks)
                ? data.elections.featuredLinks
                    .filter((l) => l && typeof l.label === 'string' && l.label.trim() !== '')
                    .map((l) => ({
                      label: String(l.label).trim(),
                      href: isSafeNavHref(String(l.href ?? '')) ? String(l.href).trim() : '/elections',
                      badge: l.badge ? String(l.badge).trim() : '',
                    }))
                : DEFAULT_ELECTIONS_CONFIG.featuredLinks,
            }
          : DEFAULT_ELECTIONS_CONFIG,
      banner: data.banner ?? null,
      socials: Array.isArray(data.socials)
        ? data.socials
            .filter((s) => s && typeof s.label === 'string' && s.label.trim() !== '')
            .map((s) => {
              const rawUrl = String(s.url ?? '').trim();
              return {
                id: String(s.id || s.label).toLowerCase().trim(),
                label: String(s.label).trim(),
                handle: String(s.handle ?? '').trim(),
                url: isSafeHttpUrl(rawUrl) ? rawUrl : '',
                enabled: Boolean(s.enabled),
                description: s.description ? String(s.description).trim() : '',
              };
            })
        : DEFAULT_SOCIALS,
      support:
        data.support && typeof data.support === 'object'
          ? {
              mode:
                data.support.mode === 'qoe_tiers' || data.support.mode === 'campagne'
                  ? data.support.mode
                  : 'communaute',
              eyebrow: String(data.support.eyebrow || DEFAULT_SUPPORT_CONFIG.eyebrow).trim(),
              headline: String(data.support.headline || DEFAULT_SUPPORT_CONFIG.headline).trim(),
              intro: String(data.support.intro || DEFAULT_SUPPORT_CONFIG.intro).trim(),
              showHomeSupportCard: data.support.showHomeSupportCard !== false,
              showSocials: data.support.showSocials !== false,
              showNewsletter: data.support.showNewsletter !== false,
              showShareBlock: data.support.showShareBlock !== false,
              showBudget: Boolean(data.support.showBudget),
              showFaq: data.support.showFaq !== false,
              campaignCtaLabel: data.support.campaignCtaLabel
                ? String(data.support.campaignCtaLabel).trim()
                : undefined,
              campaignUrl:
                data.support.campaignUrl && isSafeHttpUrl(String(data.support.campaignUrl))
                  ? String(data.support.campaignUrl).trim()
                  : undefined,
              campaignNote: data.support.campaignNote
                ? String(data.support.campaignNote).trim()
                : undefined,
            }
          : DEFAULT_SUPPORT_CONFIG,
      legal: normalizeLegalConfig(data.legal),
      updatedAt: data.updatedAt,
    };
    cachedSettings = { value, expiresAt: Date.now() + 20_000 };
    return value;
  } catch {
    return cachedSettings?.value ?? DEFAULT_SETTINGS;
  } finally {
    clearTimeout(timeout);
  }
}

export function getActiveSocials(settings?: SiteSettings | null): SocialLink[] {
  const list = settings?.socials ?? DEFAULT_SOCIALS;
  return list.filter((s) => s.enabled && s.url.trim() !== '' && isSafeHttpUrl(s.url));
}

export function isBannerActiveNow(settings: SiteSettings): boolean {
  const b = settings.banner;
  if (!b || !b.enabled || !b.text.trim()) return false;
  const now = Date.now();
  if (b.startsAt) {
    const start = new Date(b.startsAt).getTime();
    if (Number.isFinite(start) && now < start) return false;
  }
  if (b.endsAt) {
    const end = new Date(b.endsAt).getTime();
    if (Number.isFinite(end) && now > end) return false;
  }
  return true;
}
