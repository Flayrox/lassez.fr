import type { Metadata } from 'next';
import { Suspense } from 'react';
import Script from 'next/script';
import './globals.css';
import { Inter, Playfair_Display } from 'next/font/google';
import { getNavItems } from '@/lib/provider';
import ThemeInitializer from '@/components/ThemeInitializer';
import { getSettings } from '@/lib/get-settings';
import { SettingsProvider } from '@/components/SettingsProvider';
import { UIProvider } from '@/components/UIProvider';

// Duo fonts : Playfair (brand serif L'Assez) + Inter (générique sans)
// Les autres (mono/headline) tombent en fallback système pour alléger ~120kb
const inter = Inter({ subsets: ['latin'], variable: '--font-inter', display: 'swap' });
const playfair = Playfair_Display({ subsets: ['latin'], variable: '--font-playfair', display: 'swap' });

const matomoBootstrapScript = (url: string, id: string) => `
  var _paq = window._paq = window._paq || [];
  _paq.push(['trackPageView']);
  _paq.push(['enableLinkTracking']);
  (function () {
    var u = "${url.endsWith('/') ? url : url + '/'}";
    _paq.push(['setTrackerUrl', u + 'matomo.php']);
    _paq.push(['setSiteId', '${id}']);
    var d = document, g = d.createElement('script'), s = d.getElementsByTagName('script')[0];
    g.async = true; g.src = u + 'matomo.js'; s.parentNode.insertBefore(g, s);
  })();
`;

const organizationJsonLd = {
    '@context': 'https://schema.org',
    '@type': 'Organization',
    name: "L'Assez",
    url: 'https://lassez.fr',
    logo: 'https://lassez.fr/android-chrome-512x512.png',
    sameAs: [
        'https://twitter.com/lasse_media',
        'https://www.linkedin.com/company/lassez/',
    ],
    description: "Média indépendant : enquêtes, récits documentés et décryptages. 0 % milliardaire, 0 % publicité, 100 % lecteurs.",
};

const websiteJsonLd = {
    '@context': 'https://schema.org',
    '@type': 'WebSite',
    name: "L'Assez",
    url: 'https://lassez.fr',
    potentialAction: {
        '@type': 'SearchAction',
        target: 'https://lassez.fr/search?q={search_term_string}',
        'query-input': 'required name=search_term_string',
    },
};



export const metadata: Metadata = {
    metadataBase: new URL('https://lassez.fr'),
    title: {
        default: "L'Assez | Média indépendant : Enquêtes, Récit, Réel",
        template: "%s | L'Assez",
    },
    description: "Journalisme d'enquête, récits documentés et décryptages indépendants. 0 % milliardaire, 0 % publicité, 100 % lecteurs.",
    keywords: [
        "L'Assez",
        "l'Assez media",
        "journalisme d'enquête",
        "média indépendant",
        "enquêtes",
        "actualité politique",
        "analyse sociale",
    ],
    icons: {
        icon: [{ url: '/favicon-mascot.svg', type: 'image/svg+xml' }],
        apple: '/android-chrome-512x512.png',
    },
    manifest: '/manifest.webmanifest',
    alternates: {
        canonical: 'https://lassez.fr',
    },
    robots: {
        index: true,
        follow: true,
        googleBot: {
            index: true,
            follow: true,
            'max-image-preview': 'large',
            'max-snippet': -1,
            'max-video-preview': -1,
        },
    },
    openGraph: {
        siteName: "L'Assez",
        locale: 'fr_FR',
        type: 'website',
        url: 'https://lassez.fr',
    },
    twitter: {
        card: 'summary_large_image',
        site: '@lasse_media',
    },
};

import { NavProvider } from '@/components/NavProvider';
import CommunicationLayer from '@/components/CommunicationLayer';
import { HeaderWrapper, FooterWrapper } from '@/components/LayoutWrappers';
import { HoverCoverProvider } from '@/components/lassez-final/HoverCoverPreview';
import { getContentClient } from '@/lib/provider';
import { getArticleUrl } from '@/lib/getArticleUrl';
import type { Category, Post } from '@/lib/types';

export default async function RootLayout({
    children,
}: {
    children: React.ReactNode;
}) {
    const navItems = await getNavItems();
    const settings = await getSettings();

    let categories: Category[] = [];
    let latestActus: { title: string; href: string }[] = [];
    try {
        const content = await getContentClient();
        const [catsRes, postsRes] = await Promise.all([
            content.find({ collection: 'categories', limit: 20 }),
            content.find({
                collection: 'posts',
                where: { _status: { equals: 'published' } },
                limit: 4,
                sort: '-publishedAt',
            }),
        ]);
        categories = (catsRes.docs || []) as Category[];
        latestActus = ((postsRes.docs || []) as Post[]).map((post) => ({
            title: post.title,
            href: getArticleUrl(post),
        }));
    } catch {
        categories = [];
        latestActus = [];
    }

    const socialSameAs = [
        settings.socialLinks?.twitter,
        settings.socialLinks?.bluesky,
        settings.socialLinks?.mastodon,
        settings.socialLinks?.instagram,
        settings.socialLinks?.tiktok,
        settings.socialLinks?.telegram,
        settings.socialLinks?.linkedin,
    ].filter(Boolean) as string[];

    const orgLd = {
        ...organizationJsonLd,
        sameAs: socialSameAs.length > 0 ? socialSameAs : organizationJsonLd.sameAs,
    };

    const bodyClassName = 'public-plane bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased overflow-x-clip';

    return (
        <html lang="fr" className={`${inter.variable} ${playfair.variable}`}>
            <head>
                <meta name="fediverse:creator" content="@lassezmedia@mastodon.social" />
                <script
                    id="structured-data-org"
                    type="application/ld+json"
                    dangerouslySetInnerHTML={{ __html: JSON.stringify(orgLd) }}
                />
                <script
                    id="structured-data-website"
                    type="application/ld+json"
                    dangerouslySetInnerHTML={{ __html: JSON.stringify(websiteJsonLd) }}
                />
            </head>
            <body className={bodyClassName}>
                <Script 
                    id="matomo-script" 
                    strategy="afterInteractive" 
                    dangerouslySetInnerHTML={{ 
                        __html: matomoBootstrapScript(
                            settings.matomoSettings?.matomoUrl || 'https://stats.lassez.fr/', 
                            settings.matomoSettings?.matomoId || '1'
                        ) 
                    }} 
                />

                <ThemeInitializer />


                <>
                    <SettingsProvider settings={settings}>
                        <CommunicationLayer />
                        <NavProvider initialNavItems={navItems as any}>
                            <UIProvider>
                                <HoverCoverProvider>
                                    <div id="root" className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D]">
                                        <Suspense fallback={null}>
                                            <HeaderWrapper categories={categories} latestActus={latestActus} />
                                        </Suspense>
                                        {children}
                                        <Suspense fallback={null}>
                                            <FooterWrapper categories={categories} />
                                        </Suspense>
                                    </div>
                                </HoverCoverProvider>
                            </UIProvider>
                        </NavProvider>
                    </SettingsProvider>
                </>

            </body>
        </html>
    );
}
