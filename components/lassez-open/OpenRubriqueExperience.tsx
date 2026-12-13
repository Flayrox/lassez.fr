'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import gsap from 'gsap';
import {
  AnimatePresence,
  motion,
  useReducedMotion,
  useScroll,
  useSpring,
  useVelocity,
} from 'motion/react';
import { IconArrowRight } from '@tabler/icons-react';

export interface RubriqueArticle {
  id: string;
  theme: 'Climat' | 'Mobilité' | 'Économie' | 'Culture' | 'Société';
  dateNum: string;
  dateFull: string;
  readTime: string;
  author: string;
  title: string;
  excerpt: string;
  image: string;
  aspect: 'aspect-[4/5]' | 'aspect-[16/10]' | 'aspect-square';
  colSpan: string;
  staggerClass: string;
  href: string;
}

const RUBRIQUE_ARTICLES: RubriqueArticle[] = [
  {
    id: 'rub-1',
    theme: 'Mobilité',
    dateNum: '13 DÉC',
    dateFull: 'Dimanche 13 décembre',
    readTime: '8 min',
    author: 'Camille Laurent',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    excerpt:
      'Entre péages d’infrastructure prohibitifs et pénurie de voitures couchettes, la promesse ferroviaire reste bloquée à quai.',
    image: '/da-preview/img/hero-collage.jpg',
    aspect: 'aspect-[4/5]',
    colSpan: 'md:col-span-5',
    staggerClass: '',
    href: '/da-preview/sans-cadre/article',
  },
  {
    id: 'rub-2',
    theme: 'Économie',
    dateNum: '11 DÉC',
    dateFull: 'Vendredi 11 décembre',
    readTime: '6 min',
    author: 'Nadia Khelifi',
    title: 'Comment le calcul des loyers commerciaux étouffe les librairies de quartier',
    excerpt:
      'L’indexation mécanique sur l’indice des loyers propulse les pas-de-porte hors de portée des commerces culturels indépendants.',
    image: '/da-preview/img/paris-defense.jpg',
    aspect: 'aspect-[16/10]',
    colSpan: 'md:col-span-7',
    staggerClass: 'md:mt-16',
    href: '/da-preview/sans-cadre/article',
  },
  {
    id: 'rub-3',
    theme: 'Climat',
    dateNum: '09 DÉC',
    dateFull: 'Mercredi 9 décembre',
    readTime: '7 min',
    author: 'Hugo Delmas',
    title: 'Nappes phréatiques : l’illusion des retenues de substitution en plaine',
    excerpt:
      'Les bilans hydrologiques de l’automne montrent une évaporation estivale deux fois supérieure aux estimations de 2018.',
    image: '/da-preview/img/ministry-duotone.jpg',
    aspect: 'aspect-square',
    colSpan: 'md:col-span-4',
    staggerClass: '',
    href: '/da-preview/sans-cadre/article',
  },
  {
    id: 'rub-4',
    theme: 'Société',
    dateNum: '06 DÉC',
    dateFull: 'Samedi 6 décembre',
    readTime: '9 min',
    author: 'Sonia Benali',
    title: 'Centres de santé municipaux : le modèle qui retient les jeunes praticiens',
    excerpt:
      'Salariat partagé, secrétariat mutualisé et temps dédié à la prévention réduisent la désertification dans les villes moyennes.',
    image: '/da-preview/img/hero-collage.jpg',
    aspect: 'aspect-[16/10]',
    colSpan: 'md:col-span-8',
    staggerClass: 'md:mt-10',
    href: '/da-preview/sans-cadre/article',
  },
  {
    id: 'rub-5',
    theme: 'Culture',
    dateNum: '03 DÉC',
    dateFull: 'Mercredi 3 décembre',
    readTime: '5 min',
    author: 'Tomás Vieira',
    title: 'Festivals d’été : la facture énergétique pousse les scènes locales au regroupement',
    excerpt:
      'Mutualiser les plateaux techniques et ralentir les tournées devient la condition de survie des programmations autonomes.',
    image: '/da-preview/img/paris-defense.jpg',
    aspect: 'aspect-[4/5]',
    colSpan: 'md:col-span-6',
    staggerClass: '',
    href: '/da-preview/sans-cadre/article',
  },
  {
    id: 'rub-6',
    theme: 'Économie',
    dateNum: '30 NOV',
    dateFull: 'Dimanche 30 novembre',
    readTime: '6 min',
    author: 'Camille Laurent',
    title: 'Tarifs bleus et réseaux locaux : qui finance la modernisation électrique rurale ?',
    excerpt:
      'Les syndicats départementaux réclament une révision de la péréquation nationale pour enfouir les lignes fragilisées.',
    image: '/da-preview/img/ministry-duotone.jpg',
    aspect: 'aspect-[16/10]',
    colSpan: 'md:col-span-6',
    staggerClass: 'md:mt-12',
    href: '/da-preview/sans-cadre/article',
  },
];

const THEMES = ['Tout', 'Climat', 'Mobilité', 'Économie', 'Culture', 'Société'] as const;
type ThemeFilter = (typeof THEMES)[number];
type ViewMode = 'table' | 'index' | 'frise';

function CursorProximityHeading({
  words,
  prefersReduced,
}: {
  words: string[];
  prefersReduced: boolean | null;
}) {
  const containerRef = useRef<HTMLHeadingElement | null>(null);
  const letterRefs = useRef<(HTMLSpanElement | null)[]>([]);
  const rafRef = useRef<number | null>(null);

  const handleMouseMove = (e: React.MouseEvent<HTMLHeadingElement>) => {
    if (prefersReduced) return;
    if (typeof window !== 'undefined' && window.matchMedia('(pointer: coarse)').matches) {
      return;
    }

    const clientX = e.clientX;
    const clientY = e.clientY;

    if (rafRef.current) cancelAnimationFrame(rafRef.current);
    rafRef.current = requestAnimationFrame(() => {
      for (const el of letterRefs.current) {
        if (!el) continue;
        const rect = el.getBoundingClientRect();
        const cx = rect.left + rect.width / 2;
        const cy = rect.top + rect.height / 2;
        const dist = Math.hypot(clientX - cx, clientY - cy);
        const radius = 150;
        if (dist < radius) {
          const factor = Math.pow(1 - dist / radius, 1.6);
          const lift = -7 * factor;
          el.style.transform = `translate3d(0, ${lift.toFixed(2)}px, 0)`;
          el.style.color = factor > 0.32 ? '#E0241A' : '#0A0A0C';
        } else {
          el.style.transform = 'translate3d(0, 0, 0)';
          el.style.color = '#0A0A0C';
        }
      }
    });
  };

  const resetLetters = () => {
    if (rafRef.current) cancelAnimationFrame(rafRef.current);
    for (const el of letterRefs.current) {
      if (!el) continue;
      el.style.transform = 'translate3d(0, 0, 0)';
      el.style.color = '#0A0A0C';
    }
  };

  useEffect(() => {
    return () => {
      if (rafRef.current) cancelAnimationFrame(rafRef.current);
    };
  }, []);

  let globalCharIndex = 0;

  return (
    <h1
      ref={containerRef}
      onMouseMove={handleMouseMove}
      onMouseLeave={resetLetters}
      className="font-display font-black text-4xl sm:text-6xl lg:text-[5.25rem] leading-[0.92] tracking-[-0.04em] select-none flex flex-wrap gap-x-[0.26em] gap-y-1"
    >
      {words.map((word, wIdx) => (
        <span key={`${word}-${wIdx}`} className="inline-flex whitespace-nowrap">
          {Array.from(word).map((char, cIdx) => {
            const idx = globalCharIndex++;
            return (
              <span
                key={`${wIdx}-${cIdx}`}
                ref={(el) => {
                  letterRefs.current[idx] = el;
                }}
                className="inline-block transition-[color] duration-150 will-change-transform"
              >
                {char}
              </span>
            );
          })}
        </span>
      ))}
    </h1>
  );
}

function ScrollVelocityTicker({ prefersReduced }: { prefersReduced: boolean | null }) {
  const trackRef = useRef<HTMLDivElement | null>(null);
  const { scrollY } = useScroll();
  const scrollVelocity = useVelocity(scrollY);
  const smoothVelocity = useSpring(scrollVelocity, {
    damping: 45,
    stiffness: 320,
  });

  useEffect(() => {
    if (prefersReduced) return;
    let rafId = 0;
    let offset = 0;
    let direction = -1;

    const tick = () => {
      const vel = smoothVelocity.get();
      if (vel > 20) direction = -1;
      else if (vel < -20) direction = 1;

      const speed = 0.45 + Math.min(Math.abs(vel) * 0.008, 4.2);
      offset += direction * speed;
      if (offset <= -50) offset += 50;
      if (offset >= 0) offset -= 50;

      if (trackRef.current) {
        trackRef.current.style.transform = `translate3d(${offset.toFixed(3)}%, 0, 0)`;
      }
      rafId = requestAnimationFrame(tick);
    };

    rafId = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(rafId);
  }, [prefersReduced, smoothVelocity]);

  const items = [
    'Trains de nuit',
    'Nappes phréatiques',
    'Loyers culturels',
    'Réseaux ruraux',
    'Centres municipaux',
    'Péréquation énergétique',
  ];

  return (
    <div
      aria-label="Mots-clés cinétiques de la rubrique"
      className="w-full overflow-x-clip border-y border-black/15 bg-[#EFECE5] py-3"
    >
      <div
        ref={trackRef}
        className="flex items-center whitespace-nowrap will-change-transform w-max"
      >
        {[0, 1].map((dup) => (
          <div key={dup} className="flex items-center gap-8 pr-8">
            {items.map((label, idx) => (
              <span
                key={`${dup}-${idx}`}
                className="inline-flex items-center gap-4 text-xs font-bold uppercase tracking-[0.12em] text-[#0A0A0C]"
              >
                <span className="h-1.5 w-1.5 bg-[#E0241A]" />
                <span>{label}</span>
              </span>
            ))}
          </div>
        ))}
      </div>
    </div>
  );
}

export function OpenRubriqueExperience() {
  const prefersReduced = useReducedMotion();
  const [theme, setTheme] = useState<ThemeFilter>('Tout');
  const [viewMode, setViewMode] = useState<ViewMode>('table');
  const [hoveredRow, setHoveredRow] = useState<RubriqueArticle | null>(null);
  const [tableHoverActive, setTableHoverActive] = useState(false);

  const previewRef = useRef<HTMLDivElement | null>(null);
  const badgeRef = useRef<HTMLDivElement | null>(null);
  const lastXRef = useRef<number>(0);

  const xPreviewTo = useRef<((v: number) => void) | null>(null);
  const yPreviewTo = useRef<((v: number) => void) | null>(null);
  const rPreviewTo = useRef<((v: number) => void) | null>(null);
  const xBadgeTo = useRef<((v: number) => void) | null>(null);
  const yBadgeTo = useRef<((v: number) => void) | null>(null);

  useEffect(() => {
    if (prefersReduced) return;
    if (previewRef.current) {
      xPreviewTo.current = gsap.quickTo(previewRef.current, 'x', {
        duration: 0.35,
        ease: 'power3.out',
      });
      yPreviewTo.current = gsap.quickTo(previewRef.current, 'y', {
        duration: 0.35,
        ease: 'power3.out',
      });
      rPreviewTo.current = gsap.quickTo(previewRef.current, 'rotation', {
        duration: 0.4,
        ease: 'power2.out',
      });
    }
    if (badgeRef.current) {
      xBadgeTo.current = gsap.quickTo(badgeRef.current, 'x', {
        duration: 0.24,
        ease: 'power3.out',
      });
      yBadgeTo.current = gsap.quickTo(badgeRef.current, 'y', {
        duration: 0.24,
        ease: 'power3.out',
      });
    }
  }, [prefersReduced, viewMode]);

  const filteredArticles = useMemo(() => {
    if (theme === 'Tout') return RUBRIQUE_ARTICLES;
    return RUBRIQUE_ARTICLES.filter((a) => a.theme === theme);
  }, [theme]);

  const handleIndexMouseMove = (e: React.MouseEvent<HTMLDivElement>) => {
    if (prefersReduced) return;
    const dx = e.clientX - lastXRef.current;
    lastXRef.current = e.clientX;
    const tilt = Math.max(-4.5, Math.min(4.5, dx * 0.16));

    xPreviewTo.current?.(e.clientX + 48);
    yPreviewTo.current?.(e.clientY - 140);
    rPreviewTo.current?.(tilt);
  };

  const handleTableMouseMove = (e: React.MouseEvent<HTMLDivElement>) => {
    if (prefersReduced) return;
    xBadgeTo.current?.(e.clientX + 16);
    yBadgeTo.current?.(e.clientY + 16);
  };

  return (
    <div id="rubrique-top" className="bg-[#FAF8F4] text-[#0A0A0C]">
      {/* 1. CURSOR-PROXIMITY HEADING + LIVE COUNT */}
      <header className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-10 sm:pt-14 pb-8">
        <div className="flex flex-wrap items-baseline justify-between gap-4 mb-5">
          <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
            Dossier &amp; Archives Thématiques
          </span>
          <div className="inline-flex items-baseline gap-2 text-xs font-semibold text-[#52525A]">
            <AnimatePresence mode="popLayout" initial={false}>
              <motion.span
                key={filteredArticles.length}
                initial={prefersReduced ? { opacity: 0 } : { y: 8, opacity: 0 }}
                animate={{ y: 0, opacity: 1 }}
                exit={prefersReduced ? { opacity: 0 } : { y: -8, opacity: 0 }}
                transition={{ duration: 0.2 }}
                className="font-display font-black text-xl text-[#0A0A0C] tabular-nums"
              >
                {String(filteredArticles.length).padStart(2, '0')}
              </motion.span>
            </AnimatePresence>
            <span>enquêtes publiées</span>
          </div>
        </div>

        <CursorProximityHeading
          words={['ÉCOLOGIE', '&', 'SOCIÉTÉ']}
          prefersReduced={prefersReduced}
        />

        <p className="mt-5 max-w-2xl text-base sm:text-lg leading-relaxed text-[#52525A]">
          Climat, infrastructures publiques, logement et mobilités du quotidien : parcourez les enquêtes sur trois plans ouverts sans aucune carte fermée.
        </p>

        {/* 2. CLIP-PATH ZERO-REFLOW FILTERS + SPATIAL VIEW SWITCHER */}
        <div className="mt-8 pt-6 border-t border-black/15 flex flex-wrap items-center justify-between gap-6">
          {/* Theme filter ink buttons */}
          <div role="tablist" aria-label="Filtrer par thématique" className="flex flex-wrap items-center gap-5">
            {THEMES.map((item) => {
              const active = theme === item;
              return (
                <button
                  key={item}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => setTheme(item)}
                  className={`relative pb-1.5 text-xs font-bold tracking-[0.02em] transition-colors cursor-pointer ${
                    active ? 'text-[#E0241A]' : 'text-[#52525A] hover:text-[#0A0A0C]'
                  }`}
                >
                  <span>{item}</span>
                  <span
                    aria-hidden="true"
                    className="absolute inset-x-0 bottom-0 h-[2px] bg-[#E0241A] transition-[clip-path] duration-300"
                    style={{
                      clipPath: active
                        ? 'inset(0% 0% 0% 0%)'
                        : 'inset(0% 100% 0% 0%)',
                    }}
                  />
                </button>
              );
            })}
          </div>

          {/* 3-View Spatial Mode Switch */}
          <div role="tablist" aria-label="Mode d'affichage" className="flex flex-wrap items-center gap-5">
            {[
              { id: 'table' as const, label: 'Table Lumineuse' },
              { id: 'index' as const, label: 'Index + Aperçu' },
              { id: 'frise' as const, label: 'Frise chronologique' },
            ].map((v) => {
              const active = viewMode === v.id;
              return (
                <button
                  key={v.id}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => setViewMode(v.id)}
                  className={`relative pb-1.5 text-xs font-semibold transition-colors cursor-pointer ${
                    active ? 'text-[#0A0A0C]' : 'text-[#52525A] hover:text-[#0A0A0C]'
                  }`}
                >
                  <span>{v.label}</span>
                  {active && (
                    <motion.span
                      layoutId="rubrique-view-line"
                      aria-hidden="true"
                      className="absolute inset-x-0 bottom-0 h-[2px] bg-[#0A0A0C]"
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
      </header>

      {/* 3. BANDE CINÉTIQUE DE VÉLOCITÉ */}
      <ScrollVelocityTicker prefersReduced={prefersReduced} />

      {/* 4. SPATIAL ARTICLE STREAM (Zero Card Borders / Zero Shadows) */}
      <section className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-12 pb-24">
        <AnimatePresence mode="wait">
          {viewMode === 'table' && (
            <motion.div
              key="view-table"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.2 }}
              onMouseMove={handleTableMouseMove}
              className="grid grid-cols-1 md:grid-cols-12 gap-x-10 gap-y-16 items-start"
            >
              {filteredArticles.map((article) => (
                <Link
                  key={article.id}
                  href={article.href}
                  onMouseEnter={() => setTableHoverActive(true)}
                  onMouseLeave={() => setTableHoverActive(false)}
                  className={`${article.colSpan} ${article.staggerClass} group block space-y-4`}
                >
                  <div className={`${article.aspect} w-full overflow-hidden bg-[#0A0A0C]`}>
                    <img
                      src={article.image}
                      alt={article.title}
                      className="w-full h-full object-cover transition-transform duration-700 group-hover:scale-[1.03]"
                    />
                  </div>
                  <div className="space-y-2">
                    <div className="flex items-center justify-between text-xs font-bold uppercase tracking-[0.06em]">
                      <span className="text-[#E0241A]">{article.theme}</span>
                      <span className="text-[#52525A] tabular-nums">
                        {article.dateNum} · {article.readTime}
                      </span>
                    </div>
                    <h2 className="font-display font-black text-2xl sm:text-3xl leading-[1.05] tracking-[-0.025em] group-hover:text-[#E0241A] transition-colors">
                      {article.title}
                    </h2>
                    <p className="text-sm leading-relaxed text-[#52525A]">
                      {article.excerpt}
                    </p>
                    <div className="text-xs font-semibold text-[#0A0A0C]">
                      Par {article.author}
                    </div>
                  </div>
                </Link>
              ))}
            </motion.div>
          )}

          {viewMode === 'index' && (
            <motion.div
              key="view-index"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.2 }}
              onMouseMove={handleIndexMouseMove}
              onMouseLeave={() => setHoveredRow(null)}
              className="divide-y divide-black/15 border-y border-black/15"
            >
              {filteredArticles.map((article) => (
                <Link
                  key={article.id}
                  href={article.href}
                  onMouseEnter={() => setHoveredRow(article)}
                  onFocus={() => setHoveredRow(article)}
                  onBlur={() => setHoveredRow(null)}
                  className="py-7 flex flex-col md:flex-row md:items-center justify-between gap-4 group"
                >
                  <div className="flex items-baseline gap-6 sm:gap-10 min-w-0">
                    <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A] w-20 shrink-0 tabular-nums">
                      {article.dateNum}
                    </span>
                    <div className="min-w-0 space-y-1">
                      <div className="text-[11px] font-bold uppercase tracking-[0.08em] text-[#52525A]">
                        {article.theme} · {article.author}
                      </div>
                      <h2 className="font-display font-black text-2xl sm:text-4xl leading-[1.04] tracking-[-0.03em] group-hover:text-[#E0241A] transition-colors">
                        {article.title}
                      </h2>
                    </div>
                  </div>
                  <div className="flex items-center gap-4 shrink-0 pl-0 sm:pl-28 md:pl-0">
                    <span className="text-xs font-semibold text-[#52525A] tabular-nums">
                      {article.readTime}
                    </span>
                    <IconArrowRight
                      size={18}
                      className="text-[#52525A] group-hover:text-[#E0241A] group-hover:translate-x-1.5 transition-all"
                    />
                  </div>
                </Link>
              ))}
            </motion.div>
          )}

          {viewMode === 'frise' && (
            <motion.div
              key="view-frise"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.2 }}
              className="divide-y divide-black/15 border-y border-black/15"
            >
              {filteredArticles.map((article) => (
                <Link
                  key={article.id}
                  href={article.href}
                  className="py-8 grid grid-cols-1 md:grid-cols-12 gap-6 items-baseline group"
                >
                  <div className="md:col-span-3 space-y-1">
                    <div className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em] tabular-nums text-[#E0241A]">
                      {article.dateNum}
                    </div>
                    <div className="text-xs font-semibold text-[#52525A]">
                      {article.theme} · {article.readTime}
                    </div>
                  </div>
                  <div className="md:col-span-7 space-y-2">
                    <h2 className="font-display font-black text-2xl sm:text-3xl leading-[1.08] tracking-[-0.025em] group-hover:text-[#E0241A] transition-colors">
                      {article.title}
                    </h2>
                    <p className="text-sm sm:text-base leading-relaxed text-[#52525A] max-w-2xl">
                      {article.excerpt}
                    </p>
                  </div>
                  <div className="md:col-span-2 md:text-right text-xs font-semibold text-[#0A0A0C] group-hover:text-[#E0241A] transition-colors">
                    Lire l’enquête →
                  </div>
                </Link>
              ))}
            </motion.div>
          )}
        </AnimatePresence>
      </section>

      {/* Cursor-following bare "Lire" cue in Table Lumineuse */}
      {!prefersReduced && viewMode === 'table' && (
        <div
          ref={badgeRef}
          aria-hidden="true"
          className={`hidden lg:flex fixed top-0 left-0 z-40 pointer-events-none items-center gap-1.5 text-xs font-bold uppercase tracking-[0.08em] text-[#FAF8F4] bg-[#E0241A] px-3 py-1 transition-opacity duration-200 ${
            tableHoverActive ? 'opacity-100' : 'opacity-0'
          }`}
        >
          <span>Lire</span>
          <IconArrowRight size={12} />
        </div>
      )}

      {/* Cursor-following floating raw image in Index + Aperçu */}
      {!prefersReduced && viewMode === 'index' && (
        <div
          ref={previewRef}
          aria-hidden="true"
          className={`hidden lg:block fixed top-0 left-0 z-40 pointer-events-none w-72 aspect-[16/10] overflow-hidden bg-[#0A0A0C] transition-opacity duration-200 ${
            hoveredRow ? 'opacity-100' : 'opacity-0'
          }`}
        >
          {hoveredRow && (
            <img
              src={hoveredRow.image}
              alt=""
              className="w-full h-full object-cover"
            />
          )}
        </div>
      )}
    </div>
  );
}
