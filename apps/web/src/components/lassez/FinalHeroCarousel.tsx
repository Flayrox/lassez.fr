import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import {
  IconArrowRight,
  IconChevronLeft,
  IconChevronRight,
} from '@tabler/icons-react';
import { type ButtonFamily, FinalActionButton } from './FinalButtons';
import { LassezApostropheWalker } from './LassezSigneEnMarche';
import type { SupportConfig } from '@/lib/types';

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
  buttonFamily,
  onSupportSelect,
  comprendreHref = '/da-preview/final/comprendre',
  soutenirHref = '/da-preview/soutenir',
  support,
}: {
  articles: FinalHeroArticle[];
  buttonFamily: ButtonFamily;
  onSupportSelect?: (msg: string) => void;
  comprendreHref?: string;
  soutenirHref?: string;
  support?: SupportConfig | null;
}) {
  const showSupportCard = support?.showHomeSupportCard !== false;
  const supportMode = support?.mode ?? 'communaute';
  const prefersReduced = useReducedMotion();
  const totalSlides = articles.length + 1;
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
    if (paused || prefersReduced) return;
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
  }, [paused, prefersReduced, idx, goTo]);

  const isComprendreSlide = idx === articles.length;
  const activeArticle = !isComprendreSlide ? articles[idx] : null;

  const previewIndices =
    totalSlides <= 1
      ? []
      : totalSlides === 2
        ? [(idx + 1) % totalSlides]
        : [(idx + 1) % totalSlides, (idx + 2) % totalSlides];

  const getPreviewItem = (slideIdx: number) => {
    if (slideIdx === articles.length) {
      return {
        slideIdx,
        num: `0${slideIdx + 1}`,
        category: 'Série pédagogique',
        title: 'Comprendre le système.',
        image: '/img/ministry-duotone.jpg',
      };
    }
    const art = articles[slideIdx];
    return {
      slideIdx,
      num: `0${slideIdx + 1}`,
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
    >
      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-start">
        {/* SLIDE ACTIVE (8/12) : IMAGE DÉGAGÉE + TITRE QUI CHEVAUCHE JUSTE LE BORD BAS */}
        <div className="xl:col-span-8 space-y-4">
          <div
            className="relative w-full aspect-[16/10] min-h-[260px] sm:min-h-[340px] lg:h-[365px] overflow-hidden bg-[#0B0B0D] text-[#FAF9F6]"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 26px) 0, 100% 26px, 100% 100%, 0 100%)',
            }}
          >
            {!isComprendreSlide && activeArticle ? (
              <>
                <img
                  key={activeArticle.id}
                  src={activeArticle.image}
                  alt={activeArticle.title}
                  width={1200}
                  height={750}
                  className={`w-full h-full object-cover object-center ${
                    prefersReduced ? '' : 'hero-ken-burns'
                  }`}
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
                {/* Étiquette catégorie compacte en haut à gauche */}
                <div className="absolute top-3.5 left-3.5 z-20 inline-flex items-center gap-2 bg-[#0B0B0D]/90 text-[#FAF9F6] px-2.5 py-1 text-xs font-semibold">
                  <span className="inline-block w-2 h-2 bg-[#FF7B6B]" />
                  <span>{activeArticle.category}</span>
                </div>
              </>
            ) : (
              /* Slide 4 : Comprendre le système */
              <div className="relative w-full h-full bg-[#E9E9E5] text-[#0B0B0D] flex items-center overflow-hidden p-6 sm:p-8">
                <img
                  src="/img/ministry-duotone.jpg"
                  alt="Architecture institutionnelle"
                  width={1000}
                  height={700}
                  className="hidden sm:block absolute right-0 top-0 bottom-0 w-[48%] h-full object-cover grayscale contrast-125 opacity-30"
                  style={{
                    maskImage:
                      'linear-gradient(90deg, transparent 0%, #000 50%, #000 100%)',
                    WebkitMaskImage:
                      'linear-gradient(90deg, transparent 0%, #000 50%, #000 100%)',
                  }}
                />
                <div className="relative z-10 max-w-md space-y-3">
                  <p className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#FF1E00]">
                    <span className="inline-block w-2 h-2 bg-[#FF1E00]" />
                    <span>Dossier pédagogique</span>
                  </p>
                  <h1 className="font-display font-black text-3xl sm:text-5xl leading-[0.94] tracking-[-0.035em]">
                    Comprendre le système.
                  </h1>
                  <p className="text-sm sm:text-base text-[#45454B] leading-relaxed">
                    Budget social, financement public, concentration des médias : des fiches claires pour ne plus subir l’actualité.
                  </p>
                  <div className="pt-1">
                    <FinalActionButton
                      family={buttonFamily}
                      label="Explorer Comprendre"
                      href={comprendreHref}
                      variant="primary"
                      icon="arrow"
                      compact
                    />
                  </div>
                </div>
              </div>
            )}

            {/* Contrôles carrousel haut-droit en ardoise */}
            <div className="absolute top-3.5 right-7 z-20 flex items-center gap-1 bg-[#0B0B0D]/90 border border-white/15 px-1 py-0.5">
              <button
                type="button"
                onClick={() => goTo(idx - 1)}
                aria-label="Sujet précédent"
                className="w-10 h-10 sm:w-8 sm:h-8 inline-flex items-center justify-center text-white/90 hover:text-white hover:bg-[#FF1E00] transition-[background-color,color] duration-150 cursor-pointer"
              >
                <IconChevronLeft size={16} />
              </button>
              <span className="px-1.5 text-xs font-semibold tabular-nums text-white">
                0{idx + 1} / 0{totalSlides}
              </span>
              <button
                type="button"
                onClick={() => goTo(idx + 1)}
                aria-label="Sujet suivant"
                className="w-10 h-10 sm:w-8 sm:h-8 inline-flex items-center justify-center text-white/90 hover:text-white hover:bg-[#FF1E00] transition-[background-color,color] duration-150 cursor-pointer"
              >
                <IconChevronRight size={15} />
              </button>
            </div>

            {/* Barre de progression 2px */}
            <div
              aria-hidden="true"
              className="absolute bottom-0 inset-x-0 h-[2px] bg-white/20 z-30"
            >
              <div
                className="h-full bg-[#FF1E00] transition-[width] duration-75 ease-linear"
                style={{ width: `${progress}%` }}
              />
            </div>
          </div>

          {/* TITRE QUI CHEVAUCHE UNIQUEMENT LE BORD BAS DE LA PHOTO + CHAPÔ & CTA SUR PAPIER */}
          {!isComprendreSlide && activeArticle && (
            <div className="space-y-4">
              <div className="-mt-9 sm:-mt-11 relative z-20 pr-4 sm:pr-8">
                <h1 className="font-display font-black text-2xl sm:text-4xl lg:text-[2.45rem] leading-[1.08] tracking-[-0.03em]">
                  <span
                    className="box-decoration-clone bg-[#FAF9F6] text-[#0B0B0D] px-3 py-1"
                    style={{
                      boxDecorationBreak: 'clone',
                      WebkitBoxDecorationBreak: 'clone',
                    }}
                  >
                    {activeArticle.title}
                  </span>
                </h1>
              </div>

              <p className="text-base leading-relaxed text-[#45454B]">
                {activeArticle.excerpt}
              </p>

              <div className="flex flex-wrap items-center justify-between gap-4 pt-1">
                <span className="text-xs font-semibold text-[#0B0B0D]">
                  Par {activeArticle.author} · {activeArticle.date}
                </span>
                <FinalActionButton
                  family={buttonFamily}
                  label="Lire l’enquête"
                  href={activeArticle.href}
                  variant="primary"
                  icon="arrow"
                  compact
                />
              </div>

              <div className="flex flex-wrap items-center gap-x-5 gap-y-2 pt-3 border-t border-[#0B0B0D]/10 text-xs font-semibold">
                {activeArticle.related.map((rel) => (
                  <a
                    key={rel.label}
                    href={rel.href}
                    className="text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150"
                  >
                    → {rel.label}
                  </a>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* FLANC DROIT (4/12) : SOUTENIR ARDOISE BLEUE AU-DESSUS + 2 PROCHAINES SLIDES DESSOUS */}
        <div className="xl:col-span-4 space-y-5">
          {/* Bloc Soutenir Ardoise Bleue (#0B0B0D) chanfreiné — pilotable depuis La Planque */}
          {showSupportCard && (
            <div
              id="soutenir-une"
              onMouseEnter={() => setSupportHovered(true)}
              onMouseLeave={() => setSupportHovered(false)}
              className="scroll-mt-24 group bg-[#0B0B0D] text-[#FAF9F6] p-5 space-y-4"
              style={{
                clipPath:
                  'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
              }}
            >
              <div className="flex items-start justify-between gap-3">
                <div className="space-y-1">
                  <div className="text-xs font-bold text-[#FF7B6B]">
                    Indépendance éditoriale
                  </div>
                  <h2 className="font-display font-black text-xl leading-[1.08] tracking-[-0.02em]">
                    {supportMode === 'qoe_tiers'
                      ? 'Faire vivre les enquêtes sans publicité.'
                      : 'Un média libre, sans pub ni actionnaire.'}
                  </h2>
                </div>
                <LassezApostropheWalker
                  size={68}
                  onDark
                  mode={
                    supportCelebrated
                      ? 'kick'
                      : supportHovered
                        ? 'walk'
                        : 'idle'
                  }
                  trackPointer={!supportHovered && !supportCelebrated}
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
                          onClick={() => {
                            setSupportTier(tier);
                            triggerCelebrate();
                          }}
                          className={`py-2.5 text-xs font-bold tabular-nums transition-[background-color,color] duration-150 cursor-pointer ${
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
                    <FinalActionButton
                      family={buttonFamily}
                      label={`Soutenir · ${supportTier} €`}
                      onDark
                      icon="arrow"
                      href={soutenirHref}
                      compact
                      onClick={() => {
                        triggerCelebrate();
                        onSupportSelect?.(`Soutien ${supportTier} € / mois sélectionné`);
                      }}
                    />
                    <span className="text-xs text-white/75">Sans engagement</span>
                  </div>
                </>
              ) : supportMode === 'campagne' ? (
                <div className="flex items-center justify-between gap-3 pt-1">
                  <FinalActionButton
                    family={buttonFamily}
                    label={support?.campaignCtaLabel || 'Participer'}
                    onDark
                    icon="arrow"
                    href={support?.campaignUrl || soutenirHref}
                    compact
                    onClick={triggerCelebrate}
                  />
                  <span className="text-xs text-white/75">
                    {support?.campaignNote || 'Campagne en cours'}
                  </span>
                </div>
              ) : (
                <div className="flex items-center justify-between gap-3 pt-1">
                  <FinalActionButton
                    family={buttonFamily}
                    label="Rejoindre L’Assez"
                    onDark
                    icon="arrow"
                    href={soutenirHref}
                    compact
                    onClick={triggerCelebrate}
                  />
                  <span className="text-xs text-white/75">Accès libre</span>
                </div>
              )}
            </div>
          )}

          {/* 2 Prochaines slides cliquables */}
          <div className="space-y-2.5">
            <div className="flex items-center justify-between text-xs font-bold text-[#0B0B0D]">
              <span>À suivre dans la Une</span>
              <span className="text-[#45454B] tabular-nums">
                {upcomingSlides.length} {upcomingSlides.length > 1 ? 'aperçus' : 'aperçu'}
              </span>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-1 gap-3">
              {upcomingSlides.map((preview) => (
                <button
                  key={preview.num}
                  type="button"
                  onClick={() => goTo(preview.slideIdx)}
                  className="group relative w-full h-[106px] overflow-hidden bg-[#0B0B0D] text-left text-white cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00]"
                  style={{
                    clipPath:
                      'polygon(14px 0, 100% 0, 100% 100%, 0 100%)',
                  }}
                >
                  <img
                    src={preview.image}
                    alt=""
                    width={480}
                    height={260}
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
                    <div className="flex items-center justify-between text-xs font-bold">
                      <span className="text-[#FF7B6B] tabular-nums">
                        {preview.num} · {preview.category}
                      </span>
                      <IconArrowRight
                        size={14}
                        className="text-white/85 group-hover:translate-x-1 transition-[transform] duration-200"
                      />
                    </div>
                    <div className="font-display font-bold text-sm leading-tight text-white line-clamp-2">
                      {preview.title}
                    </div>
                  </div>
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
