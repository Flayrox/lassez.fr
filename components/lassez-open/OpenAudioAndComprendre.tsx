'use client';

import React, { useEffect, useRef, useState } from 'react';
import { gsap } from 'gsap';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconHeadphones,
  IconPlayerPauseFilled,
  IconPlayerPlayFilled,
  IconRewindBackward15,
  IconRewindForward15,
} from '@tabler/icons-react';

/* ============================================================================
   ACT 5: FULL-BLEED AUDIO SCOPE ("Le Scope Sonore")
   - Full-viewport #0A0A0C obsidian band, ZERO boxed card or nested deck
   - 64 bare vertical needle waveform bars rising straight from #0A0A0C
   - Gaussian hover swell + 1D Doppler optical wake tracking playhead/hover
   ============================================================================ */
const TOTAL_SECONDS = 28 * 60 + 40;
const NEEDLES = Array.from({ length: 64 }, (_, i) => {
  const h = Math.round(
    22 +
      Math.abs(Math.sin(i * 0.36) * 48) +
      Math.abs(Math.cos(i * 0.77) * 24)
  );
  return Math.min(98, h);
});

const POD_CHAPTERS = [
  { time: 0, code: '00:00', label: 'Introduction · Le retour de la question foncière' },
  { time: 6 * 60 + 20, code: '06:20', label: 'L’explosion des loyers et l’effet métropole' },
  { time: 18 * 60 + 5, code: '18:05', label: 'Les pistes concrètes pour débloquer l’offre' },
];

const SPEEDS = [1, 1.25, 1.5] as const;

function formatSec(sec: number) {
  const m = Math.floor(sec / 60);
  const s = Math.floor(sec % 60);
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function OpenAudioScope({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [playing, setPlaying] = useState(false);
  const [currentSec, setCurrentSec] = useState(6 * 60 + 20);
  const [speedIdx, setSpeedIdx] = useState(0);
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);
  const wakeRef = useRef<HTMLDivElement | null>(null);
  const trackRef = useRef<HTMLDivElement | null>(null);
  const quickWakeX = useRef<((val: number) => void) | null>(null);

  const speed = SPEEDS[speedIdx];

  useEffect(() => {
    if (wakeRef.current && !prefersReduced) {
      quickWakeX.current = gsap.quickTo(wakeRef.current, 'x', {
        duration: 0.24,
        ease: 'power2.out',
      });
    }
  }, [prefersReduced]);

  useEffect(() => {
    if (!playing) return;
    const t = setInterval(() => {
      setCurrentSec((prev) => {
        const next = prev + speed;
        return next >= TOTAL_SECONDS ? 0 : next;
      });
    }, 1000);
    return () => clearInterval(t);
  }, [playing, speed]);

  const ratio = currentSec / TOTAL_SECONDS;
  const activeBar = Math.floor(ratio * NEEDLES.length);

  const handleTrackMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!trackRef.current || prefersReduced) return;
    const r = trackRef.current.getBoundingClientRect();
    const relX = Math.max(0, Math.min(r.width, e.clientX - r.left));
    const idx = Math.floor((relX / r.width) * NEEDLES.length);
    setHoverIdx(idx);
    quickWakeX.current?.(relX - 56);
  };

  return (
    <section
      id="audio"
      className="w-full bg-[#0A0A0C] text-white py-20 sm:py-28 overflow-hidden"
    >
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 grid grid-cols-1 lg:grid-cols-12 gap-12 items-end">
        {/* Left 5 cols: Giant ghost EP.14 + bare typographic chapter tracklist */}
        <div className="lg:col-span-5 space-y-6">
          <div className="flex items-baseline justify-between">
            <span className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
              <IconHeadphones size={14} />
              <span>Podcast · À voix haute</span>
            </span>
            <span className="font-display font-black text-4xl sm:text-5xl text-white/15 tabular-nums select-none">
              EP. 14
            </span>
          </div>

          <h2 className="font-display font-black text-3xl sm:text-4xl leading-[1.03] tracking-[-0.03em]">
            Logement : comment la pierre est devenue la première fracture générationnelle
          </h2>

          <p className="text-sm text-white/70">
            Avec Claire Moreau (urbaniste) et Hugo Delmas · La rédaction L’Assez
          </p>

          {/* Bare Typographic Chapter Tracklist (zero pill buttons) */}
          <div className="divide-y divide-white/15 border-t border-white/15 pt-1">
            {POD_CHAPTERS.map((ch) => {
              const active =
                currentSec >= ch.time &&
                (POD_CHAPTERS.find((n) => n.time > ch.time)?.time ?? Infinity) >
                  currentSec;
              return (
                <button
                  key={ch.code}
                  type="button"
                  onClick={() => {
                    setCurrentSec(ch.time);
                    onNotify?.(`Chapitre : ${ch.code}`);
                  }}
                  className="w-full py-3.5 text-left flex items-baseline gap-4 group cursor-pointer"
                >
                  <span
                    className={`text-xs font-semibold tabular-nums shrink-0 ${
                      active ? 'text-[#E0241A]' : 'text-white/50 group-hover:text-white'
                    }`}
                  >
                    {active ? '▸ ' : ''}
                    {ch.code}
                  </span>
                  <span
                    className={`text-sm font-medium transition-colors ${
                      active ? 'text-white' : 'text-white/65 group-hover:text-white'
                    }`}
                  >
                    {ch.label}
                  </span>
                </button>
              );
            })}
          </div>
        </div>

        {/* Right 7 cols: Full-Column Bare 64-Needle Scope + Doppler 1D Optical Wake */}
        <div className="lg:col-span-7 space-y-8">
          <div
            ref={trackRef}
            onPointerMove={handleTrackMove}
            onPointerLeave={() => {
              setHoverIdx(null);
              if (trackRef.current && quickWakeX.current) {
                quickWakeX.current(ratio * trackRef.current.clientWidth - 56);
              }
            }}
            className="relative h-28 flex items-end gap-[3px] border-b border-white/20 pb-0.5 cursor-pointer select-none"
            role="slider"
            aria-label="Progression de l'épisode"
            aria-valuemin={0}
            aria-valuemax={TOTAL_SECONDS}
            aria-valuenow={Math.round(currentSec)}
          >
            {/* Moving 1D Vermilion-Cobalt Doppler Optical Wake */}
            {!prefersReduced && (
              <div
                ref={wakeRef}
                aria-hidden="true"
                className="pointer-events-none absolute bottom-0 left-0 w-28 h-20 opacity-65"
                style={{
                  transform: `translateX(${ratio * 500 - 56}px)`,
                  background:
                    'linear-gradient(90deg, rgba(224,36,26,0) 0%, rgba(224,36,26,0.7) 40%, rgba(255,255,255,0.85) 52%, rgba(24,48,232,0.7) 68%, rgba(24,48,232,0) 100%)',
                  filter: 'url(#la-x-md)',
                }}
              />
            )}

            {NEEDLES.map((hPct, i) => {
              const isPlayed = i < activeBar;
              const isHead = i === activeBar;
              const swell =
                hoverIdx !== null && !prefersReduced
                  ? Math.exp(-Math.pow((i - hoverIdx) / 4, 2)) * 0.25
                  : 0;

              return (
                <button
                  key={i}
                  type="button"
                  onClick={() => setCurrentSec((i / NEEDLES.length) * TOTAL_SECONDS)}
                  aria-label={`Aller à ${formatSec((i / NEEDLES.length) * TOTAL_SECONDS)}`}
                  className="relative z-10 flex-1 h-full flex items-end cursor-pointer focus:outline-none"
                >
                  <span
                    className={`w-full transition-colors duration-150 ${
                      isHead
                        ? 'bg-white'
                        : isPlayed
                          ? 'bg-[#E0241A]'
                          : 'bg-white/25 hover:bg-white/60'
                    }`}
                    style={{
                      height: `${hPct}%`,
                      transformOrigin: 'bottom center',
                      transform: `scaleY(${1 + swell})`,
                    }}
                  />
                </button>
              );
            })}
          </div>

          {/* Bare Transport Row on Obsidian */}
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex items-center gap-5">
              <button
                type="button"
                onClick={() => {
                  setPlaying((p) => !p);
                  onNotify?.(!playing ? 'Lecture audio démarrée' : 'Lecture en pause');
                }}
                aria-label={playing ? 'Mettre en pause' : 'Lire l’épisode'}
                className="h-12 w-12 rounded-full bg-[#E0241A] hover:bg-white hover:text-[#0A0A0C] text-white inline-flex items-center justify-center transition-colors cursor-pointer"
              >
                {playing ? (
                  <IconPlayerPauseFilled size={20} />
                ) : (
                  <IconPlayerPlayFilled size={20} />
                )}
              </button>

              <button
                type="button"
                onClick={() => setCurrentSec((s) => Math.max(0, s - 15))}
                aria-label="Reculer de 15 secondes"
                className="text-white/75 hover:text-white transition-colors cursor-pointer"
              >
                <IconRewindBackward15 size={20} />
              </button>

              <button
                type="button"
                onClick={() => setCurrentSec((s) => Math.min(TOTAL_SECONDS, s + 15))}
                aria-label="Avancer de 15 secondes"
                className="text-white/75 hover:text-white transition-colors cursor-pointer"
              >
                <IconRewindForward15 size={20} />
              </button>

              <button
                type="button"
                onClick={() => setSpeedIdx((i) => (i + 1) % SPEEDS.length)}
                className="text-xs font-bold tabular-nums text-white/80 hover:text-[#E0241A] transition-colors cursor-pointer"
              >
                {speed}×
              </button>
            </div>

            <div className="text-sm font-semibold tabular-nums text-white/85">
              {formatSec(currentSec)}{' '}
              <span className="text-white/40">/ {formatSec(TOTAL_SECONDS)}</span>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

/* ============================================================================
   ACT 6: FULL-BLEED KLEIN COBALT -> PAPER COMPRENDRE & PRINT MARGINALIA
   - Zero boxed card! Left step rail + Center big stat & inline year scrubber + Right open marginalia
   ============================================================================ */
type GlossaryKey = 'CSG' | 'ONDAM' | 'PLFSS';

const GLOSSARY_MAP: Record<GlossaryKey, string> = {
  CSG: 'Contribution sociale généralisée : prélèvement sur l’ensemble des revenus qui finance directement une large part de la protection sociale.',
  ONDAM:
    'Objectif national de dépenses d’assurance maladie : plafond annuel voté par le Parlement pour l’hôpital public, la médecine de ville et les soins.',
  PLFSS:
    'Projet de loi de financement de la Sécurité sociale : texte budgétaire examiné chaque automne en parallèle du budget de l’État.',
};

const COMP_STEPS = [
  {
    code: '01',
    tab: '01 · D’où vient l’argent',
    baseBillions: 510,
    perYearDelta: 16.5,
    suffix: 'Md€',
    label: 'Budget global de la Sécurité sociale',
    text: 'Contrairement au budget général de l’État financé par l’impôt, la Sécurité sociale repose d’abord sur les cotisations sociales prélevées sur les salaires et sur la CSG.',
    term: 'CSG' as GlossaryKey,
  },
  {
    code: '02',
    tab: '02 · Où va chaque euro',
    baseBillions: 41,
    perYearDelta: 0.4,
    suffix: '%',
    label: 'Part des pensions · 38 % consacrés à la santé',
    text: 'Près de la moitié des dépenses couvre les pensions de retraite, suivie par l’assurance maladie encadrée chaque année par l’ONDAM, puis les allocations familiales.',
    term: 'ONDAM' as GlossaryKey,
  },
  {
    code: '03',
    tab: '03 · Ce qui se vote',
    baseBillions: 19,
    perYearDelta: 1,
    suffix: 'octobre',
    label: 'Rendez-vous annuel d’examen au Parlement',
    text: 'Chaque automne, députés et sénateurs débattent du PLFSS pour fixer les objectifs de recettes, le tarif des consultations et les mesures de prévention.',
    term: 'PLFSS' as GlossaryKey,
  },
];

export function OpenComprendreBand() {
  const prefersReduced = useReducedMotion();
  const [stepIdx, setStepIdx] = useState(0);
  const [year, setYear] = useState(2026);
  const [activeTerm, setActiveTerm] = useState<GlossaryKey>('CSG');

  const step = COMP_STEPS[stepIdx];
  const yearsOffset = year - 2018;
  const computedValue =
    step.suffix === 'Md€'
      ? `${Math.round(step.baseBillions + yearsOffset * step.perYearDelta)} Md€`
      : step.suffix === '%'
        ? `${Math.round(step.baseBillions + yearsOffset * step.perYearDelta)} %`
        : `${Math.min(28, 12 + yearsOffset)} octobre`;

  const parts = step.text.split(step.term);

  return (
    <section id="comprendre" className="w-full">
      {/* Full-Bleed Klein Cobalt #1830E8 Intro Band */}
      <div className="w-full bg-[#1830E8] text-white py-14 sm:py-16">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 flex flex-col md:flex-row md:items-end justify-between gap-6">
          <div className="space-y-2 max-w-2xl">
            <div className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-white/90">
              <span className="w-1.5 h-3.5 bg-white -skew-x-[18deg]" />
              <span>Comprendre · Les idées claires</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl leading-[0.98] tracking-[-0.035em]">
              Le budget de la Sécurité sociale en 3 minutes.
            </h2>
          </div>

          <div className="text-xs font-semibold text-white/80">
            3 min · Économie &amp; Société · Accès libre
          </div>
        </div>
      </div>

      {/* Full-Bleed Warm Paper Body with 3 Open Columns (Zero Boxed Card) */}
      <div className="w-full bg-[#F2EFE8] text-[#0A0A0C] py-14 sm:py-20">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-start">
          {/* Left 3 cols: Open Typographic Step Rail */}
          <div className="lg:col-span-3 flex lg:flex-col divide-x lg:divide-x-0 lg:divide-y divide-black/15 border-b lg:border-b-0 border-black/15">
            {COMP_STEPS.map((s, idx) => {
              const active = idx === stepIdx;
              return (
                <button
                  key={s.code}
                  type="button"
                  onClick={() => {
                    setStepIdx(idx);
                    setActiveTerm(s.term);
                  }}
                  className={`flex-1 lg:w-full text-left py-3.5 px-3 lg:px-0 lg:pl-4 text-xs sm:text-sm font-semibold transition-colors cursor-pointer ${
                    active
                      ? 'border-b-[3px] lg:border-b-0 lg:border-l-[3px] border-[#1830E8] text-[#0A0A0C]'
                      : 'text-[#52525A] hover:text-[#0A0A0C]'
                  }`}
                >
                  {s.tab}
                </button>
              );
            })}
          </div>

          {/* Center 6 cols: Monumental Unboxed Stat + Inline Scrubber + Prose */}
          <div className="lg:col-span-6 space-y-6">
            <AnimatePresence mode="wait">
              <motion.div
                key={step.code}
                initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
                transition={{ duration: 0.18 }}
                className="space-y-5"
              >
                <div className="space-y-1">
                  <div className="font-display font-black text-5xl sm:text-7xl leading-none tracking-[-0.045em] text-[#1830E8] tabular-nums">
                    {computedValue}
                  </div>
                  <div className="text-sm font-medium text-[#52525A]">
                    {step.label} ({year})
                  </div>
                </div>

                {/* Inline Explorable Year Scrubber (The Pudding style, zero chart card) */}
                <label className="flex items-center gap-4 border-y border-black/15 py-3 text-xs font-semibold text-[#0A0A0C]">
                  <span>Année {year}</span>
                  <input
                    type="range"
                    min={2018}
                    max={2026}
                    value={year}
                    onChange={(e) => setYear(Number(e.target.value))}
                    className="flex-1 accent-[#1830E8] cursor-pointer"
                  />
                  <span className="tabular-nums text-[#52525A]">2018 → 2026</span>
                </label>

                <p className="text-lg sm:text-[1.15rem] leading-[1.68] text-[#0A0A0C]">
                  {parts[0]}
                  <button
                    type="button"
                    onClick={() => setActiveTerm(step.term)}
                    className="inline font-bold text-[#1830E8] underline decoration-dotted decoration-2 underline-offset-4 hover:text-[#E0241A] cursor-pointer"
                  >
                    {step.term}
                  </button>
                  {parts[1]}
                </p>
              </motion.div>
            </AnimatePresence>
          </div>

          {/* Right 3 cols: Open Print Marginalia Rail (zero modal/card) */}
          <aside className="lg:col-span-3 lg:border-l lg:border-black/15 lg:pl-6 space-y-2.5">
            <div className="flex items-center justify-between text-xs font-bold uppercase tracking-[0.06em] text-[#1830E8]">
              <span>Note de marge · {activeTerm}</span>
            </div>
            <p className="text-sm text-[#404046] leading-relaxed">
              {GLOSSARY_MAP[activeTerm]}
            </p>
            <div className="text-xs text-[#52525A] pt-1">
              Cliquez sur le mot souligné dans le texte pour basculer la note.
            </div>
          </aside>
        </div>
      </div>
    </section>
  );
}
