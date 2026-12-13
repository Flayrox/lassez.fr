'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import {
  AnimatePresence,
  motion,
  useReducedMotion,
  useScroll,
  useSpring,
  useTransform,
  useVelocity,
} from 'motion/react';
import useMeasure from 'react-use-measure';
import { IconCheck, IconSearch, IconShare3 } from '@tabler/icons-react';
import { LassezWordmark } from '@/app/da-preview/components/LassezLogo';
import { OpticalDissolveButton } from '@/components/lassez-ui';

export type OpenRouteKey = 'une' | 'rubrique' | 'article' | 'podcasts';

const OPEN_NAV_ITEMS: { key: OpenRouteKey; label: string; href: string }[] = [
  { key: 'une', label: 'À la une', href: '/da-preview/sans-cadre' },
  { key: 'rubrique', label: 'Rubriques', href: '/da-preview/sans-cadre/rubrique' },
  { key: 'article', label: 'Grand Récit', href: '/da-preview/sans-cadre/article' },
  { key: 'podcasts', label: 'Podcasts', href: '/da-preview/sans-cadre/podcasts' },
];

const OPEN_RUBRIC_SHORTCUTS = [
  'Politique',
  'Société',
  'Écologie',
  'Économie',
  'Culture',
] as const;

export function VelocityCometProgress() {
  const prefersReduced = useReducedMotion();
  const [measureRef, { width }] = useMeasure();
  const { scrollYProgress, scrollY } = useScroll();
  const smoothP = useSpring(scrollYProgress, {
    stiffness: 300,
    damping: 34,
    restDelta: 0.001,
  });
  const vel = useVelocity(scrollY);
  const headX = useTransform(smoothP, (p) => p * (width || 1200));
  const cometScaleX = useTransform(vel, [-2400, 0, 2400], [3.2, 0.45, 3.2]);
  const cometOpacity = useTransform(vel, [-2400, 0, 2400], [0.95, 0.25, 0.95]);

  return (
    <div
      ref={measureRef}
      aria-hidden="true"
      className="fixed top-0 inset-x-0 z-50 h-[2px] pointer-events-none"
    >
      <motion.div
        style={{
          scaleX: prefersReduced ? scrollYProgress : smoothP,
          transformOrigin: '0% 50%',
        }}
        className="h-full w-full bg-[#0A0A0C]"
      />
      {!prefersReduced && (
        <motion.div
          style={{ x: headX }}
          className="absolute top-0 left-0 -ml-10 flex items-center"
        >
          <motion.span
            style={{
              scaleX: cometScaleX,
              opacity: cometOpacity,
              transformOrigin: '100% 50%',
              filter: 'url(#la-x-sm)',
            }}
            className="w-10 h-[2px] bg-gradient-to-r from-transparent to-[#E0241A]"
          />
          <span className="w-2.5 h-[3px] bg-[#E0241A] -skew-x-[22deg]" />
        </motion.div>
      )}
    </div>
  );
}

export function ProgressiveBlurMasthead({
  activePath = 'une',
  activeRubric,
  onSelectRubric,
  onOpenSearch,
  onJumpSupport,
}: {
  activePath?: OpenRouteKey;
  activeRubric?: string;
  onSelectRubric?: (r: string) => void;
  onOpenSearch?: () => void;
  onJumpSupport?: () => void;
}) {
  const prefersReduced = useReducedMotion();
  const [isAnimating, setIsAnimating] = useState(false);

  return (
    <header className="fixed top-0 inset-x-0 z-40">
      {/* Stacked Motion-Primitives style Progressive Blur Layers — zero solid border or rectangle */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 top-0 h-[104px]"
      >
        <div
          className="absolute inset-0 bg-[#FAF8F4]/70"
          style={{
            backdropFilter: 'blur(4px)',
            WebkitBackdropFilter: 'blur(4px)',
            maskImage: 'linear-gradient(to bottom, #000 0%, transparent 100%)',
            WebkitMaskImage:
              'linear-gradient(to bottom, #000 0%, transparent 100%)',
          }}
        />
        <div
          className="absolute inset-x-0 top-0 h-[78px] bg-[#FAF8F4]/55"
          style={{
            backdropFilter: 'blur(14px)',
            WebkitBackdropFilter: 'blur(14px)',
            maskImage: 'linear-gradient(to bottom, #000 25%, transparent 100%)',
            WebkitMaskImage:
              'linear-gradient(to bottom, #000 25%, transparent 100%)',
          }}
        />
      </div>

      <div className="relative z-10 max-w-[1400px] mx-auto px-5 sm:px-8 h-[72px] flex items-center justify-between gap-4">
        {/* Brand Wordmark */}
        <Link
          href="/da-preview/sans-cadre"
          aria-label="L'Assez — Retour à la Une"
          className="shrink-0"
        >
          <LassezWordmark height={24} />
        </Link>

        {/* Tray-less, Pill-less Open Typographic Page & Rubric Links */}
        <nav
          aria-label="Navigation de L'Assez"
          className="hidden md:flex items-center gap-5 lg:gap-6"
        >
          {OPEN_NAV_ITEMS.map((item) => {
            const active = activePath === item.key;
            return (
              <Link
                key={item.key}
                href={item.href}
                className={`relative py-1 text-xs font-semibold tracking-[-0.01em] transition-colors whitespace-nowrap ${
                  active
                    ? 'text-[#0A0A0C]'
                    : 'text-[#52525A] hover:text-[#0A0A0C]'
                }`}
              >
                <span>{item.label}</span>
                {active && (
                  <>
                    {!prefersReduced && (
                      <motion.span
                        layoutId="open-nav-wake"
                        aria-hidden="true"
                        onLayoutAnimationStart={() => setIsAnimating(true)}
                        onLayoutAnimationComplete={() => setIsAnimating(false)}
                        className="pointer-events-none absolute -bottom-1 -inset-x-4 h-[4px] bg-gradient-to-r from-[#E0241A] to-[#1830E8] transition-opacity duration-200"
                        style={{
                          filter: 'url(#la-x-md)',
                          opacity: isAnimating ? 0.95 : 0.2,
                        }}
                        transition={{ type: 'spring', stiffness: 420, damping: 30 }}
                      />
                    )}
                    <motion.span
                      layoutId="open-nav-core"
                      aria-hidden="true"
                      className="pointer-events-none absolute -bottom-1 inset-x-0 h-[2px] bg-[#E0241A]"
                      style={{
                        maskImage:
                          'linear-gradient(90deg, transparent 0%, #000 18%, #000 82%, transparent 100%)',
                        WebkitMaskImage:
                          'linear-gradient(90deg, transparent 0%, #000 18%, #000 82%, transparent 100%)',
                      }}
                      transition={
                        prefersReduced
                          ? { duration: 0 }
                          : { type: 'spring', stiffness: 460, damping: 34 }
                      }
                    />
                  </>
                )}
              </Link>
            );
          })}

          {onSelectRubric && (
            <div className="hidden xl:flex items-center gap-4 pl-4 border-l border-black/15">
              {OPEN_RUBRIC_SHORTCUTS.map((rubric) => {
                const active = activeRubric === rubric;
                return (
                  <button
                    key={rubric}
                    type="button"
                    onClick={() => onSelectRubric(rubric)}
                    className={`text-[11px] font-medium transition-colors cursor-pointer whitespace-nowrap ${
                      active
                        ? 'text-[#E0241A] font-semibold'
                        : 'text-[#52525A] hover:text-[#0A0A0C]'
                    }`}
                  >
                    {rubric}
                  </button>
                );
              })}
            </div>
          )}
        </nav>

        {/* Right Open Utilities */}
        <div className="flex items-center gap-4 shrink-0">
          {onOpenSearch ? (
            <button
              type="button"
              onClick={onOpenSearch}
              aria-label="Rechercher dans L'Assez"
              className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#0A0A0C] hover:text-[#E0241A] transition-colors cursor-pointer"
            >
              <IconSearch size={14} />
              <span className="hidden sm:inline">Rechercher</span>
              <span className="text-[11px] opacity-60">⌘K</span>
            </button>
          ) : (
            <Link
              href="/da-preview/sans-cadre/rubrique"
              className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#0A0A0C] hover:text-[#E0241A] transition-colors"
            >
              <IconSearch size={14} />
              <span className="hidden sm:inline">Archives</span>
            </Link>
          )}

          <Link
            href="/da-preview/atelier"
            className="hidden sm:inline-block text-xs font-semibold text-[#52525A] hover:text-[#0A0A0C] transition-colors"
          >
            Système UI
          </Link>

          {onJumpSupport ? (
            <OpticalDissolveButton
              label="Soutenir"
              onClick={onJumpSupport}
              className="!h-9 !px-6 !text-xs"
            />
          ) : (
            <Link
              href="/da-preview/sans-cadre#soutien"
              className="inline-flex items-center justify-center h-9 px-5 text-xs font-semibold bg-[#0A0A0C] text-white hover:bg-[#E0241A] transition-colors"
            >
              Soutenir
            </Link>
          )}
        </div>
      </div>

      {/* Mobile open sub-strip (zero boxes, fits 390px cleanly) */}
      <nav
        aria-label="Navigation mobile"
        className="relative z-10 flex md:hidden items-center justify-between px-5 pb-2.5 text-[11px] font-semibold"
      >
        {OPEN_NAV_ITEMS.map((item) => {
          const active = activePath === item.key;
          return (
            <Link
              key={item.key}
              href={item.href}
              className={active ? 'text-[#E0241A]' : 'text-[#52525A]'}
            >
              {item.label}
            </Link>
          );
        })}
      </nav>
    </header>
  );
}

const CHAPTERS = [
  { id: 'une', label: '01 Une' },
  { id: 'direct', label: '02 Direct' },
  { id: 'format', label: '03 Grand Format' },
  { id: 'edition', label: '04 Édition' },
  { id: 'audio', label: '05 Podcasts' },
  { id: 'comprendre', label: '06 Comprendre' },
  { id: 'soutien', label: '07 Soutenir' },
];

export function DissolvedBottomCompass({
  activeChapter,
  chapterMap,
  onOpenSearch,
  onNotify,
}: {
  activeChapter: string;
  chapterMap?: { id: string; label: string }[];
  onOpenSearch?: () => void;
  onNotify?: (msg: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [copied, setCopied] = useState(false);

  const sharePage = async () => {
    try {
      await navigator.clipboard.writeText(
        typeof window !== 'undefined' ? window.location.href : 'https://lassez.fr'
      );
    } catch {
      // Ignore if clipboard blocked
    }
    setCopied(true);
    onNotify?.('Lien de l’édition copié dans le presse-papier');
    setTimeout(() => setCopied(false), 1800);
  };

  const list = chapterMap ?? CHAPTERS;
  const chapterLabel =
    list.find((c) => c.id === activeChapter)?.label ?? list[0]?.label ?? '01 Une';

  return (
    <div className="fixed bottom-4 left-1/2 -translate-x-1/2 z-40 max-w-[94vw] pointer-events-auto">
      <div className="relative px-9 py-2.5 flex items-center gap-4 sm:gap-5">
        {/* Left & Right Dissolved Translucent Fluted Glass Layer — Zero Closed Frame */}
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 bg-[#FAF8F4]/80"
          style={{
            backdropFilter: 'blur(18px) saturate(135%)',
            WebkitBackdropFilter: 'blur(18px) saturate(135%)',
            maskImage:
              'linear-gradient(90deg, transparent 0%, #000 16%, #000 84%, transparent 100%)',
            WebkitMaskImage:
              'linear-gradient(90deg, transparent 0%, #000 16%, #000 84%, transparent 100%)',
          }}
        />
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 top-0 h-[1px] bg-black/20"
          style={{
            maskImage:
              'linear-gradient(90deg, transparent 0%, #000 18%, #000 82%, transparent 100%)',
            WebkitMaskImage:
              'linear-gradient(90deg, transparent 0%, #000 18%, #000 82%, transparent 100%)',
          }}
        />
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 bottom-0 h-[1px] bg-black/20"
          style={{
            maskImage:
              'linear-gradient(90deg, transparent 0%, #000 18%, #000 82%, transparent 100%)',
            WebkitMaskImage:
              'linear-gradient(90deg, transparent 0%, #000 18%, #000 82%, transparent 100%)',
          }}
        />

        {/* Active Chapter Vertical Roll */}
        <a
          href={`#${activeChapter}`}
          className="relative z-10 inline-flex items-center gap-2 text-xs font-semibold text-[#0A0A0C] whitespace-nowrap"
        >
          <span className="w-1.5 h-3 bg-[#E0241A] -skew-x-[18deg]" />
          <AnimatePresence mode="popLayout" initial={false}>
            <motion.span
              key={chapterLabel}
              initial={prefersReduced ? { opacity: 0 } : { y: 10, opacity: 0 }}
              animate={{ y: 0, opacity: 1 }}
              exit={prefersReduced ? { opacity: 0 } : { y: -10, opacity: 0 }}
              transition={{ duration: 0.2 }}
              className="tabular-nums"
            >
              {chapterLabel}
            </motion.span>
          </AnimatePresence>
        </a>

        <span aria-hidden="true" className="relative z-10 h-3 w-[1px] bg-black/20" />

        {onOpenSearch ? (
          <button
            type="button"
            onClick={onOpenSearch}
            className="relative z-10 inline-flex items-center gap-1.5 text-xs font-semibold text-[#52525A] hover:text-[#0A0A0C] transition-colors whitespace-nowrap cursor-pointer"
          >
            <IconSearch size={13} />
            <span>Index</span>
          </button>
        ) : (
          <Link
            href="/da-preview/sans-cadre/rubrique"
            className="relative z-10 inline-flex items-center gap-1.5 text-xs font-semibold text-[#52525A] hover:text-[#0A0A0C] transition-colors whitespace-nowrap"
          >
            <IconSearch size={13} />
            <span>Rubriques</span>
          </Link>
        )}

        <button
          type="button"
          onClick={sharePage}
          className="relative z-10 inline-flex items-center gap-1.5 text-xs font-semibold text-[#0A0A0C] hover:text-[#E0241A] transition-colors whitespace-nowrap cursor-pointer"
        >
          {copied ? (
            <>
              <IconCheck size={13} className="text-[#E0241A]" />
              <span className="text-[#E0241A]">Lien copié</span>
            </>
          ) : (
            <>
              <IconShare3 size={13} />
              <span>Partager</span>
            </>
          )}
        </button>
      </div>
    </div>
  );
}
