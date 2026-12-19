'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowRight, IconChevronDown } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';

type ComprendreTheme =
  | 'Tous'
  | 'Énergie & Transports'
  | 'Territoires'
  | 'Travail'
  | 'Médias';

interface ExplainerDossier {
  num: string;
  theme: Exclude<ComprendreTheme, 'Tous'>;
  figure: string;
  figureLabel: string;
  title: string;
  summary: string;
  points: string[];
  href: string;
}

const THEMES: ComprendreTheme[] = [
  'Tous',
  'Énergie & Transports',
  'Territoires',
  'Travail',
  'Médias',
];

const DOSSIERS: ExplainerDossier[] = [
  {
    num: '01',
    theme: 'Énergie & Transports',
    figure: '38 %',
    figureLabel: 'part des péages dans certains coûts nocturnes',
    title: 'Péages ferroviaires : comment est calculé le prix d’un sillon',
    summary:
      'Pour circuler sur le réseau national, chaque opérateur verse des redevances à SNCF Réseau. Un mécanisme décisif pour l’avenir des trains de nuit.',
    points: [
      'Les péages servent à financer l’entretien, la signalisation et le renouvellement des voies.',
      'Sur les lignes internationales, chaque pays applique sa propre grille tarifaire, ce qui complique les montages nocturnes.',
      'Les États peuvent compenser une partie de la facture via des conventions de service public.',
    ],
    href: '/da-preview/final/article',
  },
  {
    num: '02',
    theme: 'Territoires',
    figure: '2050',
    figureLabel: 'objectif légal de zéro artificialisation nette',
    title: 'Zéro artificialisation nette : ce que change le calcul des friches',
    summary:
      'La loi fixe un cap de sobriété foncière, mais la réhabilitation des anciens sites industriels coûte souvent plus cher que la construction neuve.',
    points: [
      'Le rythme de consommation d’espaces naturels doit être réduit par étapes jusqu’en 2050.',
      'Les petites communes disposent rarement de l’ingénierie nécessaire pour monter un dossier de dépollution.',
      'La mutualisation départementale et les financements nationaux restent au cœur des débats parlementaires.',
    ],
    href: '/da-preview/final/article',
  },
  {
    num: '03',
    theme: 'Travail',
    figure: '2×',
    figureLabel: 'hausse des contrôles dans six métropoles',
    title: 'Encadrement des loyers : comment fonctionnent les sanctions',
    summary:
      'Lorsque le loyer dépasse le plafond autorisé, les locataires peuvent saisir la préfecture ou la ville pour obtenir une baisse et un remboursement.',
    points: [
      'Chaque quartier dispose d’un loyer de référence majoré calculé selon le type et l’année de construction du logement.',
      'Le complément de loyer doit correspondre à des caractéristiques exceptionnelles et précises.',
      'La multiplication des contrôles vise surtout les annonces en ligne avant la signature du bail.',
    ],
    href: '/da-preview/final/article',
  },
  {
    num: '04',
    theme: 'Médias',
    figure: '100 %',
    figureLabel: 'financement lecteurs sur les rédactions sans pub',
    title: 'Aides publiques à la presse : qui touche réellement l’argent',
    summary:
      'Distribution postale, aides directes, déductions fiscales : une architecture ancienne qui profite encore massivement aux grands groupes nationaux.',
    points: [
      'Une large part des soutiens passe par l’acheminement papier et les coûts d’imprimerie.',
      'Les médias natifs numériques indépendants accèdent plus difficilement aux mécanismes principaux.',
      'La transparence sur la propriété capitalistique reste l’enjeu central des réformes évoquées.',
    ],
    href: '/da-preview/final/article',
  },
];

export function FinalComprendrePage({
  embedded = false,
  defaultArticleHref = '/da-preview/final/article',
}: {
  embedded?: boolean;
  defaultArticleHref?: string;
} = {}) {
  const [theme, setTheme] = useState<ComprendreTheme>('Tous');
  const [openNum, setOpenNum] = useState<string | null>('01');

  const visible =
    theme === 'Tous' ? DOSSIERS : DOSSIERS.filter((d) => d.theme === theme);

  const content = (
    <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-10">
          <header className="space-y-4 border-b border-[#0B0B0D]/15 pb-8 max-w-3xl">
            <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
              Comprendre
            </p>
            <h1 className="font-display font-black text-4xl sm:text-6xl leading-[0.96] tracking-[-0.035em] text-[#0B0B0D]">
              Les dossiers de fond pour suivre les mécanismes publics
            </h1>
            <p className="text-base sm:text-lg leading-relaxed text-[#45454B]">
              Des fiches courtes et sourcées pour replacer un texte de loi, un budget ou une polémique dans son cadre réel.
            </p>
          </header>

          {/* Filtre par thème */}
          <div className="flex flex-wrap items-center gap-2">
            {THEMES.map((item) => {
              const active = theme === item;
              return (
                <button
                  key={item}
                  type="button"
                  onClick={() => setTheme(item)}
                  className={`px-4 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
                    active
                      ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                      : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
                  }`}
                  style={{
                    clipPath:
                      'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                  }}
                >
                  {item}
                </button>
              );
            })}
          </div>

          {/* Grille de fiches CMS-ready */}
          <section className="grid grid-cols-1 md:grid-cols-2 gap-6 items-start">
            {visible.map((dossier) => {
              const isOpen = openNum === dossier.num;
              return (
                <article
                  key={dossier.num}
                  className="bg-[#EDEBE4] p-6 sm:p-8 space-y-5 border-t-2 border-[#0B0B0D]"
                  style={{
                    clipPath:
                      'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
                  }}
                >
                  <div className="flex items-start justify-between gap-4">
                    <div className="space-y-1">
                      <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                        {dossier.theme}
                      </span>
                      <p className="font-display font-black text-3xl text-[#0B0B0D]/25 leading-none tabular-nums">
                        {dossier.num}
                      </p>
                    </div>
                    <div className="text-right max-w-[170px]">
                      <p className="font-display font-black text-3xl leading-none tracking-[-0.03em] text-[#FF1E00] tabular-nums">
                        {dossier.figure}
                      </p>
                      <p className="text-xs text-[#45454B] leading-snug mt-1">
                        {dossier.figureLabel}
                      </p>
                    </div>
                  </div>

                  <h2 className="font-display font-black text-2xl leading-[1.1] tracking-[-0.025em] text-[#0B0B0D]">
                    {dossier.title}
                  </h2>

                  <p className="text-sm sm:text-base leading-relaxed text-[#45454B]">
                    {dossier.summary}
                  </p>

                  <div className="pt-2 border-t border-[#0B0B0D]/15 space-y-3">
                    <button
                      type="button"
                      onClick={() => setOpenNum(isOpen ? null : dossier.num)}
                      aria-expanded={isOpen}
                      className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.06em] text-[#0B0B0D] hover:text-[#FF1E00] cursor-pointer"
                    >
                      <span>3 points pour comprendre</span>
                      <IconChevronDown
                        size={15}
                        className={`transition-[transform] duration-150 ${
                          isOpen ? 'rotate-180' : ''
                        }`}
                      />
                    </button>

                    {isOpen && (
                      <ol className="space-y-2 text-sm leading-relaxed text-[#0B0B0D]/90 pl-4 list-decimal">
                        {dossier.points.map((pt) => (
                          <li key={pt}>{pt}</li>
                        ))}
                      </ol>
                    )}

                    <div className="pt-2">
                      <Link
                        href={embedded ? defaultArticleHref : dossier.href}
                        className="inline-flex items-center gap-2 text-sm font-bold text-[#FF1E00] hover:underline underline-offset-4"
                      >
                        <span>Lire l’enquête complète</span>
                        <IconArrowRight size={15} />
                      </Link>
                    </div>
                  </div>
                </article>
              );
            })}
          </section>
    </div>
  );

  if (embedded) return content;

  return (
    <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased">
      <FinalHeader
        buttonFamily="cesure"
        activeRubric="À la une"
        onSelectRubric={() => {}}
        alwaysShowSoutenirTab
      />
      <main id="contenu-principal" className="flex-1 w-full">
        {content}
      </main>
      <FinalFooter />
    </div>
  );
}
