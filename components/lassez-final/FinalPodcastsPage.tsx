'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import {
  IconArrowRight,
  IconCheck,
  IconChevronDown,
  IconCopy,
  IconHeadphones,
  IconPlayerPause,
  IconPlayerPlay,
  IconRewindBackward15,
  IconRewindForward15,
  IconRss,
} from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import { LassezMicCartouche } from './LassezSigneEnMarche';
import { AcousticNeedleRibbon } from './LassezEditorialAssets';

interface PodcastChapter {
  time: string;
  label: string;
}

interface PodcastEpisode {
  id: string;
  number: string;
  date: string;
  durationSec: number;
  title: string;
  guests: string;
  summary: string;
  articleHref: string;
  chapters: PodcastChapter[];
}

const EPISODES: PodcastEpisode[] = [
  {
    id: 'ep-48',
    number: 'Ép. 48',
    date: '13 décembre 2026',
    durationSec: 2340,
    title: 'Le rail sous tension : qui paie vraiment la nuit ferroviaire ?',
    guests: 'Avec Camille Laurent et Marc Vial (économiste des transports)',
    summary:
      'Pourquoi le prix des sillons nocturnes pèse jusqu’à 38 % du billet sur certaines liaisons et comment les opérateurs européens négocient leurs tarifs.',
    articleHref: '/da-preview/final/article',
    chapters: [
      { time: '00:00', label: 'Ce que coûte réellement un train de nuit' },
      { time: '11:40', label: 'Péages ferroviaires : la comparaison France et Autriche' },
      { time: '24:15', label: 'Matériel roulant et créneaux de travaux' },
    ],
  },
  {
    id: 'ep-47',
    number: 'Ép. 47',
    date: '6 décembre 2026',
    durationSec: 1980,
    title: 'Zéro artificialisation : les petites communes face aux friches polluées',
    guests: 'Avec Hugo Delmas et Claire Drouin (maire rurale dans la Meuse)',
    summary:
      'Plongée dans le budget réel d’une dépollution industrielle et les arbitrages fonciers qui opposent collectivités locales et État.',
    articleHref: '/da-preview/final/article',
    chapters: [
      { time: '00:00', label: 'Une friche, trois études et zéro financeur' },
      { time: '10:25', label: 'Le fonds vert suffit-il à absorber la demande ?' },
      { time: '22:50', label: 'Pistes portées par les associations d’élus' },
    ],
  },
  {
    id: 'ep-46',
    number: 'Ép. 46',
    date: '29 novembre 2026',
    durationSec: 2610,
    title: 'Quatre jours par semaine : retour d’usine après trois ans d’essai',
    guests: 'Avec Nadia Benali et Karim Haddad (délégué du personnel)',
    summary:
      'Organisation des équipes, cadences, vie de famille et recrutements : bilan sans détour d’une expérience menée dans douze PME industrielles.',
    articleHref: '/da-preview/final/article',
    chapters: [
      { time: '00:00', label: 'Comment la négociation a démarré' },
      { time: '15:10', label: 'Ce qui change sur les lignes de production' },
      { time: '31:00', label: 'Les limites sur les métiers en tension' },
    ],
  },
  {
    id: 'ep-45',
    number: 'Ép. 45',
    date: '22 novembre 2026',
    durationSec: 1740,
    title: 'Déserts médicaux : le pari des centres de santé municipaux',
    guests: 'Avec Sarah Khelifi et Dr. Élodie Masson',
    summary:
      'Comment des villes moyennes salarient des médecins généralistes et partagent les coûts de secrétariat pour éviter la fermeture de cabinets.',
    articleHref: '/da-preview/final/article',
    chapters: [
      { time: '00:00', label: 'Pourquoi les jeunes praticiens choisissent le salariat' },
      { time: '09:45', label: 'Équilibre financier sur trois exercices' },
      { time: '19:30', label: 'Le lien avec l’hôpital de proximité' },
    ],
  },
];

function formatTime(sec: number): string {
  const safe = Math.max(0, Math.floor(sec));
  const m = Math.floor(safe / 60);
  const s = safe % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function FinalPodcastsPage({
  embedded = false,
  defaultArticleHref = '/da-preview/final/article',
}: {
  embedded?: boolean;
  defaultArticleHref?: string;
} = {}) {
  const [activeId, setActiveId] = useState<string>(EPISODES[0].id);
  const [isPlaying, setIsPlaying] = useState(false);
  const [elapsedSec, setElapsedSec] = useState(142);
  const [expandedId, setExpandedId] = useState<string | null>(EPISODES[0].id);
  const [rssCopied, setRssCopied] = useState(false);

  const activeEp = EPISODES.find((e) => e.id === activeId) ?? EPISODES[0];

  useEffect(() => {
    if (!isPlaying) return;
    const timer = window.setInterval(() => {
      setElapsedSec((prev) => {
        if (prev + 1 >= activeEp.durationSec) {
          setIsPlaying(false);
          return activeEp.durationSec;
        }
        return prev + 1;
      });
    }, 1000);
    return () => window.clearInterval(timer);
  }, [isPlaying, activeEp.durationSec]);

  const selectEpisode = (ep: PodcastEpisode, autoplay = false) => {
    setActiveId(ep.id);
    setElapsedSec(0);
    setIsPlaying(autoplay);
  };

  const skip = (delta: number) => {
    setElapsedSec((prev) =>
      Math.max(0, Math.min(activeEp.durationSec, prev + delta))
    );
  };

  const handleCopyRss = async () => {
    try {
      await navigator.clipboard.writeText('https://lassez.fr/podcasts/rss.xml');
    } catch {
      // Fallback visuel silencieux en contexte sans permission clipboard
    }
    setRssCopied(true);
    window.setTimeout(() => setRssCopied(false), 2000);
  };

  const progressPct =
    activeEp.durationSec > 0 ? (elapsedSec / activeEp.durationSec) * 100 : 0;

  const content = (
    <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-12">
          {/* En-tête de section */}
          <header className="space-y-2 max-w-2xl">
            <p className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
              <IconHeadphones size={15} />
              <span>Studio Audio</span>
            </p>
            <h1 className="font-display font-black text-4xl sm:text-6xl leading-[0.96] tracking-[-0.035em] text-[#0B0B0D]">
              Podcasts
            </h1>
            <p className="text-base sm:text-lg leading-relaxed text-[#45454B]">
              Chaque semaine, nos journalistes racontent leurs enquêtes au micro avec leurs sources et les acteurs de terrain.
            </p>
          </header>

          {/* Lecteur vedette sombre */}
          <section
            aria-label="Lecteur audio"
            className="bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-10 space-y-7 border-l-4 border-[#FF1E00]"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 28px) 0, 100% 28px, 100% 100%, 0 100%)',
            }}
          >
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div className="flex items-center gap-4">
                <LassezMicCartouche logoHeight={20} />
                <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B] tabular-nums">
                  {activeEp.number} · {activeEp.date}
                </span>
              </div>
              <span className="text-xs font-semibold text-white/70 tabular-nums">
                {formatTime(activeEp.durationSec)}
              </span>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-end">
              <div className="lg:col-span-8 space-y-3">
                <h2 className="font-display font-black text-2xl sm:text-4xl leading-[1.06] tracking-[-0.03em] text-[#FAF9F6]">
                  {activeEp.title}
                </h2>
                <p className="text-sm font-semibold text-white/80">
                  {activeEp.guests}
                </p>
                <p className="text-sm sm:text-base leading-relaxed text-white/70 max-w-2xl">
                  {activeEp.summary}
                </p>
              </div>

              <div className="lg:col-span-4 flex items-center lg:justify-end">
                <AcousticNeedleRibbon className="w-full max-w-[260px]" />
              </div>
            </div>

            {/* Barre de progression et contrôles */}
            <div className="space-y-4 pt-2 border-t border-white/15">
              <div className="space-y-2">
                <label htmlFor="podcast-scrub" className="sr-only">
                  Progression de lecture
                </label>
                <div className="relative h-2 bg-white/15">
                  <div
                    className="absolute inset-y-0 left-0 bg-[#FF1E00]"
                    style={{ width: `${progressPct}%` }}
                  />
                  <input
                    id="podcast-scrub"
                    type="range"
                    min={0}
                    max={activeEp.durationSec}
                    value={elapsedSec}
                    onChange={(e) => setElapsedSec(Number(e.target.value))}
                    className="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
                  />
                </div>
                <div className="flex items-center justify-between text-xs font-semibold text-white/70 tabular-nums">
                  <span>{formatTime(elapsedSec)}</span>
                  <span>{formatTime(activeEp.durationSec)}</span>
                </div>
              </div>

              <div className="flex flex-wrap items-center justify-between gap-4">
                <div className="flex items-center gap-3">
                  <button
                    type="button"
                    onClick={() => skip(-15)}
                    aria-label="Reculer de 15 secondes"
                    className="inline-flex items-center justify-center w-10 h-10 bg-white/10 hover:bg-white/20 text-[#FAF9F6] transition-[background-color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-white"
                  >
                    <IconRewindBackward15 size={18} />
                  </button>

                  <button
                    type="button"
                    onClick={() => setIsPlaying((p) => !p)}
                    aria-label={isPlaying ? 'Mettre en pause' : 'Lancer la lecture'}
                    className="inline-flex items-center gap-2.5 bg-[#FF1E00] hover:bg-[#FAF9F6] text-[#FAF9F6] hover:text-[#0B0B0D] h-11 px-6 text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-white"
                    style={{
                      clipPath:
                        'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                    }}
                  >
                    {isPlaying ? (
                      <>
                        <IconPlayerPause size={18} />
                        <span>Pause</span>
                      </>
                    ) : (
                      <>
                        <IconPlayerPlay size={18} />
                        <span>Écouter</span>
                      </>
                    )}
                  </button>

                  <button
                    type="button"
                    onClick={() => skip(15)}
                    aria-label="Avancer de 15 secondes"
                    className="inline-flex items-center justify-center w-10 h-10 bg-white/10 hover:bg-white/20 text-[#FAF9F6] transition-[background-color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-white"
                  >
                    <IconRewindForward15 size={18} />
                  </button>
                </div>

                <Link
                  href={embedded ? defaultArticleHref : activeEp.articleHref}
                  className="inline-flex items-center gap-1.5 text-sm font-semibold text-[#FAF9F6] hover:text-[#FF7B6B] transition-[color] duration-150"
                >
                  <span>Lire l’enquête associée</span>
                  <IconArrowRight size={15} />
                </Link>
              </div>
            </div>
          </section>

          {/* Liste des épisodes */}
          <section className="space-y-5">
            <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
              Tous les épisodes
            </h2>

            <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
              {EPISODES.map((ep) => {
                const isSelected = ep.id === activeEp.id;
                const isExpanded = expandedId === ep.id;
                return (
                  <article
                    key={ep.id}
                    className={`py-6 transition-[background-color] duration-150 ${
                      isSelected
                        ? 'bg-[#EDEBE4]/70 pl-4 pr-3 -mx-3 border-l-4 border-[#FF1E00]'
                        : ''
                    }`}
                  >
                    <div className="flex flex-col md:flex-row md:items-start justify-between gap-4">
                      <div className="space-y-2 max-w-3xl">
                        <div className="flex flex-wrap items-center gap-3 text-xs font-semibold tabular-nums">
                          <span className="text-[#FF1E00] font-bold">
                            {ep.number}
                          </span>
                          <span className="text-[#45454B]">{ep.date}</span>
                          <span className="text-[#45454B]">
                            {formatTime(ep.durationSec)}
                          </span>
                        </div>

                        <h3 className="font-display font-bold text-xl sm:text-2xl leading-snug tracking-[-0.02em] text-[#0B0B0D]">
                          <button
                            type="button"
                            onClick={() => selectEpisode(ep, false)}
                            className="text-left hover:text-[#FF1E00] transition-[color] duration-150 cursor-pointer"
                          >
                            {ep.title}
                          </button>
                        </h3>

                        <p className="text-sm leading-relaxed text-[#45454B]">
                          {ep.summary}
                        </p>

                        <div className="pt-1 flex flex-wrap items-center gap-4">
                          <button
                            type="button"
                            onClick={() =>
                              setExpandedId(isExpanded ? null : ep.id)
                            }
                            aria-expanded={isExpanded}
                            className="inline-flex items-center gap-1.5 text-xs font-bold text-[#0B0B0D] hover:text-[#FF1E00] cursor-pointer"
                          >
                            <span>Repères de l’épisode</span>
                            <IconChevronDown
                              size={14}
                              className={`transition-[transform] duration-150 ${
                                isExpanded ? 'rotate-180' : ''
                              }`}
                            />
                          </button>

                          <Link
                            href={embedded ? defaultArticleHref : ep.articleHref}
                            className="text-xs font-semibold text-[#45454B] hover:text-[#FF1E00] underline underline-offset-4"
                          >
                            Lire l’enquête
                          </Link>
                        </div>

                        {isExpanded && (
                          <ul className="mt-3 pt-3 border-t border-[#0B0B0D]/10 space-y-1.5 text-sm text-[#45454B]">
                            {ep.chapters.map((ch) => (
                              <li
                                key={ch.time}
                                className="flex items-baseline gap-3"
                              >
                                <span className="text-xs font-bold text-[#FF1E00] tabular-nums shrink-0">
                                  {ch.time}
                                </span>
                                <span>{ch.label}</span>
                              </li>
                            ))}
                          </ul>
                        )}
                      </div>

                      <div className="flex items-center gap-2 shrink-0">
                        <button
                          type="button"
                          onClick={() => {
                            if (isSelected) {
                              setIsPlaying((p) => !p);
                            } else {
                              selectEpisode(ep, true);
                            }
                          }}
                          className={`inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold cursor-pointer transition-[background-color,color] duration-150 ${
                            isSelected && isPlaying
                              ? 'bg-[#FF1E00] text-[#FAF9F6]'
                              : 'bg-[#0B0B0D] text-[#FAF9F6] hover:bg-[#FF1E00]'
                          }`}
                          style={{
                            clipPath:
                              'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                          }}
                        >
                          {isSelected && isPlaying ? (
                            <>
                              <IconPlayerPause size={14} />
                              <span>En lecture</span>
                            </>
                          ) : (
                            <>
                              <IconPlayerPlay size={14} />
                              <span>Charger</span>
                            </>
                          )}
                        </button>
                      </div>
                    </div>
                  </article>
                );
              })}
            </div>
          </section>

          {/* Abonnement flux */}
          <section className="bg-[#EDEBE4] p-6 sm:p-8 flex flex-col md:flex-row md:items-center justify-between gap-6">
            <div className="space-y-1">
              <p className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                <IconRss size={15} />
                <span>S’abonner</span>
              </p>
              <h2 className="font-display font-bold text-xl text-[#0B0B0D]">
                Recevoir les prochains épisodes dans votre application
              </h2>
            </div>

            <div className="flex flex-wrap items-center gap-2.5">
              {['Apple Podcasts', 'Spotify', 'Pocket Casts'].map((platform) => (
                <a
                  key={platform}
                  href="#abonnement"
                  onClick={(e) => e.preventDefault()}
                  className="px-4 py-2.5 bg-[#FAF9F6] hover:bg-[#0B0B0D] hover:text-[#FAF9F6] text-xs font-bold text-[#0B0B0D] transition-[background-color,color] duration-150"
                >
                  {platform}
                </a>
              ))}
              <button
                type="button"
                onClick={handleCopyRss}
                className="inline-flex items-center gap-2 px-4 py-2.5 bg-[#0B0B0D] hover:bg-[#FF1E00] text-[#FAF9F6] text-xs font-bold transition-[background-color] duration-150 cursor-pointer"
                style={{
                  clipPath:
                    'polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%)',
                }}
              >
                {rssCopied ? (
                  <>
                    <IconCheck size={14} />
                    <span>Lien RSS copié</span>
                  </>
                ) : (
                  <>
                    <IconCopy size={14} />
                    <span>Copier le flux RSS</span>
                  </>
                )}
              </button>
            </div>
          </section>
    </div>
  );

  if (embedded) return content;

  return (
    <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased">
      <FinalHeader
        buttonFamily="cesure"
        activeRubric="Podcasts"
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
