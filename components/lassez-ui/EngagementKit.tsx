'use client';

import React, { useState } from 'react';
import { motion } from 'motion/react';
import { IconCheck, IconHeart, IconMail } from '@tabler/icons-react';
import { OpticalDissolveButton } from './DirectionalButtons';

/* ============================================================================
   1. SPLIT-CONTRAST MORNING BRIEF CARD ("Le Réveil L'Assez")
   - Bold #0A0A0C top editorial band + pure #FFFFFF body
   ============================================================================ */
export function MorningBriefCard({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const [freq, setFreq] = useState<'quotidienne' | 'hebdo'>('quotidienne');
  const [email, setEmail] = useState('');
  const [subscribed, setSubscribed] = useState(false);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!email.trim()) return;
    setSubscribed(true);
    onNotify?.(`Inscription confirmée (${freq}) pour ${email}`);
  };

  return (
    <div className="rounded-[14px] overflow-hidden border border-black/20 bg-white shadow-[0_14px_38px_-20px_rgba(0,0,0,0.14)] flex flex-col justify-between">
      {/* Bold Obsidian Header Band */}
      <div className="bg-[#0A0A0C] text-white px-6 sm:px-8 py-6 space-y-3">
        <div className="flex items-center justify-between text-xs">
          <span className="inline-flex items-center gap-1.5 font-bold uppercase tracking-[0.06em] text-[#E0241A]">
            <IconMail size={14} />
            <span>Le Réveil L&apos;Assez</span>
          </span>
          <span className="text-white/70 font-medium">Gratuite · Sans pub</span>
        </div>

        <h3 className="font-display font-black text-2xl sm:text-3xl leading-[1.04] tracking-[-0.025em]">
          L’essentiel de l’actu, chaque matin à 7h30.
        </h3>
      </div>

      {/* Pure White Body */}
      <div className="p-6 sm:p-8 flex-1 flex flex-col justify-between gap-6">
        <p className="text-sm sm:text-base text-[#404046] leading-relaxed">
          Un résumé clair de trois faits majeurs, les liens vers nos lectures du jour et la sélection culture — en moins de quatre minutes dans votre boîte mail.
        </p>

        {/* Taut Frequency Switcher */}
        <div className="inline-flex rounded-[8px] bg-[#ECEAE3] border border-black/10 p-1 w-full sm:w-auto self-start">
          {(
            [
              ['quotidienne', 'Quotidienne · 7h30'],
              ['hebdo', 'Hebdo · Dimanche'],
            ] as const
          ).map(([id, label]) => {
            const active = freq === id;
            return (
              <button
                key={id}
                type="button"
                onClick={() => setFreq(id)}
                className={`relative px-4 py-1.5 rounded-[6px] text-xs font-semibold transition-colors cursor-pointer ${
                  active ? 'text-white' : 'text-[#404046] hover:text-[#0A0A0C]'
                }`}
              >
                {active && (
                  <motion.span
                    layoutId="nl-freq-pill"
                    aria-hidden="true"
                    className="absolute inset-0 rounded-[6px] bg-[#0A0A0C]"
                    transition={{ type: 'spring', stiffness: 420, damping: 32 }}
                  />
                )}
                <span className="relative z-10">{label}</span>
              </button>
            );
          })}
        </div>

        {subscribed ? (
          <div className="rounded-[10px] bg-[#0A0A0C] text-white p-4 flex items-center justify-between gap-3 border-l-[3px] border-[#E0241A]">
            <div className="flex items-center gap-2.5 text-sm">
              <span className="w-6 h-6 rounded-full bg-[#E0241A] text-white inline-flex items-center justify-center shrink-0">
                <IconCheck size={14} />
              </span>
              <span>
                Parfait : vous recevrez l&apos;édition{' '}
                <strong className="text-white">{freq}</strong> dès demain matin.
              </span>
            </div>
            <button
              type="button"
              onClick={() => {
                setSubscribed(false);
                setEmail('');
              }}
              className="text-xs font-semibold text-white/70 hover:text-white underline cursor-pointer shrink-0"
            >
              Modifier
            </button>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center">
            <input
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="vous@exemple.fr"
              aria-label="Votre adresse e-mail"
              className="flex-1 h-12 px-4 rounded-[8px] border border-black/25 bg-[#F8F7F3] text-sm text-[#0A0A0C] placeholder:text-[#57534E] focus:outline-none focus:bg-white focus:border-[#0A0A0C] transition-colors"
            />
            <OpticalDissolveButton
              type="submit"
              label="S'inscrire"
              onClick={() => {
                if (!email.trim()) {
                  onNotify?.('Entrez une adresse e-mail valide pour tester');
                }
              }}
            />
          </form>
        )}
      </div>
    </div>
  );
}

/* ============================================================================
   2. BOLD VERMILION SIGNATURE SUPPORT CARD ("Soutenir L'Assez")
   - Rich Vermilion #C91F18 canvas, #0A0A0C active tiles, crisp white readout
   ============================================================================ */
const AMOUNTS = [5, 10, 15, 25] as const;

export function SupportMeterCard({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const [period, setPeriod] = useState<'mensuel' | 'ponctuel'>('mensuel');
  const [amount, setAmount] = useState<number>(10);

  const netCost = (amount * 0.34).toFixed(2).replace('.', ',');

  return (
    <div className="rounded-[14px] bg-[#C91F18] text-white shadow-[0_22px_54px_-22px_rgba(201,31,24,0.55)] p-6 sm:p-8 flex flex-col justify-between gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-2">
          <span className="inline-flex items-center gap-1.5 text-xs font-bold uppercase tracking-[0.06em] text-white/90">
            <IconHeart size={14} />
            <span>Soutenir L&apos;Assez</span>
          </span>
          <h3 className="font-display font-black text-2xl sm:text-3xl leading-[1.04] tracking-[-0.025em]">
            Financé à 100 % par ses lectrices et lecteurs.
          </h3>
        </div>

        <div className="inline-flex rounded-[8px] bg-black/20 border border-white/15 p-1">
          {(['mensuel', 'ponctuel'] as const).map((p) => {
            const active = period === p;
            return (
              <button
                key={p}
                type="button"
                onClick={() => setPeriod(p)}
                className={`px-3.5 py-1.5 rounded-[6px] text-xs font-semibold capitalize transition-colors cursor-pointer ${
                  active
                    ? 'bg-[#0A0A0C] text-white'
                    : 'text-white/80 hover:text-white'
                }`}
              >
                {p}
              </button>
            );
          })}
        </div>
      </div>

      {/* Tactile Amount Tiles */}
      <div className="grid grid-cols-4 gap-2.5">
        {AMOUNTS.map((val) => {
          const active = amount === val;
          return (
            <button
              key={val}
              type="button"
              onClick={() => setAmount(val)}
              className={`relative h-12 rounded-[8px] font-display font-black text-lg tabular-nums transition-colors cursor-pointer ${
                active
                  ? 'text-white'
                  : 'bg-white/15 text-white hover:bg-white/25'
              }`}
            >
              {active && (
                <motion.span
                  layoutId="support-amount-pill"
                  aria-hidden="true"
                  className="absolute inset-0 rounded-[8px] bg-[#0A0A0C] shadow-md"
                  transition={{ type: 'spring', stiffness: 420, damping: 32 }}
                />
              )}
              <span className="relative z-10">{val} €</span>
            </button>
          );
        })}
      </div>

      {/* Crisp White 66% Tax Deduction Summary */}
      <div className="rounded-[10px] bg-white text-[#0A0A0C] px-4 py-3.5 flex flex-wrap items-center justify-between gap-3 text-sm shadow-lg">
        <span>
          <strong className="font-bold tabular-nums">
            {amount} €{period === 'mensuel' ? '/mois' : ''}
          </strong>{' '}
          → vous revient à{' '}
          <strong className="font-bold text-[#C91F18] tabular-nums">{netCost} €</strong> après crédit d’impôt (66 %)
        </span>
        <button
          type="button"
          onClick={() =>
            onNotify?.(`Soutien ${period} de ${amount} € sélectionné (${netCost} € net)`)
          }
          className="px-4 py-2 rounded-[8px] bg-[#0A0A0C] hover:bg-[#C91F18] text-white text-xs font-semibold transition-colors cursor-pointer"
        >
          Contribuer →
        </button>
      </div>

      {/* High-Contrast Budget Transparency Bar */}
      <div className="space-y-2.5 pt-1">
        <div className="flex h-2 w-full rounded-[4px] overflow-hidden bg-black/25 gap-0.5">
          <div className="bg-white h-full" style={{ width: '65%' }} />
          <div className="bg-[#0A0A0C] h-full" style={{ width: '20%' }} />
          <div className="bg-white/45 h-full" style={{ width: '15%' }} />
        </div>
        <div className="flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-white/90">
          <span className="inline-flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-[2px] bg-white" /> 65 % Rédaction &amp; piges
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-[2px] bg-[#0A0A0C]" /> 20 % Podcasts &amp; formats
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-[2px] bg-white/45" /> 15 % Infra libre · 0 % pub
          </span>
        </div>
      </div>
    </div>
  );
}

/* ============================================================================
   3. HIGH-CONTRAST EDITORIAL MOTIFS STRIP (Inverting Rubric Icons + Crisp Dividers)
   ============================================================================ */
const RUBRIC_EMBLEMS = [
  {
    name: 'Actualité',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <rect x="3" y="4" width="18" height="16" rx="2.5" />
        <line x1="7" y1="9" x2="17" y2="9" stroke="#E0241A" strokeWidth="2.1" />
        <line x1="7" y1="13" x2="17" y2="13" />
        <line x1="7" y1="16" x2="12" y2="16" />
      </g>
    ),
  },
  {
    name: 'Politique',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <path d="M4 19 H20" />
        <path d="M6 19 V11 A6 6 0 0 1 18 11 V19" />
        <circle cx="12" cy="12" r="2.1" fill="#E0241A" stroke="none" />
      </g>
    ),
  },
  {
    name: 'Société',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <circle cx="9" cy="12" r="5" />
        <circle cx="15" cy="12" r="5" stroke="#E0241A" />
      </g>
    ),
  },
  {
    name: 'Écologie',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <path d="M5 19 C5 9, 12 4, 19 5 C19 13, 14 19, 5 19 Z" />
        <path d="M5 19 L14 10" stroke="#E0241A" />
      </g>
    ),
  },
  {
    name: 'Économie',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <rect x="4" y="13" width="3.5" height="6" rx="0.8" />
        <rect x="10.25" y="9" width="3.5" height="10" rx="0.8" fill="#E0241A" stroke="none" />
        <rect x="16.5" y="5" width="3.5" height="14" rx="0.8" />
      </g>
    ),
  },
  {
    name: 'Culture',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <rect x="4" y="5" width="16" height="14" rx="2.5" />
        <polygon points="10,9 16,12 10,15" fill="#E0241A" stroke="none" />
      </g>
    ),
  },
  {
    name: 'Comprendre',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
        <rect x="4" y="4" width="7" height="7" rx="1.5" />
        <rect x="13" y="4" width="7" height="7" rx="1.5" fill="#1830E8" stroke="none" />
        <rect x="4" y="13" width="16" height="7" rx="1.5" />
      </g>
    ),
  },
  {
    name: 'Podcasts',
    svg: (
      <g fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round">
        <line x1="4" y1="9" x2="4" y2="15" />
        <line x1="8" y1="5" x2="8" y2="19" stroke="#E0241A" />
        <line x1="12" y1="8" x2="12" y2="16" />
        <line x1="16" y1="4" x2="16" y2="20" stroke="#E0241A" />
        <line x1="20" y1="9" x2="20" y2="15" />
      </g>
    ),
  },
];

export function EditorialMotifsStrip() {
  return (
    <div className="rounded-[14px] bg-white border border-black/15 p-6 sm:p-8 space-y-8">
      <div className="space-y-4">
        <div className="flex items-center gap-2.5 text-xs font-bold uppercase tracking-[0.06em] text-[#0A0A0C]">
          <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
          <span>Pictogrammes de rubriques (inversion au survol)</span>
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-3">
          {RUBRIC_EMBLEMS.map((em) => (
            <div
              key={em.name}
              className="group rounded-[10px] bg-[#F8F7F3] border border-black/15 hover:bg-[#0A0A0C] hover:border-[#0A0A0C] hover:text-white p-4 flex flex-col items-center justify-center gap-2.5 transition-colors cursor-default"
            >
              <svg viewBox="0 0 24 24" className="w-6 h-6 text-[#0A0A0C] group-hover:text-white transition-colors">
                {em.svg}
              </svg>
              <span className="text-xs font-semibold">{em.name}</span>
            </div>
          ))}
        </div>
      </div>

      {/* 3 High-Contrast Architectural Dividers */}
      <div className="space-y-5 border-t border-black/15 pt-6">
        <div className="text-xs font-bold uppercase tracking-[0.06em] text-[#57534E]">
          Séparateurs architecturaux
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="space-y-2">
            <span className="text-xs font-medium text-[#404046]">Césure 22°</span>
            <svg viewBox="0 0 320 18" className="w-full h-4 text-[#0A0A0C]">
              <line x1="0" y1="9" x2="270" y2="9" stroke="currentColor" strokeWidth="1.2" />
              <polygon points="274,16 282,2 290,2 282,16" fill="#E0241A" />
              <line x1="294" y1="9" x2="320" y2="9" stroke="currentColor" strokeWidth="1.2" />
            </svg>
          </div>

          <div className="space-y-2">
            <span className="text-xs font-medium text-[#404046]">Repère Chapitre</span>
            <svg viewBox="0 0 320 18" className="w-full h-4 text-[#0A0A0C]">
              <line x1="0" y1="9" x2="146" y2="9" stroke="currentColor" strokeWidth="1.2" />
              <rect x="155" y="4" width="10" height="10" fill="#0A0A0C" />
              <rect x="158" y="7" width="4" height="4" fill="#E0241A" />
              <line x1="174" y1="9" x2="320" y2="9" stroke="currentColor" strokeWidth="1.2" />
            </svg>
          </div>

          <div className="space-y-2">
            <span className="text-xs font-medium text-[#404046]">Bandeau Édition</span>
            <svg viewBox="0 0 320 18" className="w-full h-4 text-[#0A0A0C]">
              <line x1="0" y1="6" x2="320" y2="6" stroke="currentColor" strokeWidth="1.4" />
              <line x1="0" y1="12" x2="88" y2="12" stroke="#E0241A" strokeWidth="2.4" />
              <line x1="94" y1="12" x2="320" y2="12" stroke="currentColor" strokeWidth="0.75" opacity="0.35" />
            </svg>
          </div>
        </div>
      </div>
    </div>
  );
}
