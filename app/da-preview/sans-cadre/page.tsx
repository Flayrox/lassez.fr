'use client';

import React, { useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconArrowRight, IconX } from '@tabler/icons-react';
import {
  LassezOpticsDefs,
  OpticalHorizonSeam,
  VelocityCometProgress,
  ProgressiveBlurMasthead,
  DissolvedBottomCompass,
  OpenHeroCarousel,
  OpticalLiveRibbon,
  OpenSpreadSection,
  AtmosphericRackIndex,
  OpenAudioScope,
  OpenComprendreBand,
  OpenSupportAndNewsletter,
  type OpenHeroArticle,
} from '@/components/lassez-open';

const HERO_ARTICLES: OpenHeroArticle[] = [
  {
    id: 'hero-1',
    category: 'Mobilité · Écologie',
    readTime: '6 min',
    date: 'Dimanche 13 décembre',
    author: 'Camille Laurent',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    excerpt:
      'Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes saturés par les travaux : état des lieux d’une promesse climatique très attendue mais sous-équipée.',
    image: '/da-preview/img/hero-collage.jpg',
  },
  {
    id: 'hero-2',
    category: 'Économie · Ville',
    readTime: '5 min',
    date: 'Aujourd’hui',
    author: 'Lucas Meyer',
    title: 'Télétravail et bureaux vides : la mue silencieuse de La Défense',
    excerpt:
      'Tours semi-occupées, reconversions en logements étudiants et nouveaux rythmes de semaine dans le premier quartier d’affaires européen.',
    image: '/da-preview/img/paris-defense.jpg',
  },
  {
    id: 'hero-3',
    category: 'Société · Entretien',
    readTime: '8 min',
    date: 'Hier',
    author: 'Nadia Benali',
    title: '« Réduire la semaine de travail change d’abord le rapport au temps »',
    excerpt:
      'Trois ans après les premiers retours de la semaine en quatre jours dans les PME françaises, entretien avec la sociologue Nadia Benali.',
    image: '/da-preview/img/ministry-duotone.jpg',
  },
];

const SEARCH_CORPUS: OpenHeroArticle[] = [
  ...HERO_ARTICLES,
  {
    id: 's-fest',
    category: 'Culture',
    readTime: '4 min',
    date: 'Aujourd’hui',
    author: 'Clara Vasseur',
    title: 'Festivals indépendants : la carte culturelle qui résiste loin des métropoles',
    excerpt:
      'Face à la concentration des grands tourneurs, des dizaines d’événements associatifs réinventent les programmations locales.',
    image: '/da-preview/img/hero-collage.jpg',
  },
  {
    id: 's-eau',
    category: 'Territoires',
    readTime: '7 min',
    date: 'Il y a 2 jours',
    author: 'Samir Haddad',
    title: 'Eau potable : comment quarante communes reprennent la régie publique',
    excerpt:
      'Retour sur des remunicipalisations pragmatiques qui réduisent les fuites de réseau sans alourdir la facture.',
    image: '/da-preview/img/paris-defense.jpg',
  },
];

export default function SansCadrePage() {
  const prefersReduced = useReducedMotion();
  const [activeRubric, setActiveRubric] = useState('À la une');
  const [activeChapter, setActiveChapter] = useState('une');
  const [searchOpen, setSearchOpen] = useState(false);
  const [query, setQuery] = useState('');
  const [readingArticle, setReadingArticle] = useState<OpenHeroArticle | null>(null);
  const [toast, setToast] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2200);
  };

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setSearchOpen((prev) => !prev);
      } else if (e.key === 'Escape') {
        setSearchOpen(false);
        setReadingArticle(null);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  useEffect(() => {
    const ids = ['une', 'direct', 'format', 'edition', 'audio', 'comprendre', 'soutien'];
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            setActiveChapter(entry.target.id);
          }
        });
      },
      { rootMargin: '-40% 0px -45% 0px' }
    );
    ids.forEach((id) => {
      const el = document.getElementById(id);
      if (el) observer.observe(el);
    });
    return () => observer.disconnect();
  }, []);

  const searchResults = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return SEARCH_CORPUS;
    return SEARCH_CORPUS.filter(
      (a) =>
        a.title.toLowerCase().includes(q) ||
        a.category.toLowerCase().includes(q) ||
        a.author.toLowerCase().includes(q)
    );
  }, [query]);

  const handleSelectRubric = (rubric: string) => {
    setActiveRubric(rubric);
    if (rubric === 'Podcasts') {
      document.getElementById('audio')?.scrollIntoView({ behavior: 'smooth' });
    } else if (rubric === 'Comprendre') {
      document.getElementById('comprendre')?.scrollIntoView({ behavior: 'smooth' });
    } else if (rubric === 'À la une') {
      document.getElementById('une')?.scrollIntoView({ behavior: 'smooth' });
    } else {
      document.getElementById('edition')?.scrollIntoView({ behavior: 'smooth' });
      notify(`Rubrique sélectionnée : ${rubric}`);
    }
  };

  return (
    <div className="min-h-screen bg-[#FAF8F4] text-[#0A0A0C] font-body overflow-x-clip">
      <LassezOpticsDefs />
      <VelocityCometProgress />

      <ProgressiveBlurMasthead
        activePath="une"
        activeRubric={activeRubric}
        onSelectRubric={handleSelectRubric}
        onOpenSearch={() => setSearchOpen(true)}
        onJumpSupport={() =>
          document.getElementById('soutien')?.scrollIntoView({ behavior: 'smooth' })
        }
      />

      <main className="pb-14">
        <OpenHeroCarousel
          articles={HERO_ARTICLES}
          onSelectArticle={(a) => setReadingArticle(a)}
          onJumpComprendre={() =>
            document.getElementById('comprendre')?.scrollIntoView({ behavior: 'smooth' })
          }
        />

        <OpticalLiveRibbon />

        <OpenSpreadSection onSelectArticle={(a) => setReadingArticle(a)} />

        <AtmosphericRackIndex onSelectArticle={(a) => setReadingArticle(a)} />

        <OpticalHorizonSeam topColor="#F2EFE8" bottomColor="#0A0A0C" />

        <OpenAudioScope onNotify={notify} />

        <OpenComprendreBand />

        <OpenSupportAndNewsletter onNotify={notify} />
      </main>

      <DissolvedBottomCompass
        activeChapter={activeChapter}
        onOpenSearch={() => setSearchOpen(true)}
        onNotify={notify}
      />

      {/* Full-Screen Borderless ⌘K Typographic Index Overlay (ZERO card modal) */}
      <AnimatePresence>
        {searchOpen && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#FAF8F4]/95 backdrop-blur-xl overflow-y-auto px-5 sm:px-10 py-14"
          >
            <div className="max-w-4xl mx-auto space-y-10">
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                  Recherche &amp; Index de L’Assez
                </span>
                <button
                  type="button"
                  onClick={() => setSearchOpen(false)}
                  aria-label="Fermer l'index"
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#52525A] hover:text-[#0A0A0C] cursor-pointer"
                >
                  <span>Fermer (Échap)</span>
                  <IconX size={16} />
                </button>
              </div>

              <input
                type="text"
                autoFocus
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Taper un sujet, une rubrique, un auteur…"
                className="w-full bg-transparent border-b border-black/25 focus:border-[#E0241A] pb-4 font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] text-[#0A0A0C] placeholder:text-black/25 focus:outline-none"
              />

              <div className="divide-y divide-black/10">
                {searchResults.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => {
                      setSearchOpen(false);
                      setReadingArticle(item);
                    }}
                    className="w-full py-5 text-left flex items-baseline justify-between gap-6 group cursor-pointer"
                  >
                    <div className="space-y-1">
                      <div className="text-xs font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                        {item.category} · {item.readTime}
                      </div>
                      <div className="font-display font-black text-xl sm:text-2xl tracking-[-0.02em] group-hover:text-[#E0241A] transition-colors">
                        {item.title}
                      </div>
                    </div>
                    <IconArrowRight
                      size={18}
                      className="text-[#52525A] group-hover:translate-x-1.5 group-hover:text-[#E0241A] transition-all shrink-0"
                    />
                  </button>
                ))}
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Borderless Full-Height Slide-Over Article Reader */}
      <AnimatePresence>
        {readingArticle && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#0A0A0C]/55 backdrop-blur-sm flex justify-end"
            onClick={() => setReadingArticle(null)}
          >
            <motion.article
              initial={prefersReduced ? { opacity: 0 } : { x: '100%' }}
              animate={{ x: 0 }}
              exit={prefersReduced ? { opacity: 0 } : { x: '100%' }}
              transition={{ type: 'spring', stiffness: 320, damping: 34 }}
              onClick={(e) => e.stopPropagation()}
              className="w-full max-w-2xl h-full bg-[#FAF8F4] text-[#0A0A0C] overflow-y-auto p-6 sm:p-10 space-y-8 shadow-2xl"
            >
              <div className="flex items-center justify-between border-b border-black/15 pb-4">
                <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                  {readingArticle.category} · {readingArticle.readTime}
                </span>
                <button
                  type="button"
                  onClick={() => setReadingArticle(null)}
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#52525A] hover:text-[#0A0A0C] cursor-pointer"
                >
                  <span>Fermer</span>
                  <IconX size={16} />
                </button>
              </div>

              <h2 className="font-display font-black text-3xl sm:text-5xl leading-[1.02] tracking-[-0.03em]">
                {readingArticle.title}
              </h2>

              <p className="text-sm text-[#52525A]">
                Par <strong className="text-[#0A0A0C]">{readingArticle.author}</strong> ·{' '}
                {readingArticle.date}
              </p>

              <figure className="aspect-[16/10] w-full overflow-hidden bg-[#0A0A0C]">
                <img
                  src={readingArticle.image}
                  alt={readingArticle.title}
                  className="w-full h-full object-cover"
                />
              </figure>

              <div className="space-y-5 text-lg leading-[1.7] text-[#0A0A0C]">
                <p className="font-medium text-xl leading-relaxed">
                  {readingArticle.excerpt}
                </p>
                <p>
                  Dans cet aperçu interactif de lecture sans bordure, la mise en page s’efface entièrement derrière le texte. Aucun encadré ni barre superflue ne vient interrompre l’attention portée aux arguments et aux faits documentés sur le terrain.
                </p>
                <p>
                  Chaque rubrique de L’Assez — société, écologie, économie, culture ou politique — dispose ainsi d’une respiration directe entre l’image nue, les notes de marge et le temps long du récit.
                </p>
              </div>

              <div className="pt-6 border-t border-black/15 flex flex-wrap items-center justify-between gap-4">
                <Link
                  href="/da-preview/sans-cadre/article"
                  onClick={() => setReadingArticle(null)}
                  className="inline-flex items-center gap-2 text-sm font-bold text-[#E0241A] hover:underline underline-offset-4"
                >
                  <span>Lire l’édition Grand Récit complète</span>
                  <IconArrowRight size={16} />
                </Link>
                <Link
                  href="/da-preview/sans-cadre/rubrique"
                  onClick={() => setReadingArticle(null)}
                  className="text-xs font-semibold text-[#52525A] hover:text-[#0A0A0C]"
                >
                  Explorer la rubrique →
                </Link>
              </div>
            </motion.article>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Whisper Pill Toast */}
      {toast && (
        <div className="fixed bottom-16 right-5 z-50 bg-[#0A0A0C] text-white px-4 py-2 text-xs font-semibold shadow-xl">
          {toast}
        </div>
      )}
    </div>
  );
}
