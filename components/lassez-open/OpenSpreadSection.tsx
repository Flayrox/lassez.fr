'use client';

import React, { useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import type { OpenHeroArticle } from './OpenHeroCarousel';

type FocaleDepth = '30s' | 'essentiel' | 'recit';

const SPREAD_STORIES: OpenHeroArticle[] = [
  {
    id: 'spread-def',
    category: 'Économie',
    readTime: '5 min',
    date: 'Aujourd’hui',
    author: 'Lucas Meyer',
    title: 'Télétravail et bureaux vides : la recomposition silencieuse de La Défense',
    excerpt:
      'Tours semi-occupées, reconversions en logements étudiants et nouveaux rythmes de semaine dans le premier quartier d’affaires européen.',
    image: '/da-preview/img/paris-defense.jpg',
  },
  {
    id: 'spread-fest',
    category: 'Culture',
    readTime: '4 min',
    date: 'Aujourd’hui',
    author: 'Clara Vasseur',
    title: 'Festivals indépendants : la carte culturelle qui résiste loin des métropoles',
    excerpt:
      'Face à la concentration des grands tourneurs, des dizaines d’événements associatifs réinventent les programmations locales à taille humaine.',
    image: '/da-preview/img/hero-collage.jpg',
  },
  {
    id: 'spread-tps',
    category: 'Société',
    readTime: '8 min',
    date: 'Hier',
    author: 'Propos recueillis · Nadia Benali',
    title: '« Réduire la semaine de travail change d’abord notre rapport au temps »',
    excerpt:
      'Trois ans après les premiers retours de la semaine en quatre jours dans les PME françaises, entretien avec la sociologue Nadia Benali.',
    image: '/da-preview/img/ministry-duotone.jpg',
  },
  {
    id: 'spread-train',
    category: 'Mobilité · Écologie',
    readTime: '6 min',
    date: 'Aujourd’hui',
    author: 'Camille Laurent',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    excerpt:
      'Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes saturés par les travaux : état des lieux d’une promesse climatique sous-équipée.',
    image: '/da-preview/img/hero-collage.jpg',
  },
];

export function OpenSpreadSection({
  onSelectArticle,
}: {
  onSelectArticle: (article: OpenHeroArticle) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [depth, setDepth] = useState<FocaleDepth>('essentiel');
  const [parted, setParted] = useState(false);

  const depthOptions: Array<{ id: FocaleDepth; label: string }> = [
    { id: '30s', label: 'En 30 secondes' },
    { id: 'essentiel', label: 'L’Essentiel' },
    { id: 'recit', label: 'Grand Récit' },
  ];

  return (
    <section
      id="format"
      className="w-full bg-[#FAF8F4] text-[#0A0A0C] py-16 sm:py-24"
    >
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 space-y-12">
        {/* Open Typographic Section Header + La Focale Switcher (ZERO boxes) */}
        <div className="flex flex-wrap items-end justify-between gap-6 border-b border-black/15 pb-5">
          <div className="space-y-1.5">
            <div className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>La Feuille Ouverte</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.035em]">
              Aujourd’hui dans L’Assez.
            </h2>
          </div>

          <div
            role="tablist"
            aria-label="Profondeur de lecture La Focale"
            className="flex items-center gap-6"
          >
            <span className="hidden sm:inline text-xs text-[#52525A]">
              Focale :
            </span>
            {depthOptions.map((opt) => {
              const active = depth === opt.id;
              return (
                <button
                  key={opt.id}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => setDepth(opt.id)}
                  className={`relative pb-1.5 text-sm font-semibold transition-colors cursor-pointer ${
                    active
                      ? 'text-[#0A0A0C]'
                      : 'text-[#52525A] hover:text-[#0A0A0C]'
                  }`}
                >
                  <span>{opt.label}</span>
                  {active && (
                    <motion.span
                      layoutId="focale-underline"
                      aria-hidden="true"
                      className="absolute left-0 right-0 bottom-0 h-[2px] bg-[#E0241A]"
                      transition={
                        prefersReduced
                          ? { duration: 0 }
                          : { type: 'spring', stiffness: 420, damping: 34 }
                      }
                    />
                  )}
                </button>
              );
            })}
          </div>
        </div>

        {/* Depth Views — Zero Boxed Cards */}
        <AnimatePresence mode="wait">
          {depth === '30s' && (
            <motion.div
              key="view-30s"
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -8 }}
              transition={{ duration: 0.2 }}
              className="divide-y divide-black/10 max-w-4xl"
            >
              {SPREAD_STORIES.map((story) => (
                <button
                  key={story.id}
                  type="button"
                  onClick={() => onSelectArticle(story)}
                  className="w-full py-6 grid grid-cols-1 sm:grid-cols-[120px_1fr] gap-2 sm:gap-8 text-left group cursor-pointer"
                >
                  <div className="space-y-0.5">
                    <div className="text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                      {story.category}
                    </div>
                    <div className="text-xs text-[#52525A] tabular-nums">
                      {story.readTime}
                    </div>
                  </div>
                  <div className="space-y-1.5">
                    <h3 className="font-display font-black text-xl sm:text-2xl leading-[1.08] tracking-[-0.025em] group-hover:text-[#E0241A] transition-colors">
                      {story.title}
                    </h3>
                    <p className="text-sm sm:text-base text-[#52525A] leading-relaxed">
                      {story.excerpt}
                    </p>
                  </div>
                </button>
              ))}
            </motion.div>
          )}

          {depth === 'essentiel' && (
            <motion.div
              key="view-essentiel"
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -8 }}
              transition={{ duration: 0.22 }}
              className="grid grid-cols-1 md:grid-cols-12 gap-x-8 lg:gap-x-10 gap-y-14 items-start"
            >
              {/* Col 1-5: Raw Portrait 4:5 Photo with 22° Shutter-Scan Reveal */}
              <article
                onClick={() => onSelectArticle(SPREAD_STORIES[0])}
                className="md:col-span-5 group cursor-pointer space-y-4"
              >
                <motion.figure
                  initial={
                    prefersReduced
                      ? { opacity: 1 }
                      : {
                          clipPath: 'polygon(0 0, 12% 0, 0% 100%, 0 100%)',
                        }
                  }
                  whileInView={
                    prefersReduced
                      ? { opacity: 1 }
                      : {
                          clipPath: 'polygon(0 0, 112% 0, 100% 100%, -12% 100%)',
                        }
                  }
                  viewport={{ once: true, amount: 0.05 }}
                  transition={{ duration: 0.55, ease: [0.22, 1, 0.36, 1] }}
                  className="relative aspect-[4/5] w-full overflow-hidden bg-[#0A0A0C]"
                >
                  <img
                    src={SPREAD_STORIES[0].image}
                    alt={SPREAD_STORIES[0].title}
                    className="w-full h-full object-cover transition-transform duration-700 ease-out group-hover:scale-[1.03]"
                  />
                </motion.figure>

                <div className="space-y-2.5 pt-1">
                  <div className="flex items-center gap-3 text-xs">
                    <span className="font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                      {SPREAD_STORIES[0].category}
                    </span>
                    <span className="text-[#52525A] tabular-nums">
                      {SPREAD_STORIES[0].readTime}
                    </span>
                  </div>
                  <h3 className="font-display font-black text-2xl sm:text-3xl leading-[1.04] tracking-[-0.03em] group-hover:text-[#E0241A] transition-colors">
                    {SPREAD_STORIES[0].title}
                  </h3>
                  <p className="text-sm sm:text-base text-[#52525A] leading-relaxed">
                    {SPREAD_STORIES[0].excerpt}
                  </p>
                  <div className="text-xs font-medium text-[#52525A] pt-1">
                    {SPREAD_STORIES[0].author} · Lire →
                  </div>
                </div>
              </article>

              {/* Col 6-9: Staggered Photo-less Statement Column with Media-Between-Text Headline */}
              <article
                onMouseEnter={() => setParted(true)}
                onMouseLeave={() => setParted(false)}
                onClick={() => onSelectArticle(SPREAD_STORIES[1])}
                className="md:col-span-4 md:mt-16 border-l-[3px] border-[#E0241A] pl-5 sm:pl-6 space-y-5 cursor-pointer group"
              >
                <div className="flex items-center gap-3 text-xs">
                  <span className="font-bold uppercase tracking-[0.06em] text-[#0A0A0C]">
                    Culture · Chronique
                  </span>
                  <span className="text-[#52525A] tabular-nums">4 min</span>
                </div>

                {/* Fancy Components Media Between Text Headline */}
                <h3 className="font-display font-black text-3xl sm:text-[2.15rem] leading-[1.04] tracking-[-0.03em] text-[#0A0A0C]">
                  <span>Festivals </span>
                  <motion.span
                    aria-hidden="true"
                    animate={{
                      width: parted && !prefersReduced ? 84 : 0,
                      marginLeft: parted && !prefersReduced ? 6 : 0,
                      marginRight: parted && !prefersReduced ? 6 : 0,
                      opacity: parted && !prefersReduced ? 1 : 0,
                    }}
                    transition={{ type: 'spring', stiffness: 320, damping: 28 }}
                    className="inline-block align-middle h-9 overflow-hidden"
                  >
                    <img
                      src={SPREAD_STORIES[1].image}
                      alt=""
                      className="w-[84px] h-9 object-cover"
                    />
                  </motion.span>
                  <span className="text-[#E0241A]">indépendants</span>
                  <span> : la carte culturelle qui résiste loin des métropoles</span>
                </h3>

                <p className="text-base text-[#52525A] leading-relaxed">
                  {SPREAD_STORIES[1].excerpt}
                </p>

                <div className="text-xs font-semibold text-[#0A0A0C] group-hover:text-[#E0241A] transition-colors">
                  Clara Vasseur · Survolez le titre ou cliquez pour lire →
                </div>
              </article>

              {/* Col 10-12: Uncropped 1:1 Monochrome Interview Column */}
              <article
                onClick={() => onSelectArticle(SPREAD_STORIES[2])}
                className="md:col-span-3 space-y-4 cursor-pointer group"
              >
                <figure className="aspect-square w-full overflow-hidden bg-[#0A0A0C]">
                  <img
                    src={SPREAD_STORIES[2].image}
                    alt={SPREAD_STORIES[2].title}
                    className="w-full h-full object-cover grayscale contrast-125 transition-transform duration-500 ease-out group-hover:scale-[1.04]"
                  />
                </figure>

                <div className="space-y-2">
                  <div className="flex items-center gap-2 text-xs">
                    <span className="font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                      Entretien
                    </span>
                    <span className="text-[#52525A] tabular-nums">8 min</span>
                  </div>
                  <h3 className="font-display font-black text-xl leading-[1.06] tracking-[-0.025em] group-hover:text-[#E0241A] transition-colors">
                    {SPREAD_STORIES[2].title}
                  </h3>
                  <p className="text-xs sm:text-sm text-[#52525A] leading-relaxed">
                    {SPREAD_STORIES[2].excerpt}
                  </p>
                </div>
              </article>
            </motion.div>
          )}

          {depth === 'recit' && (
            <motion.div
              key="view-recit"
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -8 }}
              transition={{ duration: 0.22 }}
              className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-start"
            >
              <div className="lg:col-span-5 space-y-4">
                <figure className="aspect-[4/3] w-full overflow-hidden bg-[#0A0A0C]">
                  <img
                    src={SPREAD_STORIES[3].image}
                    alt={SPREAD_STORIES[3].title}
                    className="w-full h-full object-cover"
                  />
                </figure>
                <div className="text-xs text-[#52525A]">
                  Photographie : Ligne Paris–Briançon, archive documentaire L’Assez.
                </div>
              </div>

              <div className="lg:col-span-4 space-y-4">
                <div className="text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                  Grand Récit · {SPREAD_STORIES[3].readTime}
                </div>
                <h3 className="font-display font-black text-3xl leading-[1.02] tracking-[-0.03em]">
                  {SPREAD_STORIES[3].title}
                </h3>
                <p className="text-base text-[#0A0A0C] leading-[1.68]">
                  À mesure que les voyageurs redécouvrent le trajet nocturne vers les Alpes ou les Pyrénées, la réalité matérielle rattrape les annonces : matériel roulant rare, sillons nocturnes absorbés par la maintenance et fiscalité asymétrique face au kérosène.
                </p>
                <button
                  type="button"
                  onClick={() => onSelectArticle(SPREAD_STORIES[3])}
                  className="text-sm font-semibold text-[#E0241A] underline underline-offset-4 cursor-pointer"
                >
                  Ouvrir le récit complet →
                </button>
              </div>

              {/* Open Right-Margin Print Marginalia (zero card or tooltip) */}
              <aside className="lg:col-span-3 lg:border-l lg:border-black/15 lg:pl-6 space-y-4 text-sm">
                <div className="text-xs font-bold uppercase tracking-[0.06em] text-[#0A0A0C]">
                  Note de marge
                </div>
                <p className="text-[#52525A] leading-relaxed">
                  <strong className="text-[#0A0A0C]">145 voitures-lits :</strong> c’est l’ensemble du parc en service aujourd’hui sur le réseau national, soit quatre fois moins qu’en 2005.
                </p>
                <p className="text-[#52525A] leading-relaxed">
                  <strong className="text-[#0A0A0C]">Sillon horaire :</strong> créneau de passage acheté par un opérateur pour faire circuler un train entre deux gares à une heure donnée.
                </p>
              </aside>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </section>
  );
}
