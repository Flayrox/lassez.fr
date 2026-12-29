export interface Category {
  id: string;
  name: string;
  slug: string;
  description?: string | null;
}

export interface Media {
  id: string;
  url?: string | null;
  alt?: string | null;
  caption?: string | null;
}

export interface Author {
  id: string;
  name: string;
  slug?: string;
}

export interface Post {
  id: string;
  title: string;
  slug: string;
  excerpt?: string | null;
  content_html?: string | null;
  categories: Category[];
  author?: Author | null;
  featuredImage?: Media | null;
  publishedAt?: string | null;
  updatedAt: string;
  createdAt: string;
  isPremium?: boolean;
  visibility?: string;
  isTruncated?: boolean;
}

export interface LatestActuItem {
  title: string;
  href: string;
  category?: string;
  time?: string;
}

export interface SiteBanner {
  enabled: boolean;
  text: string;
  level: 'info' | 'alerte';
  startsAt?: string;
  endsAt?: string;
}

export interface SocialLink {
  id: string;
  label: string;
  handle: string;
  url: string;
  enabled: boolean;
  description?: string;
}

export interface SupportConfig {
  mode: 'communaute' | 'qoe_tiers' | 'campagne';
  eyebrow: string;
  headline: string;
  intro: string;
  showHomeSupportCard?: boolean;
  showSocials: boolean;
  showNewsletter: boolean;
  showShareBlock: boolean;
  showBudget: boolean;
  showFaq: boolean;
  campaignCtaLabel?: string;
  campaignUrl?: string;
  campaignNote?: string;
}

export interface HeaderNavItem {
  id: string;
  label: string;
  href: string;
  enabled: boolean;
  highlighted: boolean;
  badge?: string;
}

export interface ElectionsLink {
  label: string;
  href: string;
  badge?: string;
}

export interface ElectionsConfig {
  enabled: boolean;
  title: string;
  subtitle: string;
  keywords: string[];
  pinnedSlugs: string[];
  featuredLinks: ElectionsLink[];
}

export interface SiteSettings {
  mode: 'normal' | 'maintenance' | 'incident' | 'degrade';
  message: string;
  windowLabel: string;
  disabledServices: string[];
  disabledCategories: string[];
  featuredSlugs?: string[];
  featuredCategorySlug?: string;
  headerNav?: HeaderNavItem[];
  elections?: ElectionsConfig | null;
  banner?: SiteBanner | null;
  socials?: SocialLink[];
  support?: SupportConfig | null;
  updatedAt?: string;
}

export interface QoePublisher {
  id: string;
  name: string;
  slug: string;
  subdomain: string;
  supportUrl?: string | null;
  logoUrl?: string | null;
}

export interface QoeBillingTier {
  id: string;
  name: string;
  description?: string | null;
  monthlyPriceCents: number;
  yearlyPriceCents?: number | null;
  currency?: string;
  features?: string[];
}
