import React, { useEffect, useId, useRef, useState } from 'react';
import { useReducedMotion } from 'motion/react';
import {
  IconArrowRight,
  IconCheck,
  IconLoader2,
  IconSearch,
  IconShare3,
} from '@tabler/icons-react';

export type CesureButtonVariant =
  | 'primary'
  | 'accent'
  | 'editorial'
  | 'outline'
  | 'ghost'
  | 'utility';

export type CesureButtonSize = 'sm' | 'md' | 'lg';

export interface CesureButtonProps {
  label: string;
  activeLabel?: string;
  variant?: CesureButtonVariant;
  size?: CesureButtonSize;
  onDark?: boolean;
  icon?: 'arrow' | 'share' | 'search' | 'none';
  href?: string;
  target?: string;
  rel?: string;
  onClick?: () => void;
  type?: 'button' | 'submit' | 'reset';
  disabled?: boolean;
  loading?: boolean;
  ariaLabel?: string;
  compact?: boolean;
  fullWidth?: boolean;
  className?: string;
}

function renderIcon(
  icon: CesureButtonProps['icon'],
  isActive: boolean,
  isLoading: boolean,
  size: CesureButtonSize
) {
  const iconSize = size === 'sm' ? 14 : 15;
  if (isLoading) {
    return <IconLoader2 size={iconSize} className="shrink-0 lassez-spin" aria-hidden="true" />;
  }
  if (isActive) {
    return <IconCheck size={iconSize} className="shrink-0" aria-hidden="true" />;
  }
  if (icon === 'arrow') {
    return <IconArrowRight size={iconSize} className="shrink-0" aria-hidden="true" />;
  }
  if (icon === 'share') {
    return <IconShare3 size={iconSize} className="shrink-0" aria-hidden="true" />;
  }
  if (icon === 'search') {
    return <IconSearch size={iconSize} className="shrink-0" aria-hidden="true" />;
  }
  return null;
}

function getSizeClasses(size: CesureButtonSize): string {
  switch (size) {
    case 'sm':
      return 'h-9 px-4 text-xs';
    case 'lg':
      return 'h-12 px-7 text-[15px]';
    case 'md':
    default:
      return 'h-11 px-6 text-sm';
  }
}

function getSurfaceClasses(variant: CesureButtonVariant, onDark: boolean) {
  const normalized = variant === 'utility' ? 'outline' : variant;

  if (normalized === 'accent') {
    return {
      base: 'bg-[#FF1E00] text-[#FAF9F6]',
      wipe: 'bg-[#0B0B0D]',
      hoverText: 'text-[#FAF9F6]',
      focus: 'focus-visible:outline-[#FAF9F6]',
    };
  }

  if (onDark) {
    if (normalized === 'outline') {
      return {
        base: 'bg-transparent text-[#FAF9F6] shadow-[inset_0_0_0_1px_rgba(255,255,255,0.28)]',
        wipe: 'bg-[#FF1E00]',
        hoverText: 'text-[#FAF9F6]',
        focus: 'focus-visible:outline-[#FAF9F6]',
      };
    }
    if (normalized === 'ghost') {
      return {
        base: 'bg-transparent text-[#FAF9F6]',
        wipe: 'bg-white/15',
        hoverText: 'text-[#FAF9F6]',
        focus: 'focus-visible:outline-[#FAF9F6]',
      };
    }
    return {
      base: 'bg-[#FAF9F6] text-[#0B0B0D]',
      wipe: 'bg-[#FF1E00]',
      hoverText: 'text-[#FAF9F6]',
      focus: 'focus-visible:outline-[#FAF9F6]',
    };
  }

  switch (normalized) {
    case 'editorial':
      return {
        base: 'bg-[#E9E9E5] text-[#0B0B0D]',
        wipe: 'bg-[#FF1E00]',
        hoverText: 'text-[#FAF9F6]',
        focus: 'focus-visible:outline-[#FF1E00]',
      };
    case 'outline':
      return {
        base: 'bg-transparent text-[#0B0B0D] shadow-[inset_0_0_0_1px_rgba(11,11,13,0.26)]',
        wipe: 'bg-[#FF1E00]',
        hoverText: 'text-[#FAF9F6]',
        focus: 'focus-visible:outline-[#FF1E00]',
      };
    case 'ghost':
      return {
        base: 'bg-transparent text-[#0B0B0D]',
        wipe: 'bg-[#EDEBE4]',
        hoverText: 'text-[#C81700]',
        focus: 'focus-visible:outline-[#FF1E00]',
      };
    case 'primary':
    default:
      return {
        base: 'bg-[#0B0B0D] text-[#FAF9F6]',
        wipe: 'bg-[#FF1E00]',
        hoverText: 'text-[#FAF9F6]',
        focus: 'focus-visible:outline-[#FF1E00]',
      };
  }
}

export function CesureButton({
  label,
  activeLabel,
  variant = 'primary',
  size,
  onDark = false,
  icon = 'none',
  href,
  target,
  rel,
  onClick,
  type = 'button',
  disabled = false,
  loading = false,
  ariaLabel,
  compact = false,
  fullWidth = false,
  className = '',
}: CesureButtonProps) {
  const prefersReduced = useReducedMotion();
  const [hovered, setHovered] = useState(false);
  const [done, setDone] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const statusId = useId();

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  const isInert = disabled || loading;
  const resolvedSize: CesureButtonSize = size ?? (compact ? 'sm' : 'md');
  const displayLabel = done && activeLabel ? activeLabel : label;
  const sizeCls = getSizeClasses(resolvedSize);
  const palette = getSurfaceClasses(variant, onDark);
  const showWipe = hovered && !isInert;

  const handleAction = () => {
    if (isInert) return;
    if (activeLabel) {
      setDone(true);
      if (timerRef.current) clearTimeout(timerRef.current);
      timerRef.current = setTimeout(() => setDone(false), 1800);
    }
    onClick?.();
  };

  const wrapperCls = `${fullWidth ? 'flex w-full' : 'inline-flex'} align-middle focus-visible:outline-2 focus-visible:outline-offset-2 ${palette.focus} transition-[transform,opacity] duration-150 ${
    isInert
      ? loading
        ? 'cursor-wait opacity-75'
        : 'cursor-not-allowed opacity-50'
      : 'cursor-pointer active:scale-[0.985]'
  } ${className}`;

  const iconEl = renderIcon(icon, done, loading, resolvedSize);

  const inner = (
    <span
      onMouseEnter={() => {
        if (!isInert) setHovered(true);
      }}
      onMouseLeave={() => setHovered(false)}
      className={`relative inline-flex items-center justify-center overflow-hidden font-bold tracking-[-0.005em] whitespace-nowrap select-none ${
        fullWidth ? 'w-full' : ''
      } ${sizeCls} ${palette.base}`}
      style={{
        clipPath: 'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
      }}
    >
      <span
        aria-hidden="true"
        className={`pointer-events-none absolute inset-0 ${palette.wipe} ${
          prefersReduced
            ? 'transition-opacity duration-150'
            : 'transition-[clip-path] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]'
        }`}
        style={
          prefersReduced
            ? { opacity: showWipe ? 1 : 0 }
            : {
                clipPath: showWipe
                  ? 'polygon(0 0, 115% 0, 100% 100%, 0 100%)'
                  : 'polygon(0 0, 0 0, 0 100%, 0 100%)',
              }
        }
      />

      <span className="relative z-10 inline-flex items-center justify-center overflow-y-clip overflow-x-visible h-[1.45em] leading-[1.45]">
        <span
          className={`inline-flex items-center justify-center gap-2 whitespace-nowrap transition-[transform,color] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] ${
            prefersReduced && showWipe ? palette.hoverText : ''
          }`}
          style={{
            transform:
              !prefersReduced && showWipe ? 'translateY(-110%)' : 'translateY(0%)',
          }}
        >
          <span>{displayLabel}</span>
          {iconEl}
        </span>
        {!prefersReduced && !isInert && (
          <span
            aria-hidden="true"
            className={`absolute inset-0 inline-flex items-center justify-center gap-2 whitespace-nowrap ${palette.hoverText} transition-[transform] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]`}
            style={{
              transform: showWipe ? 'translateY(0%)' : 'translateY(110%)',
            }}
          >
            <span>{displayLabel}</span>
            {iconEl && <span className="translate-x-0.5">{iconEl}</span>}
          </span>
        )}
      </span>
      {activeLabel && (
        <span id={statusId} role="status" className="sr-only">
          {done ? activeLabel : ''}
        </span>
      )}
    </span>
  );

  if (href) {
    if (isInert) {
      return (
        <span
          aria-disabled="true"
          aria-busy={loading || undefined}
          aria-label={ariaLabel}
          className={wrapperCls}
        >
          {inner}
        </span>
      );
    }
    return (
      <a
        href={href}
        target={target}
        rel={rel ?? (target === '_blank' ? 'noopener noreferrer' : undefined)}
        aria-label={ariaLabel}
        onClick={onClick}
        className={wrapperCls}
      >
        {inner}
      </a>
    );
  }

  return (
    <button
      type={type}
      disabled={isInert}
      aria-busy={loading || undefined}
      aria-label={ariaLabel}
      onClick={handleAction}
      className={wrapperCls}
    >
      {inner}
    </button>
  );
}
