/**
 * LE SIGNE EN MARCHE — Constructivist SVG Geometry & Pooled Ref Parts
 * Strict brand DA:
 * - Vermilion #FF1E00 (apostrophe body, eyelid shutters, exclamation bar, red shards)
 * - Ink #0B0B0D (legs, boots, BLACK pupil, structural props) — Paper #FAF9F6 on dark surfaces
 * - Paper #FAF9F6 (slanted cut-out eye sclera, razor specular notch inside black pupil)
 * Note: The pupil inside the white sclera is ALWAYS #0B0B0D even when onDark is true.
 */

import React from 'react';
import { MAX_SHARDS, type ShardKind, type WalkerMode } from './engine';

export const VIEWBOX = '0 0 132 132';
export const VIEWBOX_SIZE = 132;
export const GROUND_Y = 120;
export const BODY_PIVOT_X = 60;
export const BODY_PIVOT_Y = 70;
export const SQUASH_PIVOT_X = 60;
export const SQUASH_PIVOT_Y = 118;

/** Brand palette constants */
export const COLORS = {
  vermilion: '#FF1E00',
  ink: '#0B0B0D',
  paper: '#FAF9F6',
} as const;

/** Iconic L'Assez constructivist apostrophe torso polygon (#FF1E00). */
export const BODY_PATH = 'M 38 15 L 82 15 L 82 59 L 38 93 L 51 64 L 38 64 Z';

/** Structural pelvis wedge joining back and front hip pivots. */
export const PELVIS_PATH = 'M 39 88 L 73 61 L 78 70 L 45 91 Z';

/** Slanted cut-out eye sclera polygon (#FAF9F6). */
export const EYE_SCLERA_PATH = 'M 48 27 L 78 36 L 77 48 L 54 48 Z';

/** Eye geometry constants for eyelids & pupil placement. */
export const EYE_PUPIL_CX = 66.5;
export const EYE_PUPIL_CY = 39.2;
export const EYE_PUPIL_R = 6.2;

/** Sharp geometric upper eyelid shutter (slides downward inside eye clipPath). */
export const UPPER_LID_PATH = 'M 44 2 L 84 14 L 84 37.5 L 44 25.5 Z';

/** Sharp geometric lower eyelid shutter (slides upward inside eye clipPath). */
export const LOWER_LID_PATH = 'M 44 47.5 L 84 47.5 L 84 68 L 44 68 Z';

/** 2-segment leg pivots (local body space). */
export const LEG_BACK_HIP = { x: 51, y: 79 } as const;
export const LEG_BACK_KNEE_OFFSET = { x: 0, y: 19 } as const;

export const LEG_FRONT_HIP = { x: 67, y: 70 } as const;
export const LEG_FRONT_KNEE_OFFSET = { x: 0, y: 23 } as const;

/**
 * Chamfered constructivist thigh polygons (joint overlaps prevent seams at any bend angle).
 */
export const BACK_THIGH_PATH =
  'M -7 0 L -2 -4 L 5.5 -4 L 8.2 1 L 5.4 19.5 L 3.4 22.2 L -3.4 22.2 L -5.4 19 Z';
export const BACK_SHIN_FOOT_PATH =
  'M -4.8 0 L -2.8 -2.8 L 3.2 -2.8 L 5 0.5 L 4.4 16.2 L 13 18.6 L 10.8 22.4 L -5.5 21.6 L -5 16 Z';

export const FRONT_THIGH_PATH =
  'M -8 0 L -3 -5 L 6.2 -5 L 9.2 1 L 6.4 23 L 3.8 26.2 L -3.8 26.2 L -6 22.5 Z';
export const FRONT_SHIN_FOOT_PATH =
  'M -5.8 0 L -3.4 -3 L 3.8 -3 L 5.8 0.5 L 5.4 19.5 L 15.2 22.4 L 12.8 27 L -6.2 26 L -5.8 20 Z';

/** Pooled shard geometry points centered around (0, 0). */
export const SHARD_POINTS: Record<ShardKind, string> = {
  tri: '-4.2,-2.2 5.2,0 -2.6,3.4',
  slash: '-6.4,-1.0 6.4,-0.3 5.2,1.1 -6.4,0.6',
  diamond: '0,-4.4 3.2,0 0,4.4 -3.2,0',
};

/**
 * Computes the flexing vertical kick barrier SVG path string.
 * Straight when propTilt = 0; bows dynamically from the impact height (y=66) when struck.
 */
export function buildKickBarrierPath(propTiltDeg: number): string {
  const flex = propTiltDeg * 1.45;
  const topX = 112 + flex * 0.72;
  const midX = 107.2 + flex * 1.15;
  const baseX = 102.5;
  return `M ${baseX.toFixed(2)} 118 L ${midX.toFixed(2)} 66 L ${topX.toFixed(2)} 22`;
}

export interface MascotRefBag {
  bodyGroup: SVGElement | null;
  backThigh: SVGElement | null;
  backShin: SVGElement | null;
  frontThigh: SVGElement | null;
  frontShin: SVGElement | null;
  pupilGroup: SVGElement | null;
  upperLid: SVGElement | null;
  lowerLid: SVGElement | null;
  shadowEllipse: SVGElement | null;
  kickBarrier: SVGPathElement | null;
  pushWall: SVGRectElement | null;
  pushSparks: SVGGElement | null;
  alertPack: SVGGElement | null;
  speedLines: SVGGElement | null;
  squintTicks: SVGGElement | null;
  shards: Array<SVGPolygonElement | null>;
}

export function createRefBag(): MascotRefBag {
  return {
    bodyGroup: null,
    backThigh: null,
    backShin: null,
    frontThigh: null,
    frontShin: null,
    pupilGroup: null,
    upperLid: null,
    lowerLid: null,
    shadowEllipse: null,
    kickBarrier: null,
    pushWall: null,
    pushSparks: null,
    alertPack: null,
    speedLines: null,
    squintTicks: null,
    shards: new Array<SVGPolygonElement | null>(MAX_SHARDS).fill(null),
  };
}

/**
 * Writes the solved spring state directly to SVG DOM attributes — zero React re-renders.
 */
export function applySpringPoseToRefs(
  refs: MascotRefBag,
  pose: {
    bodyX: number;
    bodyY: number;
    bodyRot: number;
    bodySkew: number;
    squashX: number;
    squashY: number;
    hipL: number;
    kneeL: number;
    hipR: number;
    kneeR: number;
    pupilX: number;
    pupilY: number;
    pupilScale: number;
    eyelidTop: number;
    eyelidBot: number;
    eyelidTilt: number;
    propTilt: number;
    propShift: number;
    impactEnergy: number;
    speedLines: number;
    alertPulse: number;
  },
  _mode: WalkerMode
): void {
  if (refs.bodyGroup) {
    refs.bodyGroup.setAttribute(
      'transform',
      `translate(${pose.bodyX.toFixed(2)} ${pose.bodyY.toFixed(2)}) translate(${SQUASH_PIVOT_X} ${SQUASH_PIVOT_Y}) skewX(${pose.bodySkew.toFixed(2)}) scale(${pose.squashX.toFixed(3)} ${pose.squashY.toFixed(3)}) translate(${-SQUASH_PIVOT_X} ${-SQUASH_PIVOT_Y}) rotate(${pose.bodyRot.toFixed(2)} ${BODY_PIVOT_X} ${BODY_PIVOT_Y})`
    );
  }

  if (refs.backThigh) {
    refs.backThigh.setAttribute(
      'transform',
      `translate(${LEG_BACK_HIP.x} ${LEG_BACK_HIP.y}) rotate(${pose.hipL.toFixed(2)})`
    );
  }
  if (refs.backShin) {
    refs.backShin.setAttribute(
      'transform',
      `translate(${LEG_BACK_KNEE_OFFSET.x} ${LEG_BACK_KNEE_OFFSET.y}) rotate(${Math.max(0, pose.kneeL).toFixed(2)})`
    );
  }

  if (refs.frontThigh) {
    refs.frontThigh.setAttribute(
      'transform',
      `translate(${LEG_FRONT_HIP.x} ${LEG_FRONT_HIP.y}) rotate(${pose.hipR.toFixed(2)})`
    );
  }
  if (refs.frontShin) {
    refs.frontShin.setAttribute(
      'transform',
      `translate(${LEG_FRONT_KNEE_OFFSET.x} ${LEG_FRONT_KNEE_OFFSET.y}) rotate(${Math.max(0, pose.kneeR).toFixed(2)})`
    );
  }

  if (refs.pupilGroup) {
    refs.pupilGroup.setAttribute(
      'transform',
      `translate(${(EYE_PUPIL_CX + pose.pupilX).toFixed(2)} ${(EYE_PUPIL_CY + pose.pupilY).toFixed(2)}) scale(${pose.pupilScale.toFixed(3)}) translate(${-EYE_PUPIL_CX} ${-EYE_PUPIL_CY})`
    );
  }

  // Eyelid shutter translations slice cleanly inside the clipped slanted eye polygon
  if (refs.upperLid) {
    const ty = Math.max(-2, Math.min(22, pose.eyelidTop * 19.5));
    const tiltDeg = Math.max(-15, Math.min(12, pose.eyelidTilt));
    refs.upperLid.setAttribute(
      'transform',
      `translate(0 ${ty.toFixed(2)}) rotate(${tiltDeg.toFixed(2)} 64 34)`
    );
  }
  if (refs.lowerLid) {
    const ty = Math.max(0, Math.min(12, pose.eyelidBot * 16.0));
    refs.lowerLid.setAttribute(
      'transform',
      `translate(0 ${(-ty).toFixed(2)})`
    );
  }

  // Elevation-driven ground shadow (shrinks & softens opacity when airborne)
  if (refs.shadowEllipse) {
    const altitude = Math.max(0, -pose.bodyY);
    const scaleX = Math.max(0.45, Math.min(1.22, pose.squashX * (1 - altitude * 0.022)));
    const opacity = Math.max(0.28, 1 - altitude * 0.032);
    refs.shadowEllipse.setAttribute('rx', (24 * scaleX).toFixed(2));
    refs.shadowEllipse.setAttribute('cx', (61 + pose.bodyX * 0.72).toFixed(2));
    refs.shadowEllipse.setAttribute('opacity', opacity.toFixed(2));
  }

  if (refs.kickBarrier) {
    refs.kickBarrier.setAttribute('d', buildKickBarrierPath(pose.propTilt));
  }

  if (refs.pushWall) {
    refs.pushWall.setAttribute(
      'transform',
      `translate(${pose.propShift.toFixed(2)} 0)`
    );
  }

  if (refs.pushSparks) {
    const op = Math.max(0, Math.min(1, pose.impactEnergy * 1.1));
    refs.pushSparks.setAttribute('opacity', op.toFixed(2));
    refs.pushSparks.setAttribute(
      'transform',
      `translate(${(pose.propShift * 0.9).toFixed(2)} 0)`
    );
  }

  if (refs.alertPack) {
    const pulseScale = 1 + pose.alertPulse * 0.08;
    refs.alertPack.setAttribute(
      'transform',
      `translate(26 48) scale(${pulseScale.toFixed(3)}) translate(-26 -48) translate(0 ${(-pose.propShift).toFixed(2)}) rotate(${(pose.propTilt * 0.45).toFixed(2)} 26 52)`
    );
  }

  if (refs.speedLines) {
    const op = Math.max(0, Math.min(1, pose.speedLines));
    refs.speedLines.setAttribute('opacity', op.toFixed(2));
    refs.speedLines.setAttribute(
      'transform',
      `translate(${(pose.propShift * 3.5).toFixed(2)} 0)`
    );
  }

  if (refs.squintTicks) {
    const spread = pose.propTilt * 0.7;
    refs.squintTicks.setAttribute(
      'transform',
      `translate(${(spread * 0.5).toFixed(2)} 0)`
    );
  }
}

/**
 * Renders the static structural props for each mode (zero circular stamps!).
 */
export function ModeBackdropProps({
  mode,
  ink,
  refs,
  initialPropTilt = 0,
}: {
  mode: WalkerMode;
  ink: string;
  refs: React.MutableRefObject<MascotRefBag>;
  initialPropTilt?: number;
}) {
  return (
    <>
      {mode === 'squint' && (
        <g ref={(el) => { refs.current.squintTicks = el; }}>
          {/* Razor constructivist corner ticks — sharp open editorial framing (never a circle) */}
          <path
            d="M 22 30 L 22 18 L 34 18"
            stroke={ink}
            strokeWidth="2.8"
            fill="none"
          />
          <path
            d="M 110 92 L 110 104 L 98 104"
            stroke={ink}
            strokeWidth="2.8"
            fill="none"
          />
          <line x1="20" y1="119" x2="112" y2="119" stroke={ink} strokeWidth="2.4" />
        </g>
      )}

      {mode === 'sprint' && (
        <>
          <line x1="14" y1="119" x2="118" y2="119" stroke={ink} strokeWidth="4" />
          <g ref={(el) => { refs.current.speedLines = el; }} opacity="0.85">
            <polygon points="8,36 33,34 31,38 12,39" fill={COLORS.vermilion} />
            <polygon points="2,54 27,52 25,56 7,57" fill={ink} />
            <polygon points="10,72 31,70 29,73 14,74" fill={COLORS.vermilion} />
          </g>
        </>
      )}

      {mode === 'alert' && (
        <line x1="18" y1="119" x2="116" y2="119" stroke={ink} strokeWidth="3.2" />
      )}

      {mode === 'push' && (
        <>
          <line x1="14" y1="119" x2="118" y2="119" stroke={ink} strokeWidth="3.2" />
          <rect
            ref={(el) => { refs.current.pushWall = el; }}
            x="88"
            y="14"
            width="20"
            height="105"
            fill={ink}
          />
          <g ref={(el) => { refs.current.pushSparks = el; }} opacity="0">
            <polygon points="84,26 75,20 77,25" fill={COLORS.vermilion} />
            <polygon points="85,40 76,43 79,47" fill={COLORS.vermilion} />
          </g>
        </>
      )}

      {mode === 'kick' && (
        <>
          <line x1="14" y1="119" x2="118" y2="119" stroke={ink} strokeWidth="3.2" />
          <path
            ref={(el) => { refs.current.kickBarrier = el; }}
            d={buildKickBarrierPath(initialPropTilt)}
            stroke={ink}
            strokeWidth="4.6"
            strokeLinecap="square"
            fill="none"
          />
        </>
      )}
    </>
  );
}

/**
 * Pooled world-space geometric burst shard elements.
 */
export function ShardBurstPool({
  ink,
  refs,
}: {
  ink: string;
  refs: React.MutableRefObject<MascotRefBag>;
}) {
  return (
    <g aria-hidden="true">
      {Array.from({ length: MAX_SHARDS }, (_, i) => {
        const kind: ShardKind = i % 3 === 0 ? 'tri' : i % 3 === 1 ? 'slash' : 'diamond';
        const initialTone = i % 2 === 0 ? COLORS.vermilion : ink;
        return (
          <polygon
            key={i}
            ref={(el) => { refs.current.shards[i] = el; }}
            points={SHARD_POINTS[kind]}
            fill={initialTone}
            opacity="0"
          />
        );
      })}
    </g>
  );
}
