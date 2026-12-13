'use client';

import React, { createContext, useContext, useId, useState } from 'react';
import { IconArrowRight, IconSparkles } from '@tabler/icons-react';

type OpticalFilterIds = {
  blurId: string;
  anamorphicId: string;
  snapId: string;
  wakeId: string;
  blurX: number;
};

const OpticalFilterContext = createContext<OpticalFilterIds | null>(null);

function OpticalFilterDefs({
  ids,
}: {
  ids: Omit<OpticalFilterIds, 'blurX'> & { blurX: number };
}) {
  const { blurId, anamorphicId, snapId, wakeId, blurX } = ids;
  return (
    <svg
      className="pointer-events-none fixed h-0 w-0 overflow-hidden"
      aria-hidden="true"
    >
      <defs>
        <filter id={blurId} x="-100%" y="-30%" width="300%" height="160%">
          <feGaussianBlur in="SourceGraphic" stdDeviation={`${blurX} 0`} />
        </filter>
        <filter id={anamorphicId} x="-100%" y="-30%" width="300%" height="160%">
          <feGaussianBlur
            in="SourceGraphic"
            stdDeviation={`${Math.round(blurX * 1.25)} 0`}
          />
        </filter>
        <filter id={snapId} x="-60%" y="-25%" width="220%" height="150%">
          <feGaussianBlur in="SourceGraphic" stdDeviation="9 0" />
        </filter>
        <filter id={wakeId} x="-100%" y="-30%" width="300%" height="160%">
          <feGaussianBlur
            in="SourceGraphic"
            stdDeviation={`${Math.max(10, Math.round(blurX * 0.75))} 0`}
          />
        </filter>
      </defs>
    </svg>
  );
}

export function OpticalFilterProvider({
  blurX = 22,
  children,
}: {
  blurX?: number;
  children: React.ReactNode;
}) {
  const uid = useId().replace(/:/g, '');
  const value: OpticalFilterIds = {
    blurId: `la-opt-blur-${uid}`,
    anamorphicId: `la-opt-ana-${uid}`,
    snapId: `la-opt-snap-${uid}`,
    wakeId: `la-opt-wake-${uid}`,
    blurX,
  };

  return (
    <OpticalFilterContext.Provider value={value}>
      <OpticalFilterDefs ids={value} />
      {children}
    </OpticalFilterContext.Provider>
  );
}

function useOpticalFilters(blurIntensity?: number): OpticalFilterIds {
  const ctx = useContext(OpticalFilterContext);
  const localUid = useId().replace(/:/g, '');
  if (ctx && blurIntensity === undefined) {
    return ctx;
  }
  const effectiveBlur = blurIntensity ?? ctx?.blurX ?? 22;
  return {
    blurId: ctx?.blurId ?? `la-local-blur-${localUid}`,
    anamorphicId: ctx?.anamorphicId ?? `la-local-ana-${localUid}`,
    snapId: ctx?.snapId ?? `la-local-snap-${localUid}`,
    wakeId: ctx?.wakeId ?? `la-local-wake-${localUid}`,
    blurX: effectiveBlur,
  };
}

const HORIZONTAL_DISSOLVE_MASK =
  'linear-gradient(90deg, transparent 0%, rgba(0,0,0,0.45) 14%, #000 28%, #000 72%, rgba(0,0,0,0.45) 86%, transparent 100%)';

/* ============================================================================
   1. OPTICAL DISSOLVE BUTTON ("Dissolution horizontale")
   - Deep obsidian #0A0A0C (light) / Pure white #FFFFFF (dark)
   - Vermilion (#E0241A) left + Cobalt (#1830E8) right 1D dispersion prism
   ============================================================================ */
export function OpticalDissolveButton({
  label = "Lire l'article",
  type = 'button',
  dark = false,
  blurIntensity,
  onClick,
  className = '',
}: {
  label?: string;
  type?: 'button' | 'submit';
  dark?: boolean;
  blurIntensity?: number;
  onClick?: () => void;
  className?: string;
}) {
  const ctx = useContext(OpticalFilterContext);
  const filters = useOpticalFilters(blurIntensity);
  const [hovered, setHovered] = useState(false);
  const [snapping, setSnapping] = useState(false);
  const [pctX, setPctX] = useState(50);

  const handleMove = (e: React.PointerEvent<HTMLButtonElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    setPctX(Math.max(0, Math.min(100, ((e.clientX - rect.left) / rect.width) * 100)));
  };

  const handleClick = () => {
    setSnapping(true);
    setTimeout(() => setSnapping(false), 140);
    onClick?.();
  };

  const prismShift = hovered ? ((pctX - 50) / 50) * 10 : 0;

  return (
    <button
      type={type}
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => {
        setHovered(false);
        setPctX(50);
      }}
      onPointerMove={handleMove}
      onClick={handleClick}
      className={`group relative inline-flex items-center justify-center px-10 h-12 cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#E0241A] ${className}`}
    >
      {!ctx && <OpticalFilterDefs ids={filters} />}

      {/* Base 1D horizontal blur smear at rest */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-y-1 inset-x-3 transform-gpu transition-[opacity,transform] duration-300 ease-out"
        style={{
          background: dark
            ? 'linear-gradient(90deg, rgba(255,255,255,0.2), rgba(255,255,255,0.42) 50%, rgba(255,255,255,0.2))'
            : 'linear-gradient(90deg, rgba(10,10,12,0.26), rgba(10,10,12,0.48) 50%, rgba(10,10,12,0.26))',
          filter: `url(#${filters.blurId})`,
          opacity: hovered ? 0.96 : 0.78,
          transform: hovered ? 'scaleX(1.12) translateZ(0)' : 'scaleX(1) translateZ(0)',
        }}
      />

      {/* Vermilion left chromatic 1D prism */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-y-1.5 left-1 w-20 transform-gpu transition-[opacity,transform] duration-200 ease-out"
        style={{
          background: 'linear-gradient(90deg, rgba(224,36,26,0.9), rgba(224,36,26,0))',
          filter: `url(#${filters.blurId})`,
          opacity: hovered ? 0.96 : 0.36,
          transform: `translateX(${hovered ? -10 + prismShift * 0.6 : -2}px) translateZ(0)`,
        }}
      />

      {/* Cobalt right chromatic 1D prism */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-y-1.5 right-1 w-20 transform-gpu transition-[opacity,transform] duration-200 ease-out"
        style={{
          background: 'linear-gradient(270deg, rgba(24,48,232,0.88), rgba(24,48,232,0))',
          filter: `url(#${filters.blurId})`,
          opacity: hovered ? 0.92 : 0.3,
          transform: `translateX(${hovered ? 10 + prismShift * 0.6 : 2}px) translateZ(0)`,
        }}
      />

      {/* Dissolved core fill */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 transition-transform duration-200"
        style={{
          background: dark ? '#FFFFFF' : '#0A0A0C',
          maskImage: HORIZONTAL_DISSOLVE_MASK,
          WebkitMaskImage: HORIZONTAL_DISSOLVE_MASK,
          transform: snapping ? 'scaleX(0.96)' : 'scaleX(1)',
        }}
      />

      {/* Crisp 1px top/bottom fading rails */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 top-0 h-[1px] transition-colors duration-200"
        style={{
          background: hovered ? '#E0241A' : dark ? 'rgba(255,255,255,0.85)' : '#0A0A0C',
          maskImage: HORIZONTAL_DISSOLVE_MASK,
          WebkitMaskImage: HORIZONTAL_DISSOLVE_MASK,
        }}
      />
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 bottom-0 h-[1px] transition-colors duration-200"
        style={{
          background: hovered ? '#E0241A' : dark ? 'rgba(255,255,255,0.85)' : '#0A0A0C',
          maskImage: HORIZONTAL_DISSOLVE_MASK,
          WebkitMaskImage: HORIZONTAL_DISSOLVE_MASK,
        }}
      />

      {/* Horizontal pointer slit flare */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 -translate-y-1/2 h-[2px] w-32 -translate-x-1/2 transform-gpu transition-opacity duration-200"
        style={{
          left: `${pctX}%`,
          background:
            'linear-gradient(90deg, transparent 0%, rgba(224,36,26,0.96) 50%, transparent 100%)',
          filter: `url(#${filters.snapId})`,
          opacity: hovered ? 0.95 : 0,
        }}
      />

      {/* Crisp label core */}
      <span
        className={`relative z-10 inline-flex items-center gap-2.5 text-sm font-semibold tracking-[-0.01em] transition-transform duration-150 ${
          dark ? 'text-[#0A0A0C]' : 'text-white'
        } ${snapping ? 'scale-[0.97]' : ''}`}
      >
        <span
          className="transform-gpu transition-[filter] duration-100"
          style={{ filter: snapping ? `url(#${filters.snapId})` : 'none' }}
        >
          {label}
        </span>
        <IconArrowRight
          size={16}
          stroke={2.2}
          className={`transition-transform duration-200 ${
            hovered ? 'translate-x-1.5 text-[#E0241A]' : ''
          }`}
        />
      </span>
    </button>
  );
}

/* ============================================================================
   2. FLUTED GLASS BUTTON ("Verre cannelé 1D")
   - Taut rounded-[10px] machined optical glass with high-contrast 18-channel ribs
   ============================================================================ */
export function FlutedGlassButton({
  label = "Soutenir L'Assez",
  dark = false,
  blurIntensity,
  onClick,
  className = '',
}: {
  label?: string;
  dark?: boolean;
  blurIntensity?: number;
  onClick?: () => void;
  className?: string;
}) {
  const ctx = useContext(OpticalFilterContext);
  const filters = useOpticalFilters(blurIntensity);
  const [hovered, setHovered] = useState(false);
  const [pctX, setPctX] = useState(50);

  const handleMove = (e: React.PointerEvent<HTMLButtonElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    setPctX(Math.max(0, Math.min(100, ((e.clientX - rect.left) / rect.width) * 100)));
  };

  return (
    <button
      type="button"
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => {
        setHovered(false);
        setPctX(50);
      }}
      onPointerMove={handleMove}
      onClick={onClick}
      className={`relative inline-flex items-center justify-center h-12 cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#E0241A] ${className}`}
    >
      {!ctx && <OpticalFilterDefs ids={filters} />}

      {/* Vibrant 1D anamorphic horizontal light beam */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 -translate-y-1/2 -inset-x-10 h-3.5 transform-gpu transition-[opacity,transform] duration-200"
        style={{
          background:
            'linear-gradient(90deg, rgba(224,36,26,0) 0%, rgba(224,36,26,0.92) 32%, rgba(255,255,255,0.96) 50%, rgba(224,36,26,0.92) 68%, rgba(224,36,26,0) 100%)',
          filter: `url(#${filters.anamorphicId})`,
          opacity: hovered ? 0.96 : 0.52,
          transform: `translateX(${((pctX - 50) / 50) * 14}px) translateY(-50%) translateZ(0)`,
        }}
      />

      {/* Taut rounded-[10px] glass shell */}
      <span
        className={`relative z-10 inline-flex items-center gap-2.5 h-12 px-7 overflow-hidden rounded-[10px] text-sm font-semibold transition-transform duration-150 active:scale-[0.98] backdrop-blur-md border ${
          dark
            ? 'bg-white/[0.08] text-white border-white/25'
            : 'bg-white/85 text-[#0A0A0C] border-black/20'
        }`}
        style={{
          boxShadow: dark
            ? 'inset 0 1px 0 rgba(255,255,255,0.28), inset 0 -1px 0 rgba(0,0,0,0.45)'
            : 'inset 0 1px 0 rgba(255,255,255,0.95), 0 8px 20px -10px rgba(0,0,0,0.14)',
        }}
      >
        <span
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 -translate-y-1/2 h-6 w-28 -translate-x-1/2 transform-gpu transition-opacity duration-200"
          style={{
            left: `${pctX}%`,
            background:
              'linear-gradient(90deg, transparent 0%, rgba(224,36,26,0.72) 38%, rgba(255,244,230,0.92) 50%, rgba(224,36,26,0.72) 62%, transparent 100%)',
            filter: `url(#${filters.wakeId})`,
            opacity: hovered ? 0.95 : 0.58,
          }}
        />

        {/* High-contrast 18-channel vertical reeding */}
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 atelier-fluted-ribs opacity-75"
        />
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 grid grid-cols-[repeat(18,minmax(0,1fr))] opacity-35"
        >
          {Array.from({ length: 18 }).map((_, idx) => (
            <span
              key={idx}
              className="border-r border-white/25 last:border-r-0"
            />
          ))}
        </span>

        {/* Crisp typography + signature diagonal vermilion slash */}
        <span className="relative z-10 inline-flex items-center gap-2 tracking-[-0.01em]">
          <span className="inline-block w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
          <span>{label}</span>
        </span>
      </span>
    </button>
  );
}

/* ============================================================================
   3. SPLIT SHUTTER BUTTON ("Lame fendue")
   - Taut rounded-[8px] obsidian/white plates shearing +6px/-6px across bold crimson slit
   ============================================================================ */
export function SplitShutterButton({
  label = 'Écouter le podcast',
  dark = false,
  blurIntensity,
  onClick,
  className = '',
}: {
  label?: string;
  dark?: boolean;
  blurIntensity?: number;
  onClick?: () => void;
  className?: string;
}) {
  const ctx = useContext(OpticalFilterContext);
  const filters = useOpticalFilters(blurIntensity);
  const [hovered, setHovered] = useState(false);
  const [pressed, setPressed] = useState(false);

  const shear = pressed ? 0 : hovered ? 6 : 1.5;

  const plateStyle = dark
    ? 'bg-white text-[#0A0A0C] border border-white/25'
    : 'bg-[#0A0A0C] text-white border border-black';

  const content = (
    <span className="inline-flex items-center gap-2.5 px-6 h-12 text-sm font-semibold tracking-[-0.01em] whitespace-nowrap">
      <span>{label}</span>
      <IconArrowRight size={16} stroke={2.2} />
    </span>
  );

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
      className={`relative inline-flex items-center justify-center h-12 cursor-pointer select-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#E0241A] ${className}`}
    >
      {!ctx && <OpticalFilterDefs ids={filters} />}

      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-0.5 right-0 h-5 w-24 transform-gpu transition-[opacity,transform] duration-200"
        style={{
          background: 'linear-gradient(90deg, rgba(224,36,26,0), rgba(224,36,26,0.88))',
          filter: `url(#${filters.wakeId})`,
          opacity: hovered && !pressed ? 0.94 : 0.28,
          transform: `translateX(${hovered && !pressed ? 14 : 4}px) translateZ(0)`,
        }}
      />
      <span
        aria-hidden="true"
        className="pointer-events-none absolute bottom-0.5 left-0 h-5 w-24 transform-gpu transition-[opacity,transform] duration-200"
        style={{
          background: dark
            ? 'linear-gradient(270deg, rgba(255,255,255,0), rgba(255,255,255,0.7))'
            : 'linear-gradient(270deg, rgba(10,10,12,0), rgba(10,10,12,0.6))',
          filter: `url(#${filters.wakeId})`,
          opacity: hovered && !pressed ? 0.88 : 0.25,
          transform: `translateX(${hovered && !pressed ? -14 : -4}px) translateZ(0)`,
        }}
      />

      {/* Glowing crimson core slit */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-1 top-1/2 -translate-y-1/2 h-[2px] bg-[#E0241A] transition-opacity duration-150"
        style={{
          opacity: pressed ? 0.2 : hovered ? 1 : 0.85,
          boxShadow: hovered ? '0 0 12px rgba(224,36,26,0.85)' : 'none',
        }}
      />

      <span aria-hidden="true" className="opacity-0 pointer-events-none">
        {content}
      </span>

      <span
        className={`absolute inset-0 inline-flex items-center justify-center rounded-[8px] transform-gpu transition-transform duration-200 ease-out ${plateStyle}`}
        style={{
          clipPath: 'inset(0 0 51% 0)',
          transform: `translateX(${shear}px) translateZ(0)`,
        }}
      >
        {content}
      </span>

      <span
        className={`absolute inset-0 inline-flex items-center justify-center rounded-[8px] transform-gpu transition-transform duration-200 ease-out ${plateStyle}`}
        style={{
          clipPath: 'inset(51% 0 0 0)',
          transform: `translateX(${-shear}px) translateZ(0)`,
        }}
      >
        {content}
      </span>
    </button>
  );
}

/* ============================================================================
   CURATED STAGE — Crisp Ivory #F8F7F3 & Deep Obsidian #0A0A0C Chambers
   ============================================================================ */
export function DirectionalButtonsStage({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const [blurX, setBlurX] = useState(22);

  const specs = [
    {
      num: '01',
      name: 'Dissolution horizontale',
      note: 'Zéro bordure latérale : le fond et les filets 1 px se dissolvent latéralement sur X tandis qu’un prisme optique vermillon/cobalt file de part et d’autre.',
      render: (dark: boolean) => (
        <OpticalDissolveButton
          dark={dark}
          onClick={() => onNotify?.('Dissolution horizontale déclenchée')}
        />
      ),
    },
    {
      num: '02',
      name: 'Verre cannelé 1D',
      note: '18 cannelures optiques verticales réfractent un filament lumineux au curseur, doublées d’un faisceau anamorphique horizontal.',
      render: (dark: boolean) => (
        <FlutedGlassButton
          dark={dark}
          onClick={() => onNotify?.('Bouton verre cannelé activé')}
        />
      ),
    },
    {
      num: '03',
      name: 'Lame fendue',
      note: 'Deux demi-surfaces qui cisaillent à +6 px / -6 px au survol en révélant la fente centrale, avant de se réaligner net à 0 px au clic.',
      render: (dark: boolean) => (
        <SplitShutterButton
          dark={dark}
          onClick={() => onNotify?.('Lame d’obturateur verrouillée')}
        />
      ),
    },
  ];

  return (
    <OpticalFilterProvider blurX={blurX}>
      <div className="space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-2 text-sm font-medium text-[#404046]">
            <IconSparkles size={16} className="text-[#E0241A]" />
            <span>
              Contraste optique poussé sur fond ivoire clair et obsidienne pure.
            </span>
          </div>

          <label className="inline-flex items-center gap-3 rounded-[10px] bg-white border border-black/15 px-4 py-2 text-xs font-semibold text-[#0A0A0C]">
            <span>Intensité flou X</span>
            <input
              type="range"
              min={8}
              max={38}
              value={blurX}
              onChange={(e) => setBlurX(Number(e.target.value))}
              className="accent-[#E0241A] cursor-pointer w-28"
            />
            <span className="tabular-nums font-bold text-[#E0241A] w-10 text-right">
              {blurX} px
            </span>
          </label>
        </div>

        <div className="space-y-6">
          {specs.map((spec) => (
            <div
              key={spec.num}
              className="rounded-[14px] bg-white border border-black/15 p-4 sm:p-5 space-y-4 shadow-[0_8px_24px_-16px_rgba(0,0,0,0.12)]"
            >
              <div className="px-1 flex flex-wrap items-baseline justify-between gap-2">
                <div className="flex items-center gap-2.5">
                  <span className="inline-block w-1.5 h-4 bg-[#E0241A] -skew-x-[18deg]" />
                  <span className="text-xs font-bold tabular-nums text-[#E0241A]">
                    {spec.num}
                  </span>
                  <h3 className="font-display font-extrabold text-xl tracking-[-0.02em] text-[#0A0A0C]">
                    {spec.name}
                  </h3>
                </div>
                <p className="text-sm text-[#404046] max-w-2xl">{spec.note}</p>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-3.5">
                <div className="relative rounded-[10px] bg-[#F8F7F3] border border-black/15 py-12 px-8 flex flex-col items-center justify-center gap-4 overflow-hidden">
                  {spec.render(false)}
                  <span className="text-xs font-medium text-[#57534E]">
                    Surface Ivoire · #F8F7F3
                  </span>
                </div>

                <div className="relative rounded-[10px] bg-[#0A0A0C] border border-black py-12 px-8 flex flex-col items-center justify-center gap-4 overflow-hidden">
                  {spec.render(true)}
                  <span className="text-xs font-medium text-white/60">
                    Obsidienne · #0A0A0C
                  </span>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </OpticalFilterProvider>
  );
}
