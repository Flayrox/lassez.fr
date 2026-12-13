'use client';

import React, { useRef, useState } from 'react';
import Link from 'next/link';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconArrowRight, IconCheck, IconSearch, IconShare3 } from '@tabler/icons-react';

export type ButtonFamily = 'cesure' | 'fil' | 'magnet' | 'signet';

export const BUTTON_FAMILIES: {
  id: ButtonFamily;
  name: string;
  tagline: string;
  mechanism: string;
}[] = [
  {
    id: 'cesure',
    name: 'Césure Oblique',
    tagline: 'Angle -12deg + volet diagonal carmin + bascule verticale',
    mechanism: 'Écho direct à l’apostrophe de L’Assez : le bloc reste net sans halo flou, le libellé bascule verticalement au survol.',
  },
  {
    id: 'fil',
    name: 'Encre et Fil Tendu',
    tagline: 'Zéro boîte au repos, le fil carmin de 2 px s’élève en aplat plein',
    mechanism: 'Au repos, seule la ligne d’encre porte l’action ; au survol, le fil monte par scaleY sur toute la hauteur.',
  },
  {
    id: 'magnet',
    name: 'Empreinte Magnétique',
    tagline: 'Attraction curseur ±4 px + onde circulaire née au point d’entrée',
    mechanism: 'Suit légèrement le pointeur et déclenche le remplissage depuis les coordonnées exactes où la souris touche le bord.',
  },
  {
    id: 'signet',
    name: 'Signet de Presse',
    tagline: 'Encoche verticale de journal + bascule d’état intégrée sur place',
    mechanism: 'Conçu pour les gestes fréquents (Partager, Explorer, Lire) : l’encoche carmin s’allonge et confirme l’action sans décalage.',
  },
];

export interface ActionButtonProps {
  label: string;
  activeLabel?: string;
  family: ButtonFamily;
  variant?: 'primary' | 'editorial' | 'utility';
  onDark?: boolean;
  icon?: 'arrow' | 'share' | 'search' | 'none';
  href?: string;
  onClick?: () => void;
  compact?: boolean;
  className?: string;
}

function renderIcon(icon: ActionButtonProps['icon'], isActive: boolean) {
  if (isActive) return <IconCheck size={15} className="shrink-0" />;
  if (icon === 'arrow') return <IconArrowRight size={15} className="shrink-0" />;
  if (icon === 'share') return <IconShare3 size={15} className="shrink-0" />;
  if (icon === 'search') return <IconSearch size={15} className="shrink-0" />;
  return null;
}

export function CesureButton({
  label,
  activeLabel,
  variant = 'primary',
  onDark = false,
  icon = 'arrow',
  href,
  onClick,
  compact = false,
  className = '',
}: Omit<ActionButtonProps, 'family'>) {
  const prefersReduced = useReducedMotion();
  const [hovered, setHovered] = useState(false);
  const [done, setDone] = useState(false);

  const displayLabel = done && activeLabel ? activeLabel : label;
  const heightCls = compact ? 'h-9 px-4 text-xs' : 'h-11 px-6 text-sm';

  const surfaceCls = onDark
    ? 'bg-[#FAF9F6] text-[#1C2330]'
    : variant === 'primary'
      ? 'bg-[#232B38] text-[#FAF9F6]'
      : variant === 'editorial'
        ? 'bg-[#E8ECEF] text-[#1C2330]'
        : 'bg-transparent text-[#1C2330] border border-[#1C2330]/20';

  const handleAction = () => {
    if (activeLabel) {
      setDone(true);
      setTimeout(() => setDone(false), 1800);
    }
    onClick?.();
  };

  const inner = (
    <span
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      className={`relative inline-flex items-center justify-center overflow-hidden font-semibold select-none ${heightCls} ${surfaceCls} ${className}`}
      style={{
        clipPath: 'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
      }}
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[#C8281E] transition-[clip-path] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]"
        style={{
          clipPath: hovered
            ? 'polygon(0 0, 115% 0, 100% 100%, 0 100%)'
            : 'polygon(0 0, 0 0, 0 100%, 0 100%)',
        }}
      />

      <span className="relative z-10 inline-flex items-center gap-2.5 overflow-hidden h-5">
        <span
          className="inline-flex items-center gap-2 transition-[transform,color] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]"
          style={{
            transform:
              !prefersReduced && hovered ? 'translateY(-110%)' : 'translateY(0%)',
          }}
        >
          <span>{displayLabel}</span>
          {renderIcon(icon, done)}
        </span>
        <span
          aria-hidden="true"
          className="absolute inset-0 inline-flex items-center gap-2 text-[#FAF9F6] transition-[transform] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]"
          style={{
            transform:
              !prefersReduced && hovered ? 'translateY(0%)' : 'translateY(110%)',
          }}
        >
          <span>{displayLabel}</span>
          <span className="translate-x-0.5">{renderIcon(icon, done)}</span>
        </span>
      </span>
    </span>
  );

  if (href) {
    return (
      <Link href={href} className="inline-flex focus-visible:outline-2 focus-visible:outline-[#C8281E]">
        {inner}
      </Link>
    );
  }
  return (
    <button
      type="button"
      onClick={handleAction}
      className="inline-flex cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C8281E]"
    >
      {inner}
    </button>
  );
}

export function FilTenduButton({
  label,
  activeLabel,
  variant = 'primary',
  onDark = false,
  icon = 'arrow',
  href,
  onClick,
  compact = false,
  className = '',
}: Omit<ActionButtonProps, 'family'>) {
  const [hovered, setHovered] = useState(false);
  const [done, setDone] = useState(false);

  const displayLabel = done && activeLabel ? activeLabel : label;
  const heightCls = compact ? 'h-9 px-3.5 text-xs' : 'h-11 px-4 text-sm';

  const restColor = onDark
    ? 'text-[#FAF9F6] bg-[#232B38]/80'
    : variant === 'primary'
      ? 'text-[#1C2330]'
      : variant === 'editorial'
        ? 'text-[#C8281E]'
        : 'text-[#4C5768]';

  const handleAction = () => {
    if (activeLabel) {
      setDone(true);
      setTimeout(() => setDone(false), 1800);
    }
    onClick?.();
  };

  const inner = (
    <span
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      className={`relative inline-flex items-center justify-center overflow-hidden font-semibold select-none ${heightCls} ${restColor} ${className}`}
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[#C8281E] origin-bottom transition-[transform] duration-250 ease-[cubic-bezier(0.22,1,0.36,1)]"
        style={{
          transform: hovered ? 'scaleY(1)' : 'scaleY(0.06)',
        }}
      />

      <span
        className={`relative z-10 inline-flex items-center gap-2 transition-[color,transform] duration-200 ${
          hovered ? 'text-[#FAF9F6]' : ''
        }`}
      >
        <span>{displayLabel}</span>
        <span
          className={`transition-[transform] duration-200 ${
            hovered ? 'translate-x-1' : 'translate-x-0'
          }`}
        >
          {renderIcon(icon, done)}
        </span>
      </span>
    </span>
  );

  if (href) {
    return (
      <Link href={href} className="inline-flex focus-visible:outline-2 focus-visible:outline-[#C8281E]">
        {inner}
      </Link>
    );
  }
  return (
    <button
      type="button"
      onClick={handleAction}
      className="inline-flex cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C8281E]"
    >
      {inner}
    </button>
  );
}

export function MagnetInkButton({
  label,
  activeLabel,
  variant = 'primary',
  onDark = false,
  icon = 'arrow',
  href,
  onClick,
  compact = false,
  className = '',
}: Omit<ActionButtonProps, 'family'>) {
  const prefersReduced = useReducedMotion();
  const boxRef = useRef<HTMLSpanElement | null>(null);
  const [hovered, setHovered] = useState(false);
  const [done, setDone] = useState(false);
  const [origin, setOrigin] = useState({ x: 50, y: 50 });
  const [pull, setPull] = useState({ x: 0, y: 0 });

  const displayLabel = done && activeLabel ? activeLabel : label;
  const heightCls = compact ? 'h-9 px-4 text-xs' : 'h-11 px-5 text-sm';

  const surfaceCls = onDark
    ? 'bg-[#FAF9F6] text-[#1C2330]'
    : variant === 'primary'
      ? 'bg-[#232B38] text-[#FAF9F6]'
      : 'border border-[#1C2330]/25 bg-[#FAF9F6] text-[#1C2330]';

  const updatePointer = (e: React.MouseEvent<HTMLSpanElement>) => {
    if (prefersReduced || !boxRef.current) return;
    const rect = boxRef.current.getBoundingClientRect();
    const relX = e.clientX - rect.left;
    const relY = e.clientY - rect.top;
    setOrigin({
      x: Math.round((relX / Math.max(1, rect.width)) * 100),
      y: Math.round((relY / Math.max(1, rect.height)) * 100),
    });
    const dx = ((relX / Math.max(1, rect.width)) - 0.5) * 8;
    const dy = ((relY / Math.max(1, rect.height)) - 0.5) * 6;
    setPull({ x: dx, y: dy });
  };

  const handleAction = () => {
    if (activeLabel) {
      setDone(true);
      setTimeout(() => setDone(false), 1800);
    }
    onClick?.();
  };

  const inner = (
    <span
      ref={boxRef}
      onMouseEnter={(e) => {
        updatePointer(e);
        setHovered(true);
      }}
      onMouseMove={updatePointer}
      onMouseLeave={() => {
        setHovered(false);
        setPull({ x: 0, y: 0 });
      }}
      className={`relative inline-flex items-center justify-center overflow-hidden font-semibold select-none transition-[transform] duration-200 ease-out ${heightCls} ${surfaceCls} ${className}`}
      style={{
        transform:
          !prefersReduced && hovered
            ? `translate3d(${pull.x.toFixed(2)}px, ${pull.y.toFixed(2)}px, 0)`
            : 'translate3d(0, 0, 0)',
      }}
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[#C8281E] transition-[clip-path] duration-400 ease-[cubic-bezier(0.22,1,0.36,1)]"
        style={{
          clipPath: hovered
            ? `circle(150% at ${origin.x}% ${origin.y}%)`
            : `circle(0% at ${origin.x}% ${origin.y}%)`,
        }}
      />

      <span
        className={`relative z-10 inline-flex items-center gap-2 transition-[color] duration-200 ${
          hovered ? 'text-[#FAF9F6]' : ''
        }`}
      >
        <span>{displayLabel}</span>
        {renderIcon(icon, done)}
      </span>
    </span>
  );

  if (href) {
    return (
      <Link href={href} className="inline-flex focus-visible:outline-2 focus-visible:outline-[#C8281E]">
        {inner}
      </Link>
    );
  }
  return (
    <button
      type="button"
      onClick={handleAction}
      className="inline-flex cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C8281E]"
    >
      {inner}
    </button>
  );
}

export function SignetButton({
  label,
  activeLabel,
  variant = 'primary',
  onDark = false,
  icon = 'arrow',
  href,
  onClick,
  compact = false,
  className = '',
}: Omit<ActionButtonProps, 'family'>) {
  const prefersReduced = useReducedMotion();
  const [hovered, setHovered] = useState(false);
  const [done, setDone] = useState(false);

  const displayLabel = done && activeLabel ? activeLabel : label;
  const heightCls = compact ? 'min-h-[36px] pl-3.5 pr-2.5 text-xs' : 'min-h-[42px] pl-4 pr-3.5 text-sm';

  const surfaceCls = onDark
    ? 'bg-[#FAF9F6] text-[#1C2330]'
    : variant === 'primary'
      ? 'bg-[#E8ECEF] text-[#1C2330]'
      : 'text-[#1C2330]';

  const handleAction = () => {
    if (activeLabel) {
      setDone(true);
      setTimeout(() => setDone(false), 1800);
    }
    onClick?.();
  };

  const inner = (
    <span
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      className={`relative inline-flex items-center font-semibold select-none ${heightCls} ${surfaceCls} ${className}`}
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute left-0 inset-y-0 w-[3px] bg-[#C8281E] origin-center transition-[transform,width] duration-200 ease-[cubic-bezier(0.22,1,0.36,1)]"
        style={{
          transform: hovered || done ? 'scaleY(1)' : 'scaleY(0.55)',
          width: hovered ? '5px' : '3px',
        }}
      />

      <span
        className={`relative inline-flex items-center gap-2 transition-[transform,color] duration-200 ${
          hovered ? 'translate-x-1 text-[#C8281E]' : 'translate-x-0'
        }`}
      >
        <AnimatePresence mode="popLayout" initial={false}>
          <motion.span
            key={displayLabel}
            initial={prefersReduced ? { opacity: 0 } : { y: 8, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            exit={prefersReduced ? { opacity: 0 } : { y: -8, opacity: 0 }}
            transition={{ duration: 0.16 }}
          >
            {displayLabel}
          </motion.span>
        </AnimatePresence>
        {renderIcon(icon, done)}
      </span>
    </span>
  );

  if (href) {
    return (
      <Link href={href} className="inline-flex focus-visible:outline-2 focus-visible:outline-[#C8281E]">
        {inner}
      </Link>
    );
  }
  return (
    <button
      type="button"
      onClick={handleAction}
      className="inline-flex cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C8281E]"
    >
      {inner}
    </button>
  );
}

export function FinalActionButton({ family, ...props }: ActionButtonProps) {
  if (family === 'fil') return <FilTenduButton {...props} />;
  if (family === 'magnet') return <MagnetInkButton {...props} />;
  if (family === 'signet') return <SignetButton {...props} />;
  return <CesureButton {...props} />;
}
