'use client';

import React, { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconArrowRight, IconCheck, IconQuote } from '@tabler/icons-react';

export interface ArticleChapter {
  id: string;
  num: string;
  title: string;
  image: string;
  caption: string;
  credit: string;
  minutes: string;
  summaryPoints: string[];
}

export interface MarginaliaTerm {
  id: string;
  term: string;
  chapterId: string;
  definition: string;
  figure: string;
}

const CHAPTERS: ArticleChapter[] = [
  {
    id: 'chapitre-01',
    num: '01',
    title: 'Quais déserts, sillons verrouillés',
    image: '/da-preview/img/hero-collage.jpg',
    caption: 'Gare d’Austerlitz, 21h42 : l’embarquement reste concentré sur une poignée de quais non rénovés.',
    credit: 'Photographie L’Assez / Paris XIIIe',
    minutes: '2 min',
    summaryPoints: [
      'À peine 6 liaisons de nuit régulières circulent encore au départ de Paris, contre plus de vingt au début des années 2000.',
      'Les travaux de régénération nocturne ferment chaque semaine certains corridors clés entre 22h et 5h.',
    ],
  },
  {
    id: 'chapitre-02',
    num: '02',
    title: 'L’équation tarifaire des péages',
    image: '/da-preview/img/ministry-duotone.jpg',
    caption: 'Dans les arbitrages budgétaires de Bercy, le tarif d’accès au rail pèse trois fois plus lourd que la taxe kérosène.',
    credit: 'Archive éditoriale / Ministère',
    minutes: '2 min',
    summaryPoints: [
      'Les péages versés à SNCF Réseau absorbent jusqu’à 38 % du coût d’exploitation d’un train couchettes.',
      'Pendant ce temps, le kérosène des vols intérieurs demeure exonéré de TICPE sur la quasi-totalité des trajets européens.',
    ],
  },
  {
    id: 'chapitre-03',
    num: '03',
    title: 'La pénurie de matériel couchettes',
    image: '/da-preview/img/paris-defense.jpg',
    caption: 'En attendant la livraison des nouvelles voitures à l’horizon 2029, l’exploitation repose sur des rames Corail reconditionnées.',
    credit: 'Reportage terrain / Île-de-France',
    minutes: '2 min',
    summaryPoints: [
      'Seules 129 voitures Corail nuit rénovées composent aujourd’hui le parc national en service actif.',
      'L’appel d’offres européen pour 180 voitures neuves accuse déjà vingt-quatre mois de glissement industriel.',
    ],
  },
  {
    id: 'chapitre-04',
    num: '04',
    title: 'Le modèle Nightjet à l’épreuve',
    image: '/da-preview/img/hero-collage.jpg',
    caption: 'Entre Vienne et Paris, les rames autrichiennes composent avec la diversité des tensions électriques frontalières.',
    credit: 'Enquête ferroviaire européenne',
    minutes: '1 min',
    summaryPoints: [
      'L’opérateur autrichien ÖBB prouve qu’une ligne de nuit fiable dépasse 78 % de remplissage annuel.',
      'Mais la fragmentation des signalisations nationales oblige à interrompre la liaison dès qu’un corridor allemand ferme.',
    ],
  },
  {
    id: 'chapitre-05',
    num: '05',
    title: 'Rouvrir le ciel ferroviaire d’ici 2030',
    image: '/da-preview/img/ministry-duotone.jpg',
    caption: 'Sans péréquation claire ni réallocation des créneaux de fret et travaux, la promesse reste suspendue.',
    credit: 'Synthèse L’Assez',
    minutes: '1 min',
    summaryPoints: [
      'Une baisse ciblée de 50 % des péages nocturnes coûterait moins que le maintien des niches fiscales aériennes régionales.',
    ],
  },
];

const MARGINALIA_TERMS: Record<string, MarginaliaTerm> = {
  sillon: {
    id: 'sillon',
    term: 'Sillon horaire',
    chapterId: 'chapitre-01',
    figure: '22h00 — 05h30',
    definition:
      'Droit de passage attribué à un train sur une portion précise du réseau à une heure donnée. La nuit, ces sillons sont prioritairement réservés aux chantiers de maintenance.',
  },
  peage: {
    id: 'peage',
    term: 'Péage ferroviaire',
    chapterId: 'chapitre-02',
    figure: '14,80 € / train-km',
    definition:
      'Redevance payée au gestionnaire d’infrastructure pour chaque kilomètre parcouru. Sur 800 km, elle grève lourdement la rentabilité des trains à faible capacité assise.',
  },
  voiturelit: {
    id: 'voiturelit',
    term: 'Voiture-lit',
    chapterId: 'chapitre-03',
    figure: '180 caisses neuves',
    definition:
      'Voiture dotée de compartiments fermés avec vrais lits et sanitaires, distincte des voitures-couchettes à six places. Aucune n’a été commandée neuve en France depuis 1988.',
  },
};

const PROLONGATION_LINKS = [
  {
    index: '01',
    rubric: 'Dossier complet',
    title: 'Explorer la rubrique Écologie & Société',
    href: '/da-preview/sans-cadre/rubrique',
    image: '/da-preview/img/paris-defense.jpg',
  },
  {
    index: '02',
    rubric: 'Studio Audio',
    title: 'Écouter l’entretien : Le rail sous tension',
    href: '/da-preview/sans-cadre/podcasts',
    image: '/da-preview/img/ministry-duotone.jpg',
  },
  {
    index: '03',
    rubric: 'Édition du jour',
    title: 'Revenir à la Une Sans Cadre',
    href: '/da-preview/sans-cadre',
    image: '/da-preview/img/hero-collage.jpg',
  },
];

export const ARTICLE_CHAPTER_NAV = CHAPTERS.map((c) => ({
  id: c.id,
  label: `${c.num} ${c.title.split(',')[0]}`,
}));

export function OpenArticleExperience({
  onChapterChange,
}: {
  onChapterChange?: (chapterId: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [mode, setMode] = useState<'full' | '30s'>('full');
  const [activeChapter, setActiveChapter] = useState<string>('chapitre-01');
  const [activeTermId, setActiveTermId] = useState<string>('sillon');
  const [quotedId, setQuotedId] = useState<string | null>(null);
  const [hoveredMenu, setHoveredMenu] = useState<string | null>(null);

  const chapterRefs = useRef<Record<string, HTMLElement | null>>({});

  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            const id = entry.target.getAttribute('data-chapter-id');
            if (id) {
              setActiveChapter(id);
              onChapterChange?.(id);
            }
          }
        }
      },
      { rootMargin: '-32% 0px -48% 0px', threshold: 0.05 }
    );

    Object.values(chapterRefs.current).forEach((el) => {
      if (el) observer.observe(el);
    });

    return () => observer.disconnect();
  }, [mode, onChapterChange]);

  const activeChapterIndex = CHAPTERS.findIndex((c) => c.id === activeChapter);
  const currentChapterObj = CHAPTERS[activeChapterIndex >= 0 ? activeChapterIndex : 0];
  const currentTerm = MARGINALIA_TERMS[activeTermId] ?? MARGINALIA_TERMS.sillon;

  const copyQuote = async (id: string, text: string) => {
    try {
      await navigator.clipboard.writeText(`« ${text} » — L’Assez, Camille Laurent`);
    } catch {
      // Ignore clipboard failures
    }
    setQuotedId(id);
    setTimeout(() => setQuotedId((prev) => (prev === id ? null : prev)), 2200);
  };

  const scrollToChapter = (id: string) => {
    const target = chapterRefs.current[id];
    if (target) {
      target.scrollIntoView({ behavior: prefersReduced ? 'auto' : 'smooth', block: 'start' });
    }
  };

  const renderGlossaryWord = (termKey: keyof typeof MARGINALIA_TERMS, label: string) => {
    const isActive = activeTermId === termKey;
    return (
      <button
        type="button"
        onClick={() => setActiveTermId(termKey)}
        className={`inline font-medium underline decoration-dotted decoration-2 underline-offset-4 transition-colors cursor-pointer ${
          isActive
            ? 'text-[#E0241A] decoration-[#E0241A]'
            : 'text-[#0A0A0C] decoration-[#E0241A]/55 hover:text-[#E0241A]'
        }`}
      >
        {label}
      </button>
    );
  };

  return (
    <div className="bg-[#FAF8F4] text-[#0A0A0C]">
      {/* 1. OPEN EDITORIAL OPENING HEADER — Zero Box */}
      <header className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-10 sm:pt-14 pb-8 border-b border-black/15">
        <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
          <div className="flex flex-wrap items-center gap-3 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
            <span>Enquête Grand Récit</span>
            <span className="text-black/30">·</span>
            <span className="text-[#52525A]">Mobilité &amp; Écologie</span>
            <span className="text-black/30">·</span>
            <span className="text-[#52525A]">Lecture 8 min</span>
          </div>

          {/* La Focale d'Article — Bare Typographic Ink Wipe Switch */}
          <div
            role="tablist"
            aria-label="Focale de lecture"
            className="inline-flex items-center gap-6"
          >
            {[
              { id: 'full' as const, label: 'Texte intégral' },
              { id: '30s' as const, label: 'En 30 secondes' },
            ].map((item) => {
              const selected = mode === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  onClick={() => setMode(item.id)}
                  className={`relative pb-1.5 text-xs font-bold tracking-[0.02em] transition-colors cursor-pointer ${
                    selected ? 'text-[#0A0A0C]' : 'text-[#52525A] hover:text-[#0A0A0C]'
                  }`}
                >
                  <span>{item.label}</span>
                  {selected && (
                    <motion.span
                      layoutId="article-focale-line"
                      aria-hidden="true"
                      className="absolute inset-x-0 bottom-0 h-[2px] bg-[#E0241A]"
                      transition={
                        prefersReduced
                          ? { duration: 0 }
                          : { type: 'spring', stiffness: 460, damping: 32 }
                      }
                    />
                  )}
                </button>
              );
            })}
          </div>
        </div>

        <h1 className="font-display font-black text-4xl sm:text-6xl lg:text-[4.6rem] leading-[0.95] tracking-[-0.04em] max-w-5xl">
          Trains de nuit : pourquoi la relance cale encore face à l’aérien
        </h1>

        <div className="mt-6 flex flex-wrap items-baseline justify-between gap-4 text-sm text-[#52525A]">
          <p className="max-w-2xl text-base sm:text-lg leading-relaxed text-[#0A0A0C]/85">
            Rames vieillissantes, redevances ferroviaires en hausse et créneaux nocturnes absorbés par la maintenance : état des lieux d’une promesse climatique attendue mais bloquée dans les aiguillages.
          </p>
          <div className="text-xs font-semibold shrink-0">
            Par <span className="text-[#0A0A0C]">Camille Laurent</span> · Publié le 13 décembre
          </div>
        </div>
      </header>

      {/* 2. MINIMAP MARGINALE (Desktop Right Edge, Zero Box) */}
      <aside
        aria-label="Minimap des chapitres"
        className="hidden xl:flex fixed right-6 top-1/2 -translate-y-1/2 z-30 flex-col items-end gap-3.5"
      >
        {CHAPTERS.map((chap, idx) => {
          const isActive = chap.id === activeChapter;
          const isPast = idx < activeChapterIndex;
          return (
            <button
              key={chap.id}
              type="button"
              onClick={() => scrollToChapter(chap.id)}
              className="group flex items-center gap-2.5 cursor-pointer text-right"
              aria-label={`Aller au chapitre ${chap.num} : ${chap.title}`}
            >
              <span
                className={`text-[11px] font-semibold tracking-[-0.01em] transition-all duration-200 max-w-[140px] truncate ${
                  isActive
                    ? 'opacity-100 text-[#E0241A]'
                    : 'opacity-0 group-hover:opacity-100 text-[#52525A]'
                }`}
              >
                {chap.num} · {chap.title.split(',')[0]}
              </span>
              <span
                className={`block h-[2px] transition-all duration-300 ${
                  isActive
                    ? 'w-7 bg-[#E0241A]'
                    : isPast
                      ? 'w-4 bg-[#0A0A0C]/60 group-hover:w-6'
                      : 'w-3 bg-black/20 group-hover:w-5 group-hover:bg-black/45'
                }`}
              />
            </button>
          );
        })}
      </aside>

      {/* 3. DOUBLE-FLUX SCINDÉ FLUIDE (Sticky Left Photo Shutter + Right Open Prose + Live Marginalia) */}
      <section className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-10 pb-20">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-start">
          {/* Left Sticky Fluid Photo Column (Zero box, edge-to-edge shutter clip-path transitions) */}
          <div className="lg:col-span-5 lg:sticky lg:top-[84px] lg:self-start space-y-5">
            <div className="relative aspect-[4/5] w-full overflow-hidden bg-[#0A0A0C]">
              {CHAPTERS.map((chap, idx) => {
                const isRevealed = idx <= (activeChapterIndex >= 0 ? activeChapterIndex : 0);
                return (
                  <div
                    key={chap.id}
                    className="absolute inset-0 transition-[clip-path] duration-700"
                    style={{
                      zIndex: idx + 1,
                      transitionTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)',
                      clipPath: isRevealed
                        ? 'inset(0% 0% 0% 0%)'
                        : 'inset(100% 0% 0% 0%)',
                    }}
                  >
                    <img
                      src={chap.image}
                      alt={chap.caption}
                      className="w-full h-full object-cover"
                    />
                    <div
                      aria-hidden="true"
                      className="absolute inset-x-0 bottom-0 h-28 bg-gradient-to-t from-[#0A0A0C]/80 to-transparent"
                    />
                  </div>
                );
              })}

              {/* Floating bare counter in bottom left of image */}
              <div className="absolute bottom-4 left-5 right-5 z-20 flex items-baseline justify-between gap-4 text-white">
                <span className="font-display font-black text-3xl tracking-[-0.04em] tabular-nums">
                  {currentChapterObj.num}
                </span>
                <span className="text-[11px] font-medium text-white/80">
                  {currentChapterObj.credit}
                </span>
              </div>
            </div>

            <p className="text-xs leading-relaxed text-[#52525A] border-l-2 border-[#E0241A] pl-3">
              {currentChapterObj.caption}
            </p>

            {/* Note de Marge Vivante (Desktop Sticky Margin Readout — Zero Card/Border) */}
            <div className="hidden lg:block pt-5 border-t border-black/15">
              <div className="flex items-baseline justify-between gap-3 mb-2">
                <span className="text-[11px] font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                  Note de marge active
                </span>
                <span className="text-xs font-bold tabular-nums text-[#0A0A0C]">
                  {currentTerm.figure}
                </span>
              </div>
              <AnimatePresence mode="wait">
                <motion.div
                  key={currentTerm.id}
                  initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
                  transition={{ duration: 0.22 }}
                  className="space-y-1.5"
                >
                  <div className="font-display font-black text-xl tracking-[-0.02em]">
                    {currentTerm.term}
                  </div>
                  <p className="text-xs leading-relaxed text-[#52525A]">
                    {currentTerm.definition}
                  </p>
                </motion.div>
              </AnimatePresence>
            </div>
          </div>

          {/* Right Open Editorial Prose Column (max 65ch, pure typography) */}
          <div className="lg:col-span-7 lg:pl-6 xl:pl-10 xl:pr-14">
            <AnimatePresence mode="wait">
              {mode === '30s' ? (
                <motion.div
                  key="mode-30s"
                  initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -10 }}
                  transition={{ duration: 0.26 }}
                  className="max-w-[65ch] space-y-10"
                >
                  <div className="border-l-2 border-[#E0241A] pl-5 space-y-2">
                    <div className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                      Focale synthétique · L’essentiel en 30 secondes
                    </div>
                    <p className="font-display font-black text-2xl sm:text-3xl tracking-[-0.02em] leading-tight">
                      Les cinq nœuds qui freinent la renaissance du train de nuit français.
                    </p>
                  </div>

                  {/* Bare Typographic Figures */}
                  <div className="grid grid-cols-3 gap-6 py-6 border-y border-black/15">
                    <div>
                      <div className="font-display font-black text-3xl sm:text-4xl text-[#E0241A] tabular-nums">
                        38 %
                      </div>
                      <div className="text-xs text-[#52525A] mt-1">
                        Part des péages dans le coût d’un train
                      </div>
                    </div>
                    <div>
                      <div className="font-display font-black text-3xl sm:text-4xl tabular-nums">
                        129
                      </div>
                      <div className="text-xs text-[#52525A] mt-1">
                        Voitures couchettes en service réel
                      </div>
                    </div>
                    <div>
                      <div className="font-display font-black text-3xl sm:text-4xl text-[#1830E8] tabular-nums">
                        78 %
                      </div>
                      <div className="text-xs text-[#52525A] mt-1">
                        Remplissage moyen du modèle autrichien
                      </div>
                    </div>
                  </div>

                  <div className="divide-y divide-black/10">
                    {CHAPTERS.map((chap) => (
                      <div
                        key={chap.id}
                        ref={(el) => {
                          chapterRefs.current[chap.id] = el;
                        }}
                        data-chapter-id={chap.id}
                        className="py-6 space-y-3"
                      >
                        <div className="flex items-baseline gap-3">
                          <span className="font-display font-black text-sm text-[#E0241A] tabular-nums">
                            {chap.num}
                          </span>
                          <h2 className="font-display font-black text-xl tracking-[-0.02em]">
                            {chap.title}
                          </h2>
                        </div>
                        <ul className="space-y-2 text-base leading-relaxed text-[#0A0A0C]/85">
                          {chap.summaryPoints.map((pt, i) => (
                            <li key={i} className="flex items-start gap-2.5">
                              <span className="mt-2.5 h-1.5 w-1.5 bg-[#E0241A] shrink-0" />
                              <span>{pt}</span>
                            </li>
                          ))}
                        </ul>
                      </div>
                    ))}
                  </div>
                </motion.div>
              ) : (
                <motion.div
                  key="mode-full"
                  initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -10 }}
                  transition={{ duration: 0.26 }}
                  className="max-w-[65ch] space-y-14 text-lg leading-[1.78] text-[#0A0A0C]"
                >
                  {/* Chapter 01 */}
                  <section
                    id="chapitre-01"
                    ref={(el) => {
                      chapterRefs.current['chapitre-01'] = el;
                    }}
                    data-chapter-id="chapitre-01"
                    className="space-y-5 scroll-mt-24"
                  >
                    <div className="flex items-baseline justify-between border-b border-black/15 pb-3">
                      <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                        01 · Quais déserts, sillons verrouillés
                      </h2>
                      <span className="text-xs font-semibold text-[#52525A]">
                        2 min
                      </span>
                    </div>

                    <p>
                      Chaque soir à 21h42, le même rituel se répète sous la verrière d’Austerlitz. Des voyageurs chargés de sacs de randonnée et de vélos pliants convergent vers la voie 7 pour embarquer vers Briançon, Latour-de-Carol ou Toulouse. La demande n’a jamais été aussi forte : dès l’ouverture des ventes printanières, les compartiments couchettes affichent complet en moins de quarante-huit heures.
                    </p>

                    <p>
                      Pourtant, l’offre stagne dangereusement. Pour faire circuler un train entre Paris et la Côte d’Azur au cœur de la nuit, l’opérateur doit obtenir un{' '}
                      {renderGlossaryWord('sillon', 'sillon horaire')} continu entre vingt-deux heures et sept heures du matin. Or ces mêmes heures correspondent aux fenêtres prioritaires de régénération du réseau vieillissant, fermant régulièrement des axes entiers sans itinéraire alternatif électrifié.
                    </p>
                  </section>

                  {/* SVG Highlighter Pull-Quote #1 */}
                  <blockquote className="py-4 pl-6 border-l-2 border-[#E0241A] space-y-3">
                    <p className="font-display font-black text-2xl sm:text-3xl leading-[1.15] tracking-[-0.025em]">
                      « On demande au train de nuit de concurrencer l’avion sans lui accorder ni la priorité de passage, ni l’équité fiscale du kérosène. »
                    </p>
                    <div className="relative flex flex-wrap items-center justify-between gap-4 pt-1">
                      <svg
                        viewBox="0 0 280 12"
                        className="w-48 h-3 overflow-visible"
                        aria-hidden="true"
                      >
                        <path
                          d="M 2 8 Q 74 2 146 7 T 278 5"
                          fill="none"
                          stroke="#E0241A"
                          strokeWidth="2.5"
                          strokeLinecap="round"
                          className={prefersReduced ? '' : 'atelier-ink-draw'}
                          style={{ '--dash-len': 300 } as React.CSSProperties}
                        />
                      </svg>
                      <button
                        type="button"
                        onClick={() =>
                          copyQuote(
                            'q1',
                            'On demande au train de nuit de concurrencer l’avion sans lui accorder ni la priorité de passage, ni l’équité fiscale du kérosène.'
                          )
                        }
                        className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#52525A] hover:text-[#E0241A] transition-colors cursor-pointer"
                      >
                        {quotedId === 'q1' ? (
                          <>
                            <IconCheck size={14} className="text-[#E0241A]" />
                            <span className="text-[#E0241A]">Passage copié</span>
                          </>
                        ) : (
                          <>
                            <IconQuote size={14} />
                            <span>Citer ce passage</span>
                          </>
                        )}
                      </button>
                    </div>
                  </blockquote>

                  {/* Chapter 02 */}
                  <section
                    id="chapitre-02"
                    ref={(el) => {
                      chapterRefs.current['chapitre-02'] = el;
                    }}
                    data-chapter-id="chapitre-02"
                    className="space-y-5 scroll-mt-24"
                  >
                    <div className="flex items-baseline justify-between border-b border-black/15 pb-3">
                      <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                        02 · L’équation tarifaire des péages
                      </h2>
                      <span className="text-xs font-semibold text-[#52525A]">
                        2 min
                      </span>
                    </div>

                    <p>
                      Au-delà des travaux de voie, la facture d’infrastructure reste le véritable goulot d’étranglement. Avant même d’avoir embarqué le moindre passager, chaque convoi nocturne acquitte un{' '}
                      {renderGlossaryWord('peage', 'péage ferroviaire')} proportionnel à la distance parcourue, calculé sans distinction climatique ni pondération pour l’aménagement du territoire.
                    </p>

                    <p>
                      Sur un Paris–Nice de près de mille kilomètres, cette redevance absorbe près de trente-huit pour cent du chiffre d’affaires théorique de la rame. Un rééquilibrage fiscal minime, alignant progressivement le prix de la tonne de carbone aérienne sur les coûts réels du rail, suffirait pourtant à rendre quatre nouvelles transversales excédentaires dès leur troisième année.
                    </p>
                  </section>

                  {/* Mobile inline Marginalia whisper (shows directly under chapter 02 on < lg) */}
                  <div className="lg:hidden py-4 border-y border-black/15 space-y-1">
                    <div className="flex items-baseline justify-between text-xs font-bold text-[#E0241A]">
                      <span>Note · {currentTerm.term}</span>
                      <span className="tabular-nums text-[#0A0A0C]">{currentTerm.figure}</span>
                    </div>
                    <p className="text-sm leading-relaxed text-[#52525A]">
                      {currentTerm.definition}
                    </p>
                  </div>

                  {/* Chapter 03 */}
                  <section
                    id="chapitre-03"
                    ref={(el) => {
                      chapterRefs.current['chapitre-03'] = el;
                    }}
                    data-chapter-id="chapitre-03"
                    className="space-y-5 scroll-mt-24"
                  >
                    <div className="flex items-baseline justify-between border-b border-black/15 pb-3">
                      <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                        03 · La pénurie de matériel couchettes
                      </h2>
                      <span className="text-xs font-semibold text-[#52525A]">
                        2 min
                      </span>
                    </div>

                    <p>
                      Dans les ateliers de maintenance de Villeneuve-Saint-Georges, les techniciens prolongent à bout de bras des caisses Corail construites à la fin des années soixante-dix. Isolations thermiques renforcées, prises USB individuelles et bogies révisés offrent un répit bienvenu, mais le parc actif plafonne à cent vingt-neuf caisses disponibles.
                    </p>

                    <p>
                      Faute d’avoir anticipé la montée en gamme des voyageurs, aucune{' '}
                      {renderGlossaryWord('voiturelit', 'voiture-lit')} de nouvelle génération n’a encore quitté les chaînes françaises. Les premiers prototypes attendus pour la fin de la décennie devront rattraper près de quarante ans de sous-investissement industriel dans les compartiments silencieux et accessibles aux fauteuils roulants.
                    </p>
                  </section>

                  {/* Chapter 04 */}
                  <section
                    id="chapitre-04"
                    ref={(el) => {
                      chapterRefs.current['chapitre-04'] = el;
                    }}
                    data-chapter-id="chapitre-04"
                    className="space-y-5 scroll-mt-24"
                  >
                    <div className="flex items-baseline justify-between border-b border-black/15 pb-3">
                      <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                        04 · Le modèle Nightjet à l’épreuve
                      </h2>
                      <span className="text-xs font-semibold text-[#52525A]">
                        1 min
                      </span>
                    </div>

                    <p>
                      À Vienne, l’opérateur public autrichien ÖBB a fait la démonstration inverse dès 2016 en rachetant les rames délaissées par la Deutsche Bahn. En traitant le trajet nocturne comme une nuit d’hôtel mobile plutôt qu’un transport low-cost, les lignes autrichiennes dépassent aujourd’hui soixante-dix-huit pour cent de remplissage moyen.
                    </p>

                    <blockquote className="py-3 pl-5 border-l-2 border-[#1830E8] space-y-2">
                      <p className="font-display font-black text-xl sm:text-2xl leading-[1.2] tracking-[-0.02em]">
                        « Un train qui part à l’heure de centre-ville à centre-ville économise une nuit d’hôtel et évite six heures de correspondances aéroportuaires. »
                      </p>
                      <button
                        type="button"
                        onClick={() =>
                          copyQuote(
                            'q2',
                            'Un train qui part à l’heure de centre-ville à centre-ville économise une nuit d’hôtel et évite six heures de correspondances aéroportuaires.'
                          )
                        }
                        className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#52525A] hover:text-[#1830E8] transition-colors cursor-pointer"
                      >
                        {quotedId === 'q2' ? (
                          <>
                            <IconCheck size={14} className="text-[#1830E8]" />
                            <span className="text-[#1830E8]">Passage copié</span>
                          </>
                        ) : (
                          <>
                            <IconQuote size={14} />
                            <span>Citer ce passage</span>
                          </>
                        )}
                      </button>
                    </blockquote>
                  </section>

                  {/* Chapter 05 */}
                  <section
                    id="chapitre-05"
                    ref={(el) => {
                      chapterRefs.current['chapitre-05'] = el;
                    }}
                    data-chapter-id="chapitre-05"
                    className="space-y-5 scroll-mt-24"
                  >
                    <div className="flex items-baseline justify-between border-b border-black/15 pb-3">
                      <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                        05 · Rouvrir le ciel ferroviaire d’ici 2030
                      </h2>
                      <span className="text-xs font-semibold text-[#52525A]">
                        1 min
                      </span>
                    </div>

                    <p>
                      D’ici 2030, la bascule climatique des mobilités européennes se jouera aussi sur l’interconnexion des bassins hors Paris : Lyon–Barcelone, Bordeaux–Marseille ou Lille–Milan. Sans garantie de péages soutenables inscrits dans une loi de programmation pluriannuelle, ces transversales resteront des promesses de cartes géographiques plutôt que des horaires affichés en gare.
                    </p>
                  </section>
                </motion.div>
              )}
            </AnimatePresence>
          </div>
        </div>
      </section>

      {/* 4. FIL DE PROLONGEMENT (Flowing Menu — Full-Bleed Obsidian Ink Wipe) */}
      <section
        aria-label="Poursuivre la lecture"
        className="bg-[#0A0A0C] text-white pt-14 pb-24"
      >
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 mb-8 flex items-baseline justify-between gap-4">
          <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
            Prolonger le récit
          </span>
          <span className="text-xs text-white/55">
            Sans cadre · Édition du 13 décembre
          </span>
        </div>

        <div className="divide-y divide-white/15 border-y border-white/15">
          {PROLONGATION_LINKS.map((item) => {
            const isHovered = hoveredMenu === item.index;
            return (
              <Link
                key={item.index}
                href={item.href}
                onMouseEnter={() => setHoveredMenu(item.index)}
                onMouseLeave={() => setHoveredMenu(null)}
                onFocus={() => setHoveredMenu(item.index)}
                onBlur={() => setHoveredMenu(null)}
                className="relative block overflow-hidden group"
              >
                {/* Ink Wipe Background Layer */}
                <span
                  aria-hidden="true"
                  className="pointer-events-none absolute inset-0 bg-[#FAF8F4] transition-transform duration-500 ease-out origin-bottom"
                  style={{
                    transform: isHovered ? 'scaleY(1)' : 'scaleY(0)',
                  }}
                />

                <div className="relative z-10 max-w-[1400px] mx-auto px-5 sm:px-8 py-8 sm:py-10 flex items-center justify-between gap-6">
                  <div className="flex items-baseline gap-5 sm:gap-8 min-w-0">
                    <span
                      className={`font-display font-black text-2xl tabular-nums transition-colors duration-300 ${
                        isHovered ? 'text-[#E0241A]' : 'text-white/40'
                      }`}
                    >
                      {item.index}
                    </span>
                    <div className="min-w-0">
                      <div
                        className={`text-[11px] font-bold uppercase tracking-[0.08em] mb-1 transition-colors duration-300 ${
                          isHovered ? 'text-[#E0241A]' : 'text-white/60'
                        }`}
                      >
                        {item.rubric}
                      </div>
                      <div
                        className={`font-display font-black text-2xl sm:text-4xl tracking-[-0.03em] transition-colors duration-300 ${
                          isHovered ? 'text-[#0A0A0C]' : 'text-white'
                        }`}
                      >
                        {item.title}
                      </div>
                    </div>
                  </div>

                  {/* Unframed gliding thumbnail reveal */}
                  <div className="flex items-center gap-6 shrink-0">
                    <div
                      aria-hidden="true"
                      className={`hidden md:block w-28 h-16 overflow-hidden transition-all duration-300 ${
                        isHovered ? 'opacity-100 scale-100' : 'opacity-0 scale-95'
                      }`}
                    >
                      <img
                        src={item.image}
                        alt=""
                        className="w-full h-full object-cover"
                      />
                    </div>
                    <IconArrowRight
                      size={22}
                      className={`transition-all duration-300 ${
                        isHovered
                          ? 'text-[#E0241A] translate-x-1.5'
                          : 'text-white/60'
                      }`}
                    />
                  </div>
                </div>
              </Link>
            );
          })}
        </div>
      </section>
    </div>
  );
}
