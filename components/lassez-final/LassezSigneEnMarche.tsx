'use client';

import React, { useEffect, useId, useRef, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import {
  APOSTROPHE_PATH,
  buildUnifiedRibbonPath,
  LOGO_VIEW_H,
  LOGO_VIEW_W,
} from './mastheadGeometry';
import { LassezStandaloneLogo } from './LassezRibbonLogo';

export type WalkerMode =
  | 'idle'
  | 'walk'
  | 'sprint'
  | 'push'
  | 'kick'
  | 'alert'
  | 'squint'
  | 'celebrate';

const STANDALONE_MONOGRAM_RIBBON = buildUnifiedRibbonPath(0, 1583);

/**
 * 01 / LE SIGNE EN MARCHE — Mascotte constructiviste (rouge #FF1E00, encre #0B0B0D, papier #FAF9F6)
 * Pupille noire expressive, œil découpé incliné et 6 poses architecturales animées 100 % GPU.
 */
export function LassezApostropheWalker({
  size = 96,
  mode = 'idle',
  trackPointer = false,
  onDark = false,
  className = '',
}: {
  size?: number;
  mode?: WalkerMode;
  trackPointer?: boolean;
  onDark?: boolean;
  className?: string;
}) {
  const uid = useId().replace(/:/g, '');
  const eyeClipId = `lassez-walker-eye-${uid}`;
  const squintClipId = `lassez-walker-squint-${uid}`;
  const prefersReduced = useReducedMotion();

  const rootRef = useRef<SVGSVGElement | null>(null);
  const bodyGroupRef = useRef<SVGGElement | null>(null);
  const backLegRef = useRef<SVGGElement | null>(null);
  const frontLegRef = useRef<SVGGElement | null>(null);
  const eyeScaleRef = useRef<SVGGElement | null>(null);
  const pupilRef = useRef<SVGGElement | null>(null);
  const squintPupilRef = useRef<SVGGElement | null>(null);
  const shadowEllipseRef = useRef<SVGEllipseElement | null>(null);

  const kickBarRef = useRef<SVGLineElement | null>(null);
  const pushWallRef = useRef<SVGRectElement | null>(null);
  const alertPackRef = useRef<SVGGElement | null>(null);

  const animRef = useRef({
    mode,
    trackPointer,
    prefersReduced: Boolean(prefersReduced),
    gazeTargetX: 0,
    gazeTargetY: 0,
    gazeX: 0,
    gazeY: 0,
    phase: 0,
    lastTs: 0,
    nextBlinkAt: 2600,
    blinkUntil: 0,
    rafId: 0,
  });

  useEffect(() => {
    animRef.current.mode = mode;
    animRef.current.trackPointer = trackPointer;
    animRef.current.prefersReduced = Boolean(prefersReduced);
  }, [mode, trackPointer, prefersReduced]);

  useEffect(() => {
    if (!trackPointer || prefersReduced) {
      animRef.current.gazeTargetX = 0;
      animRef.current.gazeTargetY = 0;
      return;
    }

    const onPointerMove = (e: PointerEvent) => {
      const svg = rootRef.current;
      if (!svg) return;
      const rect = svg.getBoundingClientRect();
      if (!rect.width || !rect.height) return;
      const cx = rect.left + rect.width * 0.52;
      const cy = rect.top + rect.height * 0.3;
      const dx = (e.clientX - cx) / Math.max(140, rect.width * 1.4);
      const dy = (e.clientY - cy) / Math.max(140, rect.height * 1.4);
      animRef.current.gazeTargetX = Math.max(-5.2, Math.min(3.5, dx * 5.6));
      animRef.current.gazeTargetY = Math.max(-2.6, Math.min(2.6, dy * 3.4));
    };

    window.addEventListener('pointermove', onPointerMove, { passive: true });
    return () => window.removeEventListener('pointermove', onPointerMove);
  }, [trackPointer, prefersReduced]);

  useEffect(() => {
    const applyPose = (
      bodyX: number,
      bodyY: number,
      bodyRot: number,
      backAngle: number,
      frontAngle: number,
      pupilX: number,
      pupilY: number,
      eyeOpen: number,
      shadowScale: number,
      propDeg: number,
      propShift: number
    ) => {
      if (bodyGroupRef.current) {
        bodyGroupRef.current.setAttribute(
          'transform',
          `translate(${bodyX.toFixed(2)} ${bodyY.toFixed(2)}) rotate(${bodyRot.toFixed(2)} 60 70)`
        );
      }
      if (backLegRef.current) {
        backLegRef.current.setAttribute(
          'transform',
          `rotate(${backAngle.toFixed(2)} 51 84)`
        );
      }
      if (frontLegRef.current) {
        frontLegRef.current.setAttribute(
          'transform',
          `rotate(${frontAngle.toFixed(2)} 67 74)`
        );
      }
      if (eyeScaleRef.current) {
        eyeScaleRef.current.setAttribute(
          'transform',
          `translate(64 38) scale(1 ${eyeOpen.toFixed(3)}) translate(-64 -38)`
        );
      }
      if (pupilRef.current) {
        pupilRef.current.setAttribute(
          'transform',
          `translate(${pupilX.toFixed(2)} ${pupilY.toFixed(2)})`
        );
      }
      if (squintPupilRef.current) {
        squintPupilRef.current.setAttribute(
          'transform',
          `translate(${pupilX.toFixed(2)} 0)`
        );
      }
      if (shadowEllipseRef.current) {
        shadowEllipseRef.current.setAttribute(
          'rx',
          (23 * shadowScale).toFixed(2)
        );
      }
      if (kickBarRef.current) {
        kickBarRef.current.setAttribute(
          'transform',
          `rotate(${propDeg.toFixed(2)} 99 116)`
        );
      }
      if (pushWallRef.current) {
        pushWallRef.current.setAttribute(
          'transform',
          `translate(${propShift.toFixed(2)} 0)`
        );
      }
      if (alertPackRef.current) {
        alertPackRef.current.setAttribute(
          'transform',
          `translate(0 ${(-propShift).toFixed(2)}) rotate(${(propDeg * 0.5).toFixed(2)} 28 50)`
        );
      }
    };

    const getStaticDefaults = (m: WalkerMode) => {
      switch (m) {
        case 'sprint':
          return { bx: -4, by: -3, br: 13, ba: 26, fa: -26, pd: 0, ps: 0 };
        case 'push':
          return { bx: -9, by: 0, br: 8, ba: 16, fa: -18, pd: 0, ps: 0 };
        case 'kick':
          return { bx: -11, by: 0, br: -13, ba: 20, fa: -62, pd: 2, ps: 0 };
        case 'alert':
          return { bx: 8, by: 0, br: 0, ba: 9, fa: -10, pd: 0, ps: 0 };
        case 'squint':
          return { bx: 5, by: 0, br: 0, ba: -4, fa: 6, pd: 0, ps: 0 };
        default:
          return { bx: 3, by: 0, br: 0, ba: 0, fa: 0, pd: 0, ps: 0 };
      }
    };

    if (prefersReduced) {
      const d = getStaticDefaults(mode);
      applyPose(d.bx, d.by, d.br, d.ba, d.fa, 0, 0, 1, 1, d.pd, d.ps);
      return;
    }

    const tick = (ts: number) => {
      const st = animRef.current;
      const dt = st.lastTs ? Math.min(0.032, (ts - st.lastTs) / 1000) : 1 / 60;
      st.lastTs = ts;

      const lerpFactor = 1 - Math.exp(-10 * dt);
      let targetX = st.trackPointer ? st.gazeTargetX : 0;
      let targetY = st.trackPointer ? st.gazeTargetY : 0;

      let bodyX = 3;
      let bodyY = 0;
      let bodyRot = 0;
      let backAngle = 0;
      let frontAngle = 0;
      let shadowScale = 1;
      let propDeg = 0;
      let propShift = 0;

      if (st.mode === 'walk') {
        st.phase += dt * 7.2;
        const swing = Math.sin(st.phase);
        const doubleBounce = Math.abs(Math.sin(st.phase));
        backAngle = swing * 20;
        frontAngle = -swing * 20;
        bodyY = -doubleBounce * 3.0;
        bodyRot = 2.4 + Math.cos(st.phase) * 1.4;
        shadowScale = 1 - doubleBounce * 0.14;
      } else if (st.mode === 'sprint') {
        st.phase += dt * 11.2;
        const swing = Math.sin(st.phase);
        const hover = Math.abs(Math.cos(st.phase));
        bodyX = -4 + Math.sin(st.phase * 0.5) * 1.8;
        bodyY = -4 - hover * 4.5;
        bodyRot = 13 + Math.sin(st.phase) * 2.2;
        backAngle = swing * 32;
        frontAngle = -swing * 32;
        shadowScale = 1 - hover * 0.25;
      } else if (st.mode === 'push') {
        st.phase += dt * 4.6;
        const surge = Math.max(0, Math.sin(st.phase));
        bodyX = -10 + surge * 3.8;
        bodyY = Math.sin(st.phase * 2) * 0.9;
        bodyRot = 7 + surge * 5.2;
        backAngle = 14 + surge * 8;
        frontAngle = -16 - surge * 6;
        propShift = surge * 1.8;
      } else if (st.mode === 'kick') {
        st.phase += dt * 4.8;
        const impulse = Math.pow(Math.max(0, Math.sin(st.phase)), 1.6);
        bodyX = -11 - impulse * 1.5;
        bodyY = -impulse * 1.8;
        bodyRot = -11 - impulse * 4.5;
        backAngle = 18 + impulse * 5;
        frontAngle = -54 - impulse * 14;
        propDeg = impulse * 6.5;
      } else if (st.mode === 'alert') {
        st.phase += dt * 5.2;
        const pulse = Math.abs(Math.sin(st.phase));
        bodyX = 8;
        bodyY = -pulse * 2.2;
        bodyRot = Math.sin(st.phase * 0.5) * 1.6;
        backAngle = 8 + Math.sin(st.phase) * 3;
        frontAngle = -9 - Math.sin(st.phase) * 3;
        propShift = pulse * 2.6;
        propDeg = Math.sin(st.phase * 0.5) * 3.2;
      } else if (st.mode === 'squint') {
        st.phase += dt * 2.0;
        const scan = Math.sin(st.phase);
        bodyX = 5;
        bodyRot = scan * 2.0;
        bodyY = Math.sin(st.phase * 2) * 0.6;
        backAngle = -4;
        frontAngle = 6;
        if (!st.trackPointer) {
          targetX = scan * 5.4;
          targetY = 0;
        }
      } else if (st.mode === 'celebrate') {
        st.phase += dt * 9.8;
        const hop = Math.abs(Math.sin(st.phase));
        backAngle = Math.sin(st.phase * 1.2) * 24;
        frontAngle = -Math.sin(st.phase * 1.2) * 24;
        bodyY = -hop * 7.5;
        bodyRot = Math.sin(st.phase * 0.5) * 4.5;
        shadowScale = 1 - hop * 0.24;
      } else {
        st.phase += dt * 2.2;
        bodyY = Math.sin(st.phase) * 0.9;
        bodyRot = Math.sin(st.phase * 0.5) * 0.7;
      }

      st.gazeX += (targetX - st.gazeX) * lerpFactor;
      st.gazeY += (targetY - st.gazeY) * lerpFactor;

      let eyeOpen = 1;
      if (ts > st.nextBlinkAt && st.mode !== 'squint') {
        st.blinkUntil = ts + 125;
        st.nextBlinkAt = ts + 3600 + ((ts * 17) % 1800);
      }
      if (ts < st.blinkUntil) {
        const u = (st.blinkUntil - ts) / 125;
        eyeOpen = Math.max(0.12, Math.abs(u - 0.5) * 2);
      }

      applyPose(
        bodyX,
        bodyY,
        bodyRot,
        backAngle,
        frontAngle,
        st.gazeX,
        st.gazeY,
        eyeOpen,
        shadowScale,
        propDeg,
        propShift
      );

      st.rafId = requestAnimationFrame(tick);
    };

    animRef.current.rafId = requestAnimationFrame(tick);
    return () => {
      if (animRef.current.rafId) {
        cancelAnimationFrame(animRef.current.rafId);
        animRef.current.rafId = 0;
      }
    };
  }, [prefersReduced, mode]);

  const ink = onDark ? '#FAF9F6' : '#0B0B0D';
  const shadowFill = onDark
    ? 'rgba(255, 255, 255, 0.14)'
    : 'rgba(11, 11, 13, 0.12)';
  const showShadow =
    mode === 'idle' || mode === 'walk' || mode === 'celebrate';

  return (
    <svg
      ref={rootRef}
      width={size}
      height={size}
      viewBox="0 0 132 132"
      fill="none"
      aria-label="Le Signe en Marche, mascotte éditoriale de L'Assez"
      className={`block shrink-0 select-none overflow-visible ${className}`}
    >
      <defs>
        <clipPath id={eyeClipId}>
          <path d="M 48 27 L 78 36 L 77 48 L 54 48 Z" />
        </clipPath>
        <clipPath id={squintClipId}>
          <path d="M 47 34 L 78 38 L 77 43 L 49 43 Z" />
        </clipPath>
      </defs>

      {mode === 'squint' && (
        <circle cx="66" cy="68" r="43" stroke={ink} strokeWidth="2.8" />
      )}

      {mode === 'sprint' && (
        <line
          x1="18"
          y1="117"
          x2="114"
          y2="117"
          stroke={ink}
          strokeWidth="4.2"
        />
      )}

      {mode === 'alert' && (
        <line
          x1="20"
          y1="118"
          x2="114"
          y2="118"
          stroke={ink}
          strokeWidth="3.2"
        />
      )}

      {mode === 'push' && (
        <rect
          ref={pushWallRef}
          x="87"
          y="14"
          width="21"
          height="104"
          fill={ink}
        />
      )}

      {mode === 'kick' && (
        <line
          ref={kickBarRef}
          x1="99"
          y1="116"
          x2="117"
          y2="24"
          stroke={ink}
          strokeWidth="4.5"
        />
      )}

      {showShadow && (
        <ellipse
          ref={shadowEllipseRef}
          cx="63"
          cy="122"
          rx="23"
          ry="3.8"
          fill={shadowFill}
        />
      )}

      <g ref={bodyGroupRef}>
        {mode === 'alert' && (
          <g ref={alertPackRef}>
            <rect x="19" y="13" width="13" height="49" fill="#FF1E00" />
            <rect x="19" y="69" width="13" height="13" fill="#FF1E00" />
            <path
              d="M 32 19 L 38 19 L 38 56 L 32 56"
              stroke={ink}
              strokeWidth="3.2"
              fill="none"
            />
          </g>
        )}

        <g ref={backLegRef}>
          <path
            d="M 45 79 L 59 82 L 50 109 L 57 114 L 53 120 L 37 110 Z"
            fill={ink}
          />
        </g>

        <g ref={frontLegRef}>
          <path
            d="M 59 71 L 75 65 L 82 107 L 91 108 L 86 118 L 67 115 Z"
            fill={ink}
          />
        </g>

        <path d="M 39 88 L 73 61 L 78 70 L 45 91 Z" fill={ink} />

        {/* Torse Apostrophe signature (#FF1E00) */}
        <path
          d="M 38 15 L 82 15 L 82 59 L 38 93 L 51 64 L 38 64 Z"
          fill="#FF1E00"
        />

        {/* Œil découpé avec pupille noire (#0B0B0D) nette & éclat */}
        {mode === 'squint' ? (
          <g>
            <path d="M 47 34 L 78 38 L 77 43 L 49 43 Z" fill="#FAF9F6" />
            <g clipPath={`url(#${squintClipId})`}>
              <g ref={squintPupilRef}>
                <circle cx="63" cy="38.5" r="4.3" fill="#0B0B0D" />
              </g>
            </g>
          </g>
        ) : (
          <g ref={eyeScaleRef}>
            <path d="M 48 27 L 78 36 L 77 48 L 54 48 Z" fill="#FAF9F6" />
            <g clipPath={`url(#${eyeClipId})`}>
              <g ref={pupilRef}>
                <circle cx="67.5" cy="39" r="6.3" fill="#0B0B0D" />
                <circle cx="65.6" cy="36.8" r="1.45" fill="#FAF9F6" />
              </g>
            </g>
          </g>
        )}
      </g>
    </svg>
  );
}

/**
 * FAVICONS MASCOTTE (16 px à 64 px) — Trois déclinaisons graphiques centrées
 * sur le signe incarné et l'œil noir :
 * - eye    : apostrophe rouge cadrée serré sur fond encre #0B0B0D (recommandé 16 px)
 * - walker : silhouette en marche encadrée sur fond papier #FAF9F6 (avatar / app icon)
 * - red    : bloc plein #FF1E00 à biseau encre + œil incliné (ultra-visible en onglet)
 */
export function LassezMascotFavicon({
  size = 56,
  variant = 'eye',
  className = '',
}: {
  size?: number;
  variant?: 'eye' | 'walker' | 'red';
  className?: string;
}) {
  const uid = useId().replace(/:/g, '');
  const eyeClipId = `lassez-mfav-eye-${uid}`;
  const cardClipId = `lassez-mfav-card-${uid}`;

  if (variant === 'red') {
    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 64 64"
        fill="none"
        aria-label="Favicon mascotte plein rouge L'Assez"
        className={`block shrink-0 select-none ${className}`}
      >
        <defs>
          <clipPath id={cardClipId}>
            <rect x="0" y="0" width="64" height="64" rx="14" />
          </clipPath>
          <clipPath id={eyeClipId}>
            <path d="M 18 20 L 52 29 L 50 41 L 24 41 Z" />
          </clipPath>
        </defs>
        <g clipPath={`url(#${cardClipId})`}>
          <rect x="0" y="0" width="64" height="64" fill="#FF1E00" />
          <path d="M 64 38 L 64 64 L 30 64 Z" fill="#0B0B0D" />
          <path d="M 18 20 L 52 29 L 50 41 L 24 41 Z" fill="#FAF9F6" />
          <g clipPath={`url(#${eyeClipId})`}>
            <circle cx="40" cy="33.5" r="7.2" fill="#0B0B0D" />
            <circle cx="37.8" cy="31.2" r="1.7" fill="#FAF9F6" />
          </g>
        </g>
      </svg>
    );
  }

  if (variant === 'walker') {
    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 64 64"
        fill="none"
        aria-label="Favicon mascotte en marche L'Assez"
        className={`block shrink-0 select-none ${className}`}
      >
        <defs>
          <clipPath id={eyeClipId}>
            <path d="M 27 16 L 44 21 L 43 27 L 31 27 Z" />
          </clipPath>
        </defs>
        <rect
          x="1.5"
          y="1.5"
          width="61"
          height="61"
          rx="13"
          fill="#FAF9F6"
          stroke="#0B0B0D"
          strokeWidth="3"
        />
        {/* Jambes en foulée */}
        <path
          d="M 24 41 L 31 43 L 26 54 L 30 56 L 28 58 L 19 54 Z"
          fill="#0B0B0D"
        />
        <path
          d="M 32 37 L 40 34 L 44 53 L 49 53 L 46 58 L 36 56 Z"
          fill="#0B0B0D"
        />
        <path d="M 21 45 L 39 32 L 42 36 L 24 47 Z" fill="#0B0B0D" />
        {/* Torse apostrophe */}
        <path
          d="M 20 9 L 46 9 L 46 33 L 20 49 L 27 35 L 20 35 Z"
          fill="#FF1E00"
        />
        {/* Œil blanc + pupille noire */}
        <path d="M 27 16 L 44 21 L 43 27 L 31 27 Z" fill="#FAF9F6" />
        <g clipPath={`url(#${eyeClipId})`}>
          <circle cx="38" cy="22.5" r="3.4" fill="#0B0B0D" />
        </g>
      </svg>
    );
  }

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      fill="none"
      aria-label="Favicon œil dans l'apostrophe L'Assez"
      className={`block shrink-0 select-none ${className}`}
    >
      <defs>
        <clipPath id={eyeClipId}>
          <path d="M 23 19 L 47 26 L 46 35 L 28 35 Z" />
        </clipPath>
      </defs>
      <rect x="0" y="0" width="64" height="64" rx="14" fill="#0B0B0D" />
      <path
        d="M 15 10 L 51 10 L 51 39 L 21 56 L 28 38 L 15 38 Z"
        fill="#FF1E00"
      />
      <path d="M 23 19 L 47 26 L 46 35 L 28 35 Z" fill="#FAF9F6" />
      <g clipPath={`url(#${eyeClipId})`}>
        <circle cx="38.5" cy="29.2" r="5.6" fill="#0B0B0D" />
        <circle cx="36.8" cy="27.4" r="1.35" fill="#FAF9F6" />
      </g>
    </svg>
  );
}

/**
 * LOGO VIVANT 6IZQ — Le vrai logo l'assez dont l'apostrophe rouge
 * s'éveille d'un regard noir au survol (ou en permanence selon l'emplacement).
 */
export function LassezLivingLogo({
  height = 36,
  inkColor = '#0B0B0D',
  interactive = true,
  className = '',
}: {
  height?: number;
  inkColor?: string;
  interactive?: boolean;
  className?: string;
}) {
  const uid = useId().replace(/:/g, '');
  const eyeClipId = `lassez-living-eye-${uid}`;
  const prefersReduced = useReducedMotion();
  const [hovered, setHovered] = useState(false);

  const width = height * (LOGO_VIEW_W / LOGO_VIEW_H);

  return (
    <svg
      width={width}
      height={height}
      viewBox={`0 0 ${LOGO_VIEW_W} ${LOGO_VIEW_H}`}
      fill="none"
      aria-label="Logo L'Assez avec apostrophe vivante"
      onMouseEnter={() => interactive && setHovered(true)}
      onMouseLeave={() => interactive && setHovered(false)}
      className={`block shrink-0 select-none ${interactive ? 'cursor-pointer' : ''} ${className}`}
    >
      <defs>
        <clipPath id={eyeClipId}>
          <path d="M 152 24 L 222 42 L 220 69 L 166 69 Z" />
        </clipPath>
      </defs>
      <path d={STANDALONE_MONOGRAM_RIBBON} fill={inkColor} fillRule="evenodd" />
      <path d={APOSTROPHE_PATH} fill="#FF1E00" fillRule="evenodd" />
      <g
        style={{
          transformOrigin: '190px 50px',
          transform: hovered && !prefersReduced ? 'scale(1, 0.9)' : 'scale(1, 1)',
          transition: prefersReduced ? 'none' : 'transform 160ms ease-out',
        }}
      >
        <path d="M 152 24 L 222 42 L 220 69 L 166 69 Z" fill="#FAF9F6" />
        <g clipPath={`url(#${eyeClipId})`}>
          <circle
            cx={hovered && !prefersReduced ? 205 : 197}
            cy="52"
            r="14.5"
            fill="#0B0B0D"
            style={{
              transition: prefersReduced ? 'none' : 'cx 180ms ease-out',
            }}
          />
          <circle
            cx={hovered && !prefersReduced ? 200.5 : 192.5}
            cy="47"
            r="3.6"
            fill="#FAF9F6"
          />
        </g>
      </g>
    </svg>
  );
}

/**
 * MANCHETTE HYBRIDE 6IZQ — Associe Le Signe en Marche directement
 * devant le mot-symbole vectoriel l'assez.
 */
export function LassezMascotWordmark({
  height = 28,
  onDark = false,
  className = '',
}: {
  height?: number;
  onDark?: boolean;
  className?: string;
}) {
  const ink = onDark ? '#FAF9F6' : '#0B0B0D';
  return (
    <div
      className={`inline-flex items-center gap-2.5 select-none ${className}`}
      aria-label="Manchette L'Assez avec mascotte"
    >
      <LassezApostropheWalker
        size={Math.round(height * 1.48)}
        mode="walk"
        onDark={onDark}
      />
      <LassezStandaloneLogo
        height={height}
        inkColor={ink}
        accentColor="#FF1E00"
      />
    </div>
  );
}

/**
 * 05 / MONOGRAMME RUBAN 1:1 (Avatar) — Extrait vectoriel fidèle 6izq "l'a".
 */
export function LassezMonogramAvatar({
  size = 96,
  inverted = false,
  className = '',
}: {
  size?: number;
  inverted?: boolean;
  className?: string;
}) {
  const uid = useId().replace(/:/g, '');
  const clipId = `lassez-mono-clip-${uid}`;

  const bg = inverted ? '#0B0B0D' : '#FAF9F6';
  const fg = inverted ? '#FAF9F6' : '#0B0B0D';

  return (
    <div
      className={`inline-flex flex-col items-center justify-center select-none ${className}`}
      style={{
        width: size,
        height: size,
        borderRadius: Math.round(size * 0.16),
        backgroundColor: bg,
        border: '2px solid #0B0B0D',
        color: fg,
        padding: Math.round(size * 0.12),
      }}
      aria-label="Monogramme 1:1 L'Assez"
    >
      <svg
        width={size * 0.62}
        height={size * 0.54}
        viewBox="0 0 508 455"
        fill="none"
        className="block"
      >
        <defs>
          <clipPath id={clipId}>
            <rect x="0" y="0" width="500" height="455" />
          </clipPath>
        </defs>
        <g clipPath={`url(#${clipId})`}>
          <path d={STANDALONE_MONOGRAM_RIBBON} fill={fg} fillRule="evenodd" />
          <path d={APOSTROPHE_PATH} fill="#FF1E00" fillRule="evenodd" />
        </g>
      </svg>
      <span
        className="font-display font-black tracking-[0.14em] leading-none mt-1"
        style={{ fontSize: Math.max(9, Math.round(size * 0.105)) }}
      >
        L’ASSEZ
      </span>
    </div>
  );
}

/**
 * 06 / FAVICON 16PX & MONOGRAMME L’ — Isole strictement le `l` blanchi
 * et l'apostrophe #FF1E00 de 6izq pour rester lisible en 16×16.
 */
export function LassezFaviconMark({
  size = 56,
  className = '',
}: {
  size?: number;
  className?: string;
}) {
  const uid = useId().replace(/:/g, '');
  const clipId = `lassez-fav-clip-${uid}`;

  return (
    <div
      className={`inline-flex items-center justify-center bg-[#0B0B0D] select-none shrink-0 ${className}`}
      style={{
        width: size,
        height: size,
        borderRadius: Math.round(size * 0.2),
        padding: Math.round(size * 0.16),
      }}
      aria-label="Favicon L'Assez"
    >
      <svg
        width={size * 0.64}
        height={size * 0.68}
        viewBox="-6 -6 246 466"
        fill="none"
        className="block"
      >
        <defs>
          <clipPath id={clipId}>
            <rect x="0" y="0" width="234" height="455" />
          </clipPath>
        </defs>
        <g clipPath={`url(#${clipId})`}>
          <path
            d={STANDALONE_MONOGRAM_RIBBON}
            fill="#FAF9F6"
            fillRule="evenodd"
          />
          <path d={APOSTROPHE_PATH} fill="#FF1E00" fillRule="evenodd" />
        </g>
      </svg>
    </div>
  );
}

/**
 * 03 / CARTOUCHE D'ANGLE & BONNETTE MICRO — Signature vidéo / Studio Audio.
 */
export function LassezMicCartouche({
  logoHeight = 22,
  className = '',
}: {
  logoHeight?: number;
  className?: string;
}) {
  return (
    <div
      className={`inline-flex flex-col bg-[#0B0B0D] select-none shrink-0 overflow-hidden ${className}`}
    >
      <span aria-hidden="true" className="block w-full h-[3.5px] bg-[#FF1E00]" />
      <div className="px-3 py-1.5 flex items-center justify-center">
        <LassezStandaloneLogo
          height={logoHeight}
          inkColor="#FAF9F6"
          accentColor="#FF1E00"
        />
      </div>
    </div>
  );
}

/**
 * 05 / BANDEAU ALERTE ROUGE (BREAKING) — Fond #FF1E00 avec apostrophe noire #0B0B0D.
 */
export function LassezBreakingStrip({
  label = 'ENQUÊTE • EN DIRECT',
  className = '',
}: {
  label?: string;
  className?: string;
}) {
  return (
    <div
      className={`bg-[#FF1E00] text-[#FAF9F6] px-4 py-2.5 flex items-center justify-between gap-4 select-none ${className}`}
    >
      <LassezStandaloneLogo
        height={24}
        inkColor="#FAF9F6"
        accentColor="#0B0B0D"
      />
      <span className="font-display font-bold text-[10px] tracking-[0.14em] uppercase whitespace-nowrap">
        {label}
      </span>
    </div>
  );
}

/**
 * 01 / RUBAN VERTICAL (TRANCHE & MARGINALE) — Pour couvertures PDF, stories & bordures.
 */
export function LassezVerticalSpine({
  height = 108,
  className = '',
}: {
  height?: number;
  className?: string;
}) {
  const logoWidth = Math.round(height * 0.92);
  const logoH = Math.round(logoWidth * (451 / 1584));
  return (
    <div
      className={`inline-flex items-center justify-center gap-2 select-none shrink-0 ${className}`}
      style={{ height }}
      aria-label="Ruban vertical L'Assez"
    >
      <div
        className="flex items-center justify-center shrink-0"
        style={{ width: logoH + 6, height: logoWidth }}
      >
        <div style={{ transform: 'rotate(-90deg)' }}>
          <LassezStandaloneLogo
            height={logoH}
            inkColor="#0B0B0D"
            accentColor="#FF1E00"
          />
        </div>
      </div>
      <span
        aria-hidden="true"
        className="block w-[2px] bg-[#FF1E00]"
        style={{ height: logoWidth }}
      />
    </div>
  );
}

/**
 * 06 / GRILLE DE UNE ÉDITORIALE — Cartouche sombre signature
 * associant le ruban l'assez blanchi à la triade éditoriale.
 */
export function LassezEditorialLockup({
  className = '',
}: {
  className?: string;
}) {
  return (
    <div
      className={`bg-[#0B0B0D] text-[#FAF9F6] px-5 py-4 flex items-center justify-center gap-4 select-none ${className}`}
      style={{
        clipPath:
          'polygon(0 0, calc(100% - 16px) 0, 100% 16px, 100% 100%, 0 100%)',
      }}
    >
      <LassezStandaloneLogo
        height={28}
        inkColor="#FAF9F6"
        accentColor="#FF1E00"
      />
      <span
        aria-hidden="true"
        className="w-[2px] h-9 bg-[#FF1E00] shrink-0"
      />
      <div className="flex flex-col justify-center font-display font-bold text-[10px] leading-[1.3] tracking-[0.14em] text-[#FAF9F6]/90">
        <span>ENQUÊTES</span>
        <span>RÉCIT</span>
        <span>RÉEL</span>
      </div>
    </div>
  );
}
