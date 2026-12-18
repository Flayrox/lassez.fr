'use client';

import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from 'react';
import Link from 'next/link';
import gsap from 'gsap';

export interface HoverCoverItem {
  image: string;
  category: string;
  title: string;
}

interface HoverCoverContextValue {
  showCover: (item: HoverCoverItem, clientX: number, clientY: number) => void;
  moveCover: (clientX: number, clientY: number) => void;
  hideCover: () => void;
}

const HoverCoverContext = createContext<HoverCoverContextValue>({
  showCover: () => {},
  moveCover: () => {},
  hideCover: () => {},
});

export function useHoverCover() {
  return useContext(HoverCoverContext);
}

const CARD_W = 248;
const CARD_EST_H = 210;

function computeClampedPosition(clientX: number, clientY: number) {
  const vw = typeof window !== 'undefined' ? window.innerWidth : 1440;
  const vh = typeof window !== 'undefined' ? window.innerHeight : 900;
  const x = Math.max(16, Math.min(vw - CARD_W - 16, clientX + 20));
  const belowY = clientY + 18;
  const y =
    belowY + CARD_EST_H > vh - 16
      ? Math.max(16, clientY - CARD_EST_H - 16)
      : Math.max(16, belowY);
  return { x, y };
}

/**
 * Aperçu flottant de couverture GPU (GSAP quickTo) inspiré de /da-preview.
 * Désactivé automatiquement sous prefers-reduced-motion ou écrans tactiles (hover: none).
 */
export function HoverCoverProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const boxRef = useRef<HTMLDivElement | null>(null);
  const qxRef = useRef<((v: number) => void) | null>(null);
  const qyRef = useRef<((v: number) => void) | null>(null);
  const enabledRef = useRef(false);
  const [active, setActive] = useState<HoverCoverItem | null>(null);

  useEffect(() => {
    if (typeof window === 'undefined' || !boxRef.current) return;
    const reduced = window.matchMedia(
      '(prefers-reduced-motion: reduce)'
    ).matches;
    const touch = window.matchMedia('(hover: none)').matches;
    if (reduced || touch) {
      enabledRef.current = false;
      return;
    }

    enabledRef.current = true;
    qxRef.current = gsap.quickTo(boxRef.current, 'x', {
      duration: 0.36,
      ease: 'power3.out',
    });
    qyRef.current = gsap.quickTo(boxRef.current, 'y', {
      duration: 0.36,
      ease: 'power3.out',
    });

    const onScrollHide = () => setActive(null);
    window.addEventListener('scroll', onScrollHide, { passive: true });
    return () => {
      window.removeEventListener('scroll', onScrollHide);
      qxRef.current = null;
      qyRef.current = null;
      enabledRef.current = false;
    };
  }, []);

  const showCover = useCallback(
    (item: HoverCoverItem, clientX: number, clientY: number) => {
      if (!enabledRef.current || !boxRef.current) return;
      const { x, y } = computeClampedPosition(clientX, clientY);
      gsap.set(boxRef.current, { x, y });
      setActive(item);
    },
    []
  );

  const moveCover = useCallback((clientX: number, clientY: number) => {
    if (!enabledRef.current || !qxRef.current || !qyRef.current) return;
    const { x, y } = computeClampedPosition(clientX, clientY);
    qxRef.current(x);
    qyRef.current(y);
  }, []);

  const hideCover = useCallback(() => {
    setActive(null);
  }, []);

  return (
    <HoverCoverContext.Provider value={{ showCover, moveCover, hideCover }}>
      {children}

      <div
        ref={boxRef}
        aria-hidden="true"
        className={`hidden md:block pointer-events-none fixed top-0 left-0 z-50 w-[248px] bg-[#0B0B0D] text-[#FAF9F6] overflow-hidden shadow-2xl transition-opacity duration-200 ${
          active ? 'opacity-100' : 'opacity-0'
        }`}
        style={{
          clipPath:
            'polygon(0 0, calc(100% - 16px) 0, 100% 16px, 100% 100%, 0 100%)',
          willChange: 'transform, opacity',
        }}
      >
        <div className="aspect-[16/10] w-full overflow-hidden bg-[#18181B]">
          {active && (
            <img
              src={active.image}
              alt=""
              width={248}
              height={155}
              className="w-full h-full object-cover"
            />
          )}
        </div>
        <div className="px-3.5 py-2.5 space-y-1 border-t border-white/10">
          <div className="text-[10px] font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
            {active?.category ?? ''}
          </div>
          <div className="font-display font-bold text-xs leading-snug text-[#FAF9F6] line-clamp-2">
            {active?.title ?? ''}
          </div>
        </div>
      </div>
    </HoverCoverContext.Provider>
  );
}

/**
 * Lien éditorial inline déclenchant l'aperçu flottant de couverture au survol.
 */
export function InlineArticleHoverLink({
  href,
  title,
  category,
  image,
  children,
}: {
  href: string;
  title: string;
  category: string;
  image: string;
  children: React.ReactNode;
}) {
  const { showCover, moveCover, hideCover } = useHoverCover();

  return (
    <Link
      href={href}
      onPointerEnter={(e) =>
        showCover({ image, category, title }, e.clientX, e.clientY)
      }
      onPointerMove={(e) => moveCover(e.clientX, e.clientY)}
      onPointerLeave={hideCover}
      onFocus={() => hideCover()}
      className="font-semibold text-[#0B0B0D] underline decoration-[#FF1E00] decoration-2 underline-offset-4 hover:text-[#FF1E00] transition-[color] duration-150"
    >
      {children}
      <span aria-hidden="true" className="text-[#FF1E00] ml-0.5 text-[0.9em]">
        ↗
      </span>
    </Link>
  );
}
