'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowRight } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import {
  FinalHeroCarousel,
  type FinalHeroArticle,
} from './FinalHeroCarousel';
import {
  BUTTON_FAMILIES,
  ButtonFamily,
  FinalActionButton,
} from './FinalButtons';
import {
  AcousticNeedleRibbon,
  EditorialBevelDivider,
} from './LassezEditorialAssets';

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
    href: '/da-preview/sans-cadre/article',
    related: [
      { label: 'Les chiffres des péages par corridor', href: '/da-preview/sans-cadre/article' },
      { label: 'Le modèle Nightjet à l’épreuve', href: '/da-preview/sans-cadre/rubrique' },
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
    href: '/da-preview/sans-cadre/rubrique',
    related: [
      { label: 'Explorer le dossier Territoires', href: '/da-preview/sans-cadre/rubrique' },
      { label: 'Écouter le reportage sonore', href: '/da-preview/sans-cadre/podcasts' },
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
    href: '/da-preview/sans-cadre/podcasts',
    related: [
      { label: 'Écouter l’entretien intégral', href: '/da-preview/sans-cadre/podcasts' },
      { label: 'Tous les grands entretiens', href: '/da-preview/sans-cadre/rubrique' },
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
    href: '/da-preview/sans-cadre/rubrique',
  },
  {
    category: 'Santé publique',
    time: '08:15',
    title: 'Centres municipaux : comment le salariat partagé retient les praticiens',
    summary:
      'La mutualisation administrative redonne trente pour cent de temps médical direct dans douze villes moyennes.',
    href: '/da-preview/sans-cadre/article',
  },
  {
    category: 'Villes',
    time: 'Hier',
    title: 'Loyers commerciaux : comment l’indexation chasse les librairies des centres',
    href: '/da-preview/sans-cadre/rubrique',
  },
  {
    category: 'Culture',
    time: 'Hier',
    title: 'Salles d’art et d’essai : les moins de 25 ans tirent la fréquentation d’automne',
    href: '/da-preview/sans-cadre/rubrique',
  },
];

const LOWER_INVESTIGATIONS = [
  {
    category: 'Politique budgétaire',
    title: 'Les Régions réclament une part directe de la taxe aérienne pour rénover les petites lignes',
    excerpt:
      'Le besoin annuel est chiffré à un milliard et demi d’euros pour maintenir les tronçons menacés de fermeture.',
    author: 'Camille Laurent · 10 décembre',
    image: '/da-preview/img/paris-defense.jpg',
    href: '/da-preview/sans-cadre/article',
  },
  {
    category: 'Logement',
    title: 'Encadrement des loyers : quatre ans de contrôles municipaux passés au crible',
    excerpt:
      'Lorsque les villes instruisent elles-mêmes les signalements, le taux de mise en conformité double.',
    author: 'Sonia Benali · 09 décembre',
    href: '/da-preview/sans-cadre/rubrique',
  },
  {
    category: 'Industrie',
    title: 'Recyclage des batteries : les premiers sites français dépassent 90 % de récupération',
    excerpt:
      'Deux usines pilotes valident la réutilisation du cobalt et du nickel sans perte de pureté.',
    author: 'Hugo Delmas · 08 décembre',
    href: '/da-preview/sans-cadre/rubrique',
  },
];

export function FinalDAPage() {
  const [buttonFamily, setButtonFamily] = useState<ButtonFamily>('cesure');
  const [activeRubric, setActiveRubric] = useState<string>('À la une');
  const [toastMsg, setToastMsg] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToastMsg(msg);
    setTimeout(() => setToastMsg(null), 1800);
  };

  const handleShareTest = async (familyName: string) => {
    try {
      await navigator.clipboard.writeText(
        typeof window !== 'undefined' ? window.location.href : 'https://lassez.fr'
      );
    } catch {
      // Ignorer si clipboard bloqué
    }
    notify(`Lien copié (${familyName})`);
  };

  return (
    <div className="min-h-screen bg-[#FAF9F6] text-[#1C2330] font-body antialiased selection:bg-[#C8281E] selection:text-white overflow-x-clip">
      <FinalHeader
        buttonFamily={buttonFamily}
        activeRubric={activeRubric}
        onSelectRubric={setActiveRubric}
      />

      <main id="contenu-principal" className="pb-24">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-6 sm:pt-8 space-y-12">
          {/* ZONE 1 : PLANCHE AÉRÉE 3 / 9 — EN CONTINU ÉPURÉ À GAUCHE, CARROUSEL DÉGAGÉ + SOUTENIR & SUIVANTS À DROITE */}
          <section
            aria-label="À la une de L'Assez"
            className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start"
          >
            {/* COLONNE GAUCHE (3 cols) : En continu aéré, sans gros bloc sombre */}
            <div className="order-2 lg:order-1 lg:col-span-3 lg:pr-6 lg:border-r lg:border-[#1C2330]/15">
              <div className="flex items-baseline justify-between pb-3 border-b border-[#1C2330]/20">
                <h2 className="font-display font-black text-lg tracking-[-0.02em] inline-flex items-center gap-2">
                  <span className="inline-block w-2 h-3 bg-[#C8281E] -skew-x-[12deg]" />
                  <span>En continu</span>
                </h2>
                <Link
                  href="/da-preview/sans-cadre/rubrique"
                  className="text-xs font-semibold text-[#C8281E] hover:underline underline-offset-4"
                >
                  Tout voir
                </Link>
              </div>

              <div className="divide-y divide-[#1C2330]/10">
                {CONTINUOUS_DISPATCHES.map((item) => (
                  <Link
                    key={item.title}
                    href={item.href}
                    className="block py-3.5 group space-y-1"
                  >
                    <div className="flex items-center justify-between text-xs font-semibold">
                      <span className="text-[#C8281E]">{item.category}</span>
                      <span className="text-[#4C5768] tabular-nums">{item.time}</span>
                    </div>
                    <h3 className="font-display font-bold text-base leading-snug tracking-[-0.02em] text-[#1C2330] group-hover:text-[#C8281E] transition-[color] duration-150">
                      {item.title}
                    </h3>
                    {item.summary && (
                      <p className="text-sm leading-relaxed text-[#4C5768]">
                        {item.summary}
                      </p>
                    )}
                  </Link>
                ))}
              </div>
            </div>

            {/* COLONNE DROITE (9 cols) : Grande scène Carrousel dégagé + Soutenir Ardoise + Prochaines slides */}
            <div className="order-1 lg:order-2 lg:col-span-9">
              <FinalHeroCarousel
                articles={HERO_ARTICLES}
                buttonFamily={buttonFamily}
                onSupportSelect={notify}
              />
            </div>
          </section>

          <EditorialBevelDivider />

          {/* ZONE 2 : STUDIO AUDIO (ÉTAIN DOUX #E8ECEF) + 3 ENQUÊTES OUVERTES */}
          <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start border-b border-[#1C2330]/15 pb-14">
            {/* Encart Studio Audio en Étain Doux chanfreiné */}
            <div className="lg:col-span-3">
              <Link
                href="/da-preview/sans-cadre/podcasts"
                className="group block bg-[#E8ECEF] p-5 space-y-4 border-l-2 border-[#C8281E]"
                style={{
                  clipPath:
                    'polygon(0 0, 100% 0, 100% calc(100% - 16px), calc(100% - 16px) 100%, 0 100%)',
                }}
              >
                <div className="flex items-center justify-between text-xs font-bold text-[#C8281E]">
                  <span>Studio L’Assez · Ép. 48</span>
                  <IconArrowRight size={14} />
                </div>
                <AcousticNeedleRibbon />
                <h2 className="font-display font-black text-xl leading-tight tracking-[-0.02em] text-[#1C2330] group-hover:text-[#C8281E] transition-[color] duration-150">
                  Le rail sous tension : qui paie vraiment la nuit ferroviaire ?
                </h2>
                <p className="text-xs font-medium text-[#4C5768]">
                  Écouter l’entretien et lire la transcription synchronisée
                </p>
              </Link>
            </div>

            {/* 3 Enquêtes récentes ouvertes */}
            <div className="lg:col-span-9 space-y-6">
              <div className="flex items-baseline justify-between gap-4">
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                  Enquêtes et dossiers récents
                </h2>
                <Link
                  href="/da-preview/sans-cadre/rubrique"
                  className="text-xs font-semibold text-[#C8281E] hover:underline underline-offset-4"
                >
                  Toutes les rubriques →
                </Link>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-0 md:divide-x md:divide-[#1C2330]/15">
                {LOWER_INVESTIGATIONS.map((item, i) => (
                  <Link
                    key={item.title}
                    href={item.href}
                    className={`group block space-y-3 ${
                      i === 0 ? 'md:pr-6' : i === 2 ? 'md:pl-6' : 'md:px-6'
                    }`}
                  >
                    {item.image && (
                      <div
                        className="aspect-[16/9] w-full overflow-hidden bg-[#E8ECEF]"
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
                    <p className="text-xs font-bold text-[#C8281E]">
                      {item.category}
                    </p>
                    <h3 className="font-display font-black text-xl leading-tight tracking-[-0.02em] group-hover:text-[#C8281E] transition-[color] duration-150">
                      {item.title}
                    </h3>
                    <p className="text-sm leading-relaxed text-[#4C5768]">
                      {item.excerpt}
                    </p>
                    <p className="text-xs font-medium text-[#1C2330]">
                      {item.author}
                    </p>
                  </Link>
                ))}
              </div>
            </div>
          </section>

          {/* ZONE 3 : BANC DISCRET DES 4 FAMILLES DE BOUTONS POUR RÉGLAGE */}
          <section
            id="soutenir-final"
            className="bg-[#E8ECEF] p-6 sm:p-8 space-y-8"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 22px) 0, 100% 22px, 100% 100%, 0 100%)',
            }}
          >
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="space-y-1.5 max-w-xl">
                <h2 className="font-display font-black text-2xl tracking-[-0.025em]">
                  Réglage des boutons (Header et Planche)
                </h2>
                <p className="text-sm text-[#4C5768]">
                  Sélectionne un style pour le tester directement sur Soutenir dans le header, l’encart ardoise et le carrousel.
                </p>
              </div>
              <FinalActionButton
                family={buttonFamily}
                label="Soutenir le média"
                variant="primary"
                icon="arrow"
              />
            </div>

            <div className="divide-y divide-[#1C2330]/10 border-t border-[#1C2330]/15">
              {BUTTON_FAMILIES.map((fam) => {
                const isApplied = buttonFamily === fam.id;
                return (
                  <div
                    key={fam.id}
                    className="py-6 grid grid-cols-1 lg:grid-cols-12 gap-6 items-center"
                  >
                    <div className="lg:col-span-5 space-y-1">
                      <div className="flex items-center justify-between gap-3">
                        <h3 className="font-display font-bold text-lg">
                          {fam.name}
                        </h3>
                        <button
                          type="button"
                          onClick={() => setButtonFamily(fam.id)}
                          className={`text-xs font-semibold px-3 py-1.5 transition-[background-color,color] duration-150 cursor-pointer ${
                            isApplied
                              ? 'bg-[#C8281E] text-white'
                              : 'border border-[#1C2330]/25 bg-white text-[#1C2330] hover:bg-[#232B38] hover:text-white'
                          }`}
                        >
                          {isApplied ? 'Active' : 'Appliquer'}
                        </button>
                      </div>
                      <p className="text-xs text-[#4C5768]">{fam.tagline}</p>
                    </div>

                    <div className="lg:col-span-7 flex flex-wrap items-center gap-4 sm:gap-6">
                      <FinalActionButton
                        family={buttonFamily === fam.id ? fam.id : fam.id}
                        label="Soutenir"
                        variant="primary"
                        icon="arrow"
                        compact
                      />
                      <FinalActionButton
                        family={fam.id}
                        label="Lire l’enquête"
                        variant="editorial"
                        icon="arrow"
                        href="/da-preview/sans-cadre/article"
                        compact
                      />
                      <FinalActionButton
                        family={fam.id}
                        label="Partager"
                        activeLabel="Lien copié"
                        variant="utility"
                        icon="share"
                        onClick={() => handleShareTest(fam.name)}
                        compact
                      />
                    </div>
                  </div>
                );
              })}
            </div>
          </section>
        </div>
      </main>

      {toastMsg && (
        <div className="fixed bottom-5 right-5 z-50 bg-[#232B38] text-white px-4 py-2 text-xs font-semibold">
          {toastMsg}
        </div>
      )}
    </div>
  );
}
