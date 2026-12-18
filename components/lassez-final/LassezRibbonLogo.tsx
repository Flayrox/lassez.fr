'use client';

import React from 'react';
import {
  APOSTROPHE_PATH,
  buildUnifiedRibbonPath,
  LOGO_VIEW_H,
  LOGO_VIEW_W,
} from './mastheadGeometry';

const STANDALONE_RIBBON_PATH = buildUnifiedRibbonPath(0, 1583);

/**
 * Version autonome standard du logo vectorisé l'assez (6izq, contre-formes transparentes).
 */
export function LassezStandaloneLogo({
  height = 28,
  inkColor = '#0B0B0D',
  accentColor = '#FF1E00',
  className = '',
}: {
  height?: number;
  inkColor?: string;
  accentColor?: string;
  className?: string;
}) {
  const width = height * (LOGO_VIEW_W / LOGO_VIEW_H);
  return (
    <svg
      width={width}
      height={height}
      viewBox={`0 0 ${LOGO_VIEW_W} ${LOGO_VIEW_H}`}
      fill="none"
      aria-label="L'Assez"
      className={`block shrink-0 ${className}`}
    >
      <path d={STANDALONE_RIBBON_PATH} fill={inkColor} fillRule="evenodd" />
      <path d={APOSTROPHE_PATH} fill={accentColor} fillRule="evenodd" />
    </svg>
  );
}
