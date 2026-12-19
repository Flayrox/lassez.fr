'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconArrowRight, IconSearch, IconX } from '@tabler/icons-react';
import { LassezStandaloneLogo } from './LassezRibbonLogo';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

type SearchFilterKey =
  | 'all'
  | 'enquetes'
  | 'ecologie'
  | 'economie'
  | 'societe'
  | 'podcasts';

interface SearchEntry {
  id: string;
  title: string;
  excerpt: string;
  rubric: string;
  filterKeys: Exclude<SearchFilterKey, 'all'>[];
  author: string;
  date: string;
  image: string;
  href: string;
}

const SEARCH_FILTERS: { id: SearchFilterKey; label: string }[] = [
  { id: 'all', label: 'Tout' },
  { id: 'enquetes', label: 'Enquêtes' },
  { id: 'ecologie', label: 'Écologie' },
  { id: 'economie', label: 'Économie' },
  { id: 'societe', label: 'Société' },
  { id: 'podcasts', label: 'Podcasts' },
];

const QUICK_SUGGESTIONS = [
  'Trains de nuit',
  'Loyers',
  'Friches',
  'Batteries',
  'Podcast',
];

const SEARCH_CATALOG: SearchEntry[] = [
  {
    id: 's-1',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    excerpt:
      'Redevances d’infrastructure en hausse, exonération du kérosène et plages de travaux nocturnes.',
    rubric: 'Mobilité · Écologie',
    filterKeys: ['enquetes', 'ecologie'],
    author: 'Camille Laurent',
    date: '13 décembre',
    image: '/da-preview/img/hero-collage.jpg',
    href: '/da-preview/final/article',
  },
  {
    id: 's-2',
    title:
      'Zéro artificialisation : la fronde des maires contre le calcul des friches',
    excerpt:
      'Les élus ruraux demandent un financement national pour dépolluer les anciens sites industriels.',
    rubric: 'Économie · Villes',
    filterKeys: ['enquetes', 'economie', 'ecologie'],
    author: 'Hugo Delmas',
    date: '12 décembre',
    image: '/da-preview/img/paris-defense.jpg',
    href: '/da-preview/final/article',
  },
  {
    id: 's-3',
    title:
      '« Réduire la semaine de travail change d’abord le rapport au temps »',
    excerpt:
      'Trois ans après son passage à quatre jours dans douze PME industrielles, le bilan social.',
    rubric: 'Société · Entretien',
    filterKeys: ['societe'],
    author: 'Nadia Benali',
    date: '11 décembre',
    image: '/da-preview/img/ministry-duotone.jpg',
    href: '/da-preview/final/article',
  },
  {
    id: 's-4',
    title:
      'Les Régions réclament une part directe de la taxe aérienne pour rénover les petites lignes',
    excerpt:
      'Un milliard et demi d’euros par an pour maintenir les tronçons menacés de fermeture.',
    rubric: 'Politique budgétaire',
    filterKeys: ['enquetes', 'economie', 'ecologie'],
    author: 'Camille Laurent',
    date: '10 décembre',
    image: '/da-preview/img/paris-defense.jpg',
    href: '/da-preview/final/article',
  },
  {
    id: 's-5',
    title:
      'Encadrement des loyers : quatre ans de contrôles municipaux passés au crible',
    excerpt:
      'Lorsque les villes instruisent elles-mêmes les signalements, le taux de mise en conformité double.',
    rubric: 'Logement · Économie',
    filterKeys: ['enquetes', 'economie', 'societe'],
    author: 'Sonia Benali',
    date: '09 décembre',
    image: '/da-preview/img/hero-collage.jpg',
    href: '/da-preview/final/article',
  },
  {
    id: 's-6',
    title:
      'Recyclage des batteries : les premiers sites français dépassent 90 % de récupération',
    excerpt:
      'Deux usines pilotes valident la réutilisation du cobalt et du nickel sans perte de pureté.',
    rubric: 'Industrie · Écologie',
    filterKeys: ['economie', 'ecologie'],
    author: 'Hugo Delmas',
    date: '08 décembre',
    image: '/da-preview/img/ministry-duotone.jpg',
    href: '/da-preview/final/article',
  },
  {
    id: 's-7',
    title:
      'Podcast · Le rail sous tension : qui paie vraiment la nuit ferroviaire ?',
    excerpt:
      'Entretien sonore avec Camille Laurent et Jean-Marc Viala sur le coût des péages.',
    rubric: 'Studio Audio · Ép. 48',
    filterKeys: ['podcasts', 'ecologie'],
    author: 'Studio L’Assez',
    date: '07 décembre',
    image: '/da-preview/img/hero-collage.jpg',
    href: '/da-preview/final/article',
  },
];

export function FinalSearchOverlay({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  const router = useRouter();
  const prefersReduced = useReducedMotion();
  const inputRef = useRef<HTMLInputElement | null>(null);

  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<SearchFilterKey>('all');
  const [activeIndex, setActiveIndex] = useState(0);

  // Verrouille le scroll du body pendant l'ouverture et réinitialise le focus
  useEffect(() => {
    if (!open) return;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    const focusTimer = setTimeout(() => {
      inputRef.current?.focus();
    }, 30);
    return () => {
      clearTimeout(focusTimer);
      document.body.style.overflow = previousOverflow;
    };
  }, [open]);

  const results = useMemo(() => {
    const q = query.trim().toLowerCase();
    return SEARCH_CATALOG.filter((item) => {
      const matchesFilter =
        filter === 'all' || item.filterKeys.includes(filter);
      if (!matchesFilter) return false;
      if (!q) return true;
      return (
        item.title.toLowerCase().includes(q) ||
        item.excerpt.toLowerCase().includes(q) ||
        item.rubric.toLowerCase().includes(q) ||
        item.author.toLowerCase().includes(q)
      );
    });
  }, [query, filter]);

  useEffect(() => {
    setActiveIndex(0);
  }, [query, filter]);

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') {
      e.preventDefault();
      onClose();
      return;
    }
    if (!results.length) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActiveIndex((prev) => (prev + 1) % results.length);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActiveIndex((prev) => (prev - 1 + results.length) % results.length);
    } else if (e.key === 'Enter') {
      e.preventDefault();
      const target = results[activeIndex] ?? results[0];
      if (target) {
        onClose();
        router.push(target.href);
      }
    }
  };

  const handleReset = () => {
    setQuery('');
    setFilter('all');
    setActiveIndex(0);
    inputRef.current?.focus();
  };

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          role="dialog"
          aria-modal="true"
          aria-label="Rechercher dans L’Assez"
          initial={prefersReduced ? { opacity: 1 } : { opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: prefersReduced ? 0 : 0.16 }}
          onClick={onClose}
          className="fixed inset-0 z-50 bg-[#0B0B0D]/60 flex items-start justify-center px-3 sm:px-6 pt-6 sm:pt-14 pb-6 overflow-y-auto"
        >
          <motion.div
            initial={
              prefersReduced ? { opacity: 1, y: 0 } : { opacity: 0, y: 12 }
            }
            animate={{ opacity: 1, y: 0 }}
            exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 8 }}
            transition={{
              duration: prefersReduced ? 0 : 0.2,
              ease: [0.22, 1, 0.36, 1],
            }}
            onClick={(e) => e.stopPropagation()}
            onKeyDown={handleKeyDown}
            className="w-full max-w-4xl bg-[#FAF9F6] text-[#0B0B0D] overflow-hidden shadow-2xl"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 24px) 0, 100% 24px, 100% 100%, 0 100%)',
            }}
          >
            {/* Bandeau supérieur encre #0B0B0D accordé au masthead */}
            <div className="bg-[#0B0B0D] text-[#FAF9F6] px-5 sm:px-7 py-3.5 flex items-center justify-between gap-4">
              <div className="flex items-center gap-3 min-w-0">
                <LassezStandaloneLogo
                  height={20}
                  inkColor="#FAF9F6"
                  accentColor="#FF1E00"
                />
                <span
                  aria-hidden="true"
                  className="inline-block w-1.5 h-3.5 bg-[#FF1E00] -skew-x-[18deg] shrink-0"
                />
                <span className="font-display font-bold text-xs sm:text-sm tracking-[-0.01em] truncate">
                  Recherche
                </span>
              </div>

              <button
                type="button"
                onClick={onClose}
                aria-label="Fermer la recherche"
                className="inline-flex items-center gap-2 text-xs font-bold text-white/80 hover:text-[#FAF9F6] transition-[color] duration-150 cursor-pointer shrink-0 pr-2 focus-visible:outline-2 focus-visible:outline-white"
              >
                <span className="hidden sm:inline">Fermer (Échap)</span>
                <IconX size={18} />
              </button>
            </div>

            {/* Champ de recherche + Filtres */}
            <div className="px-5 sm:px-7 pt-6 pb-4 space-y-5 border-b border-[#0B0B0D]/15">
              <div className="relative flex items-center gap-3 border-b-2 border-[#0B0B0D] focus-within:border-[#FF1E00] pb-3 transition-[border-color] duration-150">
                <IconSearch
                  size={24}
                  stroke={2.2}
                  className="text-[#FF1E00] shrink-0"
                />
                <input
                  ref={inputRef}
                  type="text"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Un sujet, une ville, un auteur..."
                  className="w-full min-w-0 bg-transparent font-display font-black text-xl sm:text-3xl tracking-[-0.025em] placeholder:text-[#45454B]/50 focus:outline-none"
                />
                {query && (
                  <button
                    type="button"
                    onClick={() => {
                      setQuery('');
                      inputRef.current?.focus();
                    }}
                    aria-label="Effacer la recherche"
                    className="inline-flex items-center justify-center w-8 h-8 bg-[#E9E9E5] hover:bg-[#0B0B0D] text-[#0B0B0D] hover:text-[#FAF9F6] transition-[background-color,color] duration-150 cursor-pointer shrink-0"
                  >
                    <IconX size={16} />
                  </button>
                )}
              </div>

              <div className="flex flex-wrap items-center justify-between gap-3">
                <div
                  role="group"
                  aria-label="Filtrer par rubrique"
                  className="flex flex-wrap items-center gap-1.5"
                >
                  {SEARCH_FILTERS.map((f) => {
                    const active = filter === f.id;
                    return (
                      <button
                        key={f.id}
                        type="button"
                        onClick={() => setFilter(f.id)}
                        className={`px-3 py-1.5 text-xs font-bold transition-[background-color,color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
                          active
                            ? 'bg-[#FF1E00] text-[#FAF9F6]'
                            : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#0B0B0D] hover:text-[#FAF9F6]'
                        }`}
                        style={{
                          clipPath:
                            'polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%)',
                        }}
                      >
                        {f.label}
                      </button>
                    );
                  })}
                </div>

                <span className="text-xs font-bold text-[#45454B] tabular-nums">
                  {results.length}{' '}
                  {results.length > 1 ? 'résultats' : 'résultat'}
                </span>
              </div>

              {!query.trim() && (
                <div className="flex flex-wrap items-center gap-2 text-xs">
                  <span className="font-semibold text-[#45454B]">
                    Suggestions :
                  </span>
                  {QUICK_SUGGESTIONS.map((s) => (
                    <button
                      key={s}
                      type="button"
                      onClick={() => setQuery(s)}
                      className="font-semibold text-[#0B0B0D] hover:text-[#FF1E00] underline decoration-[#0B0B0D]/25 hover:decoration-[#FF1E00] underline-offset-4 transition-[color] duration-150 cursor-pointer"
                    >
                      {s}
                    </button>
                  ))}
                </div>
              )}
            </div>

            {/* Liste de résultats ou état vide */}
            <div className="max-h-[52vh] overflow-y-auto px-5 sm:px-7 py-3">
              {results.length > 0 ? (
                <ul role="listbox" className="divide-y divide-[#0B0B0D]/10">
                  {results.map((item, idx) => {
                    const isActive = idx === activeIndex;
                    return (
                      <li key={item.id}>
                        <Link
                          href={item.href}
                          onMouseEnter={() => setActiveIndex(idx)}
                          onClick={onClose}
                          className={`group flex items-center gap-4 py-3.5 px-3 -mx-3 transition-[background-color,border-color] duration-150 border-l-2 ${
                            isActive
                              ? 'bg-[#E9E9E5] border-[#FF1E00]'
                              : 'bg-transparent border-transparent hover:bg-[#E9E9E5]'
                          }`}
                        >
                          <div
                            className="hidden sm:block w-[88px] h-[56px] shrink-0 overflow-hidden bg-[#0B0B0D]"
                            style={{
                              clipPath:
                                'polygon(0 0, calc(100% - 10px) 0, 100% 10px, 100% 100%, 0 100%)',
                            }}
                          >
                            <img
                              src={item.image}
                              alt=""
                              width={88}
                              height={56}
                              className="w-full h-full object-cover"
                            />
                          </div>

                          <div className="flex-1 min-w-0 space-y-0.5">
                            <div className="flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[11px]">
                              <span className="font-bold text-[#FF1E00]">
                                {item.rubric}
                              </span>
                              <span className="text-[#45454B]">
                                {item.author} · {item.date}
                              </span>
                            </div>
                            <div className="font-display font-bold text-base sm:text-lg leading-snug tracking-[-0.015em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150 line-clamp-2">
                              {item.title}
                            </div>
                          </div>

                          <IconArrowRight
                            size={18}
                            className={`shrink-0 transition-[transform,color] duration-150 ${
                              isActive
                                ? 'text-[#FF1E00] translate-x-0.5'
                                : 'text-[#45454B]'
                            }`}
                          />
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              ) : (
                <div
                  className="my-4 bg-[#E9E9E5] p-6 sm:p-8 flex flex-col sm:flex-row items-center gap-6"
                  style={{
                    clipPath:
                      'polygon(0 0, calc(100% - 18px) 0, 100% 18px, 100% 100%, 0 100%)',
                  }}
                >
                  <div className="shrink-0 bg-[#FAF9F6] p-2">
                    <LassezApostropheWalker size={72} mode="squint" />
                  </div>
                  <div className="space-y-3 text-center sm:text-left">
                    <h3 className="font-display font-black text-xl tracking-[-0.02em]">
                      Aucun article trouvé
                    </h3>
                    <p className="text-sm text-[#45454B]">
                      Aucun résultat pour « {query} ». Essayez un autre mot-clé ou réinitialisez les filtres.
                    </p>
                    <button
                      type="button"
                      onClick={handleReset}
                      className="inline-flex items-center gap-2 bg-[#0B0B0D] hover:bg-[#FF1E00] text-[#FAF9F6] px-4 py-2 text-xs font-bold transition-[background-color] duration-150 cursor-pointer"
                      style={{
                        clipPath:
                          'polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%)',
                      }}
                    >
                      <span>Tout afficher</span>
                      <IconArrowRight size={14} />
                    </button>
                  </div>
                </div>
              )}
            </div>

            {/* Barre raccourcis clavier (desktop) */}
            <div className="hidden sm:flex items-center justify-between px-7 py-2.5 bg-[#E9E9E5] border-t border-[#0B0B0D]/10 text-[11px] font-semibold text-[#45454B]">
              <span>↑↓ naviguer · Entrée ouvrir · Échap fermer</span>
              <span>Catalogue éditorial L’Assez</span>
            </div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
