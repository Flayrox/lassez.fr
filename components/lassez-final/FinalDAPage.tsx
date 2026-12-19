'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowRight } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import {
  FinalHeroCarousel,
  type FinalHeroArticle,
} from './FinalHeroCarousel';
import { HoverCoverProvider, useHoverCover } from './HoverCoverPreview';
import {
  AcousticNeedleRibbon,
  EditorialBevelDivider,
} from './LassezEditorialAssets';
import { LassezMicCartouche } from './LassezSigneEnMarche';

const HERO_ARTICLES: FinalHeroArticle[] = [
  {
    id: 'h-1',
    category: 'Mobilité · Écologie',
    date: '13 décembre',
    author: 'Camille Laurent',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    excerpt:
      'Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes absorbés par les travaux : état des lieux d’une promesse attendue mais bloquée dans les aiguillages.',
    image: '/da-preview/img/hero-collage.jpg',
    href: '/da-preview/final/article',
    related: [
      { label: 'Les chiffres des péages par corridor', href: '/da-preview/final/article' },
      { label: 'Le modèle Nightjet à l’épreuve', href: '/da-preview/final/article' },
    ],
  },
  {
    id: 'h-2',
    category: 'Économie · Villes',
    date: '12 décembre',
    author: 'Hugo Delmas',
    title: 'Zéro artificialisation : la fronde des maires contre le calcul des friches',
    excerpt:
      'Les élus ruraux demandent que la dépollution des anciens sites industriels soit financée au niveau national plutôt que portée par les petites communes.',
    image: '/da-preview/img/paris-defense.jpg',
    href: '/da-preview/final/article',
    related: [
      { label: 'Explorer le dossier Territoires', href: '/da-preview/final/article' },
      { label: 'Écouter le reportage sonore', href: '/da-preview/final/article' },
    ],
  },
  {
    id: 'h-3',
    category: 'Société · Entretien',
    date: '11 décembre',
    author: 'Nadia Benali',
    title: '« Réduire la semaine de travail change d’abord le rapport au temps »',
    excerpt:
      'Trois ans après son passage à quatre jours dans douze PME industrielles, le bilan social dépasse la simple question salariale.',
    image: '/da-preview/img/ministry-duotone.jpg',
    href: '/da-preview/final/article',
    related: [
      { label: 'Écouter l’entretien intégral', href: '/da-preview/final/article' },
      { label: 'Tous les grands entretiens', href: '/da-preview/final/article' },
    ],
  },
];

const CONTINUOUS_DISPATCHES = [
  {
    category: 'Énergie',
    time: '09:40',
    title: 'Réseaux ruraux : qui finance l’enfouissement des lignes après les tempêtes',
    summary:
      'Les syndicats départementaux demandent une péréquation nationale pour sécuriser les communes fragiles.',
    href: '/da-preview/final/article',
  },
  {
    category: 'Santé publique',
    time: '08:15',
    title: 'Centres municipaux : comment le salariat partagé retient les praticiens',
    summary:
      'La mutualisation administrative redonne trente pour cent de temps médical direct dans douze villes moyennes.',
    href: '/da-preview/final/article',
  },
  {
    category: 'Villes',
    time: 'Hier',
    title: 'Loyers commerciaux : comment l’indexation chasse les librairies des centres',
    href: '/da-preview/final/article',
  },
  {
    category: 'Culture',
    time: 'Hier',
    title: 'Salles d’art et d’essai : les moins de 25 ans tirent la fréquentation d’automne',
    href: '/da-preview/final/article',
  },
];

interface LowerInvestigation {
  category: string;
  title: string;
  excerpt: string;
  author: string;
  image?: string;
  hoverImage?: string;
  href: string;
}

const LOWER_INVESTIGATIONS: LowerInvestigation[] = [
  {
    category: 'Politique budgétaire',
    title: 'Les Régions réclament une part directe de la taxe aérienne pour rénover les petites lignes',
    excerpt:
      'Le besoin annuel est chiffré à un milliard et demi d’euros pour maintenir les tronçons menacés de fermeture.',
    author: 'Camille Laurent · 10 décembre',
    image: '/da-preview/img/paris-defense.jpg',
    href: '/da-preview/final/article',
  },
  {
    category: 'Logement',
    title: 'Encadrement des loyers : quatre ans de contrôles municipaux passés au crible',
    excerpt:
      'Lorsque les villes instruisent elles-mêmes les signalements, le taux de mise en conformité double.',
    author: 'Sonia Benali · 09 décembre',
    hoverImage: '/da-preview/img/hero-collage.jpg',
    href: '/da-preview/final/article',
  },
  {
    category: 'Industrie',
    title: 'Recyclage des batteries : les premiers sites français dépassent 90 % de récupération',
    excerpt:
      'Deux usines pilotes valident la réutilisation du cobalt et du nickel sans perte de pureté.',
    author: 'Hugo Delmas · 08 décembre',
    hoverImage: '/da-preview/img/ministry-duotone.jpg',
    href: '/da-preview/final/article',
  },
];

function LowerInvestigationCard({
  item,
  positionClass,
}: {
  item: LowerInvestigation;
  positionClass: string;
}) {
  const { showCover, moveCover, hideCover } = useHoverCover();
  const hasHoverCover = !item.image && Boolean(item.hoverImage);

  return (
    <Link
      href={item.href}
      onPointerEnter={(e) => {
        if (hasHoverCover && item.hoverImage) {
          showCover(
            {
              image: item.hoverImage,
              category: item.category,
              title: item.title,
            },
            e.clientX,
            e.clientY
          );
        }
      }}
      onPointerMove={(e) => {
        if (hasHoverCover) moveCover(e.clientX, e.clientY);
      }}
      onPointerLeave={() => {
        if (hasHoverCover) hideCover();
      }}
      onFocus={() => {
        if (hasHoverCover) hideCover();
      }}
      className={`group block space-y-3 ${positionClass}`}
    >
      {item.image && (
        <div
          className="aspect-[16/9] w-full overflow-hidden bg-[#E9E9E5]"
          style={{
            clipPath:
              'polygon(0 0, 100% 0, 100% calc(100% - 14px), calc(100% - 14px) 100%, 0 100%)',
          }}
        >
          <img
            src={item.image}
            alt={item.title}
            width={480}
            height={270}
            className="w-full h-full object-cover transition-[transform] duration-500 group-hover:scale-[1.03]"
          />
        </div>
      )}
      <div className="flex items-center justify-between gap-2">
        <p className="text-xs font-bold text-[#FF1E00]">{item.category}</p>
        {hasHoverCover && (
          <span className="hidden md:inline text-[11px] font-semibold text-[#45454B] opacity-0 group-hover:opacity-100 transition-[opacity] duration-150">
            Aperçu ↗
          </span>
        )}
      </div>
      <h3 className="font-display font-black text-xl leading-tight tracking-[-0.02em] group-hover:text-[#FF1E00] transition-[color] duration-150">
        {item.title}
      </h3>
      <p className="text-sm leading-relaxed text-[#45454B]">{item.excerpt}</p>
      <p className="text-xs font-medium text-[#0B0B0D]">{item.author}</p>
    </Link>
  );
}

export function FinalDAPage() {
  const [activeRubric, setActiveRubric] = useState<string>('À la une');
  const [toastMsg, setToastMsg] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToastMsg(msg);
    setTimeout(() => setToastMsg(null), 1800);
  };

  return (
    <HoverCoverProvider>
      <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased selection:bg-[#FF1E00] selection:text-white overflow-x-clip">
        <FinalHeader
          buttonFamily="cesure"
          activeRubric={activeRubric}
          onSelectRubric={setActiveRubric}
        />

        <main id="contenu-principal" className="flex-1 pb-20">
          <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-6 sm:pt-8 space-y-12">
            {/* ZONE 1 : PLANCHE AÉRÉE 3 / 9 — EN CONTINU À GAUCHE, CARROUSEL + SOUTENIR & SUIVANTS À DROITE */}
            <section
              aria-label="À la une de L'Assez"
              className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start"
            >
              <div className="order-2 lg:order-1 lg:col-span-3 lg:pr-6 lg:border-r lg:border-[#0B0B0D]/15">
                <div className="flex items-baseline justify-between pb-3 border-b border-[#0B0B0D]/20">
                  <h2 className="font-display font-black text-lg tracking-[-0.02em] inline-flex items-center gap-2">
                    <span className="inline-block w-2 h-3 bg-[#FF1E00] -skew-x-[12deg]" />
                    <span>En continu</span>
                  </h2>
                  <Link
                    href="/da-preview/final/article"
                    className="text-xs font-semibold text-[#FF1E00] hover:underline underline-offset-4"
                  >
                    Tout voir
                  </Link>
                </div>

                <div className="divide-y divide-[#0B0B0D]/10">
                  {CONTINUOUS_DISPATCHES.map((item) => (
                    <Link
                      key={item.title}
                      href={item.href}
                      className="block py-3.5 group space-y-1"
                    >
                      <div className="flex items-center justify-between text-xs font-semibold">
                        <span className="text-[#FF1E00]">{item.category}</span>
                        <span className="text-[#45454B] tabular-nums">
                          {item.time}
                        </span>
                      </div>
                      <h3 className="font-display font-bold text-base leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                        {item.title}
                      </h3>
                      {item.summary && (
                        <p className="text-sm leading-relaxed text-[#45454B]">
                          {item.summary}
                        </p>
                      )}
                    </Link>
                  ))}
                </div>
              </div>

              <div className="order-1 lg:order-2 lg:col-span-9">
                <FinalHeroCarousel
                  articles={HERO_ARTICLES}
                  buttonFamily="cesure"
                  onSupportSelect={notify}
                />
              </div>
            </section>

            <EditorialBevelDivider />

            {/* ZONE 2 : STUDIO AUDIO + 3 ENQUÊTES RÉCENTES (APERÇU FLOTTANT AU SURVOL SUR LES CARTES SANS PHOTO) */}
            <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
              <div className="lg:col-span-3">
                <Link
                  href="/da-preview/final/podcasts"
                  className="group block bg-[#E9E9E5] p-5 space-y-4 border-l-2 border-[#FF1E00]"
                  style={{
                    clipPath:
                      'polygon(0 0, 100% 0, 100% calc(100% - 16px), calc(100% - 16px) 100%, 0 100%)',
                  }}
                >
                  <div className="flex items-center justify-between gap-2">
                    <LassezMicCartouche logoHeight={16} />
                    <span className="inline-flex items-center gap-1.5 text-xs font-bold text-[#FF1E00]">
                      <span>Ép. 48</span>
                      <IconArrowRight size={14} />
                    </span>
                  </div>
                  <AcousticNeedleRibbon />
                  <h2 className="font-display font-black text-xl leading-tight tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                    Le rail sous tension : qui paie vraiment la nuit ferroviaire ?
                  </h2>
                  <p className="text-xs font-medium text-[#45454B]">
                    Écouter l’entretien et lire la transcription synchronisée
                  </p>
                </Link>
              </div>

              <div className="lg:col-span-9 space-y-6">
                <div className="flex items-baseline justify-between gap-4">
                  <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                    Enquêtes et dossiers récents
                  </h2>
                  <Link
                    href="/da-preview/final/article"
                    className="text-xs font-semibold text-[#FF1E00] hover:underline underline-offset-4"
                  >
                    Lire le dossier →
                  </Link>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-0 md:divide-x md:divide-[#0B0B0D]/15">
                  {LOWER_INVESTIGATIONS.map((item, i) => (
                    <LowerInvestigationCard
                      key={item.title}
                      item={item}
                      positionClass={
                        i === 0 ? 'md:pr-6' : i === 2 ? 'md:pl-6' : 'md:px-6'
                      }
                    />
                  ))}
                </div>
              </div>
            </section>
          </div>
        </main>

        <FinalFooter />

        {toastMsg && (
          <div className="fixed bottom-5 right-5 z-50 bg-[#0B0B0D] text-white px-4 py-2 text-xs font-semibold">
            {toastMsg}
          </div>
        )}
      </div>
    </HoverCoverProvider>
  );
}
