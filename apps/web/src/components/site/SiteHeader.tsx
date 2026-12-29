import React, { useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconMenu2,
  IconSearch,
  IconX,
} from '@tabler/icons-react';
import {
  LassezMastheadEngine,
  STEM_OPEN_PX,
} from '@/components/lassez/LassezMastheadEngine';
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
  const [isScrolled, setIsScrolled] = useState(false);
  const [isMobile, setIsMobile] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [actuIdx, setActuIdx] = useState(0);
  const [ribbonPaused, setRibbonPaused] = useState(false);
  const [logoHovered, setLogoHovered] = useState(false);
  const [logoPressed, setLogoPressed] = useState(false);

  const actus = (latestActus.length > 0 ? latestActus : DEFAULT_ACTUS).slice(0, 3);
  const safeActuIdx = actuIdx % Math.max(1, actus.length);
  const activeActu = actus[safeActuIdx];

  useEffect(() => {
    setActuIdx(0);
  }, [latestActus]);

  useEffect(() => {
    if (actus.length <= 1 || ribbonPaused || prefersReduced) return;
    const timer = window.setInterval(() => {
      setActuIdx((prev) => (prev + 1) % actus.length);
    }, 7000);
    return () => window.clearInterval(timer);
  }, [actus.length, ribbonPaused, prefersReduced]);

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
      const ribbonBottom = ribbonRef.current
        ? ribbonRef.current.getBoundingClientRect().bottom
        : 44 - window.scrollY;
      setIsScrolled((prev) => {
        if (!prev && ribbonBottom <= -STEM_OPEN_PX) return true;
        if (prev && ribbonBottom > -STEM_OPEN_PX + 12) return false;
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

      {/* RUBAN "DERNIÈRES ACTUS" — télex mécanique branché sur /en-continu */}
      <div
        ref={ribbonRef}
        onMouseEnter={() => setRibbonPaused(true)}
        onMouseLeave={() => setRibbonPaused(false)}
        onFocus={() => setRibbonPaused(true)}
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
            setRibbonPaused(false);
          }
        }}
        className="relative z-30 w-full bg-transparent"
      >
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

              <div className="relative min-w-0 flex-1 overflow-hidden">
                <AnimatePresence mode="wait" initial={false}>
                  <motion.a
                    key={`${safeActuIdx}-${activeActu.href}`}
                    href={activeActu.href}
                    initial={prefersReduced ? { opacity: 1, y: 0 } : { opacity: 0, y: 10 }}
                    animate={{ opacity: 1, y: 0 }}
                    exit={prefersReduced ? { opacity: 0, y: 0 } : { opacity: 0, y: -10 }}
                    transition={
                      prefersReduced
                        ? { duration: 0 }
                        : { duration: 0.18, ease: [0.22, 1, 0.36, 1] }
                    }
                    className="flex items-center gap-2 min-w-0 hover:text-[#FF7B6B] transition-[color] duration-150 lassez-focus-dark"
                  >
                    {activeActu.category?.trim().toLowerCase() === 'alerte' && (
                      <span
                        aria-hidden="true"
                        className="w-1.5 h-1.5 bg-[#FF1E00] shrink-0"
                      />
                    )}
                    {activeActu.time && (
                      <span className="text-[11px] font-bold tabular-nums text-[#FF7B6B] shrink-0">
                        {activeActu.time}
                      </span>
                    )}
                    <span className="block truncate text-[12px] sm:text-[13px] font-medium text-white/95 leading-tight">
                      {activeActu.title}
                    </span>
                  </motion.a>
                </AnimatePresence>
              </div>

              {actus.length > 1 && (
                <button
                  type="button"
                  onClick={() => setActuIdx((prev) => (prev + 1) % actus.length)}
                  aria-label="Dépêche suivante"
                  className="text-[11px] font-bold tabular-nums text-white/65 hover:text-[#FAF9F6] border border-white/15 hover:border-[#FF1E00] px-1.5 py-0.5 leading-none shrink-0 cursor-pointer transition-[color,border-color] duration-150 lassez-focus-dark"
                >
                  {safeActuIdx + 1}/{actus.length}
                </button>
              )}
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

      {/* SLOT STICKY NATIF (compositor 120fps, zéro lag JS au scroll rapide) */}
      <div
        className="sticky z-40 h-[52px] md:h-[74px] w-full pointer-events-none"
        style={{ top: `${-STEM_OPEN_PX}px` }}
      >
        <header className="relative z-40 pointer-events-none bg-transparent">
          <LassezMastheadEngine
            isScrolled={isScrolled}
            isMobile={isMobile}
            prefersReduced={prefersReduced}
            currentPath={currentPath}
            logoHovered={logoHovered}
            logoPressed={logoPressed}
            alcoveRef={alcoveRef}
            signetPhysicsRef={signetPhysicsRef}
            navRowRef={navRowRef}
            navLinksRef={navLinksRef}
            logoHitRef={logoHitRef}
            zRailDropRef={zRailDropRef}
          />

          <div className="relative z-20 w-full flex items-start">
            <div
              ref={alcoveRef}
              aria-hidden="true"
              className="shrink-0 bg-transparent w-5 sm:w-[calc(max(0px,(100vw-1400px)/2)+32px)]"
            />

            <a
              ref={logoHitRef}
              href="/"
              aria-label="L'Assez, retour à la Une"
              onMouseEnter={() => setLogoHovered(true)}
              onMouseLeave={() => {
                setLogoHovered(false);
                setLogoPressed(false);
              }}
              onPointerDown={() => setLogoPressed(true)}
              onPointerUp={() => setLogoPressed(false)}
              onPointerCancel={() => setLogoPressed(false)}
              className="pointer-events-auto absolute top-0 z-20 block lassez-focus"
            />

            <div
              ref={navRowRef}
              className="relative z-20 flex-1 min-w-0 pointer-events-auto flex items-center justify-end lg:justify-between gap-2 sm:gap-4 pl-2 lg:pl-7 xl:pl-10 pr-4 sm:pr-[calc(max(0px,(100vw-1400px)/2)+32px)]"
            >
              <nav
                ref={navLinksRef}
                aria-label="Rubriques de L'Assez"
                className="snap-settle hidden lg:flex flex-1 items-stretch justify-start min-w-0 h-full gap-0.5 xl:gap-1"
              >
                {navEntries.map((entry, idx) => {
                  const active = isNavActive(entry);
                  return (
                    <a
                      key={entry.key}
                      href={entry.href}
                      onClick={() => setMobileMenuOpen(false)}
                      aria-current={active ? 'page' : undefined}
                      className={`group relative h-full -mb-[1px] pb-[1px] inline-flex items-center px-3 xl:px-4 font-display font-extrabold text-[14px] xl:text-[15px] tracking-[-0.015em] cursor-pointer whitespace-nowrap lassez-focus ${
                        active ? 'text-[#FAF9F6]' : 'text-[#0B0B0D] hover:text-[#FAF9F6]'
                      }`}
                    >
                      {!active && idx > 0 && (
                        <span
                          aria-hidden="true"
                          className="absolute left-0 top-1/2 -translate-y-1/2 w-[1px] h-3.5 bg-[#0B0B0D]/12 group-hover:opacity-0 transition-opacity duration-150"
                        />
                      )}
                      {active ? (
                        <motion.span
                          layoutId="lassez-active-rail-tab"
                          transition={
                            prefersReduced
                              ? { duration: 0 }
                              : { type: 'spring', stiffness: 520, damping: 40 }
                          }
                          aria-hidden="true"
                          className="pointer-events-none absolute inset-0 bg-[#FF1E00]"
                          style={{
                            clipPath: 'polygon(6px 0, 100% 0, 100% 100%, 0 100%)',
                          }}
                        />
                      ) : (
                        <span
                          aria-hidden="true"
                          className="pointer-events-none absolute inset-0 overflow-hidden"
                        >
                          <span
                            className={`absolute inset-0 bg-[#0B0B0D] ${
                              prefersReduced
                                ? 'opacity-0 group-hover:opacity-100 transition-opacity duration-150'
                                : 'translate-y-full group-hover:translate-y-0 transition-[transform] duration-220 ease-[cubic-bezier(0.22,1,0.36,1)]'
                            }`}
                            style={{
                              clipPath: 'polygon(6px 0, 100% 0, 100% 100%, 0 100%)',
                            }}
                          />
                        </span>
                      )}
                      <span className="relative z-10 transition-[color] duration-150">
                        {entry.label}
                      </span>
                    </a>
                  );
                })}
              </nav>

              <div className="flex items-center gap-1 sm:gap-2 shrink-0">
                <button
                  type="button"
                  onClick={() => setSearchOpen(true)}
                  aria-label="Rechercher dans L'Assez"
                  className="group inline-flex items-center gap-1.5 min-h-[36px] px-2 text-xs sm:text-sm font-semibold text-[#0B0B0D] hover:text-[#C81700] active:scale-[0.97] transition-[color,transform] duration-150 shrink-0 whitespace-nowrap cursor-pointer lassez-focus"
                >
                  <IconSearch
                    size={17}
                    stroke={2.1}
                    aria-hidden="true"
                    className={`shrink-0 transition-[transform] duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                      prefersReduced ? '' : 'group-hover:-rotate-12'
                    }`}
                  />
                  <span className="hidden xl:inline whitespace-nowrap">
                    Rechercher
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
            className="pointer-events-none absolute top-0 right-4 sm:right-[calc(max(0px,(100vw-1400px)/2)+32px)] z-[5] overflow-hidden pl-3 pb-4"
          >
            <div ref={signetPhysicsRef}>
              <a
                href="/soutenir"
                aria-label="Soutenir L'Assez"
                tabIndex={showDropTab ? 0 : -1}
                className={`group relative inline-flex items-center gap-2 overflow-hidden bg-[#FF1E00] text-[#FAF9F6] h-[31px] md:h-[35px] px-3.5 md:px-4 text-xs md:text-[13px] font-bold tracking-[-0.015em] active:scale-[0.985] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#0B0B0D] ${
                  prefersReduced
                    ? showDropTab
                      ? 'pointer-events-auto opacity-100'
                      : 'pointer-events-none opacity-0'
                    : showDropTab
                      ? 'pointer-events-auto opacity-100 translate-y-0 transition-[transform] duration-[280ms] ease-[cubic-bezier(0.22,1,0.36,1)]'
                      : 'pointer-events-none opacity-100 -translate-y-[115%] transition-[transform] duration-[170ms] ease-[cubic-bezier(0.4,0,1,1)]'
                }`}
                style={{
                  clipPath:
                    'polygon(0 0, 100% 0, 100% 100%, 10px 100%, 0 calc(100% - 14px))',
                  boxShadow: showDropTab
                    ? 'inset 0 6px 8px -6px rgba(11, 11, 13, 0.55), 0 6px 14px rgba(11, 11, 13, 0.16)'
                    : 'none',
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
                    className={`relative block ${
                      prefersReduced
                        ? ''
                        : showDropTab
                          ? 'translate-y-0 transition-[transform] duration-[240ms] delay-[55ms] ease-[cubic-bezier(0.22,1,0.36,1)]'
                          : '-translate-y-full transition-[transform] duration-[130ms] ease-[cubic-bezier(0.4,0,1,1)]'
                    }`}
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
