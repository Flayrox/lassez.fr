'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconArrowDown,
  IconArrowUp,
  IconPlayerPause,
  IconPlayerPlay,
} from '@tabler/icons-react';

export interface TranscriptSegment {
  timeSec: number;
  timeLabel: string;
  speaker: string;
  text: string;
}

export interface PodcastEpisode {
  id: string;
  num: string;
  rubric: string;
  date: string;
  durationSec: number;
  durationLabel: string;
  title: string;
  guest: string;
  image: string;
  summary: string;
  transcript: TranscriptSegment[];
}

const EPISODES: PodcastEpisode[] = [
  {
    id: 'ep-48',
    num: 'ÉP. 48',
    rubric: 'Mobilité · Grand Entretien',
    date: '13 décembre',
    durationSec: 26 * 60 + 40,
    durationLabel: '26:40',
    title: 'Le rail sous tension : qui paie vraiment la nuit ferroviaire ?',
    guest: 'Avec Camille Laurent & Jean-Marc Viala (ingénieur traction)',
    image: '/da-preview/img/hero-collage.jpg',
    summary:
      'Enquête sonore depuis les ateliers de Villeneuve-Saint-Georges et le faisceau d’Austerlitz sur le coût caché des sillons nocturnes.',
    transcript: [
      {
        timeSec: 0,
        timeLabel: '00:00',
        speaker: 'Camille Laurent',
        text: 'Il est 21h35 sur le quai 7 de Paris-Austerlitz. Le train de nuit pour Latour-de-Carol s’apprête à partir avec ses six voitures Corail rénovées, pleines jusqu’au dernier compartiment.',
      },
      {
        timeSec: 255,
        timeLabel: '04:15',
        speaker: 'Jean-Marc Viala',
        text: 'Sur une liaison transversale nocturne, près de trente-huit pour cent du coût total part immédiatement en péages vers le gestionnaire du réseau, avant même qu’un seul billet ne soit vendu.',
      },
      {
        timeSec: 570,
        timeLabel: '09:30',
        speaker: 'Camille Laurent',
        text: 'Face aux travaux d’infrastructure engagés chaque nuit entre 22 heures et 5 heures du matin, les opérateurs se disputent des sillons de contournement qui rallongent parfois le parcours de quarante minutes.',
      },
      {
        timeSec: 890,
        timeLabel: '14:50',
        speaker: 'Jean-Marc Viala',
        text: 'Le vrai verrou industriel reste la commande des nouvelles voitures-lits : sans garantie budgétaire pluriannuelle, aucun constructeur européen ne lance une chaîne dédiée avant 2029.',
      },
      {
        timeSec: 1270,
        timeLabel: '21:10',
        speaker: 'Camille Laurent',
        text: 'Ce qui se joue ici dépasse le tourisme ferroviaire : relier Lyon, Bordeaux, Milan et Barcelone sans avion suppose de traiter le rail nocturne comme un service public climatique.',
      },
    ],
  },
  {
    id: 'ep-47',
    num: 'ÉP. 47',
    rubric: 'Territoires · Enquête',
    date: '09 décembre',
    durationSec: 24 * 60 + 15,
    durationLabel: '24:15',
    title: 'Zéro artificialisation : comment les petites communes réinventent leurs friches',
    guest: 'Avec Hugo Delmas & Claire Moreau (urbaniste)',
    image: '/da-preview/img/paris-defense.jpg',
    summary:
      'Des zones commerciales en déshérence transformées en quartiers mixtes sans artificialiser un hectare agricole supplémentaire.',
    transcript: [
      {
        timeSec: 0,
        timeLabel: '00:00',
        speaker: 'Hugo Delmas',
        text: 'À la sortie nord d’Angers, quarante hectares d’entrepôts vides servent désormais de laboratoire au zéro artificialisation nette.',
      },
      {
        timeSec: 255,
        timeLabel: '04:15',
        speaker: 'Claire Moreau',
        text: 'Dépolluer coûte plus cher au mètre carré que bétonner un champ en périphérie. Sans fonds friches stable, les maires ruraux se retrouvent pris en étau.',
      },
      {
        timeSec: 570,
        timeLabel: '09:30',
        speaker: 'Hugo Delmas',
        text: 'Plusieurs intercommunalités mutualisent désormais leurs enveloppes foncières pour éviter la concurrence fiscale entre villages voisins.',
      },
      {
        timeSec: 890,
        timeLabel: '14:50',
        speaker: 'Claire Moreau',
        text: 'Surélever les supermarchés existants avec deux étages de logements sociaux permet de préserver les sols tout en revitalisant les arrêts de tramway.',
      },
    ],
  },
  {
    id: 'ep-46',
    num: 'ÉP. 46',
    rubric: 'Économie · Villes',
    date: '05 décembre',
    durationSec: 22 * 60 + 10,
    durationLabel: '22:10',
    title: 'Librairies indépendantes contre loyers indexés : la bataille des centres-villes',
    guest: 'Avec Nadia Khelifi & Lucile Fabre (libraire)',
    image: '/da-preview/img/ministry-duotone.jpg',
    summary:
      'Quand l’indice des loyers commerciaux absorbe l’intégralité de la marge d’une librairie de quartier en trois ans.',
    transcript: [
      {
        timeSec: 0,
        timeLabel: '00:00',
        speaker: 'Nadia Khelifi',
        text: 'Avec une marge nette plafonnée autour de deux pour cent, les commerces du livre encaissent mal les hausses automatiques de bail.',
      },
      {
        timeSec: 255,
        timeLabel: '04:15',
        speaker: 'Lucile Fabre',
        text: 'Notre seul salut a été le rachat des murs par la foncière culturelle municipale, qui bloque le loyer en échange d’événements gratuits.',
      },
      {
        timeSec: 570,
        timeLabel: '09:30',
        speaker: 'Nadia Khelifi',
        text: 'Paris, Lyon et Rennes expérimentent déjà ces baux d’intérêt général pour éviter le remplacement systématique par des chaînes de restauration rapide.',
      },
    ],
  },
  {
    id: 'ep-45',
    num: 'ÉP. 45',
    rubric: 'Écologie · Eau',
    date: '01 décembre',
    durationSec: 25 * 60 + 5,
    durationLabel: '25:05',
    title: 'Nappes phréatiques : sortir du face-à-face sur le partage de l’eau',
    guest: 'Avec Hugo Delmas & Marc Tavernier (hydrogéologue)',
    image: '/da-preview/img/hero-collage.jpg',
    summary:
      'Données piézométriques en main, pourquoi stocker l’eau en surface accentue les pertes par évaporation dès mai.',
    transcript: [
      {
        timeSec: 0,
        timeLabel: '00:00',
        speaker: 'Marc Tavernier',
        text: 'Une nappe souterraine bien rechargée par des haies et des sols vivants ne s’évapore pas sous quarante degrés en juillet.',
      },
      {
        timeSec: 255,
        timeLabel: '04:15',
        speaker: 'Hugo Delmas',
        text: 'Les bassins versants qui réduisent la dépendance aux cultures les plus gourmandes retrouvent un équilibre dès la quatrième saison.',
      },
    ],
  },
  {
    id: 'ep-44',
    num: 'ÉP. 44',
    rubric: 'Société · Santé',
    date: '27 novembre',
    durationSec: 21 * 60 + 50,
    durationLabel: '21:50',
    title: 'Centres de santé municipaux : l’alternative au désert médical',
    guest: 'Avec Sonia Benali & Dr Thomas Perrin',
    image: '/da-preview/img/paris-defense.jpg',
    summary:
      'Reportage dans trois maisons de santé salariées où les jeunes médecins choisissent finalement de rester dix ans.',
    transcript: [
      {
        timeSec: 0,
        timeLabel: '00:00',
        speaker: 'Sonia Benali',
        text: 'Libérés de la gestion comptable et des loyers de cabinet, les généralistes consacrent trente pour cent de temps en plus à chaque patient.',
      },
      {
        timeSec: 255,
        timeLabel: '04:15',
        speaker: 'Dr Thomas Perrin',
        text: 'Travailler en équipe avec infirmiers, psychologues et secrétaires évite l’isolement qui pousse tant de confrères vers les urgences ou l’étranger.',
      },
    ],
  },
];

const SPEEDS = [0.8, 1, 1.25, 1.5, 2] as const;

function formatTime(seconds: number): string {
  const safe = Math.max(0, Math.floor(seconds));
  const m = Math.floor(safe / 60);
  const s = safe % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function OpenPodcastsExperience() {
  const prefersReduced = useReducedMotion();
  const [activeIndex, setActiveIndex] = useState(0);
  const [isPlaying, setIsPlaying] = useState(false);
  const [speed, setSpeed] = useState<(typeof SPEEDS)[number]>(1);
  const [elapsedSec, setElapsedSec] = useState(0);

  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const pointerPullRef = useRef({ x: 0.5, y: 0.5, active: false });

  const episode = EPISODES[activeIndex];

  // Simulated audio progress timer when playing
  useEffect(() => {
    if (!isPlaying) return;
    const id = setInterval(() => {
      setElapsedSec((prev) => {
        const next = prev + speed;
        if (next >= episode.durationSec) {
          setIsPlaying(false);
          return 0;
        }
        return next;
      });
    }, 1000);
    return () => clearInterval(id);
  }, [isPlaying, speed, episode.durationSec]);

  // Select new episode safely
  const selectEpisode = (idx: number) => {
    const wrapped = (idx + EPISODES.length) % EPISODES.length;
    setActiveIndex(wrapped);
    setElapsedSec(0);
  };

  // Determine active transcript block from elapsedSec
  const activeTranscriptIdx = useMemo(() => {
    let found = 0;
    for (let i = 0; i < episode.transcript.length; i++) {
      if (elapsedSec >= episode.transcript[i].timeSec) {
        found = i;
      }
    }
    return found;
  }, [episode.transcript, elapsedSec]);

  // HTML5 Canvas 3-ribbon harmonic acoustic waveform
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    let rafId = 0;
    let phase = 0;

    const resize = () => {
      const rect = canvas.getBoundingClientRect();
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.max(1, Math.floor(rect.width * dpr));
      canvas.height = Math.max(1, Math.floor(rect.height * dpr));
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };
    resize();
    window.addEventListener('resize', resize);

    const ribbons = [
      { color: '#E0241A', amp: 32, freq: 0.011, speed: 0.045, width: 2.6, offset: 0 },
      { color: '#FAF8F4', amp: 20, freq: 0.017, speed: 0.032, width: 1.6, offset: 1.8 },
      { color: '#1830E8', amp: 14, freq: 0.023, speed: 0.056, width: 1.8, offset: 3.3 },
    ];

    const renderFrame = () => {
      const w = canvas.clientWidth;
      const h = canvas.clientHeight;
      ctx.clearRect(0, 0, w, h);

      const midY = h * 0.5;
      const pull = pointerPullRef.current;
      const progressRatio = episode.durationSec > 0 ? elapsedSec / episode.durationSec : 0;
      const progressX = w * progressRatio;

      // Subtle horizon hairlines
      ctx.strokeStyle = 'rgba(255,255,255,0.1)';
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.moveTo(0, midY);
      ctx.lineTo(w, midY);
      ctx.stroke();

      // Playhead vertical mark
      ctx.strokeStyle = 'rgba(224,36,26,0.65)';
      ctx.lineWidth = 1.5;
      ctx.beginPath();
      ctx.moveTo(progressX, 10);
      ctx.lineTo(progressX, h - 10);
      ctx.stroke();

      const activityScale = isPlaying ? 1.0 + (speed - 1) * 0.22 : 0.42;

      for (const r of ribbons) {
        ctx.strokeStyle = r.color;
        ctx.lineWidth = r.width;
        ctx.beginPath();

        for (let x = 0; x <= w; x += 4) {
          const normX = x / Math.max(1, w);
          const envelope = Math.sin(normX * Math.PI);
          let pointerBoost = 0;
          if (pull.active) {
            const dist = Math.abs(normX - pull.x);
            if (dist < 0.25) {
              pointerBoost = (1 - dist / 0.25) * (0.5 - pull.y) * 55;
            }
          }
          const y =
            midY +
            Math.sin(x * r.freq + phase * r.speed * 20 + r.offset) *
              r.amp *
              activityScale *
              envelope +
            Math.cos(x * r.freq * 0.55 - phase * 0.5 + r.offset) *
              (r.amp * 0.45) *
              activityScale +
            pointerBoost * envelope;

          if (x === 0) ctx.moveTo(x, y);
          else ctx.lineTo(x, y);
        }
        ctx.stroke();
      }

      if (!prefersReduced) {
        phase += isPlaying ? 0.045 * speed : 0.012;
        rafId = requestAnimationFrame(renderFrame);
      }
    };

    renderFrame();

    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener('resize', resize);
    };
  }, [isPlaying, speed, prefersReduced, elapsedSec, episode.durationSec]);

  const handleWaveformClick = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const ratio = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
    setElapsedSec(Math.round(ratio * episode.durationSec));
  };

  return (
    <div id="studio-top" className="bg-[#FAF8F4] text-[#0A0A0C]">
      {/* 1. FULL-BLEED OBSIDIAN AUDIO STAGE (Zero Card Chrome) */}
      <section className="bg-[#0A0A0C] text-white pt-10 sm:pt-14 pb-16">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 space-y-12">
          {/* Studio Heading + Episode Controls */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
            <div className="lg:col-span-7 space-y-5">
              <div className="flex flex-wrap items-center gap-3 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                <span>Studio Audio L’Assez</span>
                <span className="text-white/30">·</span>
                <span className="text-white/75">{episode.num}</span>
                <span className="text-white/30">·</span>
                <span className="text-white/60">{episode.date}</span>
              </div>

              <AnimatePresence mode="wait">
                <motion.h1
                  key={episode.id}
                  initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -8 }}
                  transition={{ duration: 0.25 }}
                  className="font-display font-black text-3xl sm:text-5xl lg:text-[3.7rem] leading-[0.98] tracking-[-0.035em]"
                >
                  {episode.title}
                </motion.h1>
              </AnimatePresence>

              <p className="text-sm sm:text-base text-white/75 max-w-2xl leading-relaxed">
                {episode.summary}
              </p>

              <div className="text-xs font-semibold text-white/60">
                {episode.guest}
              </div>

              {/* Open Play Controls + Graduated Micro-Tick Speed Dial */}
              <div className="pt-4 flex flex-wrap items-center gap-8 border-t border-white/15">
                <button
                  type="button"
                  onClick={() => setIsPlaying((p) => !p)}
                  aria-label={isPlaying ? 'Mettre en pause' : 'Lancer la lecture'}
                  className="inline-flex items-center gap-3 text-sm font-bold text-white hover:text-[#E0241A] transition-colors cursor-pointer"
                >
                  <span className="inline-flex items-center justify-center w-11 h-11 bg-[#E0241A] text-white">
                    {isPlaying ? (
                      <IconPlayerPause size={18} />
                    ) : (
                      <IconPlayerPlay size={18} />
                    )}
                  </span>
                  <span>{isPlaying ? 'En lecture' : 'Écouter l’épisode'}</span>
                </button>

                <div className="text-sm font-bold tabular-nums tracking-[0.04em]">
                  <span className="text-[#E0241A]">{formatTime(elapsedSec)}</span>
                  <span className="text-white/35 mx-1.5">/</span>
                  <span className="text-white/75">{episode.durationLabel}</span>
                </div>

                {/* Cadran de Vitesse Gradué (Zero Pill Frame — Pure Ruler Ticks) */}
                <div className="flex flex-col gap-1.5" role="group" aria-label="Vitesse de lecture">
                  <span className="text-[10px] font-bold uppercase tracking-[0.1em] text-white/50">
                    Cadran de vitesse
                  </span>
                  <div className="flex items-end gap-4">
                    {SPEEDS.map((s) => {
                      const active = speed === s;
                      return (
                        <button
                          key={s}
                          type="button"
                          onClick={() => setSpeed(s)}
                          className="relative flex flex-col items-center gap-1 cursor-pointer group"
                        >
                          <div className="relative h-4 flex items-end">
                            <span
                              className={`block w-[1.5px] transition-all duration-200 ${
                                active
                                  ? 'h-4 bg-[#E0241A]'
                                  : 'h-2.5 bg-white/35 group-hover:h-3.5 group-hover:bg-white'
                              }`}
                            />
                            {active && (
                              <motion.span
                                layoutId="speed-dial-needle"
                                className="absolute -top-1 left-1/2 -translate-x-1/2 w-1.5 h-1.5 bg-[#E0241A]"
                                transition={
                                  prefersReduced
                                    ? { duration: 0 }
                                    : { type: 'spring', stiffness: 460, damping: 32 }
                                }
                              />
                            )}
                          </div>
                          <span
                            className={`text-[11px] font-bold tabular-nums transition-colors ${
                              active ? 'text-[#E0241A]' : 'text-white/55 group-hover:text-white'
                            }`}
                          >
                            {s}×
                          </span>
                        </button>
                      );
                    })}
                  </div>
                </div>
              </div>
            </div>

            {/* 2. PILE TEMPORELLE D'ÉPISODES (3D Perspective Time Machine — Zero Boxes) */}
            <div className="lg:col-span-5 space-y-4">
              <div className="flex items-center justify-between text-xs font-bold uppercase tracking-[0.08em] text-white/60">
                <span>Pile temporelle · {EPISODES.length} éditions</span>
                <div className="flex items-center gap-4">
                  <button
                    type="button"
                    onClick={() => selectEpisode(activeIndex - 1)}
                    aria-label="Épisode précédent"
                    className="inline-flex items-center gap-1 hover:text-[#E0241A] transition-colors cursor-pointer"
                  >
                    <IconArrowUp size={14} />
                    <span>Précédent</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => selectEpisode(activeIndex + 1)}
                    aria-label="Épisode suivant"
                    className="inline-flex items-center gap-1 hover:text-[#E0241A] transition-colors cursor-pointer"
                  >
                    <span>Suivant</span>
                    <IconArrowDown size={14} />
                  </button>
                </div>
              </div>

              <div
                className="relative h-[280px] sm:h-[290px]"
                style={{ perspective: '900px' }}
              >
                {EPISODES.map((ep, idx) => {
                  const rawOffset = (idx - activeIndex + EPISODES.length) % EPISODES.length;
                  const visible = rawOffset <= 3;
                  if (!visible) return null;

                  const translateY = rawOffset * 16;
                  const scale = 1 - rawOffset * 0.055;
                  const opacity = rawOffset === 0 ? 1 : Math.max(0.2, 0.5 - rawOffset * 0.14);
                  const zIndex = EPISODES.length - rawOffset;
                  const rotateX = rawOffset * -3;

                  return (
                    <motion.button
                      key={ep.id}
                      type="button"
                      onClick={() => selectEpisode(idx)}
                      animate={
                        prefersReduced
                          ? { opacity, scale }
                          : { y: translateY, scale, opacity, rotateX }
                      }
                      transition={{ type: 'spring', stiffness: 320, damping: 28 }}
                      style={{
                        zIndex,
                        transformOrigin: 'top center',
                      }}
                      className="absolute inset-x-0 top-0 text-left overflow-hidden cursor-pointer group"
                    >
                      <div className="relative h-[220px] w-full overflow-hidden bg-[#141418]">
                        <img
                          src={ep.image}
                          alt={ep.title}
                          className="w-full h-full object-cover opacity-80 group-hover:opacity-100 transition-opacity"
                        />
                        <div
                          aria-hidden="true"
                          className="absolute inset-0 bg-gradient-to-t from-[#0A0A0C] via-[#0A0A0C]/45 to-transparent"
                        />
                        {rawOffset === 0 && (
                          <div className="absolute inset-x-4 bottom-4 flex items-end justify-between gap-4">
                            <div className="min-w-0">
                              <div className="text-[10px] font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                                {ep.num} · {ep.rubric}
                              </div>
                              <div className="font-display font-black text-lg sm:text-xl leading-tight text-white line-clamp-2">
                                {ep.title}
                              </div>
                            </div>
                            <span className="text-xs font-bold tabular-nums text-white/80 shrink-0">
                              {ep.durationLabel}
                            </span>
                          </div>
                        )}
                      </div>
                    </motion.button>
                  );
                })}
              </div>
            </div>
          </div>

          {/* 3. ONDE ACOUSTIQUE ORGANIQUE CANVAS (Full-Width Harmonic Scrubbing) */}
          <div className="space-y-2 pt-2">
            <div className="flex items-center justify-between text-[11px] font-semibold text-white/55">
              <span>Onde harmonique en direct — cliquer ou survoler pour moduler</span>
              <span className="tabular-nums">Vitesse {speed}×</span>
            </div>
            <canvas
              ref={canvasRef}
              onClick={handleWaveformClick}
              onMouseMove={(e) => {
                const rect = e.currentTarget.getBoundingClientRect();
                pointerPullRef.current = {
                  x: (e.clientX - rect.left) / rect.width,
                  y: (e.clientY - rect.top) / rect.height,
                  active: true,
                };
              }}
              onMouseLeave={() => {
                pointerPullRef.current.active = false;
              }}
              className="w-full h-36 sm:h-44 cursor-pointer block"
              aria-label="Onde acoustique interactive de l'épisode"
            />
          </div>
        </div>
      </section>

      {/* 4. TRANSCRIPTION SYNCHRONISÉE CLIQUABLE (Warm Alabaster Surface) */}
      <section
        id="transcription"
        className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-14 pb-24"
      >
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
          <div className="lg:col-span-4 lg:sticky lg:top-[88px] space-y-4">
            <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
              Transcription intégrale synchronisée
            </span>
            <h2 className="font-display font-black text-3xl sm:text-4xl leading-[1.02] tracking-[-0.03em]">
              Suivre et naviguer par la parole.
            </h2>
            <p className="text-sm leading-relaxed text-[#52525A]">
              Chaque paragraphe est calé sur la bande sonore. Cliquez sur n’importe quel passage pour déplacer instantanément la tête de lecture.
            </p>
            <div className="pt-4 border-t border-black/15">
              <Link
                href="/da-preview/sans-cadre/article"
                className="text-xs font-bold text-[#E0241A] hover:underline underline-offset-4"
              >
                Lire l’enquête écrite associée →
              </Link>
            </div>
          </div>

          <div className="lg:col-span-8 max-w-[65ch] divide-y divide-black/10">
            {episode.transcript.map((seg, idx) => {
              const isActive = idx === activeTranscriptIdx;
              return (
                <button
                  key={`${episode.id}-${seg.timeSec}`}
                  type="button"
                  onClick={() => {
                    setElapsedSec(seg.timeSec);
                    setIsPlaying(true);
                  }}
                  className="relative w-full py-6 pl-5 text-left grid grid-cols-1 sm:grid-cols-12 gap-3 sm:gap-5 items-baseline group cursor-pointer"
                >
                  {isActive && (
                    <motion.span
                      layoutId="active-transcript-bar"
                      aria-hidden="true"
                      className="absolute left-0 top-5 bottom-5 w-[3px] bg-[#E0241A]"
                      transition={
                        prefersReduced
                          ? { duration: 0 }
                          : { type: 'spring', stiffness: 460, damping: 32 }
                      }
                    />
                  )}

                  <div className="sm:col-span-3 flex sm:flex-col items-baseline gap-2 sm:gap-0.5">
                    <span
                      className={`font-display font-black text-lg tabular-nums transition-colors ${
                        isActive ? 'text-[#E0241A]' : 'text-[#52525A] group-hover:text-[#0A0A0C]'
                      }`}
                    >
                      {seg.timeLabel}
                    </span>
                    <span className="text-[11px] font-bold uppercase tracking-[0.06em] text-[#52525A]">
                      {seg.speaker}
                    </span>
                  </div>

                  <p
                    className={`sm:col-span-9 text-base sm:text-lg leading-[1.7] transition-colors ${
                      isActive ? 'text-[#0A0A0C] font-medium' : 'text-[#0A0A0C]/75 group-hover:text-[#0A0A0C]'
                    }`}
                  >
                    {seg.text}
                  </p>
                </button>
              );
            })}
          </div>
        </div>
      </section>
    </div>
  );
}
