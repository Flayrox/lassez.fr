'use client';

import React, { useId, useState } from 'react';
import { motion } from 'motion/react';
import {
  IconBook,
  IconChevronLeft,
  IconChevronRight,
  IconMoon,
  IconSun,
} from '@tabler/icons-react';

const CATEGORIES = [
  { label: 'Tout', count: 64 },
  { label: 'Politique', count: 14 },
  { label: 'Société', count: 16 },
  { label: 'Écologie', count: 11 },
  { label: 'Économie', count: 9 },
  { label: 'Culture', count: 8 },
  { label: 'Podcasts', count: 6 },
];

export function DirectionalFilterBar({
  dark = false,
  onSelect,
}: {
  dark?: boolean;
  onSelect?: (category: string) => void;
}) {
  const uid = useId().replace(/:/g, '');
  const wakeId = `flt-wake-${uid}`;
  const [selectedIdx, setSelectedIdx] = useState(0);
  const [travelDir, setTravelDir] = useState<1 | -1>(1);
  const [isMoving, setIsMoving] = useState(false);

  const handleSelect = (idx: number) => {
    if (idx === selectedIdx) return;
    setTravelDir(idx > selectedIdx ? 1 : -1);
    setSelectedIdx(idx);
    setIsMoving(true);
    setTimeout(() => setIsMoving(false), 260);
    onSelect?.(CATEGORIES[idx].label);
  };

  const active = CATEGORIES[selectedIdx];

  return (
    <div className="space-y-3">
      <svg className="pointer-events-none fixed h-0 w-0 overflow-hidden" aria-hidden="true">
        <defs>
          <filter id={wakeId} x="-80%" y="-20%" width="260%" height="140%">
            <feGaussianBlur in="SourceGraphic" stdDeviation="15 0" />
          </filter>
        </defs>
      </svg>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div
          className={`inline-flex flex-wrap items-center gap-1 p-1 rounded-[10px] border ${
            dark
              ? 'bg-white/[0.06] border-white/15'
              : 'bg-[#ECEAE3] border-black/15'
          }`}
        >
          {CATEGORIES.map((cat, idx) => {
            const isActive = idx === selectedIdx;
            return (
              <button
                key={cat.label}
                type="button"
                onClick={() => handleSelect(idx)}
                className={`relative inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-[7px] text-xs font-semibold transition-colors cursor-pointer ${
                  isActive
                    ? dark
                      ? 'text-[#0A0A0C]'
                      : 'text-white'
                    : dark
                      ? 'text-white/75 hover:text-white'
                      : 'text-[#404046] hover:text-[#0A0A0C]'
                }`}
              >
                {isActive && (
                  <>
                    <motion.span
                      layoutId={`filter-wake-${dark ? 'dark' : 'light'}`}
                      aria-hidden="true"
                      className="pointer-events-none absolute inset-y-0 -inset-x-3 rounded-[7px] bg-[#E0241A]/80"
                      style={{
                        filter: `url(#${wakeId})`,
                        opacity: isMoving ? 0.96 : 0.34,
                        transform: `translateX(${travelDir * -6}px)`,
                      }}
                      transition={{ type: 'spring', stiffness: 320, damping: 26 }}
                    />
                    <motion.span
                      layoutId={`filter-pill-${dark ? 'dark' : 'light'}`}
                      aria-hidden="true"
                      className={`absolute inset-0 rounded-[7px] ${
                        dark ? 'bg-white' : 'bg-[#0A0A0C]'
                      }`}
                      transition={{ type: 'spring', stiffness: 420, damping: 32 }}
                    />
                  </>
                )}
                {isActive && (
                  <span
                    aria-hidden="true"
                    className="relative z-10 w-1 h-2.5 bg-[#E0241A] -skew-x-[18deg]"
                  />
                )}
                <span className="relative z-10">{cat.label}</span>
              </button>
            );
          })}
        </div>

        <div
          className={`text-xs font-semibold tabular-nums ${
            dark ? 'text-white/70' : 'text-[#404046]'
          }`}
        >
          <span className="text-[#E0241A] font-bold">{active.count}</span> contenus ·{' '}
          {active.label}
        </div>
      </div>
    </div>
  );
}

export function KineticPagination({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const uid = useId().replace(/:/g, '');
  const smearId = `pg-smear-${uid}`;
  const [page, setPage] = useState(1);
  const pages = [1, 2, 3, 4, 5];

  const go = (p: number) => {
    setPage(p);
    onNotify?.(`Page 0${p} sélectionnée`);
  };

  return (
    <div className="inline-flex items-center rounded-[10px] bg-white border border-black/15 p-1 gap-1">
      <svg className="pointer-events-none fixed h-0 w-0 overflow-hidden" aria-hidden="true">
        <defs>
          <filter id={smearId} x="-60%" y="-20%" width="220%" height="140%">
            <feGaussianBlur in="SourceGraphic" stdDeviation="8 0" />
          </filter>
        </defs>
      </svg>

      <button
        type="button"
        onClick={() => go(Math.max(1, page - 1))}
        disabled={page === 1}
        aria-label="Page précédente"
        className="h-8 w-8 rounded-[7px] inline-flex items-center justify-center text-[#0A0A0C] hover:bg-[#ECEAE3] disabled:opacity-35 cursor-pointer disabled:cursor-default"
      >
        <IconChevronLeft size={15} />
      </button>

      {pages.map((p) => {
        const active = p === page;
        return (
          <button
            key={p}
            type="button"
            onClick={() => go(p)}
            className={`relative h-8 w-8 rounded-[7px] text-xs font-bold tabular-nums transition-colors cursor-pointer ${
              active ? 'text-[#0A0A0C]' : 'text-[#57534E] hover:text-[#0A0A0C]'
            }`}
          >
            <span>0{p}</span>
            {active && (
              <>
                <motion.span
                  layoutId="pg-underline-blur"
                  aria-hidden="true"
                  className="pointer-events-none absolute left-1 right-1 bottom-0.5 h-[3px] bg-[#E0241A]/85"
                  style={{ filter: `url(#${smearId})` }}
                  transition={{ type: 'spring', stiffness: 360, damping: 28 }}
                />
                <motion.span
                  layoutId="pg-underline"
                  aria-hidden="true"
                  className="absolute left-1.5 right-1.5 bottom-0.5 h-[2px] bg-[#E0241A]"
                  transition={{ type: 'spring', stiffness: 420, damping: 32 }}
                />
              </>
            )}
          </button>
        );
      })}

      <button
        type="button"
        onClick={() => go(Math.min(5, page + 1))}
        disabled={page === 5}
        aria-label="Page suivante"
        className="h-8 w-8 rounded-[7px] inline-flex items-center justify-center text-[#0A0A0C] hover:bg-[#ECEAE3] disabled:opacity-35 cursor-pointer disabled:cursor-default"
      >
        <IconChevronRight size={15} />
      </button>
    </div>
  );
}

export type ReadingTheme = 'papier' | 'sepia' | 'nuit';

export function OpticalModeToggle({
  value,
  onChange,
}: {
  value: ReadingTheme;
  onChange: (theme: ReadingTheme) => void;
}) {
  const options: Array<{ id: ReadingTheme; label: string; Icon: React.ComponentType<{ size?: number }> }> = [
    { id: 'papier', label: 'Papier', Icon: IconSun },
    { id: 'sepia', label: 'Sépia', Icon: IconBook },
    { id: 'nuit', label: 'Nuit', Icon: IconMoon },
  ];

  return (
    <div className="inline-flex items-center rounded-[10px] bg-[#ECEAE3] border border-black/10 p-1 gap-0.5">
      {options.map(({ id, label, Icon }) => {
        const active = value === id;
        return (
          <button
            key={id}
            type="button"
            onClick={() => onChange(id)}
            className={`relative inline-flex items-center gap-1.5 h-8 px-3 rounded-[7px] text-xs font-semibold transition-colors cursor-pointer ${
              active ? 'text-white' : 'text-[#404046] hover:text-[#0A0A0C]'
            }`}
          >
            {active && (
              <motion.span
                layoutId="opt-theme-pill"
                aria-hidden="true"
                className="absolute inset-0 rounded-[7px] bg-[#0A0A0C]"
                transition={{ type: 'spring', stiffness: 420, damping: 32 }}
              />
            )}
            <span className="relative z-10 inline-flex items-center gap-1.5">
              <Icon size={13} />
              <span>{label}</span>
            </span>
          </button>
        );
      })}
    </div>
  );
}
