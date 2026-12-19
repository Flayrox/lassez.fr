'use client';

import React, { useEffect, useRef, useState } from 'react';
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
import { FinalSearchOverlay } from './FinalSearchOverlay';
import { LassezMastheadEngine } from './LassezMastheadEngine';
import { LassezStandaloneLogo } from './LassezRibbonLogo';

const FINAL_RUBRICS = [
  'À la une',
  'Politique',
  'Société',
  'Écologie',
  'Économie',
  'Culture',
  'Podcasts',
] as const;

function getRubricHref(rubric: (typeof FINAL_RUBRICS)[number]): string {
  switch (rubric) {
    case 'À la une':
      return '/da-preview/final';
    case 'Politique':
      return '/da-preview/final/rubrique?cat=politique';
    case 'Société':
      return '/da-preview/final/rubrique?cat=societe';
    case 'Écologie':
      return '/da-preview/final/rubrique?cat=ecologie';
    case 'Économie':
      return '/da-preview/final/rubrique?cat=economie';
    case 'Culture':
      return '/da-preview/final/rubrique?cat=culture';
    case 'Podcasts':
      return '/da-preview/final/podcasts';
  }
}

const DERNIERES_ACTUS = [
  'Tarifs bleus : baisse de 6 % dès février',
  'Trains de nuit : 38 % du coût en péages',
  'Santé : douze centres municipaux ouverts',
  'Loyers : contrôles doublés dans six villes',
];

export function FinalHeader({
  buttonFamily: _buttonFamily,
  activeRubric,
  onSelectRubric,
  alwaysShowSoutenirTab = false,
}: {
  buttonFamily: ButtonFamily;
  activeRubric: string;
  onSelectRubric: (r: string) => void;
  alwaysShowSoutenirTab?: boolean;
}) {
  const prefersReduced = useReducedMotion();
  const ribbonRef = useRef<HTMLDivElement | null>(null);
  const alcoveRef = useRef<HTMLDivElement | null>(null);
  const signetPhysicsRef = useRef<HTMLDivElement | null>(null);
  const zRailDropRef = useRef<HTMLDivElement | null>(null);
  const navRowRef = useRef<HTMLDivElement | null>(null);
  const navLinksRef = useRef<HTMLElement | null>(null);
  const logoHitRef = useRef<HTMLAnchorElement | null>(null);
  const [redactPlay, setRedactPlay] = useState(0);
  const [dateShort, setDateShort] = useState('Dim. 13 déc. 2026');
  const [isPinned, setIsPinned] = useState(false);
  const [isScrolled, setIsScrolled] = useState(false);
  const [isMobile, setIsMobile] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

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

  const activeActuNum = (redactPlay % DERNIERES_ACTUS.length) + 1;
  const showDropTab = alwaysShowSoutenirTab || isScrolled;

  return (
    <>
      <a
        href="#contenu-principal"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:bg-[#0B0B0D] focus:text-[#FAF9F6] focus:px-4 focus:py-2 focus:text-sm focus:font-semibold"
      >
        Aller au contenu
      </a>

      {/* RUBAN "DERNIÈRES ACTUS" — biseau oblique signature aligné sur le fût du `l` */}
      <div ref={ribbonRef} className="relative z-30 w-full bg-transparent">
        <div
          className="ml-5 sm:ml-[calc(max(0px,(100vw-1400px)/2)+32px)] bg-[#0B0B0D] text-[#FAF9F6]"
          style={{
            clipPath: 'polygon(18px 0, 100% 0, 100% 100%, 0 100%)',
          }}
        >
          <div className="pl-7 sm:pl-9 pr-4 sm:pr-[calc(max(0px,(100vw-1400px)/2)+32px)] py-2 flex items-center justify-between gap-2 sm:gap-3">
            <div className="flex items-center gap-2 sm:gap-3 min-w-0 flex-1">
              <span className="inline-flex items-center gap-1.5 sm:gap-2 font-display text-[11px] sm:text-xs font-bold text-[#FAF9F6] shrink-0 tracking-[-0.01em]">
                <span
                  aria-hidden="true"
                  className="inline-block w-1.5 h-3 bg-[#FF1E00] -skew-x-[18deg] shrink-0"
                />
                <span className="sm:hidden">Actus</span>
                <span className="hidden sm:inline">Dernières actus</span>
              </span>

              <div className="min-w-0 flex-1 overflow-hidden [&>p]:!min-h-0 [&>p]:!max-w-none [&>p]:!justify-start [&>p]:!text-[11px] sm:[&>p]:!text-[13px] [&>p]:!text-white/95 [&>p]:!leading-tight [&_.bg-zinc-700]:!bg-[#FF1E00] line-clamp-1">
                <RedactReveal play={redactPlay} lines={DERNIERES_ACTUS} />
              </div>

              <div className="flex items-center gap-2 shrink-0">
                <span className="hidden sm:inline text-xs font-medium text-white/70 tabular-nums">
                  {activeActuNum}/{DERNIERES_ACTUS.length}
                </span>
                <button
                  type="button"
                  onClick={() => setRedactPlay((p) => p + 1)}
                  className="min-h-[26px] sm:min-h-[28px] px-3 bg-white/15 hover:bg-[#FF1E00] text-white text-[11px] sm:text-xs font-bold transition-[background-color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-white"
                  style={{
                    clipPath:
                      'polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%)',
                  }}
                >
                  Suivante
                </button>
              </div>
            </div>

            <div className="hidden lg:flex items-center gap-5 text-xs text-white/80 shrink-0 tabular-nums">
              <span>{dateShort}</span>
              <Link
                href="/da-preview/charte"
                className="font-semibold text-white hover:text-[#FF7B6B] transition-[color] duration-150"
              >
                Charte & Kit
              </Link>
            </div>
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
          {/* MOTEUR VECTORIEL & OPTIQUE SINGLE-PATH SUR 100VW (0 COUTURE AU BOUT DU Z) */}
          <LassezMastheadEngine
            isScrolled={isScrolled}
            isMobile={isMobile}
            prefersReduced={prefersReduced}
            alcoveRef={alcoveRef}
            signetPhysicsRef={signetPhysicsRef}
            navRowRef={navRowRef}
            navLinksRef={navLinksRef}
            logoHitRef={logoHitRef}
            zRailDropRef={zRailDropRef}
          />

          <div className="relative z-10 w-full flex items-start">
            {/* MARGE GAUCHE PURE (aucun élément devant le nom du média : `l` s'aligne pile sur "En continu") */}
            <div
              ref={alcoveRef}
              aria-hidden="true"
              className="shrink-0 bg-transparent w-5 sm:w-[calc(max(0px,(100vw-1400px)/2)+32px)]"
            />

            {/* ZONE CLIQUABLE DU LOGO L'ASSEZ */}
            <Link
              ref={logoHitRef}
              href="/da-preview/final"
              aria-label="L'Assez, retour à la Une"
              className="pointer-events-auto absolute top-0 z-20 block focus-visible:outline-2 focus-visible:outline-[#FF1E00]"
            />

            {/* RUBRIQUES + RECHERCHE AU-DESSUS DU RAIL CONTINU DU Z */}
            <div
              ref={navRowRef}
              className="relative z-20 flex-1 min-w-0 pointer-events-auto flex items-center justify-end lg:justify-between gap-2 sm:gap-4 pl-2 lg:pl-7 xl:pl-10 pr-4 sm:pr-[calc(max(0px,(100vw-1400px)/2)+32px)]"
            >
              <nav
                ref={navLinksRef}
                aria-label="Rubriques de L'Assez"
                className={`snap-settle hidden lg:flex flex-1 items-stretch justify-start min-w-0 h-full ${
                  isScrolled ? 'gap-3 xl:gap-6' : 'gap-4 xl:gap-7'
                }`}
              >
                {FINAL_RUBRICS.map((r) => {
                  const active = activeRubric === r;
                  return (
                    <Link
                      key={r}
                      href={getRubricHref(r)}
                      onClick={() => onSelectRubric(r)}
                      className={`group relative h-full inline-flex items-center px-0.5 font-semibold tracking-[-0.01em] snap-settle-type cursor-pointer whitespace-nowrap focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
                        isScrolled
                          ? 'text-[12.5px] xl:text-[13px]'
                          : 'text-[13px] xl:text-[14px]'
                      } ${
                        active
                          ? 'text-[#FF1E00]'
                          : 'text-[#0B0B0D] hover:text-[#FF1E00]'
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
                          className="absolute inset-x-0 bottom-0 h-[3px] bg-[#FF1E00]"
                        />
                      ) : (
                        <span
                          aria-hidden="true"
                          className="absolute inset-x-0 bottom-0 h-[3px] bg-[#FF1E00]/40 scale-x-0 group-hover:scale-x-100 origin-left transition-[transform] duration-200"
                        />
                      )}
                    </Link>
                  );
                })}
              </nav>

              <div className="flex items-center gap-1 sm:gap-2 shrink-0">
                <button
                  type="button"
                  onClick={() => setSearchOpen(true)}
                  aria-label="Rechercher dans L'Assez"
                  className="inline-flex items-center gap-1.5 min-h-[32px] px-1.5 text-xs sm:text-sm font-semibold text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00]"
                >
                  <IconSearch size={17} stroke={2.1} />
                  <span
                    aria-hidden={isScrolled}
                    className={`hidden lg:inline-flex items-center gap-1.5 overflow-hidden transition-[max-width,opacity] duration-200 ease-out ${
                      isScrolled
                        ? 'max-w-0 opacity-0'
                        : 'max-w-[140px] opacity-100'
                    }`}
                  >
                    <span className="hidden xl:inline">Rechercher</span>
                    <span className="hidden xl:inline text-[11px] font-semibold text-[#45454B] px-1.5 py-0.5 bg-[#E9E9E5]">
                      ⌘K
                    </span>
                  </span>
                </button>

                <button
                  type="button"
                  onClick={() => setMobileMenuOpen(true)}
                  aria-label="Ouvrir le menu"
                  className="lg:hidden inline-flex items-center justify-center w-9 h-9 text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00]"
                >
                  <IconMenu2 size={21} />
                </button>
              </div>
            </div>
          </div>

          {/* SIGNET MÉCANIQUE "SOUTENIR →" CACHÉ SOUS LE RAIL DU `z` (sort au scroll ou en permanence sur articles/charte) */}
          <div
            ref={zRailDropRef}
            className="pointer-events-none absolute top-0 right-4 sm:right-[calc(max(0px,(100vw-1400px)/2)+32px)] z-10 overflow-hidden pb-3"
          >
            <div ref={signetPhysicsRef}>
              <Link
                href="/da-preview/soutenir"
                aria-label="Soutenir L'Assez, média indépendant sans publicité"
                tabIndex={showDropTab ? 0 : -1}
                className={`group relative inline-flex items-center gap-2 overflow-hidden bg-[#FF1E00] text-[#FAF9F6] h-[30px] md:h-[34px] px-3.5 md:px-4 text-xs md:text-[13px] font-bold tracking-[-0.01em] focus-visible:outline-2 focus-visible:outline-[#0B0B0D] transition-[transform,opacity] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                  showDropTab
                    ? 'pointer-events-auto translate-y-0 opacity-100'
                    : 'pointer-events-none -translate-y-full opacity-0'
                }`}
                style={{
                  clipPath:
                    'polygon(0 0, 100% 0, 100% 100%, 10px 100%, 0 calc(100% - 14px))',
                  boxShadow: '0 6px 14px rgba(11, 11, 13, 0.16)',
                }}
              >
                {/* Balayage encre #0B0B0D au survol */}
                <span
                  aria-hidden="true"
                  className={`pointer-events-none absolute inset-0 bg-[#0B0B0D] ${
                    prefersReduced
                      ? 'opacity-0 group-hover:opacity-100 transition-opacity duration-150'
                      : 'origin-left -translate-x-full group-hover:translate-x-0 transition-[transform] duration-300 ease-out'
                  }`}
                />
                <span className="relative z-10 overflow-hidden h-[1.2em] leading-[1.2]">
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
                <IconArrowRight
                  size={13}
                  stroke={2.5}
                  className={`relative z-10 shrink-0 ${
                    prefersReduced
                      ? ''
                      : 'transition-[transform] duration-200 ease-out group-hover:translate-x-0.5'
                  }`}
                />
              </Link>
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
            className="fixed inset-0 z-50 bg-[#FAF9F6] text-[#0B0B0D] p-6 flex flex-col justify-between"
          >
            <div className="space-y-8">
              <div className="flex items-center justify-between border-b border-[#0B0B0D]/15 pb-4">
                <LassezStandaloneLogo height={28} />
                <button
                  type="button"
                  onClick={() => setMobileMenuOpen(false)}
                  aria-label="Fermer le menu"
                  className="w-10 h-10 inline-flex items-center justify-center text-[#0B0B0D] cursor-pointer"
                >
                  <IconX size={22} />
                </button>
              </div>

              <nav className="flex flex-col divide-y divide-[#0B0B0D]/10">
                {FINAL_RUBRICS.map((r) => (
                  <Link
                    key={r}
                    href={getRubricHref(r)}
                    onClick={() => {
                      onSelectRubric(r);
                      setMobileMenuOpen(false);
                    }}
                    className={`py-4 text-left font-display font-black text-2xl tracking-[-0.02em] cursor-pointer ${
                      activeRubric === r ? 'text-[#FF1E00]' : 'text-[#0B0B0D]'
                    }`}
                  >
                    {r}
                  </Link>
                ))}
              </nav>
            </div>

            <Link
              href="/da-preview/charte"
              onClick={() => setMobileMenuOpen(false)}
              className="text-sm font-semibold text-[#FF1E00]"
            >
              Charte & Kit Identitaire →
            </Link>
          </motion.div>
        )}
      </AnimatePresence>

      {/* OVERLAY RECHERCHE ÉDITORIAL */}
      <FinalSearchOverlay
        open={searchOpen}
        onClose={() => setSearchOpen(false)}
      />
    </>
  );
}
