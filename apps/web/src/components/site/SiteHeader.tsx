import React, { useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconMenu2,
  IconSearch,
  IconX,
} from '@tabler/icons-react';
import { LassezMastheadEngine } from '@/components/lassez/LassezMastheadEngine';
import { LassezStandaloneLogo } from '@/components/lassez/LassezRibbonLogo';
import type { Category, HeaderNavItem, LatestActuItem } from '@/lib/types';
import { filterPublicCategories, formatCategoryLabel } from '@/lib/site-helpers';
import { SiteSearchOverlay } from './SiteSearchOverlay';

interface NavEntry {
  key: string;
  label: string;
  href: string;
  highlighted?: boolean;
  badge?: string;
}

const DEFAULT_ACTUS: LatestActuItem[] = [
  { title: 'Retrouvez les dernières enquêtes de la rédaction', href: '/enquetes' },
  { title: 'Podcasts et entretiens sonores de L’Assez', href: '/podcasts' },
];

export function SiteHeader({
  pathname = '/',
  categories = [],
  latestActus = [],
  headerNav = [],
}: {
  pathname?: string;
  categories?: Category[];
  latestActus?: LatestActuItem[];
  headerNav?: HeaderNavItem[];
}) {
  const prefersReduced = useReducedMotion();
  const ribbonRef = useRef<HTMLDivElement | null>(null);
  const alcoveRef = useRef<HTMLDivElement | null>(null);
  const signetPhysicsRef = useRef<HTMLDivElement | null>(null);
  const zRailDropRef = useRef<HTMLDivElement | null>(null);
  const navRowRef = useRef<HTMLDivElement | null>(null);
  const navLinksRef = useRef<HTMLElement | null>(null);
  const logoHitRef = useRef<HTMLAnchorElement | null>(null);
  const mobileMenuBtnRef = useRef<HTMLButtonElement | null>(null);
  const mobileCloseBtnRef = useRef<HTMLButtonElement | null>(null);

  const [dateShort, setDateShort] = useState('');
  const [currentPath, setCurrentPath] = useState(pathname);
  const [isPinned, setIsPinned] = useState(false);
  const [isScrolled, setIsScrolled] = useState(false);
  const [isMobile, setIsMobile] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const actus = latestActus.length > 0 ? latestActus : DEFAULT_ACTUS;
  const activeActu = actus[0];

  const navEntries = useMemo<NavEntry[]>(() => {
    const custom = headerNav.filter((item) => item.enabled && item.label && item.href);
    if (custom.length > 0) {
      return custom.map((item) => ({
        key: item.id || item.href,
        label: item.label,
        href: item.href,
        highlighted: item.highlighted,
        badge: item.badge || '',
      }));
    }
    const publicCats = filterPublicCategories(categories).slice(0, 5);
    return [
      { key: 'home', label: 'À la une', href: '/' },
      ...publicCats.map((c) => ({
        key: c.slug,
        label: formatCategoryLabel(c.slug, c.name),
        href: `/${c.slug}`,
      })),
      { key: 'podcasts', label: 'Podcasts', href: '/podcasts' },
    ];
  }, [categories, headerNav]);

  const isHome = currentPath === '/';
  const isSoutenir = currentPath === '/soutenir';
  const showDropTab = !isSoutenir && (!isHome || isScrolled);

  useEffect(() => {
    const syncNavigation = () => {
      setCurrentPath(window.location.pathname);
      setMobileMenuOpen(false);
      setSearchOpen(false);
    };
    setCurrentPath(window.location.pathname);
    document.addEventListener('astro:page-load', syncNavigation);
    document.addEventListener('astro:after-swap', syncNavigation);
    return () => {
      document.removeEventListener('astro:page-load', syncNavigation);
      document.removeEventListener('astro:after-swap', syncNavigation);
    };
  }, []);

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
      setDateShort('');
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

  useEffect(() => {
    if (!mobileMenuOpen) return;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    const focusTimer = window.setTimeout(() => {
      mobileCloseBtnRef.current?.focus();
    }, 30);
    return () => {
      document.body.style.overflow = prevOverflow;
      window.clearTimeout(focusTimer);
      mobileMenuBtnRef.current?.focus();
    };
  }, [mobileMenuOpen]);

  const isNavActive = (entry: NavEntry) => {
    if (entry.href === '/') return currentPath === '/';
    return currentPath === entry.href || currentPath.startsWith(`${entry.href}/`);
  };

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
              <span className="font-display text-[11px] sm:text-xs font-bold text-[#FAF9F6] shrink-0 tracking-[-0.01em]">
                <span className="sm:hidden">Actus</span>
                <span className="hidden sm:inline">Dernières actus</span>
              </span>

              <a
                href={activeActu.href}
                className="min-w-0 flex-1 overflow-hidden hover:text-[#FF7B6B] transition-[color] duration-150"
              >
                <span className="block truncate text-[12px] sm:text-[13px] font-medium text-white/95 leading-tight">
                  {activeActu.title}
                </span>
              </a>
            </div>

            <div className="hidden lg:flex items-center gap-5 text-xs text-white/80 shrink-0 tabular-nums">
              {dateShort && <span>{dateShort}</span>}
              <a
                href="/comprendre"
                className="font-semibold text-white hover:text-[#FF7B6B] transition-[color] duration-150"
              >
                Comprendre
              </a>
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
            <div
              ref={alcoveRef}
              aria-hidden="true"
              className="shrink-0 bg-transparent w-5 sm:w-[calc(max(0px,(100vw-1400px)/2)+32px)]"
            />

            <a
              ref={logoHitRef}
              href="/"
              aria-label="L'Assez, retour à la Une"
              className="pointer-events-auto absolute top-0 z-20 block lassez-focus"
            />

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
                {navEntries.map((entry) => {
                  const active = isNavActive(entry);
                  return (
                    <a
                      key={entry.key}
                      href={entry.href}
                      onClick={() => setMobileMenuOpen(false)}
                      aria-current={active ? 'page' : undefined}
                      className={`group relative h-full inline-flex items-center px-0.5 font-semibold tracking-[-0.01em] snap-settle-type cursor-pointer whitespace-nowrap lassez-focus ${
                        isScrolled
                          ? 'text-[12.5px] xl:text-[13px]'
                          : 'text-[13px] xl:text-[14px]'
                      } ${
                        active
                          ? 'text-[#C81700]'
                          : 'text-[#0B0B0D] hover:text-[#C81700]'
                      }`}
                    >
                      <span>{entry.label}</span>
                      {active ? (
                        <motion.span
                          layoutId="astro-zrail-indicator"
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
                    </a>
                  );
                })}
              </nav>

              <div className="flex items-center gap-1 sm:gap-2 shrink-0">
                <button
                  type="button"
                  onClick={() => setSearchOpen(true)}
                  aria-label="Rechercher dans L'Assez"
                  className="inline-flex items-center gap-1.5 min-h-[36px] px-2 text-xs sm:text-sm font-semibold text-[#0B0B0D] hover:text-[#C81700] active:scale-[0.97] transition-[color,transform] duration-150 cursor-pointer lassez-focus"
                >
                  <IconSearch size={17} stroke={2.1} aria-hidden="true" />
                  <span
                    aria-hidden={isScrolled}
                    className={`hidden lg:inline-flex items-center gap-1.5 overflow-hidden transition-[max-width,opacity] duration-200 ease-out ${
                      isScrolled
                        ? 'max-w-0 opacity-0'
                        : 'max-w-[140px] opacity-100'
                    }`}
                  >
                    <span className="hidden xl:inline">Rechercher</span>
                  </span>
                </button>

                <button
                  ref={mobileMenuBtnRef}
                  type="button"
                  onClick={() => setMobileMenuOpen(true)}
                  aria-label="Ouvrir le menu"
                  aria-expanded={mobileMenuOpen}
                  aria-controls="mobile-nav-dialog"
                  className="lg:hidden inline-flex items-center justify-center w-11 h-11 text-[#0B0B0D] hover:text-[#C81700] active:scale-[0.96] transition-[color,transform] duration-150 cursor-pointer lassez-focus"
                >
                  <IconMenu2 size={21} aria-hidden="true" />
                </button>
              </div>
            </div>
          </div>

          <div
            ref={zRailDropRef}
            className="pointer-events-none absolute top-0 right-4 sm:right-[calc(max(0px,(100vw-1400px)/2)+32px)] z-10 overflow-hidden pb-3"
          >
            <div ref={signetPhysicsRef}>
              <a
                href="/soutenir"
                aria-label="Soutenir L'Assez"
                tabIndex={showDropTab ? 0 : -1}
                className={`group relative inline-flex items-center gap-2 overflow-hidden bg-[#FF1E00] text-[#FAF9F6] h-[30px] md:h-[34px] px-3.5 md:px-4 text-xs md:text-[13px] font-bold tracking-[-0.01em] active:scale-[0.985] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#0B0B0D] transition-[transform,opacity] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] ${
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
              </a>
            </div>
          </div>
        </header>
      </div>

      <AnimatePresence>
        {mobileMenuOpen && (
          <motion.div
            id="mobile-nav-dialog"
            role="dialog"
            aria-modal="true"
            aria-label="Menu de navigation"
            initial={prefersReduced ? { opacity: 1 } : { opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#FAF9F6] text-[#0B0B0D] p-6 flex flex-col justify-between overflow-y-auto"
          >
            <div className="space-y-8">
              <div className="flex items-center justify-between border-b border-[#0B0B0D]/15 pb-4">
                <LassezStandaloneLogo height={28} />
                <button
                  ref={mobileCloseBtnRef}
                  type="button"
                  onClick={() => setMobileMenuOpen(false)}
                  aria-label="Fermer le menu"
                  className="w-10 h-10 inline-flex items-center justify-center text-[#0B0B0D] hover:text-[#C81700] active:scale-[0.96] transition-[color,transform] duration-150 cursor-pointer lassez-focus"
                >
                  <IconX size={22} aria-hidden="true" />
                </button>
              </div>

              <nav aria-label="Menu mobile" className="flex flex-col divide-y divide-[#0B0B0D]/10">
                {navEntries.map((entry) => {
                  const active = isNavActive(entry);
                  return (
                    <a
                      key={entry.key}
                      href={entry.href}
                      onClick={() => setMobileMenuOpen(false)}
                      aria-current={active ? 'page' : undefined}
                      className={`py-4 flex items-center justify-between gap-3 text-left font-display font-black text-2xl tracking-[-0.02em] ${
                        active ? 'text-[#C81700]' : 'text-[#0B0B0D]'
                      }`}
                    >
                      <span>{entry.label}</span>
                    </a>
                  );
                })}
              </nav>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-4 border-t border-[#0B0B0D]/15 pt-4">
              <a
                href="/comprendre"
                onClick={() => setMobileMenuOpen(false)}
                className="text-sm font-semibold text-[#0B0B0D]"
              >
                Comprendre
              </a>
              <a
                href="/soutenir"
                onClick={() => setMobileMenuOpen(false)}
                className="text-sm font-bold text-[#C81700]"
              >
                Soutenir L’Assez
              </a>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      <SiteSearchOverlay
        open={searchOpen}
        onClose={() => setSearchOpen(false)}
        categories={categories}
      />
    </>
  );
}
