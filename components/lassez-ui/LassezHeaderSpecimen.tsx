'use client';

import React, { useEffect, useId, useMemo, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconArrowRight, IconSearch, IconX } from '@tabler/icons-react';
import { LassezMark, LassezWordmark } from '@/app/da-preview/components/LassezLogo';
import { OpticalDissolveButton } from './DirectionalButtons';

const RUBRICS = [
  'À la une',
  'Politique',
  'Société',
  'Écologie',
  'Culture',
  'Comprendre',
  'Podcasts',
] as const;

const SEARCH_ITEMS = [
  {
    id: 'trains-nuit',
    category: 'Écologie',
    duration: '6 min',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
  },
  {
    id: 'la-defense',
    category: 'Économie',
    duration: '5 min',
    title: 'Télétravail et bureaux vides : la recomposition silencieuse de La Défense',
  },
  {
    id: 'festivals',
    category: 'Culture',
    duration: '4 min',
    title: 'Festivals indépendants : la carte culturelle qui résiste loin des métropoles',
  },
  {
    id: 'semaine-temps',
    category: 'Société',
    duration: '8 min',
    title: '« Réduire la semaine de travail change d’abord le rapport au temps »',
  },
  {
    id: 'budget-secu',
    category: 'Comprendre',
    duration: '3 min',
    title: 'Comprendre le budget de la Sécurité sociale en 3 minutes',
  },
  {
    id: 'pod-logement',
    category: 'Podcasts',
    duration: '28 min',
    title: 'Logement : comment la pierre est devenue la première fracture générationnelle',
  },
];

export function LassezHeaderSpecimen({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const uid = useId().replace(/:/g, '');
  const navHaloId = `hdr-halo-${uid}`;

  const [headerMode, setHeaderMode] = useState<'full' | 'compact'>('full');
  const [activeRubric, setActiveRubric] = useState<string>('À la une');
  const [searchOpen, setSearchOpen] = useState(false);
  const [query, setQuery] = useState('');

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setSearchOpen((prev) => !prev);
      } else if (e.key === 'Escape') {
        setSearchOpen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return SEARCH_ITEMS;
    return SEARCH_ITEMS.filter(
      (item) =>
        item.title.toLowerCase().includes(q) ||
        item.category.toLowerCase().includes(q)
    );
  }, [query]);

  return (
    <div className="space-y-6">
      <svg className="pointer-events-none fixed h-0 w-0 overflow-hidden" aria-hidden="true">
        <defs>
          <filter id={navHaloId} x="-60%" y="-25%" width="220%" height="150%">
            <feGaussianBlur in="SourceGraphic" stdDeviation="12 0" />
          </filter>
        </defs>
      </svg>

      {/* Taut Mode Switcher */}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="inline-flex rounded-[10px] bg-[#ECEAE3] border border-black/10 p-1">
          <button
            type="button"
            onClick={() => setHeaderMode('full')}
            className={`rounded-[7px] px-4 py-1.5 text-xs font-semibold transition-all cursor-pointer ${
              headerMode === 'full'
                ? 'bg-[#0A0A0C] text-white'
                : 'text-[#404046] hover:text-[#0A0A0C]'
            }`}
          >
            En-tête complet (Haut de page)
          </button>
          <button
            type="button"
            onClick={() => setHeaderMode('compact')}
            className={`rounded-[7px] px-4 py-1.5 text-xs font-semibold transition-all cursor-pointer ${
              headerMode === 'compact'
                ? 'bg-[#0A0A0C] text-white'
                : 'text-[#404046] hover:text-[#0A0A0C]'
            }`}
          >
            En-tête compact (Au scroll)
          </button>
        </div>

        <button
          type="button"
          onClick={() => setSearchOpen(true)}
          className="inline-flex items-center gap-2 h-9 px-3.5 rounded-[8px] bg-white border border-black/15 hover:border-[#0A0A0C] text-xs font-semibold text-[#0A0A0C] transition-colors cursor-pointer"
        >
          <IconSearch size={14} className="text-[#404046]" />
          <span>Ouvrir la recherche</span>
          <kbd className="ml-1 px-1.5 py-0.5 text-[11px] font-semibold rounded-[5px] bg-[#ECEAE3] text-[#0A0A0C]">
            ⌘K
          </kbd>
        </button>
      </div>

      {/* High-Contrast Specimen Tray */}
      <div className="rounded-[14px] bg-[#ECEAE3] border border-black/15 p-4 sm:p-8">
        <AnimatePresence mode="wait">
          {headerMode === 'full' ? (
            <motion.div
              key="full-hdr"
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
              transition={{ duration: 0.2 }}
              className="rounded-[14px] bg-white border border-black/20 shadow-[0_14px_40px_-18px_rgba(0,0,0,0.18)] overflow-hidden"
            >
              {/* High-contrast #0A0A0C Obsidian Top Edition Strip */}
              <div className="bg-[#0A0A0C] text-white px-5 sm:px-7 py-2.5 flex flex-wrap items-center justify-between gap-2 text-xs">
                <div className="flex items-center gap-3">
                  <span className="inline-block w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
                  <span className="font-semibold text-white">
                    Dimanche 13 décembre · Édition du jour
                  </span>
                  <span className="hidden sm:inline text-white/25">|</span>
                  <span className="hidden sm:inline text-white/75">
                    Rubrique : {activeRubric}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => onNotify?.('Fil En Direct : 3 brèves publiées aujourd’hui')}
                  className="inline-flex items-center gap-1.5 rounded-[6px] bg-[#E0241A] text-white px-2.5 py-0.5 text-xs font-semibold hover:bg-white hover:text-[#0A0A0C] transition-colors cursor-pointer"
                >
                  <span className="w-1.5 h-1.5 rounded-full bg-white" />
                  <span>En Direct · 3 brèves</span>
                </button>
              </div>

              {/* Main Crisp #FFFFFF Masthead Row */}
              <div className="px-5 sm:px-7 py-4 flex flex-wrap items-center justify-between gap-4">
                <LassezWordmark height={26} />

                <nav
                  aria-label="Rubriques du média"
                  className="flex items-center flex-wrap gap-1"
                >
                  {RUBRICS.map((rubric) => {
                    const active = activeRubric === rubric;
                    return (
                      <button
                        key={rubric}
                        type="button"
                        onClick={() => {
                          setActiveRubric(rubric);
                          onNotify?.(`Navigation : ${rubric}`);
                        }}
                        className={`relative px-3 py-1.5 rounded-[7px] text-xs font-semibold transition-colors cursor-pointer ${
                          active ? 'text-white' : 'text-[#404046] hover:text-[#0A0A0C]'
                        }`}
                      >
                        {active && (
                          <>
                            <motion.span
                              layoutId="lassez-hdr-halo"
                              aria-hidden="true"
                              className="pointer-events-none absolute inset-y-0 -inset-x-2.5 rounded-[7px] bg-[#E0241A]/75"
                              style={{ filter: `url(#${navHaloId})` }}
                              transition={{ type: 'spring', stiffness: 360, damping: 28 }}
                            />
                            <motion.span
                              layoutId="lassez-hdr-pill"
                              aria-hidden="true"
                              className="absolute inset-0 rounded-[7px] bg-[#0A0A0C]"
                              transition={{ type: 'spring', stiffness: 420, damping: 32 }}
                            />
                          </>
                        )}
                        <span className="relative z-10 whitespace-nowrap">{rubric}</span>
                      </button>
                    );
                  })}
                </nav>

                {/* Right actions: Sharp Search Trigger + Optical Dissolve CTA */}
                <div className="flex items-center gap-2.5 shrink-0">
                  <button
                    type="button"
                    onClick={() => setSearchOpen(true)}
                    aria-label="Rechercher dans L'Assez"
                    className="inline-flex items-center gap-2 h-9 px-3 rounded-[8px] border border-black/15 bg-[#F8F7F3] hover:border-[#0A0A0C] text-xs font-semibold text-[#0A0A0C] transition-colors cursor-pointer"
                  >
                    <IconSearch size={14} className="text-[#404046]" />
                    <span className="hidden sm:inline text-[#404046]">Rechercher</span>
                    <span className="text-[11px] font-bold text-[#0A0A0C]">⌘K</span>
                  </button>

                  <OpticalDissolveButton
                    label="Soutenir"
                    onClick={() => onNotify?.('Accès à la page Soutenir')}
                    className="!h-9 !px-6 !text-xs"
                  />
                </div>
              </div>
            </motion.div>
          ) : (
            <motion.div
              key="compact-hdr"
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
              transition={{ duration: 0.2 }}
              className="flex justify-center py-4"
            >
              {/* High-Contrast #0A0A0C Obsidian Floating Capsule */}
              <div className="w-full max-w-3xl bg-[#0A0A0C] text-white border border-white/15 rounded-[12px] px-4 sm:px-5 py-2.5 shadow-2xl flex items-center justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <LassezMark size={28} />
                  <span className="text-xs truncate">
                    <span className="font-bold text-white">L&apos;Assez</span>
                    <span className="mx-2 text-[#E0241A] font-bold">/</span>
                    <span className="text-white/75">{activeRubric}</span>
                  </span>
                </div>

                <div className="flex items-center gap-2 shrink-0">
                  <button
                    type="button"
                    onClick={() => setSearchOpen(true)}
                    className="inline-flex items-center gap-1.5 h-8 px-3 rounded-[8px] bg-white/10 hover:bg-white/20 text-white text-xs font-semibold transition-colors cursor-pointer"
                  >
                    <IconSearch size={13} />
                    <span className="text-[11px]">⌘K</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => onNotify?.('Soutenir L’Assez (Barre compacte)')}
                    className="inline-flex items-center gap-1.5 h-8 px-4 rounded-[8px] bg-[#E0241A] hover:bg-white hover:text-[#0A0A0C] text-white text-xs font-semibold transition-colors cursor-pointer"
                  >
                    <span>Soutenir</span>
                  </button>
                </div>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>

      {/* High-Contrast ⌘K Quick Search Modal */}
      <AnimatePresence>
        {searchOpen && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#0A0A0C]/65 backdrop-blur-sm flex items-start justify-center p-4 pt-20"
            onClick={() => setSearchOpen(false)}
          >
            <motion.div
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -12, scale: 0.98 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -8, scale: 0.98 }}
              transition={{ duration: 0.16 }}
              onClick={(e) => e.stopPropagation()}
              className="w-full max-w-xl rounded-[14px] bg-white border border-black/20 shadow-2xl overflow-hidden"
            >
              <div className="flex items-center gap-3 px-5 py-4 border-b border-black/10">
                <IconSearch size={18} className="text-[#E0241A] shrink-0" />
                <input
                  type="text"
                  autoFocus
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Rechercher un article, un podcast, une notion..."
                  className="w-full bg-transparent text-sm text-[#0A0A0C] placeholder:text-[#78716C] focus:outline-none"
                />
                <button
                  type="button"
                  onClick={() => setSearchOpen(false)}
                  aria-label="Fermer la recherche"
                  className="p-1.5 rounded-[7px] hover:bg-[#ECEAE3] text-[#404046] hover:text-[#0A0A0C] cursor-pointer"
                >
                  <IconX size={16} />
                </button>
              </div>

              <div className="p-2 max-h-80 overflow-y-auto space-y-1">
                {filtered.length > 0 ? (
                  filtered.map((item) => (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => {
                        setSearchOpen(false);
                        onNotify?.(`Ouverture : ${item.title}`);
                      }}
                      className="group w-full text-left px-3.5 py-2.5 rounded-[8px] hover:bg-[#0A0A0C] hover:text-white transition-colors flex items-center justify-between gap-4 cursor-pointer"
                    >
                      <div className="space-y-0.5 min-w-0">
                        <div className="flex items-center gap-2 text-xs">
                          <span className="text-[#E0241A] font-bold">
                            {item.category}
                          </span>
                          <span className="text-[#78716C] group-hover:text-white/65">
                            · {item.duration}
                          </span>
                        </div>
                        <div className="text-sm font-semibold truncate">
                          {item.title}
                        </div>
                      </div>
                      <IconArrowRight size={15} className="shrink-0 opacity-60 group-hover:opacity-100" />
                    </button>
                  ))
                ) : (
                  <div className="p-6 text-center text-sm text-[#57534E]">
                    Aucun contenu ne correspond à « {query} ».
                  </div>
                )}
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
