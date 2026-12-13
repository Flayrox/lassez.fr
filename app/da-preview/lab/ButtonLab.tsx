'use client';

import React, { useId, useState } from 'react';
import { IconArrowRight } from '@tabler/icons-react';

/* ============================================================================
   1. SHUTTER BLUR BUTTON ("Obturateur / Flou Directionnel Latéral 1D")
   - At rest: sharp top/bottom edges, horizontal 1D directional blur tail left & right
   - On hover: optical focus lock — edges snap razor sharp while a vermilion streak fires sideways
   - On click: 140ms horizontal shutter blur flash on the label
   ============================================================================ */
export function ShutterBlurButton({
  label = "Lire l'enquête",
  dark = false,
  blurFilterId,
  snapFilterId,
  onClick,
}: {
  label?: string;
  dark?: boolean;
  blurFilterId: string;
  snapFilterId: string;
  onClick?: () => void;
}) {
  const [hovered, setHovered] = useState(false);
  const [snapping, setSnapping] = useState(false);

  const handleClick = () => {
    setSnapping(true);
    setTimeout(() => setSnapping(false), 150);
    onClick?.();
  };

  return (
    <button
      type="button"
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => setHovered(false)}
      onClick={handleClick}
      className="relative inline-flex items-center justify-center cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#DC2620]"
    >
      {/* Pure 1D horizontal directional blur wing layer (Y = 0!) */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-y-0 -inset-x-3 rounded-[6px] transform-gpu transition-[opacity,transform] duration-300 ease-out"
        style={{
          background: hovered
            ? 'linear-gradient(90deg, rgba(220,38,32,0.75) 0%, rgba(220,38,32,0) 22%, rgba(220,38,32,0) 78%, rgba(220,38,32,0.75) 100%)'
            : dark
              ? 'rgba(250, 250, 248, 0.42)'
              : 'rgba(11, 11, 13, 0.36)',
          filter: `url(#${blurFilterId})`,
          opacity: hovered ? 0.95 : 0.72,
          transform: hovered ? 'scaleX(1.16) translateZ(0)' : 'scaleX(1) translateZ(0)',
        }}
      />

      {/* Crisp razor-sharp core surface */}
      <span
        className={`relative z-10 inline-flex items-center gap-2.5 h-11 px-6 rounded-[6px] text-sm font-semibold border transition-[background-color,color,transform] duration-200 ${
          dark
            ? 'bg-[#FAFAF8] text-[#0B0B0D] border-white/20 hover:bg-white'
            : 'bg-[#0B0B0D] text-[#FAFAF8] border-[#0B0B0D] hover:bg-[#18181B]'
        } ${snapping ? 'scale-[0.97]' : ''}`}
      >
        <span
          className="transform-gpu transition-[filter] duration-100"
          style={{ filter: snapping ? `url(#${snapFilterId})` : 'none' }}
        >
          {label}
        </span>
        <IconArrowRight
          size={16}
          stroke={2.2}
          className={`transition-transform duration-200 ${hovered ? 'translate-x-1 text-[#DC2620]' : ''}`}
        />
      </span>
    </button>
  );
}

/* ============================================================================
   2. ANAMORPHIC FLARE BUTTON ("Flare Anamorphique Horizontal")
   - Tracks pointer X to slide a 1D horizontal flare band that bleeds left/right
   ============================================================================ */
export function AnamorphicButton({
  label = 'Soutenir le média',
  dark = false,
  anamorphicFilterId,
  onClick,
}: {
  label?: string;
  dark?: boolean;
  anamorphicFilterId: string;
  onClick?: () => void;
}) {
  const [hovered, setHovered] = useState(false);
  const [pctX, setPctX] = useState(50);

  const onMove = (e: React.PointerEvent<HTMLButtonElement>) => {
    const r = e.currentTarget.getBoundingClientRect();
    setPctX(Math.max(0, Math.min(100, ((e.clientX - r.left) / r.width) * 100)));
  };

  return (
    <button
      type="button"
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => setHovered(false)}
      onPointerMove={onMove}
      onClick={onClick}
      className="relative inline-flex items-center justify-center cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#DC2620]"
    >
      {/* External horizontal anamorphic beam bleeding beyond left & right edges */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 -translate-y-1/2 -inset-x-7 h-5 rounded-full transform-gpu transition-opacity duration-200"
        style={{
          background: `radial-gradient(closest-side, #DC2620 0%, rgba(220,38,32,0) 100%)`,
          backgroundPosition: `${pctX}% 50%`,
          filter: `url(#${anamorphicFilterId})`,
          opacity: hovered ? 0.9 : 0,
        }}
      />

      {/* Matte button body with internal sliding 1D light slit */}
      <span
        className={`relative z-10 inline-flex items-center gap-2.5 h-11 px-6 rounded-[6px] overflow-hidden text-sm font-semibold border transition-[transform,border-color] duration-150 active:scale-[0.98] ${
          dark
            ? 'bg-[#18181D] text-white border-white/20'
            : 'bg-[#DC2620] text-white border-[#B91C1C]'
        }`}
      >
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-y-0 w-16 -translate-x-1/2 transform-gpu transition-opacity duration-200"
          style={{
            left: `${pctX}%`,
            background: 'linear-gradient(90deg, transparent, rgba(255,255,255,0.55), transparent)',
            filter: `url(#${anamorphicFilterId})`,
            opacity: hovered ? 1 : 0,
          }}
        />
        <span className="relative z-10">{label}</span>
        <span
          aria-hidden="true"
          className="relative z-10 w-1.5 h-3.5 bg-white -skew-x-[22deg]"
        />
      </span>
    </button>
  );
}

/* ============================================================================
   3. BLADE SWEEP BUTTON ("Lame Directionnelle à 22°")
   - On hover, a 22-deg blade sweeps left-to-right leaving a horizontal blur wake
   ============================================================================ */
export function BladeSweepButton({
  label = 'Accéder aux archives',
  dark = false,
  blurFilterId,
  onClick,
}: {
  label?: string;
  dark?: boolean;
  blurFilterId: string;
  onClick?: () => void;
}) {
  const [hovered, setHovered] = useState(false);

  return (
    <button
      type="button"
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => setHovered(false)}
      onClick={onClick}
      className="relative inline-flex items-center justify-center cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#DC2620]"
    >
      {/* Trailing directional blur ghost at left/right edge */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-y-0 -inset-x-4 transform-gpu transition-[opacity,transform] duration-300 ease-out"
        style={{
          background: '#DC2620',
          filter: `url(#${blurFilterId})`,
          opacity: hovered ? 0.55 : 0,
          transform: hovered ? 'translateX(6px) translateZ(0)' : 'translateX(-8px) translateZ(0)',
        }}
      />

      <span
        className={`relative z-10 inline-flex items-center gap-2.5 h-11 px-6 rounded-[6px] overflow-hidden text-sm font-semibold border transition-colors duration-200 active:scale-[0.98] ${
          dark
            ? 'bg-transparent text-white border-white/25'
            : 'bg-white text-[#0B0B0D] border-[#0B0B0D]/20'
        }`}
      >
        {/* 22-deg slanted wipe fill */}
        <span
          aria-hidden="true"
          className="pointer-events-none absolute -inset-y-2 -left-6 -right-6 bg-[#DC2620] transform-gpu transition-transform duration-300 ease-out"
          style={{
            transform: hovered ? 'skewX(-22deg) translateX(0%)' : 'skewX(-22deg) translateX(-112%)',
          }}
        />
        <span
          className={`relative z-10 transition-colors duration-200 ${
            hovered ? 'text-white' : ''
          }`}
        >
          {label}
        </span>
      </span>
    </button>
  );
}

/* ============================================================================
   4. RISO REGISTER BUTTON ("Calage d'Imprimerie Riso / Rotative")
   - At rest: ink layers aligned cleanly
   - On hover: horizontal +/-4px offset with rotary directional blur
   - On active press: snaps back to tight 0px register lock
   ============================================================================ */
export function RisoRegisterButton({
  label = 'Transmettre une preuve',
  dark = false,
  risoFilterId,
  onClick,
}: {
  label?: string;
  dark?: boolean;
  risoFilterId: string;
  onClick?: () => void;
}) {
  const [hovered, setHovered] = useState(false);
  const [pressed, setPressed] = useState(false);

  const offset = hovered && !pressed ? 5 : 0;

  return (
    <button
      type="button"
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => {
        setHovered(false);
        setPressed(false);
      }}
      onPointerDown={() => setPressed(true)}
      onPointerUp={() => setPressed(false)}
      onClick={onClick}
      className="relative inline-flex items-center justify-center cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#DC2620]"
    >
      {/* Vermilion print plate offset left with 1D horizontal blur */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 rounded-[6px] border-2 border-[#DC2620] transform-gpu transition-[transform,opacity] duration-200 ease-out"
        style={{
          transform: `translateX(${-offset}px) translateZ(0)`,
          filter: offset ? `url(#${risoFilterId})` : 'none',
          opacity: offset ? 0.85 : 0,
        }}
      />

      {/* Ultramarine print plate offset right with 1D horizontal blur */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 rounded-[6px] border-2 border-[#2238F2] transform-gpu transition-[transform,opacity] duration-200 ease-out"
        style={{
          transform: `translateX(${offset}px) translateZ(0)`,
          filter: offset ? `url(#${risoFilterId})` : 'none',
          opacity: offset ? 0.8 : 0,
        }}
      />

      <span
        className={`relative z-10 inline-flex items-center gap-2 h-11 px-6 rounded-[6px] text-sm font-semibold border transition-[transform,background-color] duration-150 ${
          dark
            ? 'bg-[#0B0B0D] text-[#FAFAF8] border-white/30'
            : 'bg-[#FAFAF8] text-[#0B0B0D] border-[#0B0B0D]'
        } ${pressed ? 'scale-[0.97]' : ''}`}
      >
        <span>{label}</span>
      </span>
    </button>
  );
}

/* ============================================================================
   BUTTON LAB SECTION (With live Blur X intensity slider + light/dark trays)
   ============================================================================ */
export default function ButtonLab({ onNotify }: { onNotify: (msg: string) => void }) {
  const uid = useId().replace(/:/g, '');
  const edgeId = `la-dir-edge-${uid}`;
  const anamorphicId = `la-dir-ana-${uid}`;
  const snapId = `la-dir-snap-${uid}`;
  const risoId = `la-dir-riso-${uid}`;

  const [blurX, setBlurX] = useState(20);

  const cards = [
    {
      title: '01 · Obturateur (Flou latéral au repos → Mise au point)',
      desc: 'Les bords haut/bas restent tranchants (Y = 0), tandis que le flou file à gauche et à droite (X = ' + blurX + '). Au survol, l’objectif verrouille net ; au clic, flash directionnel rapide.',
      render: (dark: boolean) => (
        <ShutterBlurButton
          dark={dark}
          blurFilterId={edgeId}
          snapFilterId={snapId}
          onClick={() => onNotify('Obturateur déclenché')}
        />
      ),
    },
    {
      title: '02 · Flare Anamorphique (Traînée horizontale au curseur)',
      desc: 'Une fente lumineuse suit l’axe X du curseur et projette un vrai flou directionnel horizontal hors des bords gauche et droite (zéro halo rond type IA).',
      render: (dark: boolean) => (
        <AnamorphicButton
          dark={dark}
          anamorphicFilterId={anamorphicId}
          onClick={() => onNotify('Flare anamorphique activé')}
        />
      ),
    },
    {
      title: '03 · Lame 22° (Balayage oblique + sillage directionnel)',
      desc: 'La coupe à 22° du logo Le Massicot balaie le bouton au survol en laissant un sillage horizontal flouté derrière elle.',
      render: (dark: boolean) => (
        <BladeSweepButton
          dark={dark}
          blurFilterId={edgeId}
          onClick={() => onNotify('Lame 22° activée')}
        />
      ),
    },
    {
      title: '04 · Calage Riso / Presse (Plaques décalées en vitesse)',
      desc: 'Les plaques vermillon et outremer dérapent horizontalement avec un micro-flou de rotative au survol, puis claquent à 0 px quand on clique.',
      render: (dark: boolean) => (
        <RisoRegisterButton
          dark={dark}
          risoFilterId={risoId}
          onClick={() => onNotify('Calage d’imprimerie verrouillé')}
        />
      ),
    },
  ];

  return (
    <section className="space-y-6">
      {/* Global 1D Horizontal SVG Directional Blur Filters (generous x/width so blur never clips) */}
      <svg className="absolute w-0 h-0 pointer-events-none" aria-hidden="true">
        <defs>
          <filter id={edgeId} x="-85%" y="-25%" width="270%" height="150%">
            <feGaussianBlur in="SourceGraphic" stdDeviation={`${blurX} 0`} />
          </filter>
          <filter id={anamorphicId} x="-85%" y="-25%" width="270%" height="150%">
            <feGaussianBlur in="SourceGraphic" stdDeviation={`${Math.round(blurX * 1.4)} 0`} />
          </filter>
          <filter id={snapId} x="-50%" y="-20%" width="200%" height="140%">
            <feGaussianBlur in="SourceGraphic" stdDeviation="9 0" />
          </filter>
          <filter id={risoId} x="-40%" y="-20%" width="180%" height="140%">
            <feGaussianBlur in="SourceGraphic" stdDeviation="4.5 0" />
          </filter>
        </defs>
      </svg>

      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-[#0B0B0D] pb-4">
        <div>
          <h2 className="font-display font-black text-3xl sm:text-4xl tracking-[-0.03em]">
            02. Boutons à flou directionnel pur (X uniquement, Y = 0)
          </h2>
          <p className="text-base text-[#52525B] mt-1">
            Survolez et cliquez chaque bouton sur fond clair et fond noir pour ressentir la physique du flou latéral.
          </p>
        </div>

        {/* Live X-blur control */}
        <label className="inline-flex items-center gap-3 rounded-[8px] border border-[#0B0B0D]/15 bg-white px-4 py-2 text-sm font-medium">
          <span>Flou X</span>
          <input
            type="range"
            min={6}
            max={34}
            value={blurX}
            onChange={(e) => setBlurX(Number(e.target.value))}
            className="accent-[#DC2620] cursor-pointer"
          />
          <span className="tabular-nums font-semibold text-[#DC2620] w-11 text-right">
            {blurX} px
          </span>
        </label>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {cards.map((card) => (
          <div
            key={card.title}
            className="rounded-[10px] border border-[#0B0B0D]/15 bg-white overflow-hidden flex flex-col justify-between"
          >
            <div className="p-6 space-y-2 border-b border-[#0B0B0D]/10">
              <h3 className="font-display font-extrabold text-xl tracking-[-0.02em]">
                {card.title}
              </h3>
              <p className="text-sm text-[#52525B] leading-relaxed">{card.desc}</p>
            </div>

            {/* Light & Dark interactive testing trays */}
            <div className="grid grid-cols-1 sm:grid-cols-2">
              <div className="bg-[#FAFAF8] p-10 flex flex-col items-center justify-center gap-3 border-b sm:border-b-0 sm:border-r border-[#0B0B0D]/10">
                {card.render(false)}
                <span className="text-xs text-[#52525B]">Sur papier clair</span>
              </div>
              <div className="bg-[#0B0B0D] p-10 flex flex-col items-center justify-center gap-3">
                {card.render(true)}
                <span className="text-xs text-white/60">Sur fond noir</span>
              </div>
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
