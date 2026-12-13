'use client';

import React, { useEffect, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconHeadphones,
  IconPlayerPauseFilled,
  IconPlayerPlayFilled,
  IconRewindBackward15,
  IconRewindForward15,
} from '@tabler/icons-react';

/* ============================================================================
   1. HARDWARE PODCAST DECK ("Lecteur Audio de Précision")
   - Matte obsidian rounded-[14px], top vermilion bar, sharp waveform bars
   ============================================================================ */
const TOTAL_SECONDS = 28 * 60 + 40;
const WAVEFORM_BARS = Array.from({ length: 48 }, (_, i) => {
  const h = Math.round(
    26 +
      Math.abs(Math.sin(i * 0.42) * 44) +
      Math.abs(Math.cos(i * 0.88) * 24)
  );
  return Math.min(96, h);
});

const CHAPTERS = [
  { time: 0, label: '00:00 Intro' },
  { time: 6 * 60 + 20, label: '06:20 L’explosion des loyers' },
  { time: 18 * 60 + 5, label: '18:05 Les pistes concrètes' },
];

const SPEEDS = [1, 1.25, 1.5] as const;

function formatTime(sec: number) {
  const m = Math.floor(sec / 60);
  const s = Math.floor(sec % 60);
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function PodcastPlayerCard({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const [playing, setPlaying] = useState(false);
  const [currentSec, setCurrentSec] = useState(6 * 60 + 20);
  const [speedIdx, setSpeedIdx] = useState(0);

  const speed = SPEEDS[speedIdx];

  useEffect(() => {
    if (!playing) return;
    const id = setInterval(() => {
      setCurrentSec((prev) => {
        const next = prev + speed;
        return next >= TOTAL_SECONDS ? 0 : next;
      });
    }, 1000);
    return () => clearInterval(id);
  }, [playing, speed]);

  const progressRatio = currentSec / TOTAL_SECONDS;
  const activeBarCutoff = Math.floor(progressRatio * WAVEFORM_BARS.length);

  return (
    <div className="rounded-[14px] bg-[#0A0A0C] text-white border border-white/15 shadow-[0_22px_54px_-22px_rgba(0,0,0,0.55)] p-6 sm:p-8 flex flex-col justify-between gap-6">
      <div className="space-y-4">
        {/* Bold Top Vermilion Accent Bar */}
        <div className="h-1 w-16 bg-[#E0241A]" />

        <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span className="inline-flex items-center gap-1.5 font-bold uppercase tracking-[0.06em] text-[#E0241A]">
            <IconHeadphones size={14} />
            <span>Podcast · Épisode 14</span>
          </span>
          <span className="tabular-nums font-bold text-white/75">
            {formatTime(currentSec)} / {formatTime(TOTAL_SECONDS)}
          </span>
        </div>

        <h3 className="font-display font-black text-2xl sm:text-3xl leading-[1.04] tracking-[-0.025em]">
          Logement : comment la pierre est devenue la première fracture générationnelle
        </h3>
        <p className="text-sm text-white/70">
          Avec Claire Moreau (urbaniste) et Hugo Delmas · La rédaction L’Assez
        </p>
      </div>

      {/* Machined Recessed Waveform Deck */}
      <div className="rounded-[10px] bg-[#141419] border border-white/15 p-4 sm:p-5 space-y-4">
        <div
          className="h-20 flex items-end gap-[3px] cursor-pointer"
          role="slider"
          aria-label="Progression de l'épisode"
          aria-valuemin={0}
          aria-valuemax={TOTAL_SECONDS}
          aria-valuenow={Math.round(currentSec)}
        >
          {WAVEFORM_BARS.map((heightPct, idx) => {
            const isPlayed = idx < activeBarCutoff;
            const isPlayhead = idx === activeBarCutoff;
            const pulse =
              playing && isPlayhead ? Math.min(100, heightPct + 14) : heightPct;
            return (
              <button
                key={idx}
                type="button"
                onClick={() => setCurrentSec((idx / WAVEFORM_BARS.length) * TOTAL_SECONDS)}
                aria-label={`Aller à ${formatTime((idx / WAVEFORM_BARS.length) * TOTAL_SECONDS)}`}
                className="flex-1 h-full flex items-end group cursor-pointer focus:outline-none"
              >
                <span
                  className={`w-full rounded-[2px] transition-all duration-150 ${
                    isPlayhead
                      ? 'bg-white'
                      : isPlayed
                        ? 'bg-[#E0241A]'
                        : 'bg-white/25 group-hover:bg-white/60'
                  }`}
                  style={{ height: `${pulse}%` }}
                />
              </button>
            );
          })}
        </div>

        {/* High-Contrast Transport Controls */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => {
                setPlaying((p) => !p);
                onNotify?.(!playing ? 'Lecture du podcast démarrée' : 'Podcast en pause');
              }}
              aria-label={playing ? 'Mettre en pause' : 'Lire l’épisode'}
              className="h-10 w-10 rounded-full bg-[#E0241A] hover:bg-white hover:text-[#0A0A0C] text-white inline-flex items-center justify-center transition-colors cursor-pointer"
            >
              {playing ? (
                <IconPlayerPauseFilled size={18} />
              ) : (
                <IconPlayerPlayFilled size={18} />
              )}
            </button>

            <button
              type="button"
              onClick={() => setCurrentSec((s) => Math.max(0, s - 15))}
              aria-label="Reculer de 15 secondes"
              className="h-9 px-3 rounded-[8px] border border-white/15 bg-white/[0.06] hover:bg-white hover:text-[#0A0A0C] text-white inline-flex items-center justify-center transition-colors cursor-pointer"
            >
              <IconRewindBackward15 size={15} />
            </button>

            <button
              type="button"
              onClick={() => setCurrentSec((s) => Math.min(TOTAL_SECONDS, s + 15))}
              aria-label="Avancer de 15 secondes"
              className="h-9 px-3 rounded-[8px] border border-white/15 bg-white/[0.06] hover:bg-white hover:text-[#0A0A0C] text-white inline-flex items-center justify-center transition-colors cursor-pointer"
            >
              <IconRewindForward15 size={15} />
            </button>
          </div>

          <button
            type="button"
            onClick={() => setSpeedIdx((i) => (i + 1) % SPEEDS.length)}
            className="h-9 px-3.5 rounded-[8px] border border-white/20 bg-white/[0.06] hover:bg-white hover:text-[#0A0A0C] text-xs font-bold tabular-nums text-white transition-colors cursor-pointer"
          >
            Vitesse {speed}×
          </button>
        </div>
      </div>

      {/* Sharp Chapter Pills */}
      <div className="flex flex-wrap gap-2">
        {CHAPTERS.map((ch) => {
          const active =
            currentSec >= ch.time &&
            (CHAPTERS.find((next) => next.time > ch.time)?.time ?? Infinity) >
              currentSec;
          return (
            <button
              key={ch.label}
              type="button"
              onClick={() => {
                setCurrentSec(ch.time);
                onNotify?.(`Chapitre : ${ch.label}`);
              }}
              className={`px-3.5 py-1.5 rounded-[8px] text-xs font-semibold tabular-nums border transition-colors cursor-pointer ${
                active
                  ? 'bg-white text-[#0A0A0C] border-white'
                  : 'bg-white/[0.05] text-white/75 border-white/15 hover:border-white/50 hover:text-white'
              }`}
            >
              {ch.label}
            </button>
          );
        })}
      </div>
    </div>
  );
}

/* ============================================================================
   2. TWO-TONE KLEIN COBALT COMPRENDRE CARD ("Comprendre en 3 temps")
   - Klein Cobalt #1830E8 header band + crisp white interactive body
   ============================================================================ */
type GlossaryKey = 'CSG' | 'ONDAM' | 'PLFSS';

const GLOSSARY: Record<GlossaryKey, string> = {
  CSG: 'Contribution sociale généralisée : prélèvement sur l’ensemble des revenus qui finance directement une large part de la protection sociale.',
  ONDAM:
    'Objectif national de dépenses d’assurance maladie : plafond annuel voté par le Parlement pour l’hôpital public, la médecine de ville et les soins.',
  PLFSS:
    'Projet de loi de financement de la Sécurité sociale : texte budgétaire examiné chaque automne en parallèle du budget de l’État.',
};

const STEPS = [
  {
    code: '01',
    tab: '01 · D’où vient l’argent',
    figure: '640 Md€',
    figureLabel: 'Budget annuel global',
    text: 'Contrairement au budget général de l’État financé par l’impôt, la Sécurité sociale repose d’abord sur les cotisations sociales prélevées sur les salaires et sur la CSG.',
    term: 'CSG' as GlossaryKey,
  },
  {
    code: '02',
    tab: '02 · Où va chaque euro',
    figure: '44 %',
    figureLabel: 'Part des retraites · 38 % Santé',
    text: 'Près de la moitié des dépenses couvre les pensions de retraite, suivie par l’assurance maladie encadrée chaque année par l’ONDAM, puis les allocations familiales.',
    term: 'ONDAM' as GlossaryKey,
  },
  {
    code: '03',
    tab: '03 · Ce qui se vote à l’automne',
    figure: 'Octobre',
    figureLabel: 'Examen annuel au Parlement',
    text: 'Chaque automne, députés et sénateurs débattent du PLFSS pour fixer les objectifs de recettes, le tarif des consultations et les mesures de prévention.',
    term: 'PLFSS' as GlossaryKey,
  },
];

export function ComprendreCard() {
  const prefersReduced = useReducedMotion();
  const [stepIdx, setStepIdx] = useState(0);
  const [activeTerm, setActiveTerm] = useState<GlossaryKey | null>(null);

  const step = STEPS[stepIdx];
  const parts = step.text.split(step.term);

  return (
    <div className="rounded-[14px] overflow-hidden border border-black/20 bg-white shadow-[0_14px_38px_-20px_rgba(0,0,0,0.14)] flex flex-col justify-between">
      {/* Bold Klein Cobalt Header Band */}
      <div className="bg-[#1830E8] text-white px-6 sm:px-8 py-6 space-y-3">
        <div className="flex items-center justify-between text-xs">
          <span className="inline-flex items-center gap-2 font-bold uppercase tracking-[0.06em]">
            <span className="w-1.5 h-3.5 bg-white -skew-x-[18deg]" />
            <span>Comprendre · En 3 temps</span>
          </span>
          <span className="text-white/80 font-medium">3 min · Économie &amp; Société</span>
        </div>

        <h3 className="font-display font-black text-2xl sm:text-3xl leading-[1.04] tracking-[-0.025em]">
          Comprendre le budget de la Sécurité sociale en 3 minutes
        </h3>
      </div>

      {/* Crisp Pure White Body */}
      <div className="p-6 sm:p-8 flex-1 flex flex-col justify-between gap-6">
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
          {STEPS.map((s, idx) => {
            const active = idx === stepIdx;
            return (
              <button
                key={s.code}
                type="button"
                onClick={() => {
                  setStepIdx(idx);
                  setActiveTerm(null);
                }}
                className={`text-left px-3.5 py-2.5 rounded-[8px] border text-xs font-semibold transition-colors cursor-pointer ${
                  active
                    ? 'bg-[#0A0A0C] text-white border-[#0A0A0C]'
                    : 'bg-[#F8F7F3] text-[#404046] border-black/15 hover:border-[#0A0A0C] hover:text-[#0A0A0C]'
                }`}
              >
                {s.tab}
              </button>
            );
          })}
        </div>

        <AnimatePresence mode="wait">
          <motion.div
            key={step.code}
            initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
            transition={{ duration: 0.18 }}
            className="rounded-[10px] bg-[#F8F7F3] border border-black/15 p-5 sm:p-6 space-y-4 flex-1"
          >
            <div className="inline-flex items-baseline gap-3 rounded-[8px] bg-white border border-black/15 px-4 py-2.5">
              <span className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em] text-[#1830E8] tabular-nums">
                {step.figure}
              </span>
              <span className="text-xs font-semibold text-[#404046]">{step.figureLabel}</span>
            </div>

            <p className="text-sm sm:text-base leading-relaxed text-[#0A0A0C]">
              {parts[0]}
              <button
                type="button"
                onClick={() =>
                  setActiveTerm((cur) => (cur === step.term ? null : step.term))
                }
                className="inline-flex items-center px-1.5 font-bold text-[#1830E8] underline decoration-dotted decoration-2 underline-offset-4 hover:bg-[#1830E8]/10 cursor-pointer"
              >
                {step.term}
              </button>
              {parts[1]}
            </p>

            {activeTerm && (
              <div className="rounded-[8px] bg-[#0A0A0C] text-white p-4 text-xs leading-relaxed border-l-[3px] border-[#1830E8]">
                <span className="font-bold text-white mr-1.5">
                  {activeTerm} —
                </span>
                <span className="text-white/80">{GLOSSARY[activeTerm]}</span>
              </div>
            )}

            <div className="text-xs font-medium text-[#57534E]">
              Astuce : cliquez sur{' '}
              <span className="font-bold text-[#1830E8]">{step.term}</span> pour afficher sa définition sans quitter l’article.
            </div>
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  );
}
