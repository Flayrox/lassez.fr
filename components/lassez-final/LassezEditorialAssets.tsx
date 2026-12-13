'use client';

import React from 'react';

/**
 * Asset 1 : Feuillets de presse pliés en perspective oblique (-12deg)
 * Palette : Ardoise Bleue (#232B38), Papier (#FAF9F6), Carmin (#C8281E), Touche Cobalt Doux (#7DA2FF).
 */
export function PressRotaryMark({
  onDark = true,
  className = '',
}: {
  onDark?: boolean;
  className?: string;
}) {
  const strokeMain = onDark ? '#FAF9F6' : '#1C2330';
  const accentBlue = onDark ? '#7DA2FF' : '#2C52C8';

  return (
    <svg
      viewBox="0 0 120 76"
      fill="none"
      aria-hidden="true"
      className={`w-24 h-16 shrink-0 overflow-visible ${className}`}
    >
      <polygon
        points="24,12 108,4 94,64 10,72"
        stroke={accentBlue}
        strokeWidth="1.75"
        fill={onDark ? 'rgba(125, 162, 255, 0.16)' : 'rgba(44, 82, 200, 0.08)'}
        className="transition-[transform] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] origin-center group-hover:-translate-y-1 group-hover:translate-x-1"
      />

      <polygon
        points="16,18 96,12 84,66 4,70"
        stroke="#C8281E"
        strokeWidth="2"
        fill={onDark ? '#2E3848' : '#FAF9F6'}
        className="transition-[transform] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] origin-center group-hover:translate-x-0.5"
      />

      <polygon
        points="8,24 84,18 74,68 0,72"
        stroke={strokeMain}
        strokeWidth="1.75"
        fill={onDark ? '#232B38' : '#FAF9F6'}
      />
      <line x1="16" y1="34" x2="64" y2="30" stroke={strokeMain} strokeWidth="2.5" />
      <line x1="14" y1="43" x2="54" y2="40" stroke={strokeMain} strokeWidth="1.5" strokeOpacity="0.6" />
      <line x1="12" y1="51" x2="48" y2="48" stroke={strokeMain} strokeWidth="1.5" strokeOpacity="0.6" />

      <polygon points="62,22 72,21 63,62 53,63" fill="#C8281E" />
    </svg>
  );
}

/**
 * Asset 2 : Oscillogramme éditorial vectoriel à aiguille oblique Ardoise (#1C2330) + Carmin (#C8281E).
 */
export function AcousticNeedleRibbon({ className = '' }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 220 34"
      fill="none"
      aria-hidden="true"
      className={`w-full h-7 overflow-visible ${className}`}
    >
      <line x1="0" y1="17" x2="220" y2="17" stroke="#1C2330" strokeOpacity="0.2" strokeWidth="1" />

      <path
        d="M0 17 Q 22 7, 44 17 T 88 17 T 132 17 T 176 17 T 220 17"
        stroke="#4C5768"
        strokeOpacity="0.55"
        strokeWidth="1.25"
      />

      <path
        d="M0 17 C 18 3, 30 31, 48 17 C 66 3, 78 31, 96 17 C 114 5, 128 29, 146 17 C 164 6, 178 28, 196 17 C 206 11, 214 14, 220 17"
        stroke="#C8281E"
        strokeWidth="2"
        className="transition-[transform] duration-300 ease-out group-hover:scale-y-110 origin-center"
      />

      <polygon points="104,2 108,2 102,32 98,32" fill="#232B38" />
    </svg>
  );
}

/**
 * Asset 3 : Séparateur de planche entaillé d'une césure oblique (-14deg).
 */
export function EditorialBevelDivider({ className = '' }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={`relative flex items-center gap-3 w-full py-1 ${className}`}
    >
      <span className="h-[1px] flex-1 bg-[#1C2330]/20" />
      <svg viewBox="0 0 44 12" fill="none" className="w-11 h-3 shrink-0">
        <polygon points="8,0 16,0 11,12 3,12" fill="#C8281E" />
        <polygon points="22,0 28,0 23,12 17,12" fill="#232B38" />
        <polygon points="34,0 38,0 33,12 29,12" fill="#4C5768" fillOpacity="0.45" />
      </svg>
      <span className="h-[1px] flex-1 bg-[#1C2330]/20" />
    </div>
  );
}
