import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from 'react';
import { DEFAULT_FALLBACK_IMAGE } from '@/lib/site-helpers';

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
 * Aperçu flottant de couverture GPU (lerp requestAnimationFrame natif, zéro GSAP).
 * Désactivé automatiquement sous prefers-reduced-motion ou écrans tactiles (hover: none).
 */
export function HoverCoverProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  const boxRef = useRef<HTMLDivElement | null>(null);
  const enabledRef = useRef(false);
  const posRef = useRef({ curX: 0, curY: 0, targetX: 0, targetY: 0, rafId: 0 });
  const [active, setActive] = useState<HoverCoverItem | null>(null);

  const stopRaf = useCallback(() => {
    if (posRef.current.rafId) {
      cancelAnimationFrame(posRef.current.rafId);
      posRef.current.rafId = 0;
    }
  }, []);

  const ensureRaf = useCallback(() => {
    if (posRef.current.rafId) return;
    const step = () => {
      const box = boxRef.current;
      const p = posRef.current;
      if (!box) {
        p.rafId = 0;
        return;
      }
      const dx = p.targetX - p.curX;
      const dy = p.targetY - p.curY;
      p.curX += dx * 0.22;
      p.curY += dy * 0.22;
      box.style.transform = `translate3d(${p.curX.toFixed(1)}px, ${p.curY.toFixed(1)}px, 0)`;

      if (Math.abs(dx) < 0.35 && Math.abs(dy) < 0.35) {
        p.curX = p.targetX;
        p.curY = p.targetY;
        box.style.transform = `translate3d(${p.curX.toFixed(1)}px, ${p.curY.toFixed(1)}px, 0)`;
        p.rafId = 0;
      } else {
        p.rafId = requestAnimationFrame(step);
      }
    };
    posRef.current.rafId = requestAnimationFrame(step);
  }, []);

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

    const onScrollHide = () => {
      stopRaf();
      setActive(null);
    };
    window.addEventListener('scroll', onScrollHide, { passive: true });
    return () => {
      window.removeEventListener('scroll', onScrollHide);
      stopRaf();
      enabledRef.current = false;
    };
  }, [stopRaf]);

  const showCover = useCallback(
    (item: HoverCoverItem, clientX: number, clientY: number) => {
      if (!enabledRef.current || !boxRef.current) return;
      const { x, y } = computeClampedPosition(clientX, clientY);
      posRef.current.curX = x;
      posRef.current.curY = y;
      posRef.current.targetX = x;
      posRef.current.targetY = y;
      boxRef.current.style.transform = `translate3d(${x.toFixed(1)}px, ${y.toFixed(1)}px, 0)`;
      setActive(item);
    },
    []
  );

  const moveCover = useCallback(
    (clientX: number, clientY: number) => {
      if (!enabledRef.current) return;
      const { x, y } = computeClampedPosition(clientX, clientY);
      posRef.current.targetX = x;
      posRef.current.targetY = y;
      ensureRaf();
    },
    [ensureRaf]
  );

  const hideCover = useCallback(() => {
    stopRaf();
    setActive(null);
  }, [stopRaf]);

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
              loading="lazy"
              onError={(e) => {
                const img = e.currentTarget;
                if (!img.dataset.fb) {
                  img.dataset.fb = '1';
                  img.src = DEFAULT_FALLBACK_IMAGE;
                }
              }}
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
