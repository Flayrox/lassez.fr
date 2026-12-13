'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowLeft, IconFlask } from '@tabler/icons-react';
import { LassezWordmark } from '../components/LassezLogo';
import {
  LassezHeaderSpecimen,
  DirectionalButtonsStage,
  DirectionalFilterBar,
  KineticPagination,
  FeaturedArticleCard,
  StandardArticleCardsGrid,
  LiveFeedRail,
  ArticleReaderShowcase,
  PodcastPlayerCard,
  ComprendreCard,
  MorningBriefCard,
  SupportMeterCard,
  EditorialMotifsStrip,
} from '@/components/lassez-ui';

const NAV_JUMPS = [
  { href: '#header', label: 'En-tête' },
  { href: '#optique', label: 'Optique' },
  { href: '#cartes', label: 'Cartes & Direct' },
  { href: '#lecture', label: 'Lecture' },
  { href: '#formats', label: 'Podcasts & Comprendre' },
  { href: '#engagement', label: 'Soutien' },
];

export default function AtelierPage() {
  const [toast, setToast] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2200);
  };

  return (
    <div className="min-h-screen bg-[#F8F7F3] text-[#0A0A0C] font-body">
      {/* Crisp Architectural Sticky Bar (1px hairline) */}
      <header className="sticky top-0 z-40 bg-[#FAFAF8]/95 backdrop-blur-md border-b border-black/20">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 h-[72px] flex items-center justify-between gap-4">
          <div className="flex items-center gap-4 shrink-0">
            <Link href="/da-preview" aria-label="Retour à L'Assez">
              <LassezWordmark height={26} />
            </Link>
            <span className="hidden xl:inline-flex items-center gap-2 pl-4 border-l border-black/15 text-xs font-bold uppercase tracking-[0.06em] text-[#0A0A0C]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>Système UI</span>
            </span>
          </div>

          <nav
            aria-label="Modules du Design System"
            className="hidden lg:flex items-center gap-1 text-xs font-semibold"
          >
            {NAV_JUMPS.map((item) => (
              <a
                key={item.href}
                href={item.href}
                className="px-3 py-1.5 rounded-[7px] text-[#404046] hover:text-[#0A0A0C] hover:bg-black/[0.05] transition-colors whitespace-nowrap"
              >
                {item.label}
              </a>
            ))}
          </nav>

          <div className="flex items-center gap-2 shrink-0">
            <Link
              href="/da-preview/sans-cadre"
              className="hidden sm:inline-flex items-center gap-1.5 h-9 px-3.5 rounded-[8px] bg-[#E0241A] text-white hover:bg-[#0A0A0C] text-xs font-semibold transition-colors"
            >
              <span>Une Sans Cadre →</span>
            </Link>
            <Link
              href="/da-preview/lab"
              className="hidden sm:inline-flex items-center gap-1.5 h-9 px-3.5 rounded-[8px] bg-white border border-black/15 hover:border-[#0A0A0C] text-xs font-semibold text-[#0A0A0C] transition-colors"
            >
              <IconFlask size={14} className="text-[#404046]" />
              <span>Labo Logos</span>
            </Link>
            <Link
              href="/da-preview"
              className="inline-flex items-center gap-1.5 h-9 px-4 rounded-[8px] bg-[#0A0A0C] text-white hover:bg-[#E0241A] text-xs font-semibold transition-colors"
            >
              <IconArrowLeft size={14} />
              <span>À la Une</span>
            </Link>
          </div>
        </div>
      </header>

      {/* Sharp High-Contrast Hero Statement */}
      <section className="bg-[#F8F7F3] border-b border-black/15">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 py-14 sm:py-20">
          <div className="max-w-3xl space-y-5">
            <div className="inline-flex items-center gap-2.5 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
              <span className="w-2 h-4 bg-[#E0241A] -skew-x-[18deg]" />
              <span>Architecture d&apos;interface · Actualité, culture, société &amp; audio</span>
            </div>
            <h1 className="font-display font-black text-4xl sm:text-6xl lg:text-[4.3rem] leading-[0.94] tracking-[-0.04em] text-[#0A0A0C]">
              L’Assez — Design System &amp; Composants du Quotidien.
            </h1>
            <p className="text-base sm:text-xl text-[#404046] leading-relaxed max-w-2xl">
              Une suite de composants tendus, contrastés et singuliers : assez nets pour porter la tension d’un média d’actualité, assez fluides pour lire et écouter sans jamais lasser.
            </p>
          </div>
        </div>
      </section>

      {/* 01 · DUAL-TONE LIVING HEADER & ⌘K QUICK SEARCH */}
      <section id="header" className="bg-white py-16 sm:py-20 border-b border-black/15">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 space-y-8">
          <div className="space-y-2 max-w-2xl">
            <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>01 · En-tête bicolore &amp; Recherche ⌘K</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] text-[#0A0A0C]">
              Navigation optique fluide et recherche instantanée.
            </h2>
            <p className="text-sm sm:text-base text-[#404046]">
              Comparez la barre complète en deux tons et la capsule obsidienne compacte au scroll, puis testez la recherche express avec ⌘K.
            </p>
          </div>

          <LassezHeaderSpecimen onNotify={notify} />
        </div>
      </section>

      {/* 02 · DIRECTIONAL-BLUR BUTTONS & OPTICAL CONTROLS */}
      <section id="optique" className="bg-[#F8F7F3] py-16 sm:py-20 border-b border-black/15">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 space-y-10">
          <div className="space-y-2 max-w-2xl">
            <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>02 · Boutons optiques, filtres &amp; pagination</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] text-[#0A0A0C]">
              Le flou directionnel appliqué aux contrôles quotidiens.
            </h2>
          </div>

          <div className="rounded-[14px] bg-white border border-black/15 p-6 sm:p-8 space-y-6 shadow-[0_8px_24px_-16px_rgba(0,0,0,0.12)]">
            <div className="space-y-2.5">
              <div className="text-xs font-bold uppercase tracking-[0.05em] text-[#404046]">
                Filtres de rubriques à sillage directionnel 1D
              </div>
              <DirectionalFilterBar
                dark={false}
                onSelect={(cat) => notify(`Filtre rubrique : ${cat}`)}
              />
            </div>

            <div className="rounded-[10px] bg-[#0A0A0C] p-5 space-y-2.5">
              <div className="text-xs font-semibold text-white/60">
                Déclinaison sur obsidienne
              </div>
              <DirectionalFilterBar
                dark={true}
                onSelect={(cat) => notify(`Filtre rubrique : ${cat}`)}
              />
            </div>

            <div className="pt-3 border-t border-black/10 flex flex-wrap items-center justify-between gap-4">
              <span className="text-sm font-medium text-[#404046]">
                Pagination éditoriale à glissement optique :
              </span>
              <KineticPagination onNotify={notify} />
            </div>
          </div>

          <DirectionalButtonsStage onNotify={notify} />
        </div>
      </section>

      {/* 03 · HIGH-CONTRAST ARTICLE CARDS & INVERTING LIVE FEED */}
      <section id="cartes" className="bg-white py-16 sm:py-24 border-b border-black/15">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 space-y-10">
          <div className="space-y-2 max-w-2xl">
            <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>03 · Cartes contrastées &amp; Fil En Direct</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] text-[#0A0A0C]">
              Plein cadre, carte manifeste obsidienne et brèves inversées.
            </h2>
            <p className="text-sm sm:text-base text-[#404046]">
              Une mise en scène rythmée mêlant photographie plein bord, bloc chronique noir pur sans image et fil En Direct à inversion active.
            </p>
          </div>

          <FeaturedArticleCard onNotify={notify} />
          <StandardArticleCardsGrid onNotify={notify} />
          <LiveFeedRail onNotify={notify} />
        </div>
      </section>

      {/* 04 · MACHINED ARTICLE TOOLBAR & LIVE EXCERPT (Obsidian Contrast Band) */}
      <section id="lecture" className="bg-[#0A0A0C] text-white py-16 sm:py-24">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 space-y-8">
          <div className="space-y-2 max-w-2xl">
            <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>04 · Barre de lecture usinée &amp; confort</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em]">
              Lire, ajuster, sauvegarder et partager un extrait.
            </h2>
          </div>

          <ArticleReaderShowcase onNotify={notify} />
        </div>
      </section>

      {/* 05 · HARDWARE PODCAST DECK & TWO-TONE KLEIN COBALT COMPRENDRE */}
      <section id="formats" className="bg-[#F8F7F3] py-16 sm:py-24 border-b border-black/15">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 space-y-10">
          <div className="space-y-2 max-w-2xl">
            <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>05 · Lecteur audio &amp; Pédagogie Klein</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] text-[#0A0A0C]">
              Onde sonore de précision et décryptage bicolore.
            </h2>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 items-stretch">
            <PodcastPlayerCard onNotify={notify} />
            <ComprendreCard />
          </div>
        </div>
      </section>

      {/* 06 · SPLIT NEWSLETTER, SIGNATURE VERMILION SUPPORT & INVERTING MOTIFS */}
      <section id="engagement" className="bg-white py-16 sm:py-24">
        <div className="max-w-[1360px] mx-auto px-4 sm:px-6 lg:px-10 space-y-10">
          <div className="space-y-2 max-w-2xl">
            <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>06 · Réveil matinal, soutien vermillon &amp; repères</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] text-[#0A0A0C]">
              Fidéliser et financer le média avec caractère.
            </h2>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 items-stretch">
            <MorningBriefCard onNotify={notify} />
            <SupportMeterCard onNotify={notify} />
          </div>

          <EditorialMotifsStrip />
        </div>
      </section>

      {/* Crisp Floating Feedback Pill */}
      {toast && (
        <div className="fixed bottom-5 right-5 z-50 rounded-[10px] bg-[#0A0A0C] text-white px-4 py-2.5 text-xs font-semibold border border-[#E0241A] shadow-2xl">
          {toast}
        </div>
      )}
    </div>
  );
}
