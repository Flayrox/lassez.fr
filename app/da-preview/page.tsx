'use client';

import React, { useEffect, useRef, useState } from 'react';
import gsap from 'gsap';
import { useGSAP } from '@gsap/react';
import {
  IconSearch,
  IconArrowRight,
  IconArrowUpRight,
  IconBrandX,
  IconBrandBluesky,
  IconBrandMastodon,
  IconShieldCheck,
  IconMenu2,
  IconX,
} from '@tabler/icons-react';
import { SoftButton } from '@/components/uibrik/soft-button/soft-button';
import { ShareMenu, type ShareOption } from '@/components/uibrik/share-menu/share-menu';
import { ChainCopy } from '@/components/uibrik/chain-copy/chain-copy';
import { BookmarkButton } from '@/components/uibrik/bookmark-button/bookmark-button';
import { RedactReveal } from '@/components/uibrik/redact-reveal/redact-reveal';
import { FolderFaq } from '@/components/uibrik/folder-faq/folder-faq';
import { WaitlistInput } from '@/components/uibrik/waitlist-input/waitlist-input';
import EditorialHeroCarousel from './components/EditorialHeroCarousel';
import { LassezWordmark, LassezMark } from './components/LassezLogo';
import {
  HERO_ARTICLES,
  INDEX_INVESTIGATIONS,
  BREVES_CLASSIFIED,
  REVELATIONS_FEED,
  FOLDER_DOSSIERS,
  type ArticleItem,
} from './data';

if (typeof window !== 'undefined') {
  gsap.registerPlugin(useGSAP);
}

/* ============================================================================
   LETTER ROLL LINK (Awwwards motion.md pattern)
   ============================================================================ */
function RollLink({
  href,
  label,
  active = false,
  onClick,
  className = '',
}: {
  href: string;
  label: string;
  active?: boolean;
  onClick?: () => void;
  className?: string;
}) {
  return (
    <a
      href={href}
      onClick={onClick}
      aria-current={active ? 'page' : undefined}
      className={`roll relative text-[14px] font-medium whitespace-nowrap focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#DC2620] ${
        active ? 'text-[#0B0B0D]' : 'text-[#52525B] hover:text-[#0B0B0D]'
      } ${className}`}
    >
      <span className="pb-0.5">{label}</span>
      <span aria-hidden="true" className="pb-0.5 text-[#DC2620]">
        {label}
      </span>
      {active && (
        <span
          aria-hidden="true"
          className="absolute left-0 right-0 bottom-0 h-[2px] bg-[#DC2620]"
        />
      )}
    </a>
  );
}

/* ============================================================================
   CENTRALIZED UI ACTION BAR (UIBrik ChainCopy + BookmarkButton + ShareMenu)
   ============================================================================ */
function ArticleActionBar({
  article,
  onNotify,
}: {
  article: ArticleItem;
  onNotify: (msg: string) => void;
}) {
  const shareOptions: ShareOption[] = [
    {
      label: 'Partager sur X',
      Icon: IconBrandX,
      onSelect: () => onNotify(`Partage préparé pour X : ${article.title.slice(0, 40)}...`),
    },
    {
      label: 'Partager sur Bluesky',
      Icon: IconBrandBluesky,
      onSelect: () => onNotify(`Partage préparé pour Bluesky : ${article.title.slice(0, 40)}...`),
    },
    {
      label: 'Partager sur Mastodon',
      Icon: IconBrandMastodon,
      onSelect: () => onNotify(`Partage préparé pour Mastodon : ${article.title.slice(0, 40)}...`),
    },
  ];

  return (
    <div className="flex flex-wrap items-center gap-2">
      <ChainCopy
        label="Copier le lien"
        copiedLabel="Copié"
        variant="soft"
        size="sm"
        radius={8}
        successColor="#15803d"
        onCopy={() => onNotify('Lien copié dans le presse-papier')}
      />
      <BookmarkButton
        label="Sauver"
        savedLabel="Sauvé"
        variant="outline"
        size="sm"
        radius={8}
        tint
        color="#DC2620"
        onChange={(saved) =>
          onNotify(saved ? 'Enquête sauvegardée' : 'Retirée des sauvegardes')
        }
      />
      <div className="[&_div.bg-muted]:!border [&_div.bg-muted]:!border-[#0B0B0D]/15 [&_div.bg-muted]:!text-[#0B0B0D] [&_button]:!text-[#0B0B0D] [&_button]:!text-sm [&_div]:!text-sm">
        <ShareMenu label="Diffuser" options={shareOptions} duration={0.4} />
      </div>
    </div>
  );
}

/* ============================================================================
   ARTICLE READER DRAWER (Continuous state transition without page reload)
   ============================================================================ */
function ArticleDrawer({
  article,
  onClose,
  onNotify,
}: {
  article: ArticleItem | null;
  onClose: () => void;
  onNotify: (msg: string) => void;
}) {
  if (!article) return null;

  return (
    <div
      className="fixed inset-0 z-50 flex justify-end bg-[#0B0B0D]/50 backdrop-blur-sm"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      aria-label={article.title}
    >
      <div
        className="w-full max-w-2xl h-full overflow-y-auto bg-[#FAFAF8] text-[#0B0B0D] border-l border-[#0B0B0D]/15 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="sticky top-0 z-10 bg-[#FAFAF8]/95 backdrop-blur-md border-b border-[#0B0B0D]/12 px-6 sm:px-8 py-4 flex items-center justify-between">
          <div className="flex items-center gap-2.5 text-sm font-medium text-[#52525B]">
            <LassezMark size={24} />
            <span className="text-[#0B0B0D] font-semibold">{article.category}</span>
            <span>·</span>
            <span className="tabular-nums">{article.readTime}</span>
          </div>
          <SoftButton variant="secondary" size="sm" radius={7} iconRight={null} onClick={onClose}>
            Fermer
          </SoftButton>
        </div>

        <article className="px-6 sm:px-8 py-8 space-y-6">
          <div className="text-sm text-[#52525B] tabular-nums">
            {article.author} · Publié le {article.date}
          </div>

          <h2 className="font-display font-extrabold text-3xl sm:text-4xl leading-[1.06] tracking-[-0.03em]">
            {article.title}
          </h2>

          <p className="text-base sm:text-lg leading-relaxed text-[#27272A] font-medium">
            {article.excerpt}
          </p>

          <div className="overflow-hidden rounded-[6px] border border-[#0B0B0D]/12 bg-[#0B0B0D]">
            <img
              src={article.image}
              alt={article.title}
              className="w-full h-56 sm:h-72 object-cover"
            />
          </div>

          <ArticleActionBar article={article} onNotify={onNotify} />

          <div className="space-y-4 text-base leading-[1.68] text-[#18181B] max-w-[65ch] pt-2">
            {article.body.map((p, idx) => (
              <p key={idx}>{p}</p>
            ))}
          </div>

          <blockquote className="p-5 bg-[#F0F0EC] border-l-4 border-[#DC2620] rounded-r-[6px]">
            <p className="font-display font-bold text-lg leading-snug text-[#0B0B0D]">
              « {article.quote} »
            </p>
            <footer className="mt-2 text-sm text-[#52525B]">{article.quoteSource}</footer>
          </blockquote>
        </article>
      </div>
    </div>
  );
}

/* ============================================================================
   MAIN PAGE — "LA CÉSURE ROUGE" AWWWARDS EDITION
   ============================================================================ */
export default function LassezEditorialAwwwards() {
  const rootRef = useRef<HTMLDivElement>(null);
  const previewBoxRef = useRef<HTMLDivElement>(null);
  const previewQX = useRef<((v: number) => void) | null>(null);
  const previewQY = useRef<((v: number) => void) | null>(null);

  const [activeNav, setActiveNav] = useState('Enquêtes');
  const [redactPlay, setRedactPlay] = useState(0);
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);
  const [readerArticle, setReaderArticle] = useState<ArticleItem | null>(null);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [supportAmount, setSupportAmount] = useState(10);
  const [toast, setToast] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2200);
  };

  // GSAP quickTo floating image preview controller for the Index
  useGSAP(
    () => {
      if (!previewBoxRef.current) return;
      const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      const touch = window.matchMedia('(hover: none)').matches;
      if (reduced || touch) return;

      previewQX.current = gsap.quickTo(previewBoxRef.current, 'x', {
        duration: 0.42,
        ease: 'power3.out',
      });
      previewQY.current = gsap.quickTo(previewBoxRef.current, 'y', {
        duration: 0.42,
        ease: 'power3.out',
      });
    },
    { scope: rootRef }
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setSearchOpen((v) => !v);
      } else if (e.key === 'Escape') {
        setSearchOpen(false);
        setReaderArticle(null);
        setMobileMenuOpen(false);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const handleIndexMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!previewQX.current || !previewQY.current) return;
    const rect = e.currentTarget.getBoundingClientRect();
    // Place preview cleanly inside the dedicated col-span-2 gutter (60%..77%) so it clears BOTH title and metadata
    const gutterX = Math.max(rect.width * 0.605, Math.min(rect.width - 395, rect.width * 0.615));
    const localY = Math.max(8, Math.min(rect.height - 156, e.clientY - rect.top - 72));
    previewQX.current(gutterX);
    previewQY.current(localY);
  };

  // Distinct story from Hero Slide 1 so there is zero editorial/visual duplication
  const leadArticle = INDEX_INVESTIGATIONS[3];
  const hoveredInvestigation =
    hoveredIdx !== null ? INDEX_INVESTIGATIONS[hoveredIdx] : INDEX_INVESTIGATIONS[0];

  return (
    <div
      ref={rootRef}
      className="min-h-screen bg-[#FAFAF8] text-[#0B0B0D] font-body"
    >
      {/* Accessibility Skip Link */}
      <a
        href="#main-content"
        className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-[100] focus:px-4 focus:py-2 focus:rounded-[6px] focus:bg-[#0B0B0D] focus:text-white focus:text-sm focus:font-semibold"
      >
        Aller au contenu principal
      </a>

      {/* ====================================================================
          HEADER D'AUTORITÉ PRESSE EN 2 TEMPS (RUBAN REDACT + GRAND MASTHEAD)
          ==================================================================== */}
      {/* Tier 1: High-contrast Black Edition Ribbon with UIBrik RedactReveal */}
      <div className="bg-[#0B0B0D] text-[#FAFAF8] border-b border-white/10">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-2 flex items-center justify-between gap-2.5">
          <div className="flex items-center gap-2.5 min-w-0 flex-1">
            <span className="inline-flex items-center gap-1.5 text-[12px] sm:text-[13px] font-semibold text-white shrink-0">
              <span className="w-2 h-2 rounded-full bg-[#DC2620]" />
              <span>Dépêche</span>
            </span>

            <div className="min-w-0 flex-1 [&>p]:!min-h-0 [&>p]:!max-w-none [&>p]:!justify-start [&>p]:!text-[12px] sm:[&>p]:!text-[13px] [&>p]:!text-white/90 [&>p]:!leading-tight [&_.bg-zinc-700]:!bg-[#DC2620] line-clamp-2 sm:line-clamp-none">
              <RedactReveal play={redactPlay} lines={BREVES_CLASSIFIED} />
            </div>

            <button
              type="button"
              onClick={() => setRedactPlay((p) => p + 1)}
              className="px-2.5 py-1 rounded-[4px] bg-white/15 hover:bg-[#DC2620] text-white text-[12px] sm:text-[13px] font-medium transition-colors duration-150 cursor-pointer shrink-0 focus-visible:outline-2 focus-visible:outline-white"
            >
              Suivante
            </button>
          </div>

          <div className="hidden lg:flex items-center gap-5 text-[13px] text-white/65 shrink-0 tabular-nums">
            <span>Sam. 12 déc. 2026</span>
            <a
              href="/da-preview/lab"
              className="roll text-white/90 hover:text-white"
            >
              <span>Labo Logos &amp; Boutons</span>
              <span aria-hidden="true" className="text-[#FDE047]">
                Labo Logos &amp; Boutons
              </span>
            </a>
          </div>
        </div>
      </div>

      {/* Tier 2: Grand Sticky Editorial Masthead */}
      <header className="sticky top-0 z-40 bg-[#FAFAF8]/95 backdrop-blur-md border-b-2 border-[#0B0B0D]">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 h-[76px] flex items-center justify-between gap-4">
          <div className="flex items-center gap-5">
            <a
              href="#une"
              className="flex items-center focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#DC2620]"
            >
              <span className="hidden sm:block">
                <LassezWordmark height={34} />
              </span>
              <span className="sm:hidden">
                <LassezWordmark height={25} />
              </span>
            </a>

            <span className="hidden xl:inline-block pl-5 border-l border-[#0B0B0D]/20 text-[13px] font-medium text-[#52525B]">
              Investigation indépendante
            </span>
          </div>

          <nav className="hidden md:flex items-center gap-7" aria-label="Navigation principale">
            {[
              { label: 'Enquêtes', href: '#une-enquete' },
              { label: 'Index', href: '#index' },
              { label: 'Dossiers', href: '#dossiers' },
              { label: 'Soutenir', href: '#soutenir' },
            ].map((item) => (
              <RollLink
                key={item.label}
                href={item.href}
                label={item.label}
                active={activeNav === item.label}
                onClick={() => setActiveNav(item.label)}
              />
            ))}
          </nav>

          <div className="flex items-center gap-2.5">
            <button
              type="button"
              onClick={() => setSearchOpen(true)}
              aria-label="Rechercher"
              className="inline-flex items-center gap-2 h-9 px-3 rounded-[6px] border border-[#0B0B0D]/15 bg-white hover:border-[#0B0B0D] text-[13px] font-medium text-[#0B0B0D] transition-colors duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#DC2620]"
            >
              <IconSearch size={15} stroke={2} />
              <span className="hidden sm:inline">Rechercher</span>
              <span className="hidden sm:inline-flex px-1.5 py-0.5 rounded bg-[#F0F0EC] text-[11px] font-semibold text-[#52525B]">
                ⌘K
              </span>
            </button>

            <SoftButton
              variant="accent"
              color="#DC2620"
              size="md"
              radius={6}
              onClick={() =>
                document.getElementById('soutenir')?.scrollIntoView({ behavior: 'smooth' })
              }
            >
              Soutenir
            </SoftButton>

            <button
              type="button"
              onClick={() => setMobileMenuOpen(true)}
              aria-label="Menu"
              aria-expanded={mobileMenuOpen}
              className="md:hidden w-9 h-9 rounded-[6px] border border-[#0B0B0D]/15 bg-white flex items-center justify-center cursor-pointer"
            >
              <IconMenu2 size={18} />
            </button>
          </div>
        </div>
      </header>

      <main id="main-content">
        {/* ==================================================================
            1. FULL-BLEED CINEMA — HERO CAROUSEL SUBLIMÉ
            ================================================================== */}
        <section id="une" className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 pt-6 pb-12">
          <EditorialHeroCarousel
            articles={HERO_ARTICLES}
            onSelectArticle={(article) => setReaderArticle(article)}
            onOpenComprendre={() =>
              document.getElementById('dossiers')?.scrollIntoView({ behavior: 'smooth' })
            }
          />
        </section>

        {/* ==================================================================
            2. ASYMMETRIC 7/5 PAIR — ENQUÊTE À LA UNE + FIL DES RÉVÉLATIONS
            ================================================================== */}
        <section
          id="une-enquete"
          className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-10 border-t border-[#0B0B0D]/15"
        >
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
            {/* Left 7 cols: Lead Investigation */}
            <article className="lg:col-span-7 space-y-5">
              <div className="flex items-center justify-between">
                <h1 className="font-display font-extrabold text-2xl sm:text-3xl tracking-[-0.025em]">
                  Enquête de la semaine
                </h1>
                <span className="text-sm text-[#52525B] tabular-nums">
                  {leadArticle.sourcesCount} pièces vérifiées
                </span>
              </div>

              <div
                onClick={() => setReaderArticle(leadArticle)}
                className="group cursor-pointer space-y-4"
              >
                <div className="aspect-[16/9] overflow-hidden rounded-[6px] bg-[#0B0B0D]">
                  <img
                    src={leadArticle.image}
                    alt={leadArticle.title}
                    className="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-500"
                  />
                </div>

                <div className="flex items-center gap-2 text-sm text-[#52525B] tabular-nums">
                  <span className="font-semibold text-[#DC2620]">{leadArticle.category}</span>
                  <span>·</span>
                  <span>{leadArticle.date}</span>
                  <span>·</span>
                  <span>{leadArticle.readTime}</span>
                </div>

                <h2 className="font-display font-extrabold text-2xl sm:text-4xl leading-[1.08] tracking-[-0.03em] group-hover:text-[#DC2620] transition-colors duration-200">
                  {leadArticle.title}
                </h2>

                <p className="text-base sm:text-[17px] leading-[1.6] text-[#52525B] max-w-[62ch]">
                  {leadArticle.excerpt}
                </p>
              </div>

              <div className="pt-2 flex flex-wrap items-center justify-between gap-4 border-t border-[#0B0B0D]/12">
                <ArticleActionBar article={leadArticle} onNotify={notify} />
                <button
                  type="button"
                  onClick={() => setReaderArticle(leadArticle)}
                  className="link-rise text-sm font-semibold text-[#0B0B0D] pb-0.5 cursor-pointer"
                >
                  Lire le dossier complet
                </button>
              </div>
            </article>

            {/* Right 5 cols: Fil des révélations + Secure Drop */}
            <aside className="lg:col-span-5 lg:border-l lg:border-[#0B0B0D]/15 lg:pl-9 space-y-8">
              <div>
                <div className="flex items-baseline justify-between pb-3 border-b border-[#0B0B0D]">
                  <h2 className="font-display font-extrabold text-2xl tracking-[-0.025em]">
                    Fil des révélations
                  </h2>
                  <span className="text-sm text-[#52525B]">En continu</span>
                </div>

                <div className="divide-y divide-[#0B0B0D]/12">
                  {REVELATIONS_FEED.map((item, idx) => (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => setReaderArticle(HERO_ARTICLES[idx % HERO_ARTICLES.length])}
                      className="group w-full text-left py-4 flex items-start justify-between gap-4 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#DC2620]"
                    >
                      <div className="space-y-1">
                        <div className="flex items-center gap-2 text-sm tabular-nums">
                          <span className="font-semibold text-[#DC2620]">{item.time}</span>
                          <span className="text-[#52525B]">·</span>
                          <span className="font-medium text-[#52525B]">{item.category}</span>
                        </div>
                        <p className="font-display font-bold text-lg leading-snug text-[#0B0B0D] group-hover:translate-x-1 group-hover:text-[#DC2620] transition-[transform,color] duration-200">
                          {item.title}
                        </p>
                      </div>
                      <IconArrowRight
                        size={17}
                        className="shrink-0 mt-1 text-[#52525B] group-hover:text-[#DC2620] group-hover:translate-x-1 transition-[transform,color] duration-200"
                      />
                    </button>
                  ))}
                </div>
              </div>

              <div className="p-6 rounded-[6px] bg-[#F0F0EC] border border-[#0B0B0D]/12 space-y-3">
                <div className="flex items-center gap-2 font-display font-bold text-lg">
                  <IconShieldCheck size={20} className="text-[#DC2620]" />
                  <span>Transmettre une preuve</span>
                </div>
                <p className="text-sm leading-relaxed text-[#52525B]">
                  Un document administratif, une note interne ou une anomalie publique ? Notre cellule vérifie chaque pièce de manière chiffrée.
                </p>
                <SoftButton
                  variant="secondary"
                  size="sm"
                  radius={6}
                  onClick={() => notify('Protocole de transmission chiffrée prêt')}
                >
                  Déposer un document
                </SoftButton>
              </div>
            </aside>
          </div>
        </section>

        {/* ==================================================================
            3. SIGNATURE MOMENT: INTERACTIVE FULL-WIDTH INDEX + GSAP CURSOR PREVIEW
            ================================================================== */}
        <section
          id="index"
          className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-14 border-t-2 border-[#0B0B0D]"
        >
          <div className="flex flex-wrap items-end justify-between gap-4 pb-6">
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.035em] leading-[0.98]">
              L&apos;index des enquêtes
            </h2>
            <p className="text-sm text-[#52525B]">
              Survolez une ligne pour aperçu, cliquez pour ouvrir le dossier.
            </p>
          </div>

          <div
            className="relative border-t border-[#0B0B0D]/15"
            onPointerMove={handleIndexMove}
            onPointerLeave={() => setHoveredIdx(null)}
          >
            {/* Floating Cursor Photo Preview (Desktop hover only) */}
            <div
              ref={previewBoxRef}
              aria-hidden="true"
              className={`hidden md:block pointer-events-none absolute top-0 left-0 z-30 w-[212px] h-[140px] rounded-[6px] overflow-hidden border border-[#0B0B0D] shadow-2xl transition-opacity duration-200 ${
                hoveredIdx !== null ? 'opacity-100' : 'opacity-0'
              }`}
            >
              <img
                src={hoveredInvestigation.image}
                alt=""
                className="w-full h-full object-cover"
              />
              <div className="absolute inset-x-0 bottom-0 bg-[#0B0B0D]/85 text-white px-3 py-1.5 text-xs font-medium flex justify-between tabular-nums">
                <span>{hoveredInvestigation.category}</span>
                <span>{hoveredInvestigation.sourcesCount} pièces</span>
              </div>
            </div>

            {INDEX_INVESTIGATIONS.map((item, idx) => (
              <button
                key={item.id}
                type="button"
                onPointerEnter={() => setHoveredIdx(idx)}
                onClick={() => setReaderArticle(item)}
                className="index-row w-full text-left border-b border-[#0B0B0D]/15 py-5 sm:py-6 px-3 sm:px-4 grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-4 items-center cursor-pointer focus-visible:outline-2 focus-visible:outline-[#DC2620]"
              >
                <div className="md:col-span-2 flex items-center gap-3">
                  <span className="w-2 h-2 rounded-full bg-[#DC2620] shrink-0" />
                  <span className="text-sm font-semibold">{item.category}</span>
                </div>

                <div className="md:col-span-5 flex items-center gap-3.5">
                  <img
                    src={item.image}
                    alt={item.title}
                    className="md:hidden w-16 h-12 rounded-[4px] object-cover shrink-0"
                  />
                  <span className="index-title font-display font-bold text-xl sm:text-[22px] leading-tight tracking-[-0.02em]">
                    {item.title}
                  </span>
                </div>

                {/* Dedicated visual gutter on desktop for floating photo preview */}
                <div className="hidden md:block md:col-span-2" />

                <div className="md:col-span-3 flex items-center justify-between md:justify-end gap-5 text-sm index-muted text-[#52525B] tabular-nums">
                  <span>{item.sourcesCount} sources</span>
                  <span>{item.date}</span>
                  <IconArrowUpRight size={18} className="shrink-0" />
                </div>
              </button>
            ))}
          </div>
        </section>

        {/* ==================================================================
            4. DARK FIELD (#0B0B0D) — TABBED PAPER FOLDER DOSSIERS (FolderFaq)
            ================================================================== */}
        <section id="dossiers" className="bg-[#0B0B0D] text-[#FAFAF8] py-16 sm:py-20">
          <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
            <div className="lg:col-span-5 space-y-6">
              <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] leading-[1.0]">
                Les pièces versées au dossier.
              </h2>
              <p className="text-base leading-relaxed text-white/75 max-w-[48ch]">
                Chaque article s&apos;appuie sur des actes administratifs vérifiables. Ouvrez un dossier papier pour consulter ses sources primaires.
              </p>

              <div className="pt-4 border-t border-white/15 flex items-baseline gap-4">
                <span className="font-display font-black text-5xl sm:text-6xl text-[#DC2620] tabular-nums leading-none">
                  1 400
                </span>
                <span className="text-sm text-white/70 max-w-[200px]">
                  délibérations et annexes analysées sur nos trois derniers dossiers
                </span>
              </div>
            </div>

            <div className="lg:col-span-7">
              {/* Staggered paper folders resting directly on the dark desk */}
              <FolderFaq
                items={FOLDER_DOSSIERS}
                defaultOpen={0}
                tabLayout="cascade"
                sheet
                ruled
                size="md"
                className="[--folder:#fafaf8] [--folder-deep:#dcdcd6]"
              />
            </div>
          </div>
        </section>

        {/* ==================================================================
            5. COLOR-FIELD SPLIT — LETTRE DU JEUDI + CHAMP VERMILLON SOUTENIR
            ================================================================== */}
        <section
          id="soutenir"
          className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-16"
        >
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
            {/* Left 5 cols: WaitlistInput Newsletter */}
            <div className="lg:col-span-5 rounded-[10px] bg-[#F0F0EC] border border-[#0B0B0D]/12 p-7 sm:p-9 flex flex-col justify-between gap-6">
              <div className="space-y-4">
                <h2 className="font-display font-extrabold text-2xl sm:text-3xl tracking-[-0.025em]">
                  La lettre du jeudi
                </h2>
                <p className="text-base leading-relaxed text-[#52525B]">
                  Une synthèse nette de nos enquêtes, nos cartes ouvertes et nos nouvelles pièces publiées. Zéro spam.
                </p>
                <div className="pt-3 border-t border-[#0B0B0D]/10 space-y-1.5 text-sm text-[#0B0B0D]">
                  <div className="font-semibold text-[#DC2620]">Au sommaire du dernier envoi</div>
                  <p className="text-[#27272A]">• 14 délibérations régionales analysées sur les subventions vertes</p>
                  <p className="text-[#27272A]">• Notre carte ouverte des 312 captages d&apos;eau passés au privé</p>
                </div>
              </div>

              <div className="space-y-2.5">
                <WaitlistInput
                  placeholder="votre@adresse.fr"
                  buttonLabel="S'inscrire"
                  successMessage="Inscription confirmée pour {email}."
                  radius={8}
                  onSubmit={async () => {
                    await new Promise((r) => setTimeout(r, 400));
                    notify('Inscription enregistrée pour la lettre du jeudi');
                  }}
                />
                <p className="text-xs text-[#52525B] tabular-nums">
                  Envoi chaque jeudi matin · Désinscription en un clic
                </p>
              </div>
            </div>

            {/* Right 7 cols: Bold Vermilion Support Color Field */}
            <div className="lg:col-span-7 rounded-[10px] bg-[#C41E1A] text-white p-7 sm:p-10 flex flex-col justify-between gap-8 shadow-[0_18px_40px_-18px_rgba(196,30,26,0.55)]">
              <div className="space-y-3">
                <h2 className="font-display font-black text-3xl sm:text-[42px] xl:text-[46px] tracking-[-0.03em] leading-[1.0]">
                  0&nbsp;% milliardaire. 0&nbsp;% pub.{' '}
                  <span className="whitespace-nowrap">100&nbsp;% vous.</span>
                </h2>
                <p className="text-base sm:text-lg leading-relaxed text-white/90 max-w-[54ch]">
                  L&apos;Assez appartient uniquement à ses lectrices et lecteurs. Votre soutien finance le temps long d&apos;enquête et nos demandes d&apos;archives.
                </p>
              </div>

              <div className="space-y-5">
                <div
                  className="inline-flex flex-wrap rounded-[8px] bg-black/20 p-1 gap-1"
                  role="radiogroup"
                  aria-label="Montant du soutien mensuel"
                >
                  {[5, 10, 15, 25].map((amt) => {
                    const active = supportAmount === amt;
                    return (
                      <button
                        key={amt}
                        type="button"
                        role="radio"
                        aria-checked={active}
                        onClick={() => setSupportAmount(amt)}
                        className={`px-3.5 py-1.5 rounded-[6px] text-sm font-semibold tabular-nums transition-colors cursor-pointer ${
                          active
                            ? 'bg-white text-[#0B0B0D]'
                            : 'text-white/85 hover:text-white'
                        }`}
                      >
                        {amt} € / mois
                      </button>
                    );
                  })}
                </div>

                <div className="flex flex-wrap items-center justify-between gap-4">
                  <SoftButton
                    variant="primary"
                    size="lg"
                    radius={8}
                    onClick={() =>
                      notify(`Merci ! Soutien sélectionné : ${supportAmount} € / mois`)
                    }
                  >
                    Soutenir ({supportAmount} € / mois)
                  </SoftButton>
                  <span className="text-sm font-medium text-white/90 tabular-nums">
                    1 420 / 2 000 soutiens mensuels
                  </span>
                </div>
              </div>
            </div>
          </div>
        </section>
      </main>

      {/* ====================================================================
          6. MONUMENTAL FOOTER FINALE (#0B0B0D)
          ==================================================================== */}
      <footer className="bg-[#0B0B0D] text-[#FAFAF8] pt-14 pb-8 border-t border-white/10">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 space-y-12">
          <div className="grid grid-cols-1 md:grid-cols-12 gap-8 pb-10 border-b border-white/12">
            <div className="md:col-span-5 space-y-2.5">
              <p className="font-display font-bold text-xl">
                L&apos;Assez, média d&apos;investigation indépendant
              </p>
              <p className="text-sm text-white/65 max-w-sm leading-relaxed">
                Enquêtes, révélations et données publiques en accès libre. Financé à 100&nbsp;% par ses lectrices et lecteurs. Paris, France.
              </p>
            </div>

            <div className="md:col-span-7 grid grid-cols-2 sm:grid-cols-3 gap-6 text-sm">
              <div className="space-y-2.5">
                <div className="font-semibold text-white">Rédaction</div>
                <ul className="space-y-2">
                  {[
                    { label: 'Enquêtes', href: '#une-enquete' },
                    { label: 'Index des dossiers', href: '#index' },
                    { label: 'Pièces vérifiées', href: '#dossiers' },
                    { label: 'Soutenir le média', href: '#soutenir' },
                  ].map((link) => (
                    <li key={link.label}>
                      <a href={link.href} className="roll text-white/70 hover:text-white">
                        <span>{link.label}</span>
                        <span aria-hidden="true" className="text-[#DC2620]">
                          {link.label}
                        </span>
                      </a>
                    </li>
                  ))}
                </ul>
              </div>

              <div className="space-y-2.5">
                <div className="font-semibold text-white">Transparence</div>
                <ul className="space-y-2">
                  {[
                    { label: 'Charte déontologique', href: '#dossiers' },
                    { label: 'Transmettre une preuve', href: '#une-enquete' },
                    { label: 'Financement ouvert', href: '#soutenir' },
                    { label: 'Mentions légales', href: '#dossiers' },
                  ].map((link) => (
                    <li key={link.label}>
                      <a href={link.href} className="roll text-white/70 hover:text-white">
                        <span>{link.label}</span>
                        <span aria-hidden="true" className="text-[#DC2620]">
                          {link.label}
                        </span>
                      </a>
                    </li>
                  ))}
                </ul>
              </div>

              <div className="space-y-2.5">
                <div className="font-semibold text-white">Diffusion</div>
                <ul className="space-y-2">
                  {[
                    { label: 'La lettre du jeudi', href: '#soutenir' },
                    { label: 'Flux RSS', href: '/rss.xml' },
                    { label: 'Plan du site', href: '/sitemap.xml' },
                  ].map((link) => (
                    <li key={link.label}>
                      <a href={link.href} className="roll text-white/70 hover:text-white">
                        <span>{link.label}</span>
                        <span aria-hidden="true" className="text-[#DC2620]">
                          {link.label}
                        </span>
                      </a>
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          </div>

          {/* Giant Full-Width Wordmark Finale */}
          <div className="pt-2 overflow-hidden">
            <LassezWordmark dark height={135} className="w-full h-auto max-h-[180px]" />
          </div>

          <div className="flex flex-wrap items-center justify-between gap-4 text-sm text-white/55">
            <span>© 2026 L&apos;Assez</span>
            <span>Sans publicité · Sans actionnaire</span>
          </div>
        </div>
      </footer>

      {/* Mobile Fullscreen Menu Drawer */}
      {mobileMenuOpen && (
        <div className="fixed inset-0 z-50 bg-[#0B0B0D] text-[#FAFAF8] p-6 flex flex-col justify-between">
          <div className="flex items-center justify-between">
            <LassezWordmark dark height={26} />
            <button
              type="button"
              onClick={() => setMobileMenuOpen(false)}
              aria-label="Fermer le menu"
              className="w-10 h-10 rounded-[6px] bg-white/10 flex items-center justify-center cursor-pointer"
            >
              <IconX size={20} />
            </button>
          </div>
          <nav className="space-y-4">
            {[
              { label: 'Enquêtes', href: '#une-enquete' },
              { label: 'Index des dossiers', href: '#index' },
              { label: 'Pièces vérifiées', href: '#dossiers' },
              { label: 'Soutenir le média', href: '#soutenir' },
            ].map((item) => (
              <a
                key={item.label}
                href={item.href}
                onClick={() => setMobileMenuOpen(false)}
                className="block font-display font-extrabold text-3xl tracking-[-0.03em] hover:text-[#DC2620]"
              >
                {item.label}
              </a>
            ))}
          </nav>
          <div className="text-sm text-white/60">Média d&apos;investigation indépendant</div>
        </div>
      )}

      {/* Article Reader Drawer */}
      <ArticleDrawer
        article={readerArticle}
        onClose={() => setReaderArticle(null)}
        onNotify={notify}
      />

      {/* Search Modal (⌘K) */}
      {searchOpen && (
        <div
          className="fixed inset-0 z-50 bg-[#0B0B0D]/55 backdrop-blur-sm flex items-start justify-center pt-20 px-4"
          onClick={() => setSearchOpen(false)}
        >
          <div
            className="w-full max-w-lg rounded-[8px] bg-[#FAFAF8] border border-[#0B0B0D]/20 shadow-2xl overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="px-4 py-3.5 border-b border-[#0B0B0D]/12 flex items-center gap-3">
              <IconSearch size={16} className="text-[#52525B]" />
              <input
                autoFocus
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Rechercher une enquête, un dossier, un sujet..."
                className="flex-1 bg-transparent text-sm focus:outline-none"
              />
              <button
                type="button"
                onClick={() => setSearchOpen(false)}
                className="px-2 py-0.5 rounded bg-[#F0F0EC] text-xs font-semibold text-[#52525B] cursor-pointer"
              >
                ESC
              </button>
            </div>
            <div className="p-2 space-y-1">
              {INDEX_INVESTIGATIONS.filter(
                (a) =>
                  !searchQuery ||
                  `${a.title} ${a.category}`.toLowerCase().includes(searchQuery.toLowerCase())
              ).map((a) => (
                <button
                  key={a.id}
                  type="button"
                  onClick={() => {
                    setSearchOpen(false);
                    setReaderArticle(a);
                  }}
                  className="w-full text-left px-3 py-2.5 rounded-[6px] hover:bg-[#F0F0EC] flex items-center justify-between gap-3 cursor-pointer"
                >
                  <span className="text-sm font-medium truncate">{a.title}</span>
                  <span className="text-xs font-semibold text-[#DC2620] shrink-0">
                    {a.category}
                  </span>
                </button>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* Subtle Toast */}
      {toast && (
        <div className="fixed bottom-5 right-5 z-50 rounded-[6px] bg-[#0B0B0D] text-white px-4 py-2.5 text-sm font-medium shadow-xl border border-white/15">
          {toast}
        </div>
      )}
    </div>
  );
}
