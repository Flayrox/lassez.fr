import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import {
  IconChevronLeft,
  IconChevronRight,
} from '@tabler/icons-react';
import { CesureButton } from './FinalButtons';
import { LassezApostropheWalker } from './LassezSigneEnMarche';
import type { SupportConfig } from '@/lib/types';
import { DEFAULT_FALLBACK_IMAGE } from '@/lib/site-helpers';

export interface FinalHeroArticle {
  id: string;
  category: string;
  date: string;
  author: string;
  title: string;
  excerpt: string;
  image: string;
  href: string;
  related: { label: string; href: string }[];
}

const SUPPORT_TIERS = [5, 10, 15] as const;

export function FinalHeroCarousel({
  articles,
  onSupportSelect,
  soutenirHref = '/soutenir',
  support,
}: {
  articles: FinalHeroArticle[];
  onSupportSelect?: (msg: string) => void;
  soutenirHref?: string;
  support?: SupportConfig | null;
}) {
  const showSupportCard = support?.showHomeSupportCard !== false;
  const supportMode = support?.mode ?? 'communaute';
  const prefersReduced = useReducedMotion();
  const totalSlides = Math.max(1, articles.length);
  const [idx, setIdx] = useState(0);
  const [paused, setPaused] = useState(false);
  const [progress, setProgress] = useState(0);
  const [supportTier, setSupportTier] =
    useState<(typeof SUPPORT_TIERS)[number]>(10);
  const [supportHovered, setSupportHovered] = useState(false);
  const [supportCelebrated, setSupportCelebrated] = useState(false);
  const celebrateTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const triggerCelebrate = useCallback(() => {
    setSupportCelebrated(true);
    if (celebrateTimerRef.current) clearTimeout(celebrateTimerRef.current);
    celebrateTimerRef.current = setTimeout(() => {
      setSupportCelebrated(false);
    }, 1400);
  }, []);

  useEffect(() => {
    return () => {
      if (celebrateTimerRef.current) clearTimeout(celebrateTimerRef.current);
    };
  }, []);

  const goTo = useCallback(
    (next: number) => {
      const wrapped = ((next % totalSlides) + totalSlides) % totalSlides;
      setIdx(wrapped);
      setProgress(0);
    },
    [totalSlides]
  );

  useEffect(() => {
    if (totalSlides <= 1 || paused || prefersReduced) return;
    const t = setInterval(() => {
      setProgress((prev) => {
        if (prev >= 100) {
          goTo(idx + 1);
          return 0;
        }
        return prev + 1.25;
      });
    }, 75);
    return () => clearInterval(t);
  }, [totalSlides, paused, prefersReduced, idx, goTo]);

  const activeArticle = articles[idx] ?? articles[0] ?? null;

  const previewIndices =
    totalSlides <= 1
      ? []
      : totalSlides === 2
        ? [(idx + 1) % totalSlides]
        : [(idx + 1) % totalSlides, (idx + 2) % totalSlides];

  const getPreviewItem = (slideIdx: number) => {
    const art = articles[slideIdx];
    return {
      slideIdx,
      category: art.category,
      title: art.title,
      image: art.image,
    };
  };

  const upcomingSlides = previewIndices.map(getPreviewItem);

  return (
    <div
      id="une"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
          setPaused(false);
        }
      }}
    >
      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-start">
        {/* SLIDE ACTIVE (8/12) : IMAGE DÉGAGÉE + TITRE QUI CHEVAUCHE JUSTE LE BORD BAS */}
        <div className="xl:col-span-8 space-y-4">
          {activeArticle ? (
            <div className="relative space-y-4">
              {totalSlides > 1 && (
                /* Contrôles carrousel haut-droit en ardoise (hors lien principal) */
                <div className="absolute top-3.5 right-7 z-30 flex items-center gap-1 bg-[#0B0B0D]/90 border border-white/15 px-1 py-0.5">
                  <button
                    type="button"
                    onClick={() => goTo(idx - 1)}
                    aria-label="Sujet précédent"
                    className="w-10 h-10 sm:w-8 sm:h-8 inline-flex items-center justify-center text-white/90 hover:text-white hover:bg-[#FF1E00] active:scale-95 transition-[background-color,color,transform] duration-150 cursor-pointer lassez-focus-dark"
                  >
                    <IconChevronLeft size={16} aria-hidden="true" />
                  </button>
                  <span className="px-1.5 text-xs font-semibold tabular-nums text-white">
                    0{idx + 1} / 0{totalSlides}
                  </span>
                  <button
                    type="button"
                    onClick={() => goTo(idx + 1)}
                    aria-label="Sujet suivant"
                    className="w-10 h-10 sm:w-8 sm:h-8 inline-flex items-center justify-center text-white/90 hover:text-white hover:bg-[#FF1E00] active:scale-95 transition-[background-color,color,transform] duration-150 cursor-pointer lassez-focus-dark"
                  >
                    <IconChevronRight size={15} aria-hidden="true" />
                  </button>
                </div>
              )}

              <a
                href={activeArticle.href}
                className="group/hero block lassez-focus space-y-0"
              >
                <div
                  className="relative w-full aspect-[16/10] min-h-[260px] sm:min-h-[340px] lg:h-[365px] overflow-hidden bg-[#0B0B0D] text-[#FAF9F6]"
                  style={{
                    clipPath:
                      'polygon(0 0, calc(100% - 26px) 0, 100% 26px, 100% 100%, 0 100%)',
                  }}
                >
                  <img
                    key={activeArticle.id}
                    src={activeArticle.image}
                    alt={activeArticle.title}
                    width={1200}
                    height={750}
                    fetchPriority="high"
                    onError={(e) => {
                      const img = e.currentTarget;
                      if (!img.dataset.fb) {
                        img.dataset.fb = '1';
                        img.src = DEFAULT_FALLBACK_IMAGE;
                      }
                    }}
                    className="w-full h-full object-cover object-center lassez-photo-print"
                  />
                  <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 ring-1 ring-inset ring-[#0B0B0D]/12"
                  />
                  {/* Voile léger uniquement sur le bas pour préserver la photo */}
                  <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0"
                    style={{
                      background:
                        'linear-gradient(180deg, rgba(28,35,48,0) 0%, rgba(28,35,48,0.06) 55%, rgba(28,35,48,0.42) 100%)',
                    }}
                  />

                  {totalSlides > 1 && (
                    /* Barre de progression 2px uniquement quand plusieurs slides */
                    <div
                      aria-hidden="true"
                      className="absolute bottom-0 inset-x-0 h-[2px] bg-white/20 z-30"
                    >
                      <div
                        className="h-full bg-[#FF1E00] transition-[width] duration-75 ease-linear"
                        style={{ width: `${progress}%` }}
                      />
                    </div>
                  )}
                </div>

                {/* TITRE QUI CHEVAUCHE LE BORD BAS DE LA PHOTO (2 couches de largeur strictement identique pour 0 débord & 0 jambage coupé) */}
                <div className="-mt-[0.95em] relative z-20 pr-4 sm:pr-8">
                  <div className="relative font-display font-black text-2xl sm:text-4xl lg:text-[2.45rem] leading-[1.14] tracking-[-0.03em]">
                    <div
                      aria-hidden="true"
                      className="pointer-events-none select-none absolute inset-0"
                    >
                      <span
                        className="box-decoration-clone bg-[#FAF9F6] text-transparent px-3 py-0.5"
                        style={{
                          boxDecorationBreak: 'clone',
                          WebkitBoxDecorationBreak: 'clone',
                        }}
                      >
                        {activeArticle.title}
                      </span>
                    </div>
                    <h1 className="relative z-10 text-[#0B0B0D]">
                      <span
                        className="box-decoration-clone bg-transparent px-3 py-0.5"
                        style={{
                          boxDecorationBreak: 'clone',
                          WebkitBoxDecorationBreak: 'clone',
                        }}
                      >
                        {activeArticle.title}
                      </span>
                    </h1>
                  </div>
                </div>
              </a>

              <p className="text-base leading-relaxed text-[#45454B]">
                {activeArticle.excerpt}
              </p>

              <div className="flex flex-wrap items-center justify-between gap-4 pt-1">
                <span className="text-xs font-semibold text-[#0B0B0D]">
                  <span className="text-[#C81700]">{activeArticle.category}</span>
                  {' · '}Par {activeArticle.author} · {activeArticle.date}
                </span>
                <CesureButton
                  label="Lire l’enquête"
                  href={activeArticle.href}
                  variant="primary"
                  icon="none"
                  compact
                />
              </div>

              <div className="flex flex-wrap items-center gap-x-5 gap-y-2 pt-3 border-t border-[#0B0B0D]/10 text-xs font-semibold">
                {activeArticle.related.map((rel) => (
                  <a
                    key={rel.label}
                    href={rel.href}
                    className="text-[#0B0B0D] hover:text-[#C81700] hover:underline underline-offset-4 transition-[color] duration-150"
                  >
                    {rel.label}
                  </a>
                ))}
              </div>
            </div>
          ) : null}
        </div>

        {/* FLANC DROIT (4/12) : SOUTENIR ARDOISE BLEUE AU-DESSUS + 2 PROCHAINES SLIDES DESSOUS */}
        <div className="xl:col-span-4 space-y-5">
          {/* Bloc Soutenir Ardoise Bleue (#0B0B0D) chanfreiné — pilotable depuis La Planque */}
          {showSupportCard && (
            <div
              id="soutenir-une"
              onMouseEnter={() => setSupportHovered(true)}
              onMouseLeave={() => setSupportHovered(false)}
              className="scroll-mt-24 group lassez-ink-surface text-[#FAF9F6] p-5 space-y-4"
            >
              <div className="flex items-start justify-between gap-3">
                <div className="space-y-1.5">
                  <h2 className="font-display font-black text-xl leading-[1.1] tracking-[-0.02em]">
                    {supportMode === 'qoe_tiers'
                      ? 'Soutenir le journal.'
                      : 'Suivre et partager L’Assez.'}
                  </h2>
                  <p className="text-xs leading-relaxed text-white/70">
                    {supportMode === 'qoe_tiers'
                      ? 'Ce journal vit grâce à ses lecteurs.'
                      : 'Retrouvez nos enquêtes et nos réseaux.'}
                  </p>
                </div>
                <LassezApostropheWalker
                  size={68}
                  onDark
                  mode={supportCelebrated ? 'celebrate' : 'idle'}
                  trackPointer={!supportCelebrated}
                  interactive
                  scrollReactive
                />
              </div>

              {supportMode === 'qoe_tiers' ? (
                <>
                  <div
                    role="group"
                    aria-label="Montant mensuel de soutien"
                    className="grid grid-cols-3 border border-white/20 divide-x divide-white/20"
                  >
                    {SUPPORT_TIERS.map((tier) => {
                      const selected = supportTier === tier;
                      return (
                        <button
                          key={tier}
                          type="button"
                          aria-pressed={selected}
                          onClick={() => {
                            setSupportTier(tier);
                            triggerCelebrate();
                          }}
                          className={`py-2.5 text-xs font-bold tabular-nums transition-[background-color,color,transform] duration-150 active:scale-[0.985] cursor-pointer lassez-focus-dark ${
                            selected
                              ? 'bg-[#FF1E00] text-white'
                              : 'bg-transparent text-white/85 hover:bg-white/10'
                          }`}
                        >
                          {tier} € / mois
                        </button>
                      );
                    })}
                  </div>

                  <div className="flex items-center justify-between gap-3">
                    <CesureButton
                      label={`Soutenir · ${supportTier} €`}
                      onDark
                      icon="none"
                      href={soutenirHref}
                      compact
                      onClick={() => {
                        triggerCelebrate();
                        onSupportSelect?.(`Soutien ${supportTier} € / mois sélectionné`);
                      }}
                    />
                  </div>
                </>
              ) : supportMode === 'campagne' ? (
                <div className="flex items-center justify-between gap-3 pt-1">
                  <CesureButton
                    label={support?.campaignCtaLabel || 'Participer'}
                    onDark
                    icon="none"
                    href={support?.campaignUrl || soutenirHref}
                    compact
                    onClick={triggerCelebrate}
                  />
                </div>
              ) : (
                <div className="pt-1">
                  <CesureButton
                    label="Rejoindre L’Assez"
                    onDark
                    icon="none"
                    href={soutenirHref}
                    compact
                    onClick={triggerCelebrate}
                  />
                </div>
              )}
            </div>
          )}

          {/* 2 Prochaines slides cliquables */}
          {upcomingSlides.length > 0 && (
            <div className="space-y-2.5">
              <div className="text-xs font-bold text-[#0B0B0D]">
                À suivre dans la Une
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-1 gap-3">
                {upcomingSlides.map((preview) => (
                  <button
                    key={preview.slideIdx}
                    type="button"
                    onClick={() => goTo(preview.slideIdx)}
                    className="group relative w-full h-[106px] overflow-hidden bg-[#0B0B0D] text-left text-white cursor-pointer active:scale-[0.99] transition-[transform] duration-150 lassez-focus"
                  >
                    <img
                      src={preview.image}
                      alt=""
                      width={480}
                      height={260}
                      loading="lazy"
                      onError={(e) => {
                        const img = e.currentTarget;
                        if (!img.dataset.fb) {
                          img.dataset.fb = '1';
                          img.src = DEFAULT_FALLBACK_IMAGE;
                        }
                      }}
                      className="w-full h-full object-cover opacity-65 transition-[transform,opacity] duration-300 group-hover:scale-105 group-hover:opacity-85"
                    />
                    <div
                      aria-hidden="true"
                      className="absolute inset-0"
                      style={{
                        background:
                          'linear-gradient(90deg, rgba(35,43,56,0.92) 0%, rgba(35,43,56,0.68) 70%, rgba(35,43,56,0.34) 100%)',
                      }}
                    />
                    <div className="absolute inset-0 p-3.5 pl-6 flex flex-col justify-between">
                      <div className="text-xs font-bold text-[#FF7B6B]">
                        {preview.category}
                      </div>
                      <div className="font-display font-bold text-sm leading-tight text-white line-clamp-2">
                        {preview.title}
                      </div>
                    </div>
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
