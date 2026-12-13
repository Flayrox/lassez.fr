'use client';

import React, { useState } from 'react';
import { useReducedMotion } from 'motion/react';
import type { OpenHeroArticle } from './OpenHeroCarousel';

type AtmosphericRow = OpenHeroArticle & {
  num: string;
  bgColor: string;
};

const ATMOSPHERIC_EDITION: AtmosphericRow[] = [
  {
    num: '01',
    id: 'ed-01',
    category: 'Écologie',
    readTime: '6 min',
    date: 'Aujourd’hui',
    author: 'Camille Laurent',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    excerpt:
      'Rames vieillissantes, péages ferroviaires et sillons nocturnes saturés freinent une alternative climatique plébiscitée.',
    image: '/da-preview/img/hero-collage.jpg',
    bgColor: '#142920',
  },
  {
    num: '02',
    id: 'ed-02',
    category: 'Économie',
    readTime: '5 min',
    date: 'Aujourd’hui',
    author: 'Lucas Meyer',
    title: 'Télétravail et bureaux vides : la mue discrète de La Défense',
    excerpt:
      'Entre reconversions en résidences étudiantes et nouveaux baux modulables, le quartier d’affaires cherche un second équilibre.',
    image: '/da-preview/img/paris-defense.jpg',
    bgColor: '#121E36',
  },
  {
    num: '03',
    id: 'ed-03',
    category: 'Société',
    readTime: '8 min',
    date: 'Hier',
    author: 'Nadia Benali',
    title: '« Réduire la semaine de travail change d’abord le rapport au temps »',
    excerpt:
      'Bilan sans fard après trois ans d’expérimentation de la semaine en quatre jours dans quatorze PME industrielles et de services.',
    image: '/da-preview/img/ministry-duotone.jpg',
    bgColor: '#471E17',
  },
  {
    num: '04',
    id: 'ed-04',
    category: 'Culture',
    readTime: '4 min',
    date: 'Aujourd’hui',
    author: 'Clara Vasseur',
    title: 'Festivals indépendants : la carte culturelle qui résiste en région',
    excerpt:
      'Loins des grands tourneurs privés, des équipes associatives maintiennent une création vivante à prix accessibles.',
    image: '/da-preview/img/hero-collage.jpg',
    bgColor: '#29182E',
  },
  {
    num: '05',
    id: 'ed-05',
    category: 'Territoires',
    readTime: '7 min',
    date: 'Il y a 2 jours',
    author: 'Samir Haddad',
    title: 'Eau potable : comment quarante communes reprennent la régie publique',
    excerpt:
      'Retour sur des remunicipalisations pragmatiques qui réduisent les fuites de réseau sans alourdir la facture.',
    image: '/da-preview/img/paris-defense.jpg',
    bgColor: '#1830E8',
  },
  {
    num: '06',
    id: 'ed-06',
    category: 'Médias',
    readTime: '6 min',
    date: 'Il y a 3 jours',
    author: 'La rédaction',
    title: 'Presse locale : ce que changent les coopératives de lecteurs',
    excerpt:
      'Des rédactions rurales aux quotidiens urbains, de nouveaux modèles d’actionnariat citoyen garantissent l’indépendance.',
    image: '/da-preview/img/ministry-duotone.jpg',
    bgColor: '#0A0A0C',
  },
];

export function AtmosphericRackIndex({
  onSelectArticle,
}: {
  onSelectArticle: (article: OpenHeroArticle) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  const activeRow = hoveredIdx !== null ? ATMOSPHERIC_EDITION[hoveredIdx] : null;
  const isDarkAtmosphere = activeRow !== null;

  return (
    <section
      id="edition"
      onMouseLeave={() => setHoveredIdx(null)}
      className="relative w-full py-20 sm:py-28 transition-colors duration-500 ease-out overflow-hidden"
      style={{
        backgroundColor: activeRow ? activeRow.bgColor : '#F2EFE8',
        color: isDarkAtmosphere ? '#FAF8F4' : '#0A0A0C',
      }}
    >
      {/* Subtle 44px atmospheric ambient background bleed when hovering a row */}
      {activeRow && !prefersReduced && (
        <img
          src={activeRow.image}
          alt=""
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 w-full h-full object-cover opacity-20 transition-opacity duration-500"
          style={{ filter: 'blur(44px)' }}
        />
      )}

      <div className="relative z-10 max-w-[1400px] mx-auto px-5 sm:px-8 space-y-12">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="space-y-1.5">
            <div
              className={`inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] ${
                isDarkAtmosphere ? 'text-white/80' : 'text-[#E0241A]'
              }`}
            >
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>L’Édition du Jour · 6 temps forts</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.035em]">
              Index atmosphérique à mise au point optique.
            </h2>
          </div>
          <span
            className={`text-xs ${
              isDarkAtmosphere ? 'text-white/70' : 'text-[#52525A]'
            }`}
          >
            Survolez un titre pour basculer l’atmosphère et flouter ses voisins
          </span>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
          {/* Open Rack-Focus Index Rows (ZERO card boxes) */}
          <div className="lg:col-span-8">
            {ATMOSPHERIC_EDITION.map((row, idx) => {
              const isFocused = hoveredIdx === idx;
              const isSiblingDefocused =
                hoveredIdx !== null && hoveredIdx !== idx;

              return (
                <button
                  key={row.id}
                  type="button"
                  onMouseEnter={() => setHoveredIdx(idx)}
                  onFocus={() => setHoveredIdx(idx)}
                  onClick={() => onSelectArticle(row)}
                  className={`w-full py-6 sm:py-7 text-left grid grid-cols-[44px_1fr_auto] items-baseline gap-4 sm:gap-6 cursor-pointer group focus:outline-none border-b ${
                    isDarkAtmosphere ? 'border-white/15' : 'border-black/15'
                  }`}
                >
                  <span
                    className={`text-sm font-bold tabular-nums transition-colors ${
                      isFocused ? 'text-[#E0241A]' : 'opacity-65'
                    }`}
                  >
                    {row.num}
                  </span>

                  {/* Dual-Layer GPU Crossfade Title for 60fps 1D Rack-Focus Sibling Blur */}
                  <div
                    className={`relative transition-transform duration-300 ease-out ${
                      isFocused && !prefersReduced ? 'translate-x-3' : ''
                    }`}
                  >
                    <div className="flex items-center gap-2 text-xs mb-1 opacity-75">
                      <span className="font-bold uppercase tracking-[0.06em]">
                        {row.category}
                      </span>
                      <span>· {row.author}</span>
                    </div>

                    <div className="relative">
                      {/* Crisp primary title */}
                      <span
                        className={`block font-display font-black text-2xl sm:text-3xl leading-[1.06] tracking-[-0.03em] transition-opacity duration-200 ${
                          isSiblingDefocused && !prefersReduced
                            ? 'opacity-25'
                            : isSiblingDefocused
                              ? 'opacity-40'
                              : 'opacity-100'
                        }`}
                      >
                        {isFocused && (
                          <span className="inline-block w-2 h-5 bg-[#E0241A] -skew-x-[18deg] mr-2.5 align-middle" />
                        )}
                        {row.title}
                      </span>

                      {/* Pre-filtered 1D horizontal blur phantom (GPU opacity crossfade only!) */}
                      {!prefersReduced && (
                        <span
                          aria-hidden="true"
                          className={`pointer-events-none absolute inset-0 font-display font-black text-2xl sm:text-3xl leading-[1.06] tracking-[-0.03em] transition-opacity duration-200 ${
                            isSiblingDefocused ? 'opacity-65' : 'opacity-0'
                          }`}
                          style={{ filter: 'url(#la-x-sm)' }}
                        >
                          {row.title}
                        </span>
                      )}
                    </div>
                  </div>

                  <span className="text-xs font-medium tabular-nums opacity-65">
                    {row.readTime}
                  </span>
                </button>
              );
            })}
          </div>

          {/* Unframed Dissolved-Edge Photo Preview Column (Desktop lg:+) */}
          <div className="hidden lg:block lg:col-span-4 sticky top-28 space-y-4">
            {activeRow ? (
              <div className="space-y-4">
                <div
                  className="aspect-[4/5] w-full overflow-hidden"
                  style={{
                    maskImage:
                      'linear-gradient(90deg, transparent 0%, #000 12%, #000 88%, transparent 100%)',
                    WebkitMaskImage:
                      'linear-gradient(90deg, transparent 0%, #000 12%, #000 88%, transparent 100%)',
                  }}
                >
                  <img
                    key={activeRow.id}
                    src={activeRow.image}
                    alt={activeRow.title}
                    className="w-full h-full object-cover"
                  />
                </div>
                <p className="text-sm text-white/85 leading-relaxed">
                  {activeRow.excerpt}
                </p>
                <div className="text-xs font-semibold text-white">
                  Cliquer sur le titre pour lire l’article →
                </div>
              </div>
            ) : (
              <div className="py-12 space-y-3 text-sm text-[#52525A]">
                <div className="w-10 h-[2px] bg-[#E0241A]" />
                <p className="leading-relaxed">
                  Pointez n’importe quel temps fort à gauche : la page bascule dans sa tonalité, isole le sujet et ouvre son tirage photographique sans cadre.
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
