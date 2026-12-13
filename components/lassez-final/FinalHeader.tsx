'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconArrowRight,
  IconMenu2,
  IconSearch,
  IconX,
} from '@tabler/icons-react';
import { RedactReveal } from '@/components/uibrik/redact-reveal/redact-reveal';
import { ButtonFamily } from './FinalButtons';
import {
  getRailMetrics,
  LassezArchitecturalLogo,
  LassezStandaloneLogo,
} from './LassezRibbonLogo';

const FINAL_RUBRICS = [
  'À la une',
  'Politique',
  'Société',
  'Écologie',
  'Économie',
  'Culture',
  'Podcasts',
] as const;

const DERNIERES_ACTUS = [
  'Tarifs bleus : baisse de 6 % dès février',
  'Trains de nuit : 38 % du coût en péages',
  'Santé : douze centres municipaux ouverts',
  'Loyers : contrôles doublés dans six villes',
];

const SEARCH_ENTRIES = [
  {
    rubric: 'Mobilité · Écologie',
    title: 'Trains de nuit: pourquoi les péages ferroviaires bloquent les nouvelles lignes',
    href: '/da-preview/sans-cadre/article',
  },
  {
    rubric: 'Économie · Villes',
    title: 'Loyers commerciaux: comment l’indexation chasse les librairies des centres',
    href: '/da-preview/sans-cadre/rubrique',
  },
  {
    rubric: 'Studio Audio',
    title: 'Le rail sous tension: entretien avec Camille Laurent et Jean-Marc Viala',
    href: '/da-preview/sans-cadre/podcasts',
  },
];

/**
 * Signet architectural "Soutenir" suspendu au plafond dans l'encoche transparente
 * à gauche du fût du `l`. Son biseau inférieur gauche reprend exactement l'angle
 * de l'apostrophe rouge du logo L'Assez.
 */
function SoutenirArchitecturalSignet({
  isScrolled,
  isMobile,
  prefersReduced,
}: {
  isScrolled: boolean;
  isMobile: boolean;
  prefersReduced: boolean | null;
}) {
  const bevelClip = isMobile
    ? isScrolled
      ? 'polygon(0 0, 100% 0, 100% 100%, 7px 100%, 0 calc(100% - 13px))'
      : 'polygon(0 0, 100% 0, 100% 100%, 8px 100%, 0 calc(100% - 15px))'
    : isScrolled
      ? 'polygon(0 0, 100% 0, 100% 100%, 9px 100%, 0 calc(100% - 16px))'
      : 'polygon(0 0, 100% 0, 100% 100%, 11px 100%, 0 calc(100% - 20px))';

  const labelSizeClass = isScrolled
    ? 'text-[12px] sm:text-[13px]'
    : 'text-[12.5px] sm:text-[13.5px] md:text-[14px]';

  return (
    <div
      className="pointer-events-auto transition-[filter] duration-200"
      style={{
        filter: isScrolled
          ? 'drop-shadow(0 2px 6px rgba(28, 35, 48, 0.16))'
          : 'none',
      }}
    >
      <a
        href="#soutenir-final"
        aria-label="Soutenir L'Assez — média indépendant sans publicité"
        className={`group relative flex items-stretch overflow-hidden bg-[#C8281E] text-[#FAF9F6] focus-visible:outline-2 focus-visible:outline-[#232B38] snap-settle ${
          isScrolled
            ? 'h-[32px] md:h-[36px] w-[100px] sm:w-[118px] md:w-[144px] lg:w-[156px]'
            : 'h-[36px] md:h-[46px] w-[106px] sm:w-[124px] md:w-[144px] lg:w-[158px]'
        }`}
        style={{ clipPath: bevelClip }}
      >
        {/* Balayage Ardoise Bleue (#232B38) au survol */}
        <span
          aria-hidden="true"
          className={`pointer-events-none absolute inset-0 bg-[#232B38] ${
            prefersReduced
              ? 'opacity-0 group-hover:opacity-100 transition-opacity duration-150'
              : 'origin-bottom-left -translate-x-full group-hover:translate-x-0 transition-[transform] duration-300 ease-out'
          }`}
        />

        {/* Compartiment principal : micro-ligne unique "Média libre" (ouvert desktop) + "Soutenir" */}
        <span className="relative z-10 flex-1 min-w-0 flex flex-col justify-center pl-3.5 sm:pl-4 md:pl-5 pr-2">
          <span
            className={`hidden md:block whitespace-nowrap overflow-hidden text-[10px] font-semibold tracking-[0.03em] text-white/80 leading-none transition-[max-height,opacity,margin] duration-200 ease-out ${
              isScrolled ? 'max-h-0 opacity-0 mb-0' : 'max-h-[12px] opacity-100 mb-1'
            }`}
          >
            Média libre
          </span>
          <span
            className={`relative block overflow-hidden h-[1.2em] leading-[1.2] font-bold tracking-[-0.015em] snap-settle-type ${labelSizeClass}`}
          >
            <span
              className={`block whitespace-nowrap ${
                prefersReduced
                  ? ''
                  : 'transition-[transform] duration-200 ease-out group-hover:-translate-y-full'
              }`}
            >
              Soutenir
            </span>
            {!prefersReduced && (
              <span
                aria-hidden="true"
                className="absolute inset-0 block whitespace-nowrap translate-y-full transition-[transform] duration-200 ease-out group-hover:translate-y-0"
              >
                Soutenir
              </span>
            )}
          </span>
        </span>

        {/* Compartiment droit : filet vertical fin + flèche architecturale */}
        <span className="relative z-10 w-[28px] sm:w-[30px] md:w-[36px] shrink-0 border-l border-white/20 group-hover:border-transparent bg-[#A41E15]/60 group-hover:bg-[#C8281E] flex items-center justify-center transition-[background-color,border-color] duration-200">
          <IconArrowRight
            size={14}
            stroke={2.4}
            className={
              prefersReduced
                ? ''
                : 'transition-[transform] duration-200 ease-out group-hover:translate-x-0.5'
            }
          />
        </span>
      </a>
    </div>
  );
}

export function FinalHeader({
  buttonFamily: _buttonFamily,
  activeRubric,
  onSelectRubric,
}: {
  buttonFamily: ButtonFamily;
  activeRubric: string;
  onSelectRubric: (r: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const ribbonRef = useRef<HTMLDivElement | null>(null);
  const [redactPlay, setRedactPlay] = useState(0);
  const [dateShort, setDateShort] = useState('Dim. 13 déc. 2026');
  const [isPinned, setIsPinned] = useState(false);
  const [isScrolled, setIsScrolled] = useState(false);
  const [isMobile, setIsMobile] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [query, setQuery] = useState('');

  useEffect(() => {
    try {
      const formatted = new Intl.DateTimeFormat('fr-FR', {
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
      }).format(new Date());
      setDateShort(formatted.charAt(0).toUpperCase() + formatted.slice(1));
    } catch {
      // Conserver valeur par défaut
    }
  }, []);

  useEffect(() => {
    const syncViewport = () => {
      setIsMobile(window.innerWidth < 768);
    };
    const syncScroll = () => {
      const ribbonH = ribbonRef.current?.offsetHeight ?? 44;
      const y = window.scrollY;
      setIsPinned(y >= ribbonH);
      setIsScrolled((prev) => {
        if (!prev && y > ribbonH + 56) return true;
        if (prev && y < ribbonH + 24) return false;
        return prev;
      });
    };

    syncViewport();
    syncScroll();
    window.addEventListener('scroll', syncScroll, { passive: true });
    window.addEventListener('resize', syncViewport, { passive: true });
    window.addEventListener('resize', syncScroll, { passive: true });
    return () => {
      window.removeEventListener('scroll', syncScroll);
      window.removeEventListener('resize', syncViewport);
      window.removeEventListener('resize', syncScroll);
    };
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setSearchOpen((v) => !v);
      } else if (e.key === 'Escape') {
        setSearchOpen(false);
        setMobileMenuOpen(false);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const filteredSearch = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return SEARCH_ENTRIES;
    return SEARCH_ENTRIES.filter(
      (item) =>
        item.title.toLowerCase().includes(q) ||
        item.rubric.toLowerCase().includes(q)
    );
  }, [query]);

  // Proportions monumentales du logo + tige du `l` courte et architecturale (CLS = 0)
  const wordHeight = isMobile
    ? isScrolled
      ? 34
      : 42
    : isScrolled
      ? 46
      : 64;
  const stemExtraPx = isMobile
    ? isScrolled
      ? 8
      : 10
    : isScrolled
      ? 8
      : 10;

  const { lCenterXPx, xHeightTopPx, zBarHeightPx, zBarBottomOffsetPx } =
    getRailMetrics(wordHeight);

  const navBoxHeightPx =
    wordHeight + stemExtraPx - zBarBottomOffsetPx - zBarHeightPx;
  // Alignement optique des liens exactement dans la bande x-height de "assez"
  const navOpticalPadTopPx = Math.round(stemExtraPx + xHeightTopPx * 0.62);

  const activeActuNum = (redactPlay % DERNIERES_ACTUS.length) + 1;

  return (
    <>
      <a
        href="#contenu-principal"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:bg-[#232B38] focus:text-[#FAF9F6] focus:px-4 focus:py-2 focus:text-sm focus:font-semibold"
      >
        Aller au contenu
      </a>

      {/* RUBAN ARDOISE BLEUE "DERNIÈRES ACTUS" — sort naturellement au scroll */}
      <div
        ref={ribbonRef}
        className="relative z-30 bg-[#232B38] text-[#FAF9F6] border-b border-white/15"
      >
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-2 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 sm:gap-3 min-w-0 flex-1">
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-white shrink-0">
              <span className="w-2 h-2 bg-[#FF7B6B] shrink-0" />
              <span className="sm:hidden">Actus</span>
              <span className="hidden sm:inline">Dernières actus</span>
            </span>

            <div className="min-w-0 flex-1 overflow-hidden [&>p]:!min-h-0 [&>p]:!max-w-none [&>p]:!justify-start [&>p]:!text-[12px] sm:[&>p]:!text-[13px] [&>p]:!text-white/95 [&>p]:!leading-tight [&_.bg-zinc-700]:!bg-[#C8281E] line-clamp-2 sm:line-clamp-none">
              <RedactReveal play={redactPlay} lines={DERNIERES_ACTUS} />
            </div>

            <div className="flex items-center gap-2 shrink-0">
              <span className="hidden sm:inline text-xs font-medium text-white/70 tabular-nums">
                {activeActuNum}/{DERNIERES_ACTUS.length}
              </span>
              <button
                type="button"
                onClick={() => setRedactPlay((p) => p + 1)}
                className="min-h-[28px] px-2.5 bg-white/15 hover:bg-[#C8281E] text-white text-xs font-semibold transition-[background-color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-white"
              >
                Suivante
              </button>
            </div>
          </div>

          <div className="hidden lg:flex items-center gap-5 text-xs text-white/80 shrink-0 tabular-nums">
            <span>{dateShort}</span>
            <Link
              href="/da-preview/sans-cadre"
              className="font-semibold text-white hover:text-[#FF7B6B] transition-[color] duration-150"
            >
              Sans Cadre
            </Link>
          </div>
        </div>
      </div>

      {/* SLOT RÉSERVÉ À HAUTEUR CONSTANTE (52px mobile / 74px desktop) POUR CLS = 0 */}
      <div className="relative h-[52px] md:h-[74px]">
        <header
          className={`${
            isPinned ? 'fixed top-0 inset-x-0 z-40' : 'relative z-40'
          } pointer-events-none bg-transparent`}
        >
          <div className="w-full flex items-stretch">
            {/* ZONE GAUCHE TRANSPARENTE À GAUCHE DU `l` : alignée au bord de la grille éditoriale (max-w-1400) */}
            <div className="shrink-0 bg-transparent flex items-start justify-end pl-5 sm:pl-[calc(max(0px,(100vw-1400px)/2)+32px)] pr-2 md:pr-2.5">
              <SoutenirArchitecturalSignet
                isScrolled={isScrolled}
                isMobile={isMobile}
                prefersReduced={prefersReduced}
              />
            </div>

            {/* CORPS DU HEADER DESSINÉ PAR LE LOGO : fût du `l` au plafond + rail du `z` jusqu'au bord droit */}
            <div className="flex-1 min-w-0 relative pointer-events-auto flex items-end">
              {/* Fond opaque papier UNIQUEMENT à l'intérieur du grand L formé par `l` et `z` */}
              <div
                aria-hidden="true"
                className={`pointer-events-none absolute top-0 right-0 bg-[#FAF9F6] snap-settle ${
                  isScrolled
                    ? 'shadow-[0_10px_28px_rgba(28,35,48,0.09)]'
                    : 'shadow-none'
                }`}
                style={{
                  left: `${lCenterXPx}px`,
                  bottom: `${zBarBottomOffsetPx + zBarHeightPx * 0.5}px`,
                }}
              />

              {/* LOGO ARCHITECTURAL MONUMENTAL (le `l` touche le plafond, contre-formes 100 % ouvertes) */}
              <Link
                href="/da-preview/final"
                aria-label="L'Assez, retour à la Une"
                className="relative z-10 block shrink-0 focus-visible:outline-2 focus-visible:outline-[#C8281E]"
              >
                <LassezArchitecturalLogo
                  wordHeight={wordHeight}
                  stemExtraPx={stemExtraPx}
                  className="snap-settle"
                />
              </Link>

              {/* ZONE À DROITE DU LOGO : Rubriques + Rechercher ancrés sur le rail horizontal du `z` */}
              <div
                className="relative z-10 flex-1 min-w-0 flex flex-col justify-end self-stretch"
                style={{ marginLeft: '-1px' }}
              >
                <div
                  className="snap-settle flex items-center justify-end lg:justify-between gap-2 sm:gap-4 pl-3 lg:pl-7 xl:pl-10 pr-4 sm:pr-[calc(max(0px,(100vw-1400px)/2)+32px)]"
                  style={{
                    height: `${navBoxHeightPx}px`,
                    paddingTop: `${isMobile ? 4 : navOpticalPadTopPx}px`,
                  }}
                >
                  {/* Rubriques ancrées sur le rail du `z` (indicateur carmin posé à fleur du rail) */}
                  <nav
                    aria-label="Rubriques de L'Assez"
                    className={`snap-settle hidden lg:flex flex-1 items-stretch justify-start min-w-0 h-full ${
                      isScrolled ? 'gap-3 xl:gap-6' : 'gap-4 xl:gap-7'
                    }`}
                  >
                    {FINAL_RUBRICS.map((r) => {
                      const active = activeRubric === r;
                      return (
                        <button
                          key={r}
                          type="button"
                          onClick={() => onSelectRubric(r)}
                          className={`group relative h-full inline-flex items-center px-0.5 font-semibold tracking-[-0.01em] snap-settle-type cursor-pointer whitespace-nowrap focus-visible:outline-2 focus-visible:outline-[#C8281E] ${
                            isScrolled ? 'text-[12.5px] xl:text-[13px]' : 'text-[13px] xl:text-[14px]'
                          } ${
                            active
                              ? 'text-[#C8281E]'
                              : 'text-[#1C2330] hover:text-[#C8281E]'
                          }`}
                        >
                          <span>{r}</span>
                          {active ? (
                            <motion.span
                              layoutId="final-zrail-indicator"
                              transition={
                                prefersReduced
                                  ? { duration: 0 }
                                  : { type: 'spring', stiffness: 480, damping: 38 }
                              }
                              aria-hidden="true"
                              className="absolute inset-x-0 bottom-0 h-[3px] bg-[#C8281E]"
                            />
                          ) : (
                            <span
                              aria-hidden="true"
                              className="absolute inset-x-0 bottom-0 h-[3px] bg-[#C8281E]/40 scale-x-0 group-hover:scale-x-100 origin-left transition-[transform] duration-200"
                            />
                          )}
                        </button>
                      );
                    })}
                  </nav>

                  {/* Rechercher + Menu mobile/tablette */}
                  <div className="flex items-center gap-1 sm:gap-2 shrink-0">
                    <button
                      type="button"
                      onClick={() => setSearchOpen(true)}
                      aria-label="Rechercher dans L'Assez"
                      className="inline-flex items-center gap-1.5 min-h-[32px] px-1.5 text-xs sm:text-sm font-semibold text-[#1C2330] hover:text-[#C8281E] transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C8281E]"
                    >
                      <IconSearch size={17} stroke={2.1} />
                      <span
                        aria-hidden={isScrolled}
                        className={`hidden lg:inline-flex items-center gap-1.5 overflow-hidden transition-[max-width,opacity] duration-200 ease-out ${
                          isScrolled ? 'max-w-0 opacity-0' : 'max-w-[140px] opacity-100'
                        }`}
                      >
                        <span className="hidden xl:inline">Rechercher</span>
                        <span className="hidden xl:inline text-[11px] font-semibold text-[#4C5768] px-1.5 py-0.5 bg-[#E8ECEF]">
                          ⌘K
                        </span>
                      </span>
                    </button>

                    <button
                      type="button"
                      onClick={() => setMobileMenuOpen(true)}
                      aria-label="Ouvrir le menu"
                      className="lg:hidden inline-flex items-center justify-center w-9 h-9 text-[#1C2330] hover:text-[#C8281E] transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C8281E]"
                    >
                      <IconMenu2 size={21} />
                    </button>
                  </div>
                </div>

                {/* PROLONGEMENT SANS COUTURE DE LA BARRE BASSE DU `z` JUSQU'AU BORD DROIT DE L'ÉCRAN */}
                <div
                  aria-hidden="true"
                  className="snap-settle w-full bg-[#232B38]"
                  style={{
                    height: `${zBarHeightPx}px`,
                    marginBottom: `${zBarBottomOffsetPx}px`,
                  }}
                />
              </div>
            </div>
          </div>
        </header>
      </div>

      {/* MENU TIROIR MOBILE / TABLETTE */}
      <AnimatePresence>
        {mobileMenuOpen && (
          <motion.div
            initial={prefersReduced ? { opacity: 1 } : { opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#FAF9F6] text-[#1C2330] p-6 flex flex-col justify-between"
          >
            <div className="space-y-8">
              <div className="flex items-center justify-between border-b border-[#1C2330]/15 pb-4">
                <LassezStandaloneLogo height={28} />
                <button
                  type="button"
                  onClick={() => setMobileMenuOpen(false)}
                  aria-label="Fermer le menu"
                  className="w-10 h-10 inline-flex items-center justify-center text-[#1C2330] cursor-pointer"
                >
                  <IconX size={22} />
                </button>
              </div>

              <nav className="flex flex-col divide-y divide-[#1C2330]/10">
                {FINAL_RUBRICS.map((r) => (
                  <button
                    key={r}
                    type="button"
                    onClick={() => {
                      onSelectRubric(r);
                      setMobileMenuOpen(false);
                    }}
                    className={`py-4 text-left font-display font-black text-2xl tracking-[-0.02em] cursor-pointer ${
                      activeRubric === r ? 'text-[#C8281E]' : 'text-[#1C2330]'
                    }`}
                  >
                    {r}
                  </button>
                ))}
              </nav>
            </div>

            <Link
              href="/da-preview/sans-cadre"
              onClick={() => setMobileMenuOpen(false)}
              className="text-sm font-semibold text-[#C8281E]"
            >
              Retour à Sans Cadre →
            </Link>
          </motion.div>
        )}
      </AnimatePresence>

      {/* OVERLAY RECHERCHE PLEIN CADRE */}
      <AnimatePresence>
        {searchOpen && (
          <motion.div
            initial={prefersReduced ? { opacity: 1 } : { opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#FAF9F6] text-[#1C2330] px-5 sm:px-10 py-14 overflow-y-auto"
          >
            <div className="max-w-3xl mx-auto space-y-10">
              <div className="flex items-center justify-between">
                <span className="text-sm font-bold text-[#C8281E]">
                  Rechercher dans L’Assez
                </span>
                <button
                  type="button"
                  onClick={() => setSearchOpen(false)}
                  aria-label="Fermer la recherche"
                  className="inline-flex items-center gap-2 text-sm font-semibold text-[#4C5768] hover:text-[#1C2330] cursor-pointer"
                >
                  <span>Fermer</span>
                  <IconX size={18} />
                </button>
              </div>

              <input
                type="text"
                autoFocus
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Taper un sujet, une ville, un auteur..."
                className="w-full bg-transparent border-b border-[#1C2330]/25 focus:border-[#C8281E] pb-4 font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] focus:outline-none"
              />

              <div className="divide-y divide-[#1C2330]/10">
                {filteredSearch.map((item) => (
                  <Link
                    key={item.title}
                    href={item.href}
                    onClick={() => setSearchOpen(false)}
                    className="py-5 flex items-baseline justify-between gap-4 group"
                  >
                    <div className="space-y-1">
                      <div className="text-xs font-bold text-[#C8281E]">
                        {item.rubric}
                      </div>
                      <div className="font-display font-black text-xl sm:text-2xl group-hover:text-[#C8281E] transition-[color] duration-150">
                        {item.title}
                      </div>
                    </div>
                    <IconArrowRight size={18} className="text-[#4C5768] shrink-0" />
                  </Link>
                ))}
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </>
  );
}
