import React, { useId, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import { IconArrowRight, IconCheck, IconSearch, IconShare3 } from '@tabler/icons-react';

export interface CesureButtonProps {
  label: string;
  activeLabel?: string;
  variant?: 'primary' | 'editorial' | 'utility';
  onDark?: boolean;
  icon?: 'arrow' | 'share' | 'search' | 'none';
  href?: string;
  onClick?: () => void;
  compact?: boolean;
  className?: string;
}

function renderIcon(icon: CesureButtonProps['icon'], isActive: boolean) {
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
  icon = 'none',
  href,
  onClick,
  compact = false,
  className = '',
}: CesureButtonProps) {
  const prefersReduced = useReducedMotion();
  const [hovered, setHovered] = useState(false);
  const [done, setDone] = useState(false);
  const statusId = useId();

  const displayLabel = done && activeLabel ? activeLabel : label;
  const heightCls = compact ? 'h-9 px-4 text-xs' : 'h-11 px-6 text-sm';

  const surfaceCls = onDark
    ? 'bg-[#FAF9F6] text-[#0B0B0D]'
    : variant === 'primary'
      ? 'bg-[#0B0B0D] text-[#FAF9F6]'
      : variant === 'editorial'
        ? 'bg-[#E9E9E5] text-[#0B0B0D]'
        : 'bg-transparent text-[#0B0B0D] border border-[#0B0B0D]/20';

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
        className="pointer-events-none absolute inset-0 bg-[#FF1E00] transition-[clip-path] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]"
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
      {activeLabel && (
        <span id={statusId} role="status" className="sr-only">
          {done ? activeLabel : ''}
        </span>
      )}
    </span>
  );

  if (href) {
    return (
      <a href={href} className="inline-flex focus-visible:outline-2 focus-visible:outline-[#FF1E00]">
        {inner}
      </a>
    );
  }
  return (
    <button
      type="button"
      onClick={handleAction}
      className="inline-flex cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00]"
    >
      {inner}
    </button>
  );
}
