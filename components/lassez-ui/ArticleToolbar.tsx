'use client';

import React, { useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconBrandBluesky,
  IconBrandWhatsapp,
  IconBrandX,
  IconCheck,
  IconCopy,
  IconLink,
  IconMail,
  IconShare3,
} from '@tabler/icons-react';
import { OpticalModeToggle, type ReadingTheme } from './OpticalControls';

type FontSizeStep = 15 | 17 | 20;

export function ArticleToolbar({
  dark = false,
  progress = 62,
  fontSize,
  onFontSizeChange,
  theme,
  onThemeChange,
  onNotify,
}: {
  dark?: boolean;
  progress?: number;
  fontSize?: FontSizeStep;
  onFontSizeChange?: (size: FontSizeStep) => void;
  theme?: ReadingTheme;
  onThemeChange?: (t: ReadingTheme) => void;
  onNotify?: (msg: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [shareOpen, setShareOpen] = useState(false);
  const [copied, setCopied] = useState(false);
  const [bookmarked, setBookmarked] = useState(false);

  const clamped = Math.max(0, Math.min(100, Math.round(progress)));
  const radius = 14;
  const circumference = 2 * Math.PI * radius;
  const strokeOffset = circumference - (clamped / 100) * circumference;

  const sizes: FontSizeStep[] = [15, 17, 20];
  const currentIdx = sizes.indexOf(fontSize ?? 17);

  const stepSize = (delta: -1 | 1) => {
    const next = sizes[Math.max(0, Math.min(sizes.length - 1, currentIdx + delta))];
    onFontSizeChange?.(next);
  };

  const copyLink = async () => {
    try {
      await navigator.clipboard.writeText(
        typeof window !== 'undefined' ? window.location.href : 'https://lassez.fr'
      );
    } catch {
      // Ignore if clipboard permission is unavailable
    }
    setCopied(true);
    onNotify?.('Lien de l’article copié');
    setTimeout(() => setCopied(false), 1800);
  };

  const shell = dark
    ? 'bg-[#141419] text-white border border-white/20 shadow-[0_18px_40px_-14px_rgba(0,0,0,0.6)]'
    : 'bg-white text-[#0A0A0C] border border-black/20 shadow-[0_14px_34px_-16px_rgba(0,0,0,0.16)]';

  const subtleDivider = dark ? 'border-white/15' : 'border-black/15';
  const actionBtn = dark
    ? 'bg-white/10 hover:bg-white hover:text-[#0A0A0C] text-white'
    : 'bg-[#F3F2EC] hover:bg-[#0A0A0C] hover:text-white text-[#0A0A0C]';

  const shareTargets = [
    { label: copied ? 'Copié' : 'Copier le lien', Icon: copied ? IconCheck : IconLink, action: copyLink },
    { label: 'X', Icon: IconBrandX, action: () => onNotify?.('Partage X prêt') },
    { label: 'Bluesky', Icon: IconBrandBluesky, action: () => onNotify?.('Partage Bluesky prêt') },
    { label: 'WhatsApp', Icon: IconBrandWhatsapp, action: () => onNotify?.('Lien préparé pour WhatsApp') },
    { label: 'Mail', Icon: IconMail, action: () => onNotify?.('Envoi par courriel prêt') },
  ];

  return (
    <div
      className={`inline-flex flex-wrap items-center gap-1.5 p-2 rounded-[12px] max-w-full ${shell}`}
    >
      {/* 1. Crisp 3px Vermilion Progress Ring */}
      <div className={`inline-flex items-center gap-2.5 pl-1.5 pr-3 py-0.5 border-r ${subtleDivider}`}>
        <svg
          width="34"
          height="34"
          viewBox="0 0 36 36"
          className="-rotate-90 shrink-0"
          aria-hidden="true"
        >
          <circle
            cx="18"
            cy="18"
            r={radius}
            fill="none"
            stroke={dark ? 'rgba(255,255,255,0.16)' : 'rgba(10,10,12,0.12)'}
            strokeWidth="3"
          />
          <circle
            cx="18"
            cy="18"
            r={radius}
            fill="none"
            stroke="#E0241A"
            strokeWidth="3"
            strokeLinecap="butt"
            strokeDasharray={circumference}
            strokeDashoffset={strokeOffset}
            className="transition-[stroke-dashoffset] duration-150"
          />
        </svg>
        <div className="leading-none">
          <div className={`text-[11px] font-semibold ${dark ? 'text-white/60' : 'text-[#57534E]'}`}>
            Lecture
          </div>
          <div className="text-xs font-bold tabular-nums mt-0.5">
            {clamped}%
          </div>
        </div>
      </div>

      {/* 2. Expanding High-Contrast Share Drawer */}
      <div className="inline-flex flex-wrap items-center gap-1 max-w-full">
        <button
          type="button"
          onClick={() => setShareOpen((o) => !o)}
          aria-expanded={shareOpen}
          className={`inline-flex items-center gap-1.5 h-9 px-3.5 rounded-[8px] text-xs font-semibold transition-colors cursor-pointer ${
            shareOpen ? 'bg-[#E0241A] text-white' : actionBtn
          }`}
        >
          <IconShare3 size={15} />
          <span>Partager</span>
        </button>

        <AnimatePresence initial={false}>
          {shareOpen && (
            <motion.div
              initial={prefersReduced ? { opacity: 0 } : { opacity: 0, scale: 0.96 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={prefersReduced ? { opacity: 0 } : { opacity: 0, scale: 0.96 }}
              transition={{ type: 'spring', stiffness: 420, damping: 32 }}
              className="inline-flex flex-wrap items-center gap-1 max-w-full pl-0 sm:pl-1"
            >
              {shareTargets.map(({ label, Icon, action }) => (
                <button
                  key={label}
                  type="button"
                  onClick={action}
                  className={`inline-flex items-center gap-1.5 h-9 px-3 rounded-[8px] text-xs font-semibold transition-colors whitespace-nowrap cursor-pointer ${actionBtn}`}
                >
                  <Icon size={14} />
                  <span>{label}</span>
                </button>
              ))}
            </motion.div>
          )}
        </AnimatePresence>
      </div>

      {/* 3. Mechanical Bookmark */}
      <button
        type="button"
        onClick={() => {
          const next = !bookmarked;
          setBookmarked(next);
          onNotify?.(next ? 'Article enregistré dans votre liste' : 'Retiré de votre liste');
        }}
        aria-pressed={bookmarked}
        className={`inline-flex items-center gap-2 h-9 px-3.5 rounded-[8px] text-xs font-semibold transition-colors cursor-pointer ${
          bookmarked ? 'bg-[#0A0A0C] text-white border border-white/20' : actionBtn
        }`}
      >
        <motion.svg
          width="13"
          height="15"
          viewBox="0 0 14 16"
          animate={prefersReduced ? undefined : { y: bookmarked ? [0, 3, 0] : 0 }}
          transition={{ duration: 0.22 }}
        >
          <path
            d="M2 1 H12 V15 L7 11.5 L2 15 Z"
            fill={bookmarked ? '#E0241A' : 'none'}
            stroke={bookmarked ? '#E0241A' : 'currentColor'}
            strokeWidth="1.6"
            strokeLinejoin="miter"
          />
        </motion.svg>
        <span>{bookmarked ? 'Enregistré' : 'Enregistrer'}</span>
      </button>

      {/* 4. Font Size + Mode Switcher */}
      {onFontSizeChange && (
        <div className="inline-flex items-center rounded-[8px] bg-[#ECEAE3] border border-black/10 p-0.5 text-[#0A0A0C]">
          <button
            type="button"
            onClick={() => stepSize(-1)}
            disabled={currentIdx <= 0}
            aria-label="Réduire la taille du texte"
            className="h-8 w-8 rounded-[6px] text-xs font-bold hover:bg-white disabled:opacity-35 cursor-pointer disabled:cursor-default"
          >
            A-
          </button>
          <span className="px-2 text-xs font-semibold tabular-nums text-[#404046]">
            {fontSize}px
          </span>
          <button
            type="button"
            onClick={() => stepSize(1)}
            disabled={currentIdx >= sizes.length - 1}
            aria-label="Agrandir la taille du texte"
            className="h-8 w-8 rounded-[6px] text-xs font-bold hover:bg-white disabled:opacity-35 cursor-pointer disabled:cursor-default"
          >
            A+
          </button>
        </div>
      )}

      {theme && onThemeChange && (
        <OpticalModeToggle value={theme} onChange={onThemeChange} />
      )}
    </div>
  );
}

export function ArticleReaderShowcase({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const [progress, setProgress] = useState(64);
  const [fontSize, setFontSize] = useState<FontSizeStep>(17);
  const [theme, setTheme] = useState<ReadingTheme>('papier');
  const [quoteMenuOpen, setQuoteMenuOpen] = useState(false);

  const themeSurface: Record<ReadingTheme, string> = {
    papier: 'bg-white text-[#0A0A0C] border-black/20',
    sepia: 'bg-[#F7F1E4] text-[#1C1812] border-black/20',
    nuit: 'bg-[#141419] text-white border-white/15',
  };

  const highlightSentence =
    'La question du rail de nuit montre qu’un choix budgétaire modeste peut transformer concrètement la mobilité d’un territoire.';

  const copyExcerpt = async () => {
    try {
      await navigator.clipboard.writeText(`« ${highlightSentence} » — L'Assez`);
    } catch {
      // Ignore sandboxed clipboard denials
    }
    setQuoteMenuOpen(false);
    onNotify?.('Extrait copié dans le presse-papier');
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-white/15 pb-4">
        <span className="text-sm text-white/75">
          Ajustez la taille du texte, passez en mode Papier, Sépia ou Nuit, dépliez Partager ou cliquez la phrase soulignée.
        </span>

        <label className="inline-flex items-center gap-3 rounded-[10px] bg-white/[0.07] border border-white/15 px-4 py-2 text-xs font-semibold text-white">
          <span>Progression</span>
          <input
            type="range"
            min={0}
            max={100}
            value={progress}
            onChange={(e) => setProgress(Number(e.target.value))}
            className="accent-[#E0241A] cursor-pointer w-28"
          />
          <span className="tabular-nums font-bold text-white w-9 text-right">
            {progress}%
          </span>
        </label>
      </div>

      {/* Machined Specimen Trays */}
      <div className="space-y-4">
        <div className="rounded-[14px] bg-[#F8F7F3] border border-white/15 p-5 sm:p-7 space-y-3">
          <div className="text-xs font-semibold text-[#57534E]">
            Barre de lecture · Papier clair (connectée à l&apos;extrait)
          </div>
          <ArticleToolbar
            dark={false}
            progress={progress}
            fontSize={fontSize}
            onFontSizeChange={setFontSize}
            theme={theme}
            onThemeChange={setTheme}
            onNotify={onNotify}
          />
        </div>

        <div className="rounded-[14px] bg-[#141419] border border-white/15 p-5 sm:p-7 space-y-3">
          <div className="text-xs font-semibold text-white/60">
            Barre de lecture · Mode Nuit
          </div>
          <ArticleToolbar dark={true} progress={progress} onNotify={onNotify} />
        </div>
      </div>

      {/* Live Article Excerpt */}
      <div
        className={`rounded-[14px] border p-6 sm:p-10 transition-colors duration-200 ${themeSurface[theme]}`}
      >
        <div className="max-w-2xl mx-auto space-y-5">
          <div className="flex items-center justify-between text-xs font-semibold opacity-65">
            <span>
              Aperçu de l&apos;article · {theme} · {fontSize} px
            </span>
            <span className="tabular-nums">6 min de lecture</span>
          </div>

          <p style={{ fontSize: `${fontSize}px`, lineHeight: 1.66 }}>
            À l’heure où les lignes ferroviaires régionales cherchent un second souffle, les usagers décrivent un quotidien à deux vitesses.{' '}
            <span className="relative inline">
              <button
                type="button"
                onClick={() => setQuoteMenuOpen((o) => !o)}
                className={`text-left inline px-1 underline decoration-[#E0241A] decoration-2 underline-offset-4 cursor-pointer transition-colors ${
                  theme === 'nuit'
                    ? 'bg-[#E0241A]/25 hover:bg-[#E0241A]/40'
                    : 'bg-[#E0241A]/10 hover:bg-[#E0241A]/20'
                }`}
              >
                {highlightSentence}
              </button>

              {quoteMenuOpen && (
                <span className="mt-2 inline-flex flex-wrap items-center gap-1 rounded-[10px] bg-[#0A0A0C] text-white p-1.5 text-xs shadow-2xl border border-white/20">
                  <button
                    type="button"
                    onClick={copyExcerpt}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-[7px] bg-[#E0241A] hover:bg-white hover:text-[#0A0A0C] font-semibold transition-colors cursor-pointer"
                  >
                    <IconCopy size={13} />
                    <span>Copier la citation</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setQuoteMenuOpen(false);
                      onNotify?.('Extrait préparé pour Bluesky');
                    }}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-[7px] bg-white/10 hover:bg-white hover:text-[#0A0A0C] font-semibold transition-colors cursor-pointer"
                  >
                    <IconBrandBluesky size={13} />
                    <span>Partager sur Bluesky</span>
                  </button>
                </span>
              )}
            </span>
          </p>
        </div>
      </div>
    </div>
  );
}
