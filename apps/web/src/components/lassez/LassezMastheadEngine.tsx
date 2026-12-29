import React, { useEffect, useId, useLayoutEffect, useRef } from 'react';
import {
  APOSTROPHE_PATH,
  buildHeaderClipPathPx,
  buildUnifiedRibbonPath,
  LOGO_VIEW_H,
  LOGO_VIEW_W,
  X_HEIGHT_TOP_Y,
  Z_BOTTOM_BOTTOM_Y,
  Z_BOTTOM_TOP_Y,
} from './mastheadGeometry';

const DESKTOP_OPEN_H = 64;
const DESKTOP_SNAP_H = DESKTOP_OPEN_H;
const MOBILE_OPEN_H = 42;
const MOBILE_SNAP_H = MOBILE_OPEN_H;
export const STEM_OPEN_PX = 10;
const STEM_SNAP_PX = STEM_OPEN_PX;

// Grain papier presse pré-cuit (64×64 monochrome) : zéro re-rastérisation <feTurbulence> par frame
const STATIC_NEWSPRINT_GRAIN_URI =
  "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='64' height='64'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3CfeColorMatrix type='saturate' values='0'/%3E%3C/filter%3E%3Crect width='64' height='64' filter='url(%23n)'/%3E%3C/svg%3E\")";

function lerp(a: number, b: number, t: number): number {
  return a + (b - a) * t;
}

function clamp(v: number, min: number, max: number): number {
  return v < min ? min : v > max ? max : v;
}

export interface MastheadEngineProps {
  isScrolled: boolean;
  isMobile: boolean;
  prefersReduced: boolean | null;
  currentPath?: string;
  logoHovered?: boolean;
  logoPressed?: boolean;
  alcoveRef: React.RefObject<HTMLDivElement | null>;
  signetPhysicsRef: React.RefObject<HTMLDivElement | null>;
  navRowRef: React.RefObject<HTMLDivElement | null>;
  navLinksRef: React.RefObject<HTMLElement | null>;
  logoHitRef: React.RefObject<HTMLAnchorElement | null>;
  zRailDropRef?: React.RefObject<HTMLDivElement | null>;
}

const RAIL_START_X = 1580;

/**
 * L'Assez Single-Path Masthead Engine (100 % GPU / Zéro Layout Thrash) :
 * - Un unique <path> SVG sur 100vw soudant [fût du l + l'assez + rail z] sans couture.
 * - Mesures DOM strictement isolées dans ResizeObserver / resize (jamais dans rAF).
 * - Contraction au scroll pilotée exclusivement par transforms GPU (translate3d / scale).
 * - Ombre profilée constante + trame grain statique mise en cache GPU.
 */
export function LassezMastheadEngine({
  isScrolled,
  isMobile,
  prefersReduced,
  currentPath = '/',
  logoHovered = false,
  logoPressed = false,
  alcoveRef,
  signetPhysicsRef,
  navRowRef,
  navLinksRef,
  logoHitRef,
  zRailDropRef,
}: MastheadEngineProps) {
  const uid = useId().replace(/:/g, '');
  const ceilingClipId = `lassez-ceiling-${uid}`;

  const backdropRef = useRef<HTMLDivElement | null>(null);
  const backdropTintRef = useRef<HTMLDivElement | null>(null);
  const highlightEdgeRef = useRef<HTMLDivElement | null>(null);
  const svgShadowWrapRef = useRef<HTMLDivElement | null>(null);
  const logoGroupRef = useRef<SVGGElement | null>(null);
  const ribbonPathRef = useRef<SVGPathElement | null>(null);
  const progressPathRef = useRef<SVGPathElement | null>(null);
  const haloPathRef = useRef<SVGPathElement | null>(null);

  // Valeurs initiales SSR figées une seule fois (React ne ré-écrase jamais les refs lors des re-renders)
  const ssrRef = useRef<{
    unifiedD: string;
    clipD: string;
    scale: number;
    transform: string;
    strokeWidth: string;
  } | null>(null);
  if (!ssrRef.current) {
    const s = DESKTOP_OPEN_H / LOGO_VIEW_H;
    ssrRef.current = {
      unifiedD: buildUnifiedRibbonPath(-STEM_OPEN_PX / s - 8, 4200),
      clipD: buildHeaderClipPathPx(52, STEM_OPEN_PX, s, 1440),
      scale: s,
      transform: `translate(52, ${STEM_OPEN_PX}) scale(${s.toFixed(6)})`,
      strokeWidth: (2.8 / s).toFixed(2),
    };
  }

  // État mutable haute fréquence du moteur physique (zéro lecture DOM en animation)
  const physRef = useRef({
    p: isScrolled ? 1 : 0,
    lastAppliedP: -999,
    v: 0,
    targetP: isScrolled ? 1 : 0,
    bobY: 0,
    bobV: 0,
    lastScrollY: 0,
    viewportW: 1440,
    logoLeftPx: 52,
    rightUnits: 4200,
    isMobile,
    openScale: DESKTOP_OPEN_H / LOGO_VIEW_H,
    openLogoWidthPx: LOGO_VIEW_W * (DESKTOP_OPEN_H / LOGO_VIEW_H),
    openNavH: STEM_OPEN_PX + Z_BOTTOM_TOP_Y * (DESKTOP_OPEN_H / LOGO_VIEW_H),
    prefersReduced: Boolean(prefersReduced),
    rafId: 0,
    lastTs: 0,
  });

  // GPU pur sur le signet Soutenir (aucun toucher au reste du header)
  const applySignetBobRef = useRef<() => void>(() => {});
  applySignetBobRef.current = () => {
    if (!signetPhysicsRef.current) return;
    const st = physRef.current;
    const bob = st.prefersReduced ? 0 : st.bobY;
    signetPhysicsRef.current.style.transform =
      Math.abs(bob) > 0.02 ? `translate3d(0, ${bob.toFixed(2)}px, 0)` : 'none';
  };

  // Mise à jour géométrique et GPU du masthead (exécutée uniquement si p change ou au resize)
  const applyHeaderGeometryRef = useRef<(force?: boolean) => void>(() => {});
  applyHeaderGeometryRef.current = (force = false) => {
    const st = physRef.current;
    if (!force && Math.abs(st.p - st.lastAppliedP) < 0.0002) {
      return;
    }
    st.lastAppliedP = st.p;

    const p = clamp(st.p, -0.04, 1.04);
    const pVisual = clamp(p, 0, 1);

    const openH = st.isMobile ? MOBILE_OPEN_H : DESKTOP_OPEN_H;
    const snapH = st.isMobile ? MOBILE_SNAP_H : DESKTOP_SNAP_H;
    const wordHeight = lerp(openH, snapH, p);
    const stemExtraPx = lerp(STEM_OPEN_PX, STEM_SNAP_PX, p);
    const scale = wordHeight / LOGO_VIEW_H;

    // -8 unités au-dessus de y=0 puis rasé net par ceilingClipId (y >= 0) -> 0 trait blanc au plafond
    const topUnits = -stemExtraPx / scale - 8;
    const rightUnits = Math.max(
      LOGO_VIEW_W + 60,
      (st.viewportW - st.logoLeftPx) / scale + 16
    );
    st.rightUnits = rightUnits;
    const unifiedD = buildUnifiedRibbonPath(topUnits, rightUnits);
    const clipD = buildHeaderClipPathPx(
      st.logoLeftPx,
      stemExtraPx,
      scale,
      st.viewportW
    );

    if (backdropRef.current) {
      backdropRef.current.style.clipPath = `path('${clipD}')`;
    }
    if (backdropTintRef.current) {
      backdropTintRef.current.style.backgroundColor = '#EDEBE4';
    }
    if (highlightEdgeRef.current) {
      highlightEdgeRef.current.style.opacity = pVisual.toFixed(3);
    }

    if (logoGroupRef.current) {
      logoGroupRef.current.setAttribute(
        'transform',
        `translate(${st.logoLeftPx.toFixed(2)}, ${stemExtraPx.toFixed(2)}) scale(${scale.toFixed(6)})`
      );
    }
    if (ribbonPathRef.current) {
      ribbonPathRef.current.setAttribute('d', unifiedD);
    }
    if (haloPathRef.current) {
      haloPathRef.current.setAttribute('d', unifiedD);
      haloPathRef.current.setAttribute(
        'stroke-width',
        (2.8 / scale).toFixed(2)
      );
      haloPathRef.current.setAttribute(
        'stroke-opacity',
        (pVisual * 0.9).toFixed(3)
      );
    }

    // Transforms GPU purs : 0 mutation marginLeft / height / paddingTop / width pendant l'animation
    const logoWidthPx = LOGO_VIEW_W * scale;
    const navH = stemExtraPx + Z_BOTTOM_TOP_Y * scale;

    if (navRowRef.current) {
      const dy = navH - st.openNavH;
      navRowRef.current.style.transform =
        Math.abs(dy) > 0.05 ? `translate3d(0, ${dy.toFixed(2)}px, 0)` : 'none';
    }
    if (navLinksRef.current) {
      const dx = logoWidthPx - st.openLogoWidthPx;
      navLinksRef.current.style.transform =
        Math.abs(dx) > 0.05 ? `translate3d(${dx.toFixed(2)}px, 0, 0)` : 'none';
    }
    if (logoHitRef.current) {
      const hitScale = scale / st.openScale;
      logoHitRef.current.style.transform =
        Math.abs(hitScale - 1) > 0.0005
          ? `scale(${hitScale.toFixed(5)})`
          : 'none';
    }
    if (zRailDropRef?.current) {
      const zBottomY = stemExtraPx + Z_BOTTOM_BOTTOM_Y * scale - 1;
      zRailDropRef.current.style.transform = `translate3d(0, ${zBottomY.toFixed(2)}px, 0)`;
    }
  };

  // Mesure DOM isolée (exécutée uniquement au montage et sur ResizeObserver / resize)
  const measureLayoutRef = useRef<() => void>(() => {});
  measureLayoutRef.current = () => {
    const st = physRef.current;
    if (typeof window !== 'undefined') {
      const vw = window.innerWidth;
      if (vw > 0) {
        st.viewportW = vw;
        st.isMobile = vw < 768;
      }
    }
    if (alcoveRef.current) {
      const rect = alcoveRef.current.getBoundingClientRect();
      if (rect.right > 0) {
        st.logoLeftPx = rect.right;
      }
    }

    const openH = st.isMobile ? MOBILE_OPEN_H : DESKTOP_OPEN_H;
    const openScale = openH / LOGO_VIEW_H;
    const openLogoWidthPx = LOGO_VIEW_W * openScale;
    const openNavH = STEM_OPEN_PX + Z_BOTTOM_TOP_Y * openScale;
    const openOpticalPadTop = st.isMobile
      ? 10
      : Math.round(STEM_OPEN_PX + X_HEIGHT_TOP_Y * openScale * 0.62);

    st.openScale = openScale;
    st.openLogoWidthPx = openLogoWidthPx;
    st.openNavH = openNavH;

    if (navRowRef.current) {
      navRowRef.current.style.marginLeft = `${openLogoWidthPx.toFixed(1)}px`;
      navRowRef.current.style.height = `${openNavH.toFixed(1)}px`;
      navRowRef.current.style.paddingTop = `${openOpticalPadTop}px`;
      navRowRef.current.style.willChange = 'transform';
    }
    if (navLinksRef.current) {
      navLinksRef.current.style.willChange = 'transform';
    }
    if (logoHitRef.current) {
      logoHitRef.current.style.left = `${st.logoLeftPx.toFixed(1)}px`;
      logoHitRef.current.style.width = `${openLogoWidthPx.toFixed(1)}px`;
      logoHitRef.current.style.height = `${(openH + STEM_OPEN_PX).toFixed(1)}px`;
      logoHitRef.current.style.transformOrigin = 'top left';
      logoHitRef.current.style.willChange = 'transform';
    }
    if (zRailDropRef?.current) {
      zRailDropRef.current.style.willChange = 'transform';
    }

    applyHeaderGeometryRef.current(true);
    applySignetBobRef.current();
  };

  // Boucle de ressort semi-implicite (auto-sleep à 0 % CPU dès convergence)
  const ensureLoopRef = useRef<() => void>(() => {});
  ensureLoopRef.current = () => {
    const st = physRef.current;
    if (st.rafId) return;
    st.lastTs = 0;

    const tick = (ts: number) => {
      const cur = physRef.current;
      const dt = cur.lastTs ? Math.min(0.032, (ts - cur.lastTs) / 1000) : 1 / 60;
      cur.lastTs = ts;

      if (cur.prefersReduced) {
        cur.p = cur.targetP;
        cur.v = 0;
        cur.bobY = 0;
        cur.bobV = 0;
        applyHeaderGeometryRef.current();
        applySignetBobRef.current();
        cur.rafId = 0;
        return;
      }

      const pActive =
        Math.abs(cur.targetP - cur.p) >= 0.0008 || Math.abs(cur.v) >= 0.002;
      if (pActive) {
        const stiffness = 360;
        const damping = 36;
        const force = stiffness * (cur.targetP - cur.p) - damping * cur.v;
        cur.v += force * dt;
        cur.p += cur.v * dt;
      } else {
        cur.p = cur.targetP;
        cur.v = 0;
      }

      const bobActive =
        Math.abs(cur.bobY) >= 0.02 || Math.abs(cur.bobV) >= 0.05;
      if (bobActive) {
        const bobForce = 220 * (0 - cur.bobY) - 22 * cur.bobV;
        cur.bobV += bobForce * dt;
        cur.bobY = clamp(cur.bobY + cur.bobV * dt, -2.5, 2.5);
        applySignetBobRef.current();
      } else if (cur.bobY !== 0 || cur.bobV !== 0) {
        cur.bobY = 0;
        cur.bobV = 0;
        applySignetBobRef.current();
      }

      if (Math.abs(cur.p - cur.lastAppliedP) >= 0.0002) {
        applyHeaderGeometryRef.current();
      }

      const settledP =
        Math.abs(cur.targetP - cur.p) < 0.0008 && Math.abs(cur.v) < 0.002;
      const settledBob =
        Math.abs(cur.bobY) < 0.02 && Math.abs(cur.bobV) < 0.05;

      if (settledP && settledBob) {
        cur.p = cur.targetP;
        cur.v = 0;
        cur.bobY = 0;
        cur.bobV = 0;
        applyHeaderGeometryRef.current();
        applySignetBobRef.current();
        cur.rafId = 0;
      } else {
        cur.rafId = requestAnimationFrame(tick);
      }
    };

    st.rafId = requestAnimationFrame(tick);
  };

  useLayoutEffect(() => {
    const onResize = () => measureLayoutRef.current();
    onResize();
    const ro = new ResizeObserver(onResize);
    if (alcoveRef.current) ro.observe(alcoveRef.current);
    ro.observe(document.documentElement);
    window.addEventListener('resize', onResize, { passive: true });
    return () => {
      ro.disconnect();
      window.removeEventListener('resize', onResize);
    };
  }, [alcoveRef]);

  // Déclenchement du ressort lorsque l'état binaire ou le viewport change
  useEffect(() => {
    const st = physRef.current;
    const viewportChanged = st.isMobile !== isMobile;
    st.isMobile = isMobile;
    st.prefersReduced = Boolean(prefersReduced);
    st.targetP = isScrolled ? 1 : 0;
    if (viewportChanged) {
      measureLayoutRef.current();
    }
    ensureLoopRef.current();
  }, [isScrolled, isMobile, prefersReduced]);

  // Impulsion de micro-inertie au scroll sur le signet uniquement
  useEffect(() => {
    physRef.current.lastScrollY = window.scrollY;
    const onScroll = () => {
      const st = physRef.current;
      const y = window.scrollY;
      const dy = y - st.lastScrollY;
      st.lastScrollY = y;
      if (st.prefersReduced || Math.abs(dy) < 2) return;
      st.bobV = clamp(st.bobV - dy * 0.35, -32, 32);
      ensureLoopRef.current();
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => {
      window.removeEventListener('scroll', onScroll);
      if (physRef.current.rafId) {
        cancelAnimationFrame(physRef.current.rafId);
        physRef.current.rafId = 0;
      }
    };
  }, []);

  // Flux d'encre rouge progressif à l'intérieur du rail du `z` (pages article uniquement)
  useEffect(() => {
    const pathEl = progressPathRef.current;
    if (!pathEl) return;

    let raf = 0;
    const updateProgress = () => {
      raf = 0;
      const target = progressPathRef.current;
      if (!target) return;
      const article = document.querySelector<HTMLElement>('main article');
      if (!article) {
        target.setAttribute('d', '');
        return;
      }
      const rect = article.getBoundingClientRect();
      const startY = Math.max(0, window.scrollY + rect.top - 120);
      const endY = window.scrollY + rect.bottom - window.innerHeight * 0.72;
      const progress =
        endY <= startY
          ? 0
          : clamp((window.scrollY - startY) / (endY - startY), 0, 1);
      const rightUnits = physRef.current.rightUnits;
      if (progress <= 0.002 || rightUnits <= RAIL_START_X + 4) {
        target.setAttribute('d', '');
        return;
      }
      const tipX = lerp(RAIL_START_X, rightUnits, progress);
      const tipTop = Math.min(rightUnits, tipX + 18);
      target.setAttribute(
        'd',
        `M ${RAIL_START_X} ${Z_BOTTOM_TOP_Y} L ${tipTop.toFixed(1)} ${Z_BOTTOM_TOP_Y} L ${tipX.toFixed(1)} ${Z_BOTTOM_BOTTOM_Y} L ${RAIL_START_X} ${Z_BOTTOM_BOTTOM_Y} Z`
      );
    };

    const schedule = () => {
      if (!raf) raf = requestAnimationFrame(updateProgress);
    };

    updateProgress();
    window.addEventListener('scroll', schedule, { passive: true });
    window.addEventListener('resize', schedule, { passive: true });
    return () => {
      window.removeEventListener('scroll', schedule);
      window.removeEventListener('resize', schedule);
      if (raf) cancelAnimationFrame(raf);
    };
  }, [currentPath]);

  const ssr = ssrRef.current;

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 z-0 overflow-visible"
    >
      {/* COUCHE 1 : PAPIER MINÉRAL MAT OPAQUE + TRAME GRAIN STATIQUE */}
      <div
        ref={backdropRef}
        className="absolute top-0 left-0 right-0 h-[120px] overflow-hidden"
        style={{
          clipPath: `path('${ssr.clipD}')`,
          contain: 'layout style',
          willChange: 'transform',
        }}
      >
        <div
          ref={backdropTintRef}
          className="absolute inset-0"
          style={{ backgroundColor: '#EDEBE4' }}
        />
        {/* Tuile grain papier presse mise en cache GPU (64×64 statique) */}
        <div
          className="absolute inset-0 opacity-[0.045] mix-blend-multiply"
          style={{
            backgroundImage: STATIC_NEWSPRINT_GRAIN_URI,
            backgroundRepeat: 'repeat',
            backgroundSize: '64px 64px',
          }}
        />
        {/* Liseré spéculaire supérieur 1px aligné sur le haut de l'apostrophe au scroll */}
        <div
          ref={highlightEdgeRef}
          className="absolute inset-x-0 h-[1px] bg-white/70"
          style={{ top: `${STEM_OPEN_PX}px`, opacity: 0 }}
        />
      </div>

      {/* COUCHE 2 : SVG PLEIN ÉCRAN SINGLE-PATH (l étendu + l'assez + rail z 100vw, 0 couture) */}
      <div
        ref={svgShadowWrapRef}
        className="absolute inset-0 overflow-visible"
        style={{
          filter: 'drop-shadow(0 8px 16px rgba(11, 11, 13, 0.16))',
          contain: 'layout style',
          willChange: 'transform',
        }}
      >
        <svg className="w-full h-[120px] overflow-visible block">
          <defs>
            <clipPath id={ceilingClipId}>
              <rect x="-40" y="0" width="12000" height="400" />
            </clipPath>
          </defs>
          <g clipPath={`url(#${ceilingClipId})`}>
            <g ref={logoGroupRef} transform={ssr.transform}>
              <path
                ref={haloPathRef}
                d={ssr.unifiedD}
                fill="none"
                stroke="#FAF9F6"
                strokeOpacity={0}
                strokeWidth={ssr.strokeWidth}
                strokeLinejoin="round"
              />
              <path
                ref={ribbonPathRef}
                d={ssr.unifiedD}
                fill="#0B0B0D"
                fillRule="evenodd"
              />
              <path
                ref={progressPathRef}
                d=""
                fill="#FF1E00"
              />
              <g
                style={{
                  transformOrigin: '175px 155px',
                  transform: prefersReduced
                    ? 'none'
                    : logoPressed
                      ? 'translate(0px, 8px) rotate(-2deg) scale(1.04, 0.90)'
                      : logoHovered
                        ? 'translate(0px, 2px) rotate(-6deg) scale(1)'
                        : 'translate(0px, 0px) rotate(0deg) scale(1)',
                  transition: prefersReduced
                    ? 'none'
                    : 'transform 240ms cubic-bezier(0.34, 1.56, 0.64, 1)',
                }}
              >
                <path d={APOSTROPHE_PATH} fill="#FF1E00" fillRule="evenodd" />
              </g>
            </g>
          </g>
        </svg>
      </div>
    </div>
  );
}
