'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { IconArrowUpRight } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import { CesureButton } from './FinalButtons';
import { HoverCoverProvider, useHoverCover } from './HoverCoverPreview';
import { EditorialBevelDivider } from './LassezEditorialAssets';

export type RubricSlug =
  | 'politique'
  | 'societe'
  | 'ecologie'
  | 'economie'
  | 'culture';

interface RubricArticle {
  title: string;
  format: 'Enquête' | 'Reportage' | 'Entretien' | 'Analyse';
  date: string;
  author: string;
  excerpt: string;
  image: string;
  href: string;
}

interface RubricConfig {
  slug: RubricSlug;
  label: string;
  description: string;
  count: number;
  lead: RubricArticle;
  items: RubricArticle[];
}

const RUBRIC_ORDER: RubricSlug[] = [
  'politique',
  'societe',
  'ecologie',
  'economie',
  'culture',
];

const RUBRIC_DATA: Record<RubricSlug, RubricConfig> = {
  politique: {
    slug: 'politique',
    label: 'Politique',
    description:
      'Suivi parlementaire, décisions locales, finances publiques et rapports de force institutionnels.',
    count: 42,
    lead: {
      title: 'Commission d’enquête sur les fonds locaux : ce que révèlent les PV non publiés',
      format: 'Enquête',
      date: '14 décembre 2026',
      author: 'Camille Laurent',
      excerpt:
        'Trois mois de comptes rendus budgétaires passés au crible montrent comment les arbitrages régionaux échappent au contrôle des conseils municipaux.',
      image: '/da-preview/img/ministry-duotone.jpg',
      href: '/da-preview/final/article',
    },
    items: [
      {
        title: 'Loi finances : les amendements adoptés de nuit sur les dotations rurales',
        format: 'Analyse',
        date: '11 décembre 2026',
        author: 'Hugo Delmas',
        excerpt: 'Décryptage des transferts entre intercommunalités et communes de moins de 2 000 habitants.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Dans l’Allier, des maires sans étiquette organisent la transparence des marchés',
        format: 'Reportage',
        date: '9 décembre 2026',
        author: 'Nadia Benali',
        excerpt: 'Six communes publient désormais leurs contrats publics en format ouvert avant vote.',
        image: '/da-preview/img/hero-collage.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: '« Le cumul des mandats locaux freine le renouvellement des assemblées »',
        format: 'Entretien',
        date: '6 décembre 2026',
        author: 'Julien Moreau',
        excerpt: 'La politiste Claire Vidal analyse la persistance des notables dans les départements.',
        image: '/da-preview/img/ministry-duotone.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Cabinets de conseil : état des commandes dans les agences régionales de santé',
        format: 'Enquête',
        date: '3 décembre 2026',
        author: 'Camille Laurent',
        excerpt: 'Près de 19 millions d’euros engagés sur deux ans sans évaluation publique des résultats.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
    ],
  },
  societe: {
    slug: 'societe',
    label: 'Société',
    description:
      'Travail, santé publique, logement, école et transformations du quotidien sur le terrain.',
    count: 58,
    lead: {
      title: '« Réduire la semaine de travail change d’abord le rapport au temps »',
      format: 'Entretien',
      date: '11 décembre 2026',
      author: 'Nadia Benali',
      excerpt:
        'Trois ans après son passage à quatre jours dans douze PME industrielles, le bilan social dépasse la simple question salariale.',
      image: '/da-preview/img/ministry-duotone.jpg',
      href: '/da-preview/final/article',
    },
    items: [
      {
        title: 'Centres municipaux de santé : comment le salariat partagé retient les praticiens',
        format: 'Reportage',
        date: '13 décembre 2026',
        author: 'Sarah Khelifi',
        excerpt: 'À Saint-Denis et Nevers, douze nouvelles structures réduisent le délai moyen de rendez-vous.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Encadrement des loyers : les contrôles doublés dans six métropoles',
        format: 'Analyse',
        date: '10 décembre 2026',
        author: 'Thomas Leroy',
        excerpt: 'Premiers effets concrets des sanctions administratives sur les dépassements abusifs.',
        image: '/da-preview/img/hero-collage.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Aides à domicile : dans la Loire, des salariées négocient leurs temps de trajet',
        format: 'Reportage',
        date: '7 décembre 2026',
        author: 'Nadia Benali',
        excerpt: 'Une grille horaire revue qui limite les journées hachées et les départs du métier.',
        image: '/da-preview/img/ministry-duotone.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Lycées professionnels : un an après la réforme, le point sur les stages introuvables',
        format: 'Enquête',
        date: '4 décembre 2026',
        author: 'Sarah Khelifi',
        excerpt: 'Dans plusieurs filières techniques, près d’un élève sur cinq reste sans entreprise.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
    ],
  },
  ecologie: {
    slug: 'ecologie',
    label: 'Écologie',
    description:
      'Mobilité, énergie, eau, aménagement du territoire et enquêtes sur la transition réelle.',
    count: 37,
    lead: {
      title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
      format: 'Enquête',
      date: '13 décembre 2026',
      author: 'Camille Laurent',
      excerpt:
        'Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes absorbés par les travaux : état des lieux d’une promesse bloquée dans les aiguillages.',
      image: '/da-preview/img/hero-collage.jpg',
      href: '/da-preview/final/article',
    },
    items: [
      {
        title: 'Réseaux ruraux : qui finance l’enfouissement des lignes après les tempêtes',
        format: 'Analyse',
        date: '12 décembre 2026',
        author: 'Hugo Delmas',
        excerpt: 'Les syndicats départementaux réclament une péréquation nationale pour les communes fragiles.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Zéro artificialisation : la fronde des maires contre le calcul des friches',
        format: 'Enquête',
        date: '10 décembre 2026',
        author: 'Hugo Delmas',
        excerpt: 'La dépollution des anciens sites industriels pèse lourdement sur les petits budgets communaux.',
        image: '/da-preview/img/ministry-duotone.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Dans le Morvan, des syndicats d’eau reprennent la gestion en régie directe',
        format: 'Reportage',
        date: '8 décembre 2026',
        author: 'Clara Lefèvre',
        excerpt: 'Moins de fuites sur le réseau et un tarif stabilisé trois ans après le départ du délégataire.',
        image: '/da-preview/img/hero-collage.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Fret ferroviaire : où sont passés les crédits annoncés pour les petites lignes',
        format: 'Enquête',
        date: '5 décembre 2026',
        author: 'Camille Laurent',
        excerpt: 'Des chantiers reportés de deux à quatre ans dans le Massif central et l’Est.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
    ],
  },
  economie: {
    slug: 'economie',
    label: 'Économie',
    description:
      'Prix, industrie, fiscalité locale, aides publiques et contrôle des grandes concessions.',
    count: 34,
    lead: {
      title: 'Zéro artificialisation : la fronde des maires contre le calcul des friches',
      format: 'Enquête',
      date: '12 décembre 2026',
      author: 'Hugo Delmas',
      excerpt:
        'Les élus ruraux demandent que la dépollution des anciens sites industriels soit financée au niveau national plutôt que portée par les petites communes.',
      image: '/da-preview/img/paris-defense.jpg',
      href: '/da-preview/final/article',
    },
    items: [
      {
        title: 'Tarifs bleus de l’électricité : comprendre la baisse de 6 % dès février',
        format: 'Analyse',
        date: '13 décembre 2026',
        author: 'Thomas Leroy',
        excerpt: 'Ce qui relève de la baisse des marchés de gros et ce qui change sur les taxes.',
        image: '/da-preview/img/ministry-duotone.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Concessions autoroutières : ce que pèsent les travaux d’entretien en fin de contrat',
        format: 'Enquête',
        date: '9 décembre 2026',
        author: 'Hugo Delmas',
        excerpt: 'Les négociations autour de la remise en état des ouvrages avant leur retour à l’État.',
        image: '/da-preview/img/hero-collage.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Industrie papetière : une scop relance une usine dans la Haute-Vienne',
        format: 'Reportage',
        date: '6 décembre 2026',
        author: 'Clara Lefèvre',
        excerpt: 'Quatre-vingt-dix salariés ont repris l’outil de production avec l’appui de collectivités locales.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Aides publiques aux entreprises : le manque d’indicateurs partagés entre ministères',
        format: 'Analyse',
        date: '2 décembre 2026',
        author: 'Thomas Leroy',
        excerpt: 'Un rapport sénatorial pointe la difficulté à suivre les contreparties en emploi.',
        image: '/da-preview/img/ministry-duotone.jpg',
        href: '/da-preview/final/article',
      },
    ],
  },
  culture: {
    slug: 'culture',
    label: 'Culture',
    description:
      'Médias, édition indépendante, cinéma, lieux associatifs et politiques culturelles.',
    count: 29,
    lead: {
      title: 'Aides à la presse : pourquoi les rédactions indépendantes restent désavantagées',
      format: 'Enquête',
      date: '10 décembre 2026',
      author: 'Julien Moreau',
      excerpt:
        'Un calcul hérité des tirages papier concentre toujours l’essentiel des soutiens publics sur quelques grands groupes nationaux.',
      image: '/da-preview/img/paris-defense.jpg',
      href: '/da-preview/final/article',
    },
    items: [
      {
        title: 'Cinémas associatifs : comment les salles de proximité tiennent face aux multiplexes',
        format: 'Reportage',
        date: '8 décembre 2026',
        author: 'Nadia Benali',
        excerpt: 'Rencontre avec des programmateurs qui misent sur la rencontre et le tarif accessible.',
        image: '/da-preview/img/hero-collage.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Bibliothèques municipales : la hausse du prix de l’énergie rogne les achats de livres',
        format: 'Analyse',
        date: '5 décembre 2026',
        author: 'Clara Lefèvre',
        excerpt: 'Dans plusieurs villes moyennes, les budgets d’acquisition reculent pour la deuxième année.',
        image: '/da-preview/img/ministry-duotone.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: '« Le livre de poche reste le meilleur outil de circulation des sciences sociales »',
        format: 'Entretien',
        date: '2 décembre 2026',
        author: 'Julien Moreau',
        excerpt: 'Deux éditrices indépendantes reviennent sur la fabrication et la diffusion en librairie.',
        image: '/da-preview/img/paris-defense.jpg',
        href: '/da-preview/final/article',
      },
      {
        title: 'Scènes de musiques actuelles : le casse-tête des renouvellements de baux',
        format: 'Reportage',
        date: '29 novembre 2026',
        author: 'Sarah Khelifi',
        excerpt: 'Entre pression immobilière et normes acoustiques, les lieux intermédiaires résistent.',
        image: '/da-preview/img/hero-collage.jpg',
        href: '/da-preview/final/article',
      },
    ],
  },
};

function resolveRubricSlug(value?: string): RubricSlug {
  if (
    value === 'politique' ||
    value === 'societe' ||
    value === 'ecologie' ||
    value === 'economie' ||
    value === 'culture'
  ) {
    return value;
  }
  return 'politique';
}

function RubricIndexRow({ item }: { item: RubricArticle }) {
  const { showCover, moveCover, hideCover } = useHoverCover();

  return (
    <Link
      href={item.href}
      onMouseEnter={(e) =>
        showCover(
          { image: item.image, category: item.format, title: item.title },
          e.clientX,
          e.clientY
        )
      }
      onMouseMove={(e) => moveCover(e.clientX, e.clientY)}
      onMouseLeave={hideCover}
      onFocus={(e) => {
        const rect = e.currentTarget.getBoundingClientRect();
        showCover(
          { image: item.image, category: item.format, title: item.title },
          rect.left + rect.width * 0.5,
          rect.top
        );
      }}
      onBlur={hideCover}
      className="group grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-6 py-6 items-start hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2"
    >
      <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-3 md:gap-1">
        <span className="inline-flex items-center gap-1.5 text-xs font-bold text-[#FF1E00]">
          <span
            aria-hidden="true"
            className="inline-block w-1.5 h-2.5 bg-[#FF1E00] -skew-x-[18deg]"
          />
          <span>{item.format}</span>
        </span>
        <span className="text-xs font-medium text-[#45454B] tabular-nums">
          {item.date}
        </span>
      </div>

      <div className="md:col-span-7 space-y-1.5">
        <h3 className="font-display font-bold text-xl sm:text-2xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
          {item.title}
        </h3>
        <p className="text-sm sm:text-base leading-relaxed text-[#45454B]">
          {item.excerpt}
        </p>
      </div>

      <div className="md:col-span-3 flex items-center md:justify-end gap-2 text-xs font-semibold text-[#0B0B0D]">
        <span className="text-[#45454B]">Par {item.author}</span>
        <IconArrowUpRight
          size={16}
          className="text-[#FF1E00] shrink-0 transition-[transform] duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5"
        />
      </div>
    </Link>
  );
}

export function FinalRubriquePage({ initialSlug }: { initialSlug?: string }) {
  const [activeSlug, setActiveSlug] = useState<RubricSlug>(() =>
    resolveRubricSlug(initialSlug)
  );

  useEffect(() => {
    setActiveSlug(resolveRubricSlug(initialSlug));
  }, [initialSlug]);

  const activeCat = RUBRIC_DATA[activeSlug];

  return (
    <HoverCoverProvider>
      <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased">
        <FinalHeader
          buttonFamily="cesure"
          activeRubric={activeCat.label}
          onSelectRubric={(label) => {
            const match = RUBRIC_ORDER.find(
              (s) => RUBRIC_DATA[s].label === label
            );
            if (match) setActiveSlug(match);
          }}
          alwaysShowSoutenirTab
        />

        <main id="contenu-principal" className="flex-1 w-full">
          <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-12">
            {/* En-tête de rubrique + sélecteur biseauté */}
            <header className="space-y-6 border-b border-[#0B0B0D]/15 pb-8">
              <div className="flex flex-wrap items-center gap-2">
                {RUBRIC_ORDER.map((slug) => {
                  const cfg = RUBRIC_DATA[slug];
                  const isActive = slug === activeSlug;
                  return (
                    <Link
                      key={slug}
                      href={`/da-preview/final/rubrique?cat=${slug}`}
                      onClick={() => setActiveSlug(slug)}
                      className={`px-4 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
                        isActive
                          ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                          : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
                      }`}
                      style={{
                        clipPath:
                          'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                      }}
                    >
                      {cfg.label}
                    </Link>
                  );
                })}
              </div>

              <div className="flex flex-col md:flex-row md:items-end justify-between gap-4">
                <div className="space-y-2 max-w-2xl">
                  <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                    Rubrique
                  </p>
                  <h1 className="font-display font-black text-4xl sm:text-6xl leading-[0.96] tracking-[-0.035em] text-[#0B0B0D]">
                    {activeCat.label}
                  </h1>
                  <p className="text-base sm:text-lg leading-relaxed text-[#45454B]">
                    {activeCat.description}
                  </p>
                </div>

                <span className="text-xs font-semibold text-[#45454B] tabular-nums shrink-0">
                  {activeCat.count} articles publiés
                </span>
              </div>
            </header>

            {/* Une de rubrique */}
            <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
              <div className="lg:col-span-7">
                <Link href={activeCat.lead.href} className="block group">
                  <div
                    className="relative aspect-[16/10] w-full overflow-hidden bg-[#0B0B0D]"
                    style={{
                      clipPath:
                        'polygon(0 0, calc(100% - 26px) 0, 100% 26px, 100% 100%, 0 100%)',
                    }}
                  >
                    <img
                      src={activeCat.lead.image}
                      alt={activeCat.lead.title}
                      width={1200}
                      height={750}
                      className="w-full h-full object-cover object-center transition-[transform] duration-500 ease-out group-hover:scale-[1.03]"
                    />
                    <span className="absolute top-3.5 left-3.5 inline-flex items-center gap-2 bg-[#0B0B0D]/90 text-[#FAF9F6] px-2.5 py-1 text-xs font-semibold">
                      <span className="inline-block w-2 h-2 bg-[#FF7B6B]" />
                      <span>{activeCat.lead.format}</span>
                    </span>
                  </div>
                </Link>
              </div>

              <div className="lg:col-span-5 space-y-5">
                <p className="text-xs font-semibold text-[#45454B] tabular-nums">
                  {activeCat.lead.date} · Par {activeCat.lead.author}
                </p>
                <h2 className="font-display font-black text-3xl sm:text-4xl leading-[1.05] tracking-[-0.03em] text-[#0B0B0D]">
                  <Link
                    href={activeCat.lead.href}
                    className="hover:text-[#FF1E00] transition-[color] duration-150"
                  >
                    {activeCat.lead.title}
                  </Link>
                </h2>
                <p className="text-base leading-relaxed text-[#45454B]">
                  {activeCat.lead.excerpt}
                </p>
                <div className="pt-1">
                  <CesureButton
                    label="Lire l’article"
                    href={activeCat.lead.href}
                    variant="primary"
                    icon="arrow"
                  />
                </div>
              </div>
            </section>

            <EditorialBevelDivider />

            {/* Index éditorial avec aperçu flottant GPU */}
            <section className="space-y-4">
              <div className="flex items-baseline justify-between gap-4">
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                  Derniers articles en {activeCat.label}
                </h2>
                <span className="hidden sm:inline text-xs font-medium text-[#45454B]">
                  Survolez un titre pour voir l’image
                </span>
              </div>

              <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
                {activeCat.items.map((item) => (
                  <RubricIndexRow key={`${activeSlug}-${item.title}`} item={item} />
                ))}
              </div>
            </section>

            {/* Encart de soutien discret */}
            <section className="bg-[#EDEBE4] px-6 sm:px-8 py-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-l-2 border-[#FF1E00]">
              <div className="space-y-1">
                <p className="font-display font-bold text-lg text-[#0B0B0D]">
                  Un média indépendant financé uniquement par ses lecteurs
                </p>
                <p className="text-sm text-[#45454B]">
                  Zéro publicité, zéro actionnaire milliardaire. Vos dons permettent de garder ces articles en accès libre.
                </p>
              </div>
              <CesureButton
                label="Soutenir L’Assez"
                href="/da-preview/soutenir"
                variant="primary"
                icon="arrow"
                compact
                className="shrink-0"
              />
            </section>
          </div>
        </main>

        <FinalFooter />
      </div>
    </HoverCoverProvider>
  );
}
