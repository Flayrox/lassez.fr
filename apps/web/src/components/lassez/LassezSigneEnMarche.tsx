import React, { useCallback, useEffect, useId, useRef, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import {
  createEngineState,
  MAX_SHARDS,
  setEngineMode,
  setHoverActive,
  stepEngine,
  triggerFlinch,
  triggerInteractiveClick,
  type EngineState,
  type WalkerMode,
} from './mascot/engine';
import { getStaticSignaturePose, sampleModePose } from './mascot/poses';
import {
  applySpringPoseToRefs,
  BACK_SHIN_FOOT_PATH,
  BACK_THIGH_PATH,
  BODY_PATH,
  BODY_PIVOT_X,
  BODY_PIVOT_Y,
  COLORS,
  createRefBag,
  EYE_PUPIL_CX,
  EYE_PUPIL_CY,
  EYE_PUPIL_R,
  EYE_SCLERA_PATH,
  FRONT_SHIN_FOOT_PATH,
  FRONT_THIGH_PATH,
  LEG_BACK_HIP,
  LEG_BACK_KNEE_OFFSET,
  LEG_FRONT_HIP,
  LEG_FRONT_KNEE_OFFSET,
  LOWER_LID_PATH,
  ModeBackdropProps,
  PELVIS_PATH,
  ShardBurstPool,
  SQUASH_PIVOT_X,
  SQUASH_PIVOT_Y,
  UPPER_LID_PATH,
  VIEWBOX,
  type MascotRefBag,
} from './mascot/svgParts';

export type { WalkerMode };

export interface LassezApostropheWalkerProps {
  size?: number;
  mode?: WalkerMode;
  trackPointer?: boolean;
  onDark?: boolean;
  interactive?: boolean;
  scrollReactive?: boolean;
  className?: string;
}

function hashSeed(input: string): number {
  let h = 2166136261;
  for (let i = 0; i < input.length; i++) {
    h ^= input.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return (h >>> 0) || 1337;
}

/**
 * LE SIGNE EN MARCHE — Mascotte constructiviste L'Assez
 * Moteur physique à ressorts harmoniques amortis, jambes articulées 2 segments,
 * paupières découpées (clignements simples/doubles), micro-saccades, suivi du regard,
 * réactivité au défilement et éclats géométriques en pool sans re-render React.
 *
 * Palette stricte : Vermillon #FF1E00, Encre #0B0B0D (pupille toujours noire), Papier #FAF9F6.
 */
export function LassezApostropheWalker({
  size = 96,
  mode = 'idle',
  trackPointer = false,
  onDark = false,
  interactive = false,
  scrollReactive = false,
  className = '',
}: LassezApostropheWalkerProps) {
  const uid = useId().replace(/:/g, '');
  const eyeClipId = `lassez-walker-eye-${uid}`;
  const prefersReduced = useReducedMotion();

  const rootRef = useRef<SVGSVGElement | null>(null);
  const refs = useRef<MascotRefBag>(createRefBag());
  const engineRef = useRef<EngineState | null>(null);
  if (!engineRef.current) {
    engineRef.current = createEngineState(mode, hashSeed(uid));
    const initial = getStaticSignaturePose(mode);
    const sp = engineRef.current.springs;
    sp.bodyX.value = initial.bodyX;
    sp.bodyY.value = initial.bodyY;
    sp.bodyRot.value = initial.bodyRot;
    sp.bodySkew.value = initial.bodySkew;
    sp.squashX.value = initial.squashX;
    sp.squashY.value = initial.squashY;
    sp.hipL.value = initial.hipL;
    sp.kneeL.value = initial.kneeL;
    sp.hipR.value = initial.hipR;
    sp.kneeR.value = initial.kneeR;
    sp.pupilX.value = initial.pupilX;
    sp.pupilY.value = initial.pupilY;
    sp.pupilScale.value = initial.pupilScale;
    sp.eyelidTop.value = initial.eyelidTop;
    sp.eyelidBot.value = initial.eyelidBot;
    sp.eyelidTilt.value = initial.eyelidTilt;
    sp.propTilt.value = initial.propTilt;
    sp.propShift.value = initial.propShift;
    sp.impactEnergy.value = initial.impactEnergy;
    sp.speedLines.value = initial.speedLines;
    sp.alertPulse.value = initial.alertPulse;
  }

  const cachedRectRef = useRef<DOMRect | null>(null);
  const isVisibleRef = useRef(true);
  const isDocVisibleRef = useRef(true);
  const rafIdRef = useRef(0);
  const trackPointerRef = useRef(trackPointer);
  const prefersReducedRef = useRef(Boolean(prefersReduced));
  const onDarkRef = useRef(onDark);

  useEffect(() => {
    trackPointerRef.current = trackPointer;
    prefersReducedRef.current = Boolean(prefersReduced);
    onDarkRef.current = onDark;
  }, [trackPointer, prefersReduced, onDark]);

  // Smooth momentum-preserving mode transitions (never resets springs or tears down rAF)
  useEffect(() => {
    const engine = engineRef.current;
    if (!engine) return;
    setEngineMode(engine, mode);
    if (prefersReduced) {
      applySpringPoseToRefs(refs.current, getStaticSignaturePose(mode), mode);
    }
  }, [mode, prefersReduced]);

  // Pointer gaze, proximity lean & fast-swipe flinch tracking (zero layout thrash)
  useEffect(() => {
    const engine = engineRef.current;
    if (!engine) return;

    if ((!trackPointer && !interactive) || prefersReduced) {
      engine.hasPointerGaze = false;
      engine.gazeTargetX = 0;
      engine.gazeTargetY = 0;
      engine.cursorProximity = 0;
      engine.cursorLocalX = 0;
      return;
    }

    const updateRect = () => {
      if (rootRef.current) {
        cachedRectRef.current = rootRef.current.getBoundingClientRect();
      }
    };

    updateRect();

    let prevX = 0;
    let prevY = 0;
    let prevT = 0;

    const onPointerMove = (e: PointerEvent) => {
      if (!isVisibleRef.current || !isDocVisibleRef.current) return;
      const rect = cachedRectRef.current;
      if (!rect || !rect.width || !rect.height) return;

      const cx = rect.left + rect.width * 0.5;
      const cy = rect.top + rect.height * 0.42;
      const rawDx = e.clientX - cx;
      const rawDy = e.clientY - cy;
      const dist = Math.hypot(rawDx, rawDy);

      // Proximity lean (curious follow when cursor enters 160px aura)
      const prox = Math.max(0, Math.min(1, 1 - dist / 160));
      engine.cursorProximity = prox;
      engine.cursorLocalX = Math.max(-1, Math.min(1, rawDx / Math.max(60, rect.width)));

      // Fast-swipe flinch detection (cursor whips close at >1600 px/s)
      const now = performance.now();
      if (prevT > 0) {
        const dtSec = Math.max(0.008, (now - prevT) / 1000);
        const vx = (e.clientX - prevX) / dtSec;
        const vy = (e.clientY - prevY) / dtSec;
        const speed = Math.hypot(vx, vy);
        if (
          dist < 70 &&
          speed > 1600 &&
          engine.timeMs - engine.lastFlinchAtMs > 1100
        ) {
          triggerFlinch(engine, Math.sign(vx) || 1);
        }
      }
      prevX = e.clientX;
      prevY = e.clientY;
      prevT = now;

      if (trackPointer) {
        const dx = rawDx / Math.max(150, rect.width * 1.45);
        const dy = (e.clientY - (rect.top + rect.height * 0.3)) / Math.max(150, rect.height * 1.45);
        engine.hasPointerGaze = true;
        engine.gazeTargetX = Math.max(-5.8, Math.min(3.6, dx * 6.0));
        engine.gazeTargetY = Math.max(-2.6, Math.min(2.4, dy * 3.4));
      } else {
        engine.hasPointerGaze = false;
      }
    };

    const onPointerLeaveWindow = () => {
      engine.hasPointerGaze = false;
      engine.cursorProximity = 0;
      prevT = 0;
    };

    window.addEventListener('pointermove', onPointerMove, { passive: true });
    window.addEventListener('scroll', updateRect, { passive: true });
    window.addEventListener('resize', updateRect, { passive: true });
    document.addEventListener('mouseleave', onPointerLeaveWindow);

    return () => {
      window.removeEventListener('pointermove', onPointerMove);
      window.removeEventListener('scroll', updateRect);
      window.removeEventListener('resize', updateRect);
      document.removeEventListener('mouseleave', onPointerLeaveWindow);
    };
  }, [trackPointer, interactive, prefersReduced]);

  // Optional scroll-velocity reactivity (leans body forward & boosts cadence briefly)
  useEffect(() => {
    const engine = engineRef.current;
    if (!engine || !scrollReactive || prefersReduced) {
      if (engine) engine.scrollVelocity = 0;
      return;
    }

    let lastY = window.scrollY;
    let lastT = performance.now();

    const onScroll = () => {
      const now = performance.now();
      const dt = Math.max(0.016, (now - lastT) / 1000);
      const dy = window.scrollY - lastY;
      lastY = window.scrollY;
      lastT = now;

      const normalized = Math.max(-1.6, Math.min(1.6, dy / (dt * 1100)));
      engine.scrollVelocity =
        engine.scrollVelocity * 0.45 + normalized * 0.55;
    };

    window.addEventListener('scroll', onScroll, { passive: true });
    return () => {
      window.removeEventListener('scroll', onScroll);
    };
  }, [scrollReactive, prefersReduced]);

  // Main 60/120fps rAF loop — direct DOM attribute updates, zero React setState
  useEffect(() => {
    const engine = engineRef.current;
    if (!engine) return;

    const flushShards = () => {
      const inkHex = onDarkRef.current ? COLORS.paper : COLORS.ink;
      for (let i = 0; i < MAX_SHARDS; i++) {
        const el = refs.current.shards[i];
        if (!el) continue;
        const s = engine.shards[i];
        if (!s.active) {
          el.setAttribute('opacity', '0');
          continue;
        }
        const progress = s.life / s.maxLife;
        const fade = progress < 0.7 ? 1 : Math.max(0, 1 - (progress - 0.7) / 0.3);
        const curScale = s.scale * (1 - progress * 0.25);
        el.setAttribute(
          'transform',
          `translate(${s.x.toFixed(2)} ${s.y.toFixed(2)}) rotate(${s.rot.toFixed(1)}) scale(${curScale.toFixed(2)})`
        );
        el.setAttribute('fill', s.tone === 'red' ? COLORS.vermilion : inkHex);
        el.setAttribute('opacity', fade.toFixed(2));
      }
    };

    if (prefersReduced) {
      applySpringPoseToRefs(refs.current, getStaticSignaturePose(engine.mode), engine.mode);
      flushShards();
      return;
    }

    const tick = (ts: number) => {
      if (!isVisibleRef.current || !isDocVisibleRef.current) {
        rafIdRef.current = 0;
        engine.lastTs = 0;
        return;
      }

      const dt = engine.lastTs
        ? Math.min(0.032, (ts - engine.lastTs) / 1000)
        : 1 / 60;
      engine.lastTs = ts;

      const target = sampleModePose(engine, dt);
      const sp = stepEngine(engine, target, dt);

      applySpringPoseToRefs(
        refs.current,
        {
          bodyX: sp.bodyX.value,
          bodyY: sp.bodyY.value,
          bodyRot: sp.bodyRot.value,
          bodySkew: sp.bodySkew.value,
          squashX: sp.squashX.value,
          squashY: sp.squashY.value,
          hipL: sp.hipL.value,
          kneeL: sp.kneeL.value,
          hipR: sp.hipR.value,
          kneeR: sp.kneeR.value,
          pupilX: sp.pupilX.value,
          pupilY: sp.pupilY.value,
          pupilScale: sp.pupilScale.value,
          eyelidTop: sp.eyelidTop.value,
          eyelidBot: sp.eyelidBot.value,
          eyelidTilt: sp.eyelidTilt.value,
          propTilt: sp.propTilt.value,
          propShift: sp.propShift.value,
          impactEnergy: sp.impactEnergy.value,
          speedLines: sp.speedLines.value,
          alertPulse: sp.alertPulse.value,
        },
        engine.mode
      );
      flushShards();

      rafIdRef.current = requestAnimationFrame(tick);
    };

    const startLoop = () => {
      if (!rafIdRef.current && isVisibleRef.current && isDocVisibleRef.current) {
        engine.lastTs = 0;
        rafIdRef.current = requestAnimationFrame(tick);
      }
    };

    const stopLoop = () => {
      if (rafIdRef.current) {
        cancelAnimationFrame(rafIdRef.current);
        rafIdRef.current = 0;
      }
    };

    const onVisibilityChange = () => {
      isDocVisibleRef.current = document.visibilityState !== 'hidden';
      if (isDocVisibleRef.current) {
        startLoop();
      } else {
        stopLoop();
      }
    };
    isDocVisibleRef.current =
      typeof document === 'undefined' || document.visibilityState !== 'hidden';
    document.addEventListener('visibilitychange', onVisibilityChange);

    const svgEl = rootRef.current;
    let observer: IntersectionObserver | null = null;
    if (svgEl && typeof IntersectionObserver !== 'undefined') {
      observer = new IntersectionObserver(
        (entries) => {
          const entry = entries[0];
          const visible = Boolean(entry?.isIntersecting);
          isVisibleRef.current = visible;
          if (visible) {
            cachedRectRef.current = entry.boundingClientRect;
            startLoop();
          } else {
            stopLoop();
          }
        },
        { threshold: 0.01 }
      );
      observer.observe(svgEl);
    } else {
      isVisibleRef.current = true;
      startLoop();
    }

    return () => {
      document.removeEventListener('visibilitychange', onVisibilityChange);
      observer?.disconnect();
      stopLoop();
    };
  }, [prefersReduced]);

  const fireImpulse = useCallback(() => {
    const engine = engineRef.current;
    if (!engine || prefersReducedRef.current) return;
    triggerInteractiveClick(engine);
  }, []);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent<SVGSVGElement>) => {
      if (!interactive) return;
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        fireImpulse();
      }
    },
    [interactive, fireImpulse]
  );

  const handlePointerEnter = useCallback(() => {
    if (!interactive || prefersReducedRef.current || !engineRef.current) return;
    setHoverActive(engineRef.current, true);
  }, [interactive]);

  const handlePointerLeave = useCallback(() => {
    if (!interactive || !engineRef.current) return;
    setHoverActive(engineRef.current, false);
  }, [interactive]);

  // SSR/initial hydration signature pose (zero flash before rAF tick 1)
  const initPose = getStaticSignaturePose(mode);
  const ink = onDark ? COLORS.paper : COLORS.ink;
  const shadowFill = onDark
    ? 'rgba(255, 255, 255, 0.16)'
    : 'rgba(11, 11, 13, 0.14)';
  const showShadow =
    mode === 'idle' || mode === 'walk' || mode === 'celebrate' || mode === 'sprint';

  const initBodyTransform = `translate(${initPose.bodyX.toFixed(2)} ${initPose.bodyY.toFixed(2)}) translate(${SQUASH_PIVOT_X} ${SQUASH_PIVOT_Y}) skewX(${initPose.bodySkew.toFixed(2)}) scale(${initPose.squashX.toFixed(3)} ${initPose.squashY.toFixed(3)}) translate(${-SQUASH_PIVOT_X} ${-SQUASH_PIVOT_Y}) rotate(${initPose.bodyRot.toFixed(2)} ${BODY_PIVOT_X} ${BODY_PIVOT_Y})`;
  const initBackThigh = `translate(${LEG_BACK_HIP.x} ${LEG_BACK_HIP.y}) rotate(${initPose.hipL.toFixed(2)})`;
  const initBackShin = `translate(${LEG_BACK_KNEE_OFFSET.x} ${LEG_BACK_KNEE_OFFSET.y}) rotate(${Math.max(0, initPose.kneeL).toFixed(2)})`;
  const initFrontThigh = `translate(${LEG_FRONT_HIP.x} ${LEG_FRONT_HIP.y}) rotate(${initPose.hipR.toFixed(2)})`;
  const initFrontShin = `translate(${LEG_FRONT_KNEE_OFFSET.x} ${LEG_FRONT_KNEE_OFFSET.y}) rotate(${Math.max(0, initPose.kneeR).toFixed(2)})`;
  const initPupil = `translate(${(EYE_PUPIL_CX + initPose.pupilX).toFixed(2)} ${(EYE_PUPIL_CY + initPose.pupilY).toFixed(2)}) scale(${initPose.pupilScale.toFixed(3)}) translate(${-EYE_PUPIL_CX} ${-EYE_PUPIL_CY})`;
  const initUpperLidTy = Math.max(-2, Math.min(22, initPose.eyelidTop * 19.5));
  const initUpperTilt = Math.max(-15, Math.min(12, initPose.eyelidTilt));
  const initLowerLidTy = Math.max(0, Math.min(12, initPose.eyelidBot * 16.0));

  return (
    <svg
      ref={rootRef}
      width={size}
      height={size}
      viewBox={VIEWBOX}
      fill="none"
      role={interactive ? 'button' : undefined}
      tabIndex={interactive ? 0 : undefined}
      aria-label={interactive ? "Mascotte L'Assez — cliquer pour animer" : undefined}
      aria-hidden={interactive ? undefined : true}
      focusable={interactive ? true : false}
      onClick={interactive ? fireImpulse : undefined}
      onKeyDown={interactive ? handleKeyDown : undefined}
      onPointerEnter={interactive ? handlePointerEnter : undefined}
      onPointerLeave={interactive ? handlePointerLeave : undefined}
      data-mode={mode}
      className={`block shrink-0 select-none overflow-visible ${
        interactive
          ? 'cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-[#FF1E00]'
          : ''
      } ${className}`}
    >
      <defs>
        <clipPath id={eyeClipId}>
          <path d={EYE_SCLERA_PATH} />
        </clipPath>
      </defs>

      <ModeBackdropProps mode={mode} ink={ink} refs={refs} initialPropTilt={initPose.propTilt} />

      {showShadow && (
        <ellipse
          ref={(el) => {
            refs.current.shadowEllipse = el;
          }}
          cx={(61 + initPose.bodyX * 0.72).toFixed(2)}
          cy="122"
          rx="24"
          ry="3.6"
          fill={shadowFill}
        />
      )}

      {/* Articulated character group */}
      <g
        ref={(el) => {
          refs.current.bodyGroup = el;
        }}
        transform={initBodyTransform}
      >
        {mode === 'alert' && (
          <g
            ref={(el) => {
              refs.current.alertPack = el;
            }}
          >
            <rect x="18" y="13" width="12.5" height="48" fill={COLORS.vermilion} />
            <rect x="18" y="68" width="12.5" height="12.5" fill={COLORS.vermilion} />
            <path
              d="M 30.5 19 L 36.5 19 L 36.5 55 L 30.5 55"
              stroke={ink}
              strokeWidth="3.2"
              fill="none"
            />
          </g>
        )}

        {/* Back articulated leg (thigh -> knee -> shin/boot) */}
        <g
          ref={(el) => {
            refs.current.backThigh = el;
          }}
          transform={initBackThigh}
        >
          <path d={BACK_THIGH_PATH} fill={ink} />
          <g
            ref={(el) => {
              refs.current.backShin = el;
            }}
            transform={initBackShin}
          >
            <path d={BACK_SHIN_FOOT_PATH} fill={ink} />
          </g>
        </g>

        {/* Front articulated leg (thigh -> knee -> shin/boot) */}
        <g
          ref={(el) => {
            refs.current.frontThigh = el;
          }}
          transform={initFrontThigh}
        >
          <path d={FRONT_THIGH_PATH} fill={ink} />
          <g
            ref={(el) => {
              refs.current.frontShin = el;
            }}
            transform={initFrontShin}
          >
            <path d={FRONT_SHIN_FOOT_PATH} fill={ink} />
          </g>
        </g>

        {/* Structural pelvis wedge */}
        <path d={PELVIS_PATH} fill={ink} />

        {/* Iconic Apostrophe torso (#FF1E00) */}
        <path d={BODY_PATH} fill={COLORS.vermilion} />

        {/* Slanted constructivist eye cutout (#FAF9F6), BLACK pupil (#0B0B0D) & articulated shutters */}
        <g>
          <path d={EYE_SCLERA_PATH} fill={COLORS.paper} />
          <g clipPath={`url(#${eyeClipId})`}>
            <g
              ref={(el) => {
                refs.current.pupilGroup = el;
              }}
              transform={initPupil}
            >
              {/* Pupil MUST ALWAYS remain crisp ink black #0B0B0D */}
              <circle
                cx={EYE_PUPIL_CX}
                cy={EYE_PUPIL_CY}
                r={EYE_PUPIL_R}
                fill={COLORS.ink}
              />
              {/* Razor-sharp angled geometric specular notch */}
              <polygon
                points="64.2,35.8 66.2,36.8 65.2,38.7 63.2,37.7"
                fill={COLORS.paper}
              />
            </g>

            {/* Movable vermilion upper eyelid shutter */}
            <path
              ref={(el) => {
                refs.current.upperLid = el;
              }}
              d={UPPER_LID_PATH}
              fill={COLORS.vermilion}
              transform={`translate(0 ${initUpperLidTy.toFixed(2)}) rotate(${initUpperTilt} 64 34)`}
            />

            {/* Movable vermilion lower eyelid shutter */}
            <path
              ref={(el) => {
                refs.current.lowerLid = el;
              }}
              d={LOWER_LID_PATH}
              fill={COLORS.vermilion}
              transform={`translate(0 ${(-initLowerLidTy).toFixed(2)})`}
            />
          </g>
        </g>
      </g>

      {/* Pooled world-space geometric impact/celebration shards */}
      <ShardBurstPool ink={ink} refs={refs} />
    </svg>
  );
}

const STAGE_MODES: ReadonlyArray<{ id: WalkerMode; label: string }> = [
  { id: 'idle', label: 'Veille' },
  { id: 'walk', label: 'Marche' },
  { id: 'sprint', label: 'Course' },
  { id: 'push', label: 'Effort' },
  { id: 'kick', label: 'Impact' },
  { id: 'alert', label: 'Alerte' },
  { id: 'squint', label: 'Scrutin' },
  { id: 'celebrate', label: 'Élan' },
];

export interface LassezMascotStageProps {
  initialMode?: WalkerMode;
  size?: number;
  onDark?: boolean;
  showControls?: boolean;
  showCaption?: boolean;
  caption?: string;
  trackPointer?: boolean;
  scrollReactive?: boolean;
  className?: string;
}

/**
 * Minimal constructivist showcase stage for Le Signe en Marche.
 * Crisp hairline baseline, zero rounded slop, optional French editorial mode controls.
 */
export function LassezMascotStage({
  initialMode = 'idle',
  size = 132,
  onDark = false,
  showControls = true,
  showCaption = true,
  caption = 'Le Signe en Marche',
  trackPointer = true,
  scrollReactive = false,
  className = '',
}: LassezMascotStageProps) {
  const [activeMode, setActiveMode] = useState<WalkerMode>(initialMode);

  useEffect(() => {
    setActiveMode(initialMode);
  }, [initialMode]);

  const surface = onDark
    ? 'bg-[#0B0B0D] text-[#FAF9F6] border-[#FAF9F6]/20'
    : 'bg-[#FAF9F6] text-[#0B0B0D] border-[#0B0B0D]';
  const baselineColor = onDark ? 'bg-[#FAF9F6]/25' : 'bg-[#0B0B0D]';
  const inactiveBtn = onDark
    ? 'text-[#FAF9F6]/70 border-[#FAF9F6]/20 hover:text-[#FAF9F6] hover:border-[#FAF9F6]'
    : 'text-[#0B0B0D]/70 border-[#0B0B0D]/25 hover:text-[#0B0B0D] hover:border-[#0B0B0D]';

  return (
    <div
      className={`border p-5 sm:p-6 ${surface} ${className}`}
      data-mascot-stage={activeMode}
    >
      <div className="relative flex min-h-[168px] items-end justify-center pb-3">
        <LassezApostropheWalker
          size={size}
          mode={activeMode}
          trackPointer={trackPointer}
          onDark={onDark}
          interactive
          scrollReactive={scrollReactive}
        />
        <span
          aria-hidden="true"
          className={`pointer-events-none absolute inset-x-0 bottom-0 h-px ${baselineColor}`}
        />
      </div>

      {showCaption && (
        <div className="mt-3 flex items-baseline justify-between gap-4 font-mono text-[11px] uppercase tracking-[0.14em]">
          <span className="font-semibold">{caption}</span>
          <span className="opacity-60">
            {STAGE_MODES.find((m) => m.id === activeMode)?.label ?? activeMode}
          </span>
        </div>
      )}

      {showControls && (
        <div
          className="mt-4 flex flex-wrap gap-1.5"
          role="group"
          aria-label="Postures de la mascotte"
        >
          {STAGE_MODES.map((m) => {
            const active = m.id === activeMode;
            return (
              <button
                key={m.id}
                type="button"
                onClick={() => setActiveMode(m.id)}
                aria-pressed={active}
                className={`cursor-pointer border px-2.5 py-1 font-mono text-[10px] uppercase tracking-[0.12em] transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#FF1E00] ${
                  active
                    ? 'border-[#FF1E00] bg-[#FF1E00] text-[#FAF9F6]'
                    : inactiveBtn
                }`}
              >
                {m.label}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
