'use client';

import React from 'react';

export type LogoConceptId = 'massicot' | 'ligne' | 'sceau' | 'fente';

export interface LogoConceptMeta {
  id: LogoConceptId;
  name: string;
  subtitle: string;
  rationale: string;
}

export const LOGO_CONCEPTS: LogoConceptMeta[] = [
  {
    id: 'massicot',
    name: 'Le Massicot',
    subtitle: 'La césure franche à 22°',
    rationale:
      'Un bloc d’encre tranché à 22° dont la partie haute glisse vers la droite pour laisser passer une lame vermillon. Exprime la rupture et ce qui apparaît derrière le cadre.',
  },
  {
    id: 'ligne',
    name: 'La Ligne Rouge',
    subtitle: 'La coupe est pleine',
    rationale:
      'Un bloc carré très strict formant un L en négatif, traversé par une ligne vermillon qui sort franchement du cadre à droite. Sens littéral de « l’assez » et du dépassement.',
  },
  {
    id: 'sceau',
    name: 'Le Sceau L’Z',
    subtitle: 'Ligature architecturale',
    rationale:
      'Fusion géométrique du L initial et du Z final en un seul glyphe propriétaire, ponctué par l’apostrophe rouge. Lisible comme un label culturel ou maison d’édition.',
  },
  {
    id: 'fente',
    name: 'La Fente',
    subtitle: 'Caviardage inversé',
    rationale:
      'Une barre noire de censure fendue par un coup de scalpel oblique d’où émerge le L’. Fait le lien direct avec le composant RedactReveal des dépêches.',
  },
];

export function ConceptMark({
  id,
  size = 48,
  dark = false,
  className = '',
}: {
  id: LogoConceptId;
  size?: number;
  dark?: boolean;
  className?: string;
}) {
  const ink = dark ? '#FAFAF8' : '#0B0B0D';
  const paper = dark ? '#0B0B0D' : '#FAFAF8';
  const red = '#DC2620';

  if (id === 'massicot') {
    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 48 48"
        fill="none"
        className={className}
        aria-label="Logo Le Massicot"
      >
        {/* Lower-left cut block */}
        <path d="M5 7H25.5L13.5 41H5V7Z" fill={ink} />
        {/* Vermilion 22-deg cut blade */}
        <path d="M27.5 4H33.5L21 44H15L27.5 4Z" fill={red} />
        {/* Upper-right shifted block */}
        <path d="M36 7H45V41H24.5L36 7Z" fill={ink} />
      </svg>
    );
  }

  if (id === 'ligne') {
    const width = Math.round(size * 1.25);
    return (
      <svg
        width={width}
        height={size}
        viewBox="0 0 60 48"
        fill="none"
        className={className}
        aria-label="Logo La Ligne Rouge"
      >
        {/* Strict dark square container */}
        <rect x="4" y="6" width="38" height="36" rx="2" fill={ink} />
        {/* Negative-space L inside */}
        <path d="M12 13H19V29H31V35H12V13Z" fill={paper} />
        {/* Vermilion bar breaking past the right edge of the frame */}
        <rect x="24" y="19" width="33" height="6" fill={red} />
      </svg>
    );
  }

  if (id === 'sceau') {
    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 48 48"
        fill="none"
        className={className}
        aria-label="Logo Le Sceau L'Z"
      >
        <rect x="2" y="2" width="44" height="44" rx="8" fill={ink} />
        {/* Interlocking architectural L + Z glyph */}
        <path
          d="M11 12H17.5V31H35V36.5H11V12Z"
          fill={paper}
        />
        <path
          d="M21 15H36V20L24.5 29.5H36V34H18.5V29L30 19.5H21V15Z"
          fill={paper}
          opacity="0.92"
        />
        {/* Vermilion apostrophe blade nested in upper counter */}
        <path d="M23.5 8.5H29L25.2 17.5H20.8L23.5 8.5Z" fill={red} />
      </svg>
    );
  }

  // fente: Caviardage inversé
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 48 48"
      fill="none"
      className={className}
      aria-label="Logo La Fente"
    >
      {/* Dual redaction bars split by diagonal scalpel light */}
      <path d="M4 9H44V20.5L4 28.5V9Z" fill={ink} />
      <path d="M4 32.5L44 24.5V39H4V32.5Z" fill={ink} />
      {/* Emerging vermilion slash */}
      <path d="M2 29.5L46 20.5V25.5L2 34.5V29.5Z" fill={red} />
      {/* Subtle L' emergence notch */}
      <path d="M13 13H18.5V22.5H13V13Z" fill={paper} />
    </svg>
  );
}

export function ConceptLockup({
  id,
  dark = false,
  height = 30,
}: {
  id: LogoConceptId;
  dark?: boolean;
  height?: number;
}) {
  const textColor = dark ? '#FAFAF8' : '#0B0B0D';
  return (
    <div className="inline-flex items-center gap-3 select-none">
      <ConceptMark id={id} size={height} dark={dark} />
      <span
        className="font-display font-black tracking-[-0.045em] leading-none uppercase"
        style={{ fontSize: Math.round(height * 0.92), color: textColor }}
      >
        L<span className="text-[#DC2620]">’</span>ASSEZ
      </span>
    </div>
  );
}

export default function LogoLab({
  activeLogo,
  onSelectLogo,
}: {
  activeLogo: LogoConceptId;
  onSelectLogo: (id: LogoConceptId) => void;
}) {
  return (
    <section className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-[#0B0B0D] pb-4">
        <div>
          <h2 className="font-display font-black text-3xl sm:text-4xl tracking-[-0.03em]">
            01. Quatre pistes de logo propriétaire
          </h2>
          <p className="text-base text-[#52525B] mt-1">
            Chaque symbole est testé sur fond clair, fond noir, en favicon 16 px et en avatar Instagram 44 px.
          </p>
        </div>
        <span className="text-sm font-medium text-[#52525B]">
          Cliquez sur « Tester dans le header » pour juger en haut de page
        </span>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {LOGO_CONCEPTS.map((logo) => {
          const isSelected = logo.id === activeLogo;
          return (
            <div
              key={logo.id}
              className={`rounded-[10px] border transition-colors duration-200 overflow-hidden bg-white ${
                isSelected ? 'border-[#DC2620] ring-1 ring-[#DC2620]' : 'border-[#0B0B0D]/15'
              }`}
            >
              {/* Dual light/dark showcase stage */}
              <div className="grid grid-cols-2 border-b border-[#0B0B0D]/10">
                <div className="bg-[#FAFAF8] p-7 flex items-center justify-center min-h-[136px]">
                  <ConceptMark id={logo.id} size={62} />
                </div>
                <div className="bg-[#0B0B0D] p-7 flex items-center justify-center min-h-[136px]">
                  <ConceptMark id={logo.id} size={62} dark />
                </div>
              </div>

              {/* Lockup + Micro-scale checks (Favicon 16px & Insta 44px) */}
              <div className="p-6 space-y-5">
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <h3 className="font-display font-extrabold text-xl tracking-[-0.02em]">
                      {logo.name}
                    </h3>
                    <p className="text-sm font-medium text-[#DC2620]">{logo.subtitle}</p>
                  </div>
                  <button
                    type="button"
                    onClick={() => onSelectLogo(logo.id)}
                    className={`px-3.5 py-1.5 rounded-[6px] text-xs font-semibold transition-colors duration-150 cursor-pointer shrink-0 ${
                      isSelected
                        ? 'bg-[#DC2620] text-white'
                        : 'bg-[#F0F0EC] text-[#0B0B0D] hover:bg-[#0B0B0D] hover:text-white'
                    }`}
                  >
                    {isSelected ? 'Actif dans le header' : 'Tester dans le header'}
                  </button>
                </div>

                <p className="text-sm leading-relaxed text-[#52525B]">{logo.rationale}</p>

                {/* Real-world lockup & tiny scale stress test */}
                <div className="pt-4 border-t border-[#0B0B0D]/10 flex flex-wrap items-center justify-between gap-4">
                  <ConceptLockup id={logo.id} height={26} />

                  <div className="flex items-center gap-4">
                    {/* 16px Favicon test */}
                    <div className="flex items-center gap-2 text-xs text-[#52525B]">
                      <div className="w-7 h-7 rounded-[6px] border border-[#0B0B0D]/15 bg-[#FAFAF8] flex items-center justify-center">
                        <ConceptMark id={logo.id} size={16} />
                      </div>
                      <span>16 px</span>
                    </div>

                    {/* 44px Circular Insta Avatar test */}
                    <div className="flex items-center gap-2 text-xs text-[#52525B]">
                      <div className="w-11 h-11 rounded-full bg-[#0B0B0D] border border-[#0B0B0D]/15 flex items-center justify-center overflow-hidden">
                        <ConceptMark id={logo.id} size={24} dark />
                      </div>
                      <span>Insta</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}
