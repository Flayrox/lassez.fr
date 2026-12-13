'use client';

import React, { useMemo, useState } from 'react';
import Link from 'next/link';
import { IconArrowRight } from '@tabler/icons-react';

type DirectionKey = 'outremer' | 'foret' | 'affiche';
type TopicKey = 'Tous les sujets' | 'Climat' | 'Économie' | 'Société';
type AfficheMode = 'Edition du jour' | 'Fil chronologique';

const DIRECTION_TABS: { key: DirectionKey; name: string; fonts: string }[] = [
  { key: 'outremer', name: 'Outremer et Galène', fonts: 'Syne + Schibsted Grotesk' },
  { key: 'foret', name: 'Forêt et Craie', fonts: 'Bricolage + Switzer' },
  { key: 'affiche', name: 'Affiche et Carmin', fonts: 'Big Shoulders + Schibsted' },
];

const OUTREMER_STORIES = [
  {
    meta: 'Société · Camille Laurent · 8 min',
    title: 'Trains de nuit: pourquoi les péages ferroviaires bloquent les nouvelles lignes',
    summary:
      'Entre sillons nocturnes réservés aux travaux et coût des redevances kilométriques, l’ouverture des liaisons transversales patine malgré la demande.',
    href: '/da-preview/sans-cadre/article',
  },
  {
    meta: 'Économie · Nadia Khelifi · 6 min',
    title: 'Loyers commerciaux: comment l’indexation chasse les librairies des centres',
    summary:
      'La hausse mécanique de l’indice des baux absorbe l’intégralité des marges des commerces culturels dans douze métropoles.',
    href: '/da-preview/sans-cadre/rubrique',
  },
  {
    meta: 'Territoires · Hugo Delmas · 7 min',
    title: 'Nappes phréatiques: ce que mesurent vraiment les bilans hydrologiques',
    summary:
      'Les relevés d’automne confirment que la recharge souterraine par les sols vivants limite mieux l’évaporation que le stockage de surface.',
    href: '/da-preview/sans-cadre/rubrique',
  },
];

const FORET_DISPATCHES: {
  topic: Exclude<TopicKey, 'Tous les sujets'>;
  date: string;
  author: string;
  readTime: string;
  title: string;
  summary: string;
  image: string;
}[] = [
  {
    topic: 'Société',
    date: '13 décembre',
    author: 'Sonia Benali',
    readTime: '9 min',
    title: 'Centres de santé municipaux: le modèle salarié qui retient les praticiens',
    summary:
      'Mutualiser la gestion administrative et le secrétariat redonne trente pour cent de temps médical direct dans les villes moyennes.',
    image: '/da-preview/img/paris-defense.jpg',
  },
  {
    topic: 'Climat',
    date: '11 décembre',
    author: 'Camille Laurent',
    readTime: '8 min',
    title: 'Réseaux électriques ruraux: l’enfouissement face aux tempêtes d’hiver',
    summary:
      'Les syndicats départementaux demandent une révision de la péréquation nationale pour sécuriser les lignes aériennes vulnérables.',
    image: '/da-preview/img/hero-collage.jpg',
  },
  {
    topic: 'Économie',
    date: '09 décembre',
    author: 'Nadia Khelifi',
    readTime: '6 min',
    title: 'Zéro artificialisation: comment les petites communes reconvertissent leurs friches',
    summary:
      'Surélever les bâtiments existants et dépolluer les anciens entrepôts permet de loger sans consommer de terres agricoles.',
    image: '/da-preview/img/ministry-duotone.jpg',
  },
  {
    topic: 'Société',
    date: '06 décembre',
    author: 'Tomás Vieira',
    readTime: '5 min',
    title: 'Scènes locales: la mutualisation technique comme réponse aux factures d’énergie',
    summary:
      'Partager le matériel scénique et ralentir l’itinérance permet aux festivals indépendants d’équilibrer leurs saisons.',
    image: '/da-preview/img/hero-collage.jpg',
  },
];

const AFFICHE_ROWS = [
  {
    time: '08:15',
    section: 'Politique budgétaire · Camille Laurent',
    title: 'Financement du rail régional: les Régions réclament une part de la taxe kérosène',
    summary:
      'Les présidents d’exécutifs régionaux chiffrent à un milliard et demi d’euros le besoin annuel pour rénover les petites lignes.',
  },
  {
    time: '10:30',
    section: 'Logement · Sonia Benali',
    title: 'Encadrement des loyers: quatre ans de contrôles municipaux passés au crible',
    summary:
      'Lorsque les villes instruisent elles-mêmes les signalements de dépassement, le taux de mise en conformité double dès le sixième mois.',
  },
  {
    time: '12:40',
    section: 'Industrie verte · Hugo Delmas',
    title: 'Batteries européennes: le coût caché du recyclage des électrodes locales',
    summary:
      'Les premiers sites pilotes atteignent quatre-vingt-douze pour cent de récupération sur le cobalt et le nickel.',
  },
  {
    time: '15:10',
    section: 'Culture · Nadia Khelifi',
    title: 'Salles d’art et d’essai: la fréquentation des moins de vingt-cinq ans au plus haut',
    summary:
      'Le tarif solidaire du mardi soir relance les débats en salle dans soixante-dix cinémas indépendants.',
  },
];

const NAV_LINKS = [
  { label: 'Édition sans cadre', href: '/da-preview/sans-cadre' },
  { label: 'Grand Récit', href: '/da-preview/sans-cadre/article' },
  { label: 'Rubriques', href: '/da-preview/sans-cadre/rubrique' },
  { label: 'Podcasts', href: '/da-preview/sans-cadre/podcasts' },
];

export function DirectionsShowcase() {
  const [active, setActive] = useState<DirectionKey>('outremer');
  const [topic, setTopic] = useState<TopicKey>('Tous les sujets');
  const [afficheMode, setAfficheMode] = useState<AfficheMode>('Edition du jour');

  const filteredForet = useMemo(() => {
    if (topic === 'Tous les sujets') return FORET_DISPATCHES;
    return FORET_DISPATCHES.filter((d) => d.topic === topic);
  }, [topic]);

  const activeMeta = DIRECTION_TABS.find((t) => t.key === active) ?? DIRECTION_TABS[0];

  return (
    <div className="dir-motion min-h-screen">
      {/* Studio direction switcher: compact single line, connected non-button tablist */}
      <div className="sticky top-0 z-40 bg-[#0E1525] text-white border-b border-white/15">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-3 flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <Link
              href="/da-preview/sans-cadre"
              className="text-sm font-semibold text-white/85 hover:text-white transition-[color] duration-200 whitespace-nowrap"
            >
              Retour à Sans Cadre
            </Link>
            <span className="hidden md:inline text-sm text-white/70">
              {activeMeta.fonts}
            </span>
          </div>

          <div
            role="tablist"
            aria-label="Directions visuelles de L'Assez"
            className="grid grid-cols-3 sm:inline-flex items-stretch border border-white/25 divide-x divide-white/25 w-full sm:w-auto"
          >
            {DIRECTION_TABS.map((tab) => {
              const selected = active === tab.key;
              return (
                <button
                  key={tab.key}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  onClick={() => setActive(tab.key)}
                  className={`px-2 sm:px-3.5 py-2 text-xs sm:text-sm font-medium text-center transition-[background-color,color] duration-200 cursor-pointer ${
                    selected
                      ? 'bg-white text-[#0E1525] font-semibold'
                      : 'bg-transparent text-white hover:bg-white/10'
                  }`}
                >
                  {tab.name}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      {/* DIRECTION 1: OUTREMER & GALENE (Syne + Schibsted Grotesk, Cool Silver Stone & Cobalt) */}
      {active === 'outremer' && (
        <div className="font-schibsted bg-[#EEF1F5] text-[#0E1525]">
          <header className="border-b border-[#0E1525]/15 bg-[#EEF1F5]">
            <div className="max-w-[1400px] mx-auto px-5 sm:px-8 h-20 flex items-center justify-between gap-3 sm:gap-6">
              <span className="font-syne font-extrabold text-2xl sm:text-4xl tracking-[-0.04em] text-[#0E1525] shrink-0">
                L’ASSEZ
              </span>

              <nav
                aria-label="Navigation Outremer et Galène"
                className="hidden lg:flex items-center gap-7"
              >
                {NAV_LINKS.map((item) => (
                  <Link
                    key={item.href}
                    href={item.href}
                    className="text-sm font-semibold text-[#465166] hover:text-[#1234D6] transition-[color] duration-200 whitespace-nowrap"
                  >
                    {item.label}
                  </Link>
                ))}
              </nav>

              <Link
                href="/da-preview/sans-cadre#soutien"
                className="inline-flex items-center justify-center px-3.5 sm:px-5 py-2.5 bg-[#1234D6] text-white text-sm font-semibold hover:bg-[#0E1525] transition-[background-color,color] duration-200 whitespace-nowrap shrink-0"
              >
                Soutenir le média
              </Link>
            </div>
          </header>

          <main>
            {/* Opening Chromatic Outremer Press Stage: direct news lead, non-split full-bleed tension */}
            <section className="bg-[#1234D6] text-white">
              <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-8 sm:py-10 space-y-7">
                <h1 className="font-syne font-extrabold text-4xl sm:text-6xl lg:text-[4.25rem] leading-[0.94] tracking-[-0.04em] max-w-5xl">
                  Les chemins de fer de nuit à l’épreuve du mur tarifaire européen
                </h1>

                <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-end">
                  <div className="lg:col-span-5 space-y-5">
                    <p className="text-base leading-relaxed text-white/90 max-w-[60ch]">
                      Alors que six millions de voyageurs plébiscitent le train couchette, la hausse des redevances d’accès au réseau fige le déploiement de nouvelles liaisons directes hors de Paris.
                    </p>
                    <Link
                      href="/da-preview/sans-cadre/article"
                      className="inline-flex items-center gap-2.5 px-6 py-3 bg-white text-[#0E1525] text-sm font-semibold hover:bg-[#E2E7F0] transition-[background-color,transform] duration-200"
                    >
                      <span>Lire l’enquête complète</span>
                      <IconArrowRight size={16} />
                    </Link>
                  </div>

                  <div className="lg:col-span-7 overflow-hidden bg-[#0E1525]">
                    <img
                      src="/da-preview/img/hero-collage.jpg"
                      alt="Façade néoclassique et silhouettages d’agents publics dans l’enquête ferroviaire"
                      width={1200}
                      height={760}
                      className="w-full h-[260px] sm:h-[340px] object-cover"
                    />
                  </div>
                </div>
              </div>
            </section>

            {/* Open Galene Divider Index (Zero Boxes, 3-size body hierarchy strictly locked) */}
            <section className="max-w-[1400px] mx-auto px-5 sm:px-8 py-16 space-y-10">
              <h2 className="font-syne font-extrabold text-3xl sm:text-4xl tracking-[-0.03em]">
                Sur le pont cette semaine
              </h2>

              <div className="grid grid-cols-1 lg:grid-cols-3 gap-10 border-t border-[#0E1525]/15 pt-8">
                {OUTREMER_STORIES.map((story) => (
                  <Link
                    key={story.title}
                    href={story.href}
                    className="group block space-y-3"
                  >
                    <p className="text-sm font-semibold text-[#1234D6]">
                      {story.meta}
                    </p>
                    <h3 className="text-xl font-bold leading-snug tracking-[-0.02em] text-[#0E1525] group-hover:text-[#1234D6] transition-[color] duration-200">
                      {story.title}
                    </h3>
                    <p className="text-base leading-relaxed text-[#465166]">
                      {story.summary}
                    </p>
                  </Link>
                ))}
              </div>
            </section>

            {/* Basalt Dark Studio Band */}
            <section className="bg-[#0E1525] text-white">
              <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-16 grid grid-cols-1 lg:grid-cols-12 gap-10 items-center">
                <div className="lg:col-span-7 space-y-5">
                  <h2 className="font-syne font-extrabold text-3xl sm:text-5xl leading-[0.98] tracking-[-0.035em]">
                    Une presse libre se finance par ses lectrices et ses lecteurs
                  </h2>
                  <p className="text-base leading-relaxed text-white/85 max-w-[60ch]">
                    Zéro publicité programmatique, zéro actionnaire industriel et des enquêtes en accès clair pour comprendre les décisions qui engagent le pays.
                  </p>
                </div>
                <div className="lg:col-span-5 lg:text-right">
                  <Link
                    href="/da-preview/sans-cadre/podcasts"
                    className="inline-flex items-center gap-2.5 px-6 py-3.5 bg-[#1234D6] text-white text-sm font-semibold hover:bg-white hover:text-[#0E1525] transition-[background-color,color] duration-200"
                  >
                    <span>Ouvrir le studio audio</span>
                    <IconArrowRight size={16} />
                  </Link>
                </div>
              </div>
            </section>
          </main>
        </div>
      )}

      {/* DIRECTION 2: FORET & CRAIE (Bricolage Grotesque + Switzer, Deep Pine & Chartreuse onto Chalk White) */}
      {active === 'foret' && (
        <div className="font-body bg-white text-[#0F1915]">
          <header className="bg-[#0C1F1A] text-[#F7FAF8] border-b border-white/15">
            <div className="max-w-[1400px] mx-auto px-5 sm:px-8 h-20 flex items-center justify-between gap-6">
              <span className="font-bricolage font-extrabold text-3xl sm:text-4xl tracking-[-0.04em] text-[#C8F560]">
                L’ASSEZ
              </span>

              <nav
                aria-label="Navigation Forêt et Craie"
                className="hidden lg:flex items-center gap-7"
              >
                {NAV_LINKS.map((item) => (
                  <Link
                    key={item.href}
                    href={item.href}
                    className="text-sm font-medium text-[#F7FAF8]/85 hover:text-[#C8F560] transition-[color] duration-200 whitespace-nowrap"
                  >
                    {item.label}
                  </Link>
                ))}
              </nav>

              <Link
                href="/da-preview/sans-cadre#soutien"
                className="inline-flex items-center justify-center px-5 py-2.5 bg-[#C8F560] text-[#0C1F1A] text-sm font-semibold hover:bg-[#F7FAF8] transition-[background-color,color] duration-200 whitespace-nowrap"
              >
                Adhérer au journal
              </Link>
            </div>
          </header>

          <main>
            {/* Opening Deep Pine Full-Width Editorial Stage */}
            <section className="bg-[#0C1F1A] text-[#F7FAF8]">
              <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-10 pb-16 space-y-10">
                <h1 className="font-bricolage font-extrabold text-4xl sm:text-6xl lg:text-[5.25rem] leading-[0.94] tracking-[-0.04em] max-w-5xl">
                  Villes moyennes: la reconquête discrète des centres de santé publics
                </h1>

                <div className="relative overflow-hidden bg-[#145C3E]">
                  <img
                    src="/da-preview/img/paris-defense.jpg"
                    alt="Perspective urbaine parisienne vers La Défense dans le dossier territoires"
                    width={1200}
                    height={640}
                    className="w-full h-[320px] sm:h-[420px] object-cover opacity-90"
                  />
                </div>

                <div className="flex flex-wrap items-center justify-between gap-6 border-t border-white/15 pt-6">
                  <p className="text-base leading-relaxed text-[#F7FAF8]/90 max-w-[60ch]">
                    Douze municipalités démontrent que le salariat médical partagé permet de rouvrir des consultations de proximité en moins de dix-huit mois.
                  </p>
                  <Link
                    href="/da-preview/sans-cadre/article"
                    className="inline-flex items-center gap-2.5 px-6 py-3 bg-[#C8F560] text-[#0C1F1A] text-sm font-semibold hover:bg-white transition-[background-color] duration-200"
                  >
                    <span>Découvrir le reportage</span>
                    <IconArrowRight size={16} />
                  </Link>
                </div>
              </div>
            </section>

            {/* Gallery White Stream with Connected Segmented Filter Control */}
            <section className="bg-white text-[#0F1915] max-w-[1400px] mx-auto px-5 sm:px-8 py-16 space-y-10">
              <div className="flex flex-wrap items-center justify-between gap-6 border-b border-[#0F1915]/15 pb-6">
                <h2 className="font-bricolage font-extrabold text-3xl sm:text-4xl tracking-[-0.03em]">
                  Enquêtes et dossiers récents
                </h2>

                <div
                  role="tablist"
                  aria-label="Filtrer les sujets"
                  className="inline-flex flex-wrap items-center border border-[#0F1915]/20 divide-x divide-[#0F1915]/20"
                >
                  {(
                    ['Tous les sujets', 'Climat', 'Économie', 'Société'] as TopicKey[]
                  ).map((t) => {
                    const selected = topic === t;
                    return (
                      <button
                        key={t}
                        type="button"
                        role="tab"
                        aria-selected={selected}
                        onClick={() => setTopic(t)}
                        className={`px-4 py-2 text-sm font-medium transition-[background-color,color] duration-200 cursor-pointer ${
                          selected
                            ? 'bg-[#145C3E] text-white font-semibold'
                            : 'bg-white text-[#0F1915] hover:bg-[#F1F6F3]'
                        }`}
                      >
                        {t}
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="divide-y divide-[#0F1915]/15">
                {filteredForet.map((item) => (
                  <Link
                    key={item.title}
                    href="/da-preview/sans-cadre/rubrique"
                    className="py-8 grid grid-cols-1 lg:grid-cols-12 gap-8 items-center group"
                  >
                    <div className="lg:col-span-3 overflow-hidden bg-[#F1F6F3]">
                      <img
                        src={item.image}
                        alt={item.title}
                        width={600}
                        height={380}
                        className="w-full h-44 object-cover transition-[transform] duration-300 group-hover:scale-[1.03]"
                      />
                    </div>
                    <div className="lg:col-span-7 space-y-2.5">
                      <p className="text-sm font-semibold text-[#145C3E] tabular-figures">
                        {item.topic} · {item.date} · {item.author}
                      </p>
                      <h3 className="text-xl font-bold leading-snug tracking-[-0.02em] text-[#0F1915] group-hover:text-[#145C3E] transition-[color] duration-200">
                        {item.title}
                      </h3>
                      <p className="text-base leading-relaxed text-[#3B4D44] max-w-[62ch]">
                        {item.summary}
                      </p>
                    </div>
                    <div className="lg:col-span-2 lg:text-right text-sm font-semibold text-[#145C3E] tabular-figures">
                      {item.readTime}
                    </div>
                  </Link>
                ))}
              </div>
            </section>
          </main>
        </div>
      )}

      {/* DIRECTION 3: AFFICHE & CARMIN (Big Shoulders Display + Schibsted Grotesk, Gallery White & Carmine) */}
      {active === 'affiche' && (
        <div className="font-schibsted bg-white text-[#0B0C0E]">
          <header className="bg-white border-b border-[#0B0C0E]/15">
            <div className="max-w-[1400px] mx-auto px-5 sm:px-8 h-20 flex items-center justify-between gap-6">
              <span className="font-shoulders font-extrabold text-4xl sm:text-5xl tracking-[0.01em] uppercase text-[#0B0C0E]">
                L’ASSEZ
              </span>

              <nav
                aria-label="Navigation Affiche et Carmin"
                className="hidden lg:flex items-center gap-7"
              >
                {NAV_LINKS.map((item) => (
                  <Link
                    key={item.href}
                    href={item.href}
                    className="text-sm font-semibold text-[#494E59] hover:text-[#B81414] transition-[color] duration-200 whitespace-nowrap"
                  >
                    {item.label}
                  </Link>
                ))}
              </nav>

              <Link
                href="/da-preview/sans-cadre#soutien"
                className="inline-flex items-center justify-center px-5 py-2.5 bg-[#0B0C0E] text-white text-sm font-semibold hover:bg-[#B81414] transition-[background-color] duration-200 whitespace-nowrap"
              >
                Soutenir la rédaction
              </Link>
            </div>
          </header>

          <main>
            {/* Opening Condensed Poster Headline + Bleed Visual Strip */}
            <section className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-10 pb-14 border-b border-[#0B0C0E]/15 space-y-10">
              <h1 className="font-shoulders font-extrabold uppercase text-6xl sm:text-8xl lg:text-[7.2rem] leading-[0.88] tracking-[-0.01em] text-[#0B0C0E] max-w-6xl">
                Ce que coûtent vraiment les contrats cachés du transport public
              </h1>

              <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
                <div className="lg:col-span-8 overflow-hidden bg-[#F4F5F7]">
                  <img
                    src="/da-preview/img/ministry-duotone.jpg"
                    alt="Intérieur institutionnel dans le dossier marchés publics et transports"
                    width={1200}
                    height={720}
                    className="w-full h-[320px] sm:h-[420px] object-cover"
                  />
                </div>
                <div className="lg:col-span-4 space-y-6 pt-2">
                  <p className="text-base leading-relaxed text-[#494E59]">
                    Notre analyse des conventions régionales révèle comment les clauses d’indexation énergétique pèsent sur les budgets locaux jusqu’en 2031.
                  </p>
                  <Link
                    href="/da-preview/sans-cadre/article"
                    className="inline-flex items-center gap-2.5 px-6 py-3 bg-[#B81414] text-white text-sm font-semibold hover:bg-[#0B0C0E] transition-[background-color] duration-200"
                  >
                    <span>Consulter le dossier</span>
                    <IconArrowRight size={16} />
                  </Link>
                </div>
              </div>
            </section>

            {/* Open Platinum Band with Mode Toggle */}
            <section className="bg-[#F4F5F7] py-16">
              <div className="max-w-[1400px] mx-auto px-5 sm:px-8 space-y-10">
                <div className="flex flex-wrap items-center justify-between gap-6">
                  <h2 className="font-shoulders font-extrabold uppercase text-4xl sm:text-5xl leading-none tracking-[-0.01em]">
                    Les informations de la journée
                  </h2>

                  <div
                    role="tablist"
                    aria-label="Affichage du fil"
                    className="inline-flex items-center border border-[#0B0C0E]/25 divide-x divide-[#0B0C0E]/25 bg-white"
                  >
                    {(['Edition du jour', 'Fil chronologique'] as AfficheMode[]).map((m) => {
                      const selected = afficheMode === m;
                      return (
                        <button
                          key={m}
                          type="button"
                          role="tab"
                          aria-selected={selected}
                          onClick={() => setAfficheMode(m)}
                          className={`px-4 py-2 text-sm font-medium transition-[background-color,color] duration-200 cursor-pointer ${
                            selected
                              ? 'bg-[#0B0C0E] text-white font-semibold'
                              : 'bg-white text-[#0B0C0E] hover:bg-[#F4F5F7]'
                          }`}
                        >
                          {m}
                        </button>
                      );
                    })}
                  </div>
                </div>

                <div
                  className={
                    afficheMode === 'Edition du jour'
                      ? 'grid grid-cols-1 md:grid-cols-2 gap-x-12 gap-y-10 border-t border-[#0B0C0E]/15 pt-8'
                      : 'divide-y divide-[#0B0C0E]/15 border-y border-[#0B0C0E]/15'
                  }
                >
                  {AFFICHE_ROWS.map((row) => (
                    <Link
                      key={row.title}
                      href="/da-preview/sans-cadre/article"
                      className={
                        afficheMode === 'Edition du jour'
                          ? 'group block space-y-2.5'
                          : 'group py-7 grid grid-cols-1 md:grid-cols-12 gap-4 items-baseline'
                      }
                    >
                      <p
                        className={`text-sm font-semibold text-[#B81414] tabular-figures ${
                          afficheMode === 'Fil chronologique' ? 'md:col-span-2' : ''
                        }`}
                      >
                        {row.time}
                      </p>
                      <div
                        className={
                          afficheMode === 'Fil chronologique' ? 'md:col-span-10 space-y-2' : 'space-y-2'
                        }
                      >
                        <p className="text-sm font-semibold text-[#494E59]">
                          {row.section}
                        </p>
                        <h3 className="text-xl font-bold leading-snug tracking-[-0.02em] text-[#0B0C0E] group-hover:text-[#B81414] transition-[color] duration-200">
                          {row.title}
                        </h3>
                        <p className="text-base leading-relaxed text-[#494E59] max-w-[62ch]">
                          {row.summary}
                        </p>
                      </div>
                    </Link>
                  ))}
                </div>
              </div>
            </section>

            {/* Closing Full-Bleed Carmine Commitment Strip */}
            <section className="bg-[#B81414] text-white">
              <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-14 flex flex-wrap items-center justify-between gap-8">
                <h2 className="font-shoulders font-extrabold uppercase text-4xl sm:text-6xl leading-[0.92] max-w-3xl">
                  Rejoignez les douze mille lecteurs qui maintiennent ce journal indépendant
                </h2>
                <Link
                  href="/da-preview/sans-cadre#soutien"
                  className="inline-flex items-center gap-2.5 px-6 py-3.5 bg-white text-[#0B0C0E] text-sm font-semibold hover:bg-[#F4F5F7] transition-[background-color] duration-200"
                >
                  <span>Devenir membre</span>
                  <IconArrowRight size={16} />
                </Link>
              </div>
            </section>
          </main>
        </div>
      )}
    </div>
  );
}
