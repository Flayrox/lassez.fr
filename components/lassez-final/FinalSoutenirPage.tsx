'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowLeft, IconCheck } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import { CesureButton } from './FinalButtons';
import { EditorialBevelDivider } from './LassezEditorialAssets';
import { LassezStandaloneLogo } from './LassezRibbonLogo';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

const PRESET_AMOUNTS = [5, 10, 25] as const;

const BUDGET_BREAKDOWN = [
  {
    pct: '58 %',
    title: 'La rédaction',
    detail: 'Salaires, déplacements et temps de reportage.',
  },
  {
    pct: '26 %',
    title: 'Vérification et juridique',
    detail:
      'Relecture, frais d’avocats et demandes d’accès aux documents publics.',
  },
  {
    pct: '16 %',
    title: 'Technique et audio',
    detail: 'Hébergement du site, outils de publication et studio podcast.',
  },
];

const FAQ_ITEMS = [
  {
    q: 'Pourquoi pas de publicité ?',
    a: 'Pour ne dépendre d’aucun annonceur ni d’aucun groupe industriel. Les lecteurs restent notre seule source de financement.',
  },
  {
    q: 'Comment arrêter mon abonnement ?',
    a: 'En un clic depuis votre espace, à tout moment et sans frais.',
  },
  {
    q: 'Les articles restent-ils gratuits ?',
    a: 'Oui. Les dons servent justement à garder nos enquêtes accessibles à tout le monde, y compris à ceux qui ne peuvent pas payer.',
  },
];

export function FinalSoutenirPage({
  embedded = false,
  homeHref = '/da-preview/final',
}: {
  embedded?: boolean;
  homeHref?: string;
} = {}) {
  const [activeRubric, setActiveRubric] = useState<string>('À la une');
  const [frequency, setFrequency] = useState<'monthly' | 'once'>('monthly');
  const [selectedPreset, setSelectedPreset] = useState<number | 'custom'>(10);
  const [customAmount, setCustomAmount] = useState('15');
  const [memberName, setMemberName] = useState('');
  const [confirmed, setConfirmed] = useState(false);

  const amount =
    selectedPreset === 'custom'
      ? Math.max(1, Number.parseInt(customAmount, 10) || 1)
      : selectedPreset;

  const displayName = memberName.trim() || 'Votre nom';
  const freqSuffix = frequency === 'monthly' ? ' / mois' : '';
  const cardBadge =
    frequency === 'monthly' ? `${amount} € / mois` : `${amount} € · ponctuel`;

  const handleConfirm = () => {
    setConfirmed(true);
  };

  const content = (
    <div className="max-w-[1180px] mx-auto px-5 sm:px-8 pt-8 sm:pt-10 pb-24 space-y-14">
          {/* Retour discret */}
          <div>
            <Link
              href={homeHref}
              className="inline-flex items-center gap-1.5 text-xs font-bold text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150"
            >
              <IconArrowLeft size={14} />
              <span>Retour à la Une</span>
            </Link>
          </div>

          {/* 1. AFFICHE PLEIN ROUGE #FF1E00 */}
          <section
            aria-label="Soutenir L'Assez"
            className="bg-[#FF1E00] text-[#FAF9F6] p-7 sm:p-11 lg:p-14 grid grid-cols-1 lg:grid-cols-12 gap-8 items-center"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 28px) 0, 100% 28px, 100% 100%, 0 100%)',
            }}
          >
            <div className="lg:col-span-8 space-y-5">
              <span className="inline-block bg-[#0B0B0D] text-[#FAF9F6] px-3 py-1 text-xs font-bold uppercase tracking-[0.08em]">
                Soutenir L’Assez
              </span>
              <h1 className="font-display font-black text-4xl sm:text-5xl lg:text-[56px] leading-[1.0] tracking-[-0.03em]">
                Financer un journal sans pub ni actionnaire.
              </h1>
              <p className="text-base sm:text-lg leading-relaxed text-[#FAF9F6]/95 max-w-[56ch]">
                Nos articles sont en accès libre, sans publicité et sans groupe industriel derrière nous. Si vous lisez L’Assez et que vous voulez nous aider à continuer, vous pouvez contribuer chaque mois ou en une fois.
              </p>
            </div>

            {/* Socle encre #0B0B0D pour un contraste net du Signe en Marche rouge */}
            <div className="lg:col-span-4 flex justify-start lg:justify-end">
              <div
                className="bg-[#0B0B0D] px-8 py-7 flex items-center justify-center"
                style={{
                  clipPath:
                    'polygon(0 0, 100% 0, 100% calc(100% - 18px), calc(100% - 18px) 100%, 0 100%)',
                }}
              >
                <LassezApostropheWalker size={114} onDark mode="push" />
              </div>
            </div>
          </section>

          {/* 2. FORMULAIRE DE SOUTIEN + CARTE LIVE */}
          <section
            aria-label="Choisir votre contribution"
            className="grid grid-cols-1 lg:grid-cols-12 gap-8 xl:gap-12 items-start"
          >
            {/* Colonne gauche : choix du soutien (7 cols) */}
            <div className="lg:col-span-7 space-y-6">
              <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
                Choisir votre contribution
              </h2>

              {/* Toggle Mensuel / Ponctuel */}
              <div
                role="group"
                aria-label="Fréquence de soutien"
                className="inline-grid grid-cols-2 border border-[#0B0B0D]/20 bg-[#E9E9E5] p-1"
              >
                <button
                  type="button"
                  onClick={() => {
                    setFrequency('monthly');
                    setConfirmed(false);
                  }}
                  className={`px-5 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                    frequency === 'monthly'
                      ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                      : 'text-[#0B0B0D] hover:text-[#FF1E00]'
                  }`}
                >
                  Mensuel
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setFrequency('once');
                    setConfirmed(false);
                  }}
                  className={`px-5 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                    frequency === 'once'
                      ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                      : 'text-[#0B0B0D] hover:text-[#FF1E00]'
                  }`}
                >
                  Ponctuel
                </button>
              </div>

              {/* Paliers + Libre */}
              <div className="space-y-3">
                <div
                  role="group"
                  aria-label="Montant de soutien"
                  className="grid grid-cols-2 sm:grid-cols-4 border border-[#0B0B0D]/20 divide-x divide-y sm:divide-y-0 divide-[#0B0B0D]/20 bg-[#FAF9F6]"
                >
                  {PRESET_AMOUNTS.map((val) => {
                    const active = selectedPreset === val;
                    return (
                      <button
                        key={val}
                        type="button"
                        onClick={() => {
                          setSelectedPreset(val);
                          setConfirmed(false);
                        }}
                        className={`py-3.5 text-sm font-bold tabular-nums transition-[background-color,color] duration-150 cursor-pointer ${
                          active
                            ? 'bg-[#FF1E00] text-[#FAF9F6]'
                            : 'text-[#0B0B0D] hover:bg-[#E9E9E5]'
                        }`}
                      >
                        {val} €
                      </button>
                    );
                  })}
                  <button
                    type="button"
                    onClick={() => {
                      setSelectedPreset('custom');
                      setConfirmed(false);
                    }}
                    className={`py-3.5 text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                      selectedPreset === 'custom'
                        ? 'bg-[#FF1E00] text-[#FAF9F6]'
                        : 'text-[#0B0B0D] hover:bg-[#E9E9E5]'
                    }`}
                  >
                    Libre
                  </button>
                </div>

                {selectedPreset === 'custom' && (
                  <div className="flex items-center gap-3 bg-[#E9E9E5] px-4 py-3">
                    <label
                      htmlFor="soutenir-custom-amount"
                      className="text-xs font-bold text-[#0B0B0D] shrink-0"
                    >
                      Montant libre (€)
                    </label>
                    <input
                      id="soutenir-custom-amount"
                      type="number"
                      min={1}
                      step={1}
                      value={customAmount}
                      onChange={(e) => {
                        setCustomAmount(e.target.value);
                        setConfirmed(false);
                      }}
                      className="w-28 bg-[#FAF9F6] border border-[#0B0B0D]/20 px-3 py-1.5 text-sm font-bold tabular-nums text-[#0B0B0D] focus:border-[#FF1E00] focus:outline-none"
                    />
                  </div>
                )}
              </div>

              {/* Nom optionnel pour la carte live */}
              <div className="space-y-1.5">
                <label
                  htmlFor="soutenir-member-name"
                  className="block text-xs font-bold text-[#0B0B0D]"
                >
                  Nom affiché sur votre carte
                </label>
                <input
                  id="soutenir-member-name"
                  type="text"
                  maxLength={32}
                  value={memberName}
                  onChange={(e) => setMemberName(e.target.value)}
                  placeholder="Ex. Camille"
                  className="w-full sm:max-w-sm bg-[#FAF9F6] border border-[#0B0B0D]/25 focus:border-[#FF1E00] px-4 py-2.5 text-sm text-[#0B0B0D] placeholder:text-[#45454B]/70 focus:outline-none"
                />
              </div>

              {/* CTA */}
              <div className="pt-2 space-y-3">
                {confirmed ? (
                  <div
                    className="bg-[#0B0B0D] text-[#FAF9F6] px-5 py-4 flex items-center gap-3 max-w-md"
                    style={{
                      clipPath:
                        'polygon(0 0, 100% 0, 100% calc(100% - 14px), calc(100% - 14px) 100%, 0 100%)',
                    }}
                  >
                    <IconCheck size={18} className="text-[#FF7B6B] shrink-0" />
                    <div className="text-sm leading-snug">
                      C’est noté pour{' '}
                      <span className="tabular-nums font-bold">
                        {amount} €{freqSuffix}
                      </span>
                      . Le paiement sera branché lors de la mise en ligne.
                    </div>
                  </div>
                ) : (
                  <CesureButton
                    label={`Soutenir · ${amount} €${freqSuffix}`}
                    variant="primary"
                    icon="arrow"
                    onClick={handleConfirm}
                  />
                )}

                <p className="text-xs text-[#45454B]">
                  Sans engagement. Arrêt en un clic.
                </p>
              </div>
            </div>

            {/* Colonne droite : Carte de soutien live (5 cols) */}
            <div className="lg:col-span-5">
              <div
                aria-label="Aperçu de la carte de soutien L'Assez"
                className="relative bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-7 space-y-7 overflow-hidden"
                style={{
                  clipPath:
                    'polygon(0 0, calc(100% - 26px) 0, 100% 26px, 100% 100%, 0 100%)',
                }}
              >
                <span
                  aria-hidden="true"
                  className="pointer-events-none absolute -right-10 -top-10 w-36 h-36 bg-[#FF1E00]/20 -rotate-12"
                />

                <div className="relative z-10 flex items-start justify-between gap-4">
                  <div className="space-y-2">
                    <LassezStandaloneLogo
                      height={22}
                      inkColor="#FAF9F6"
                      accentColor="#FF1E00"
                    />
                    <div className="text-[10px] font-bold uppercase tracking-[0.14em] text-[#FF7B6B]">
                      Carte de soutien
                    </div>
                  </div>
                  <span className="text-xs font-bold tabular-nums text-white/75">
                    N° 2026-0418
                  </span>
                </div>

                <div className="relative z-10 flex items-end justify-between gap-4 pt-3 border-t border-white/15">
                  <div className="space-y-3 min-w-0">
                    <div className="space-y-0.5">
                      <div className="text-[10px] font-semibold uppercase tracking-[0.1em] text-white/60">
                        Titulaire
                      </div>
                      <div className="font-display font-black text-xl sm:text-2xl tracking-[-0.02em] truncate">
                        {displayName}
                      </div>
                    </div>

                    <div className="inline-flex items-center bg-[#FF1E00] text-[#FAF9F6] px-3 py-1 text-xs font-bold tabular-nums">
                      <span>{cardBadge}</span>
                    </div>
                  </div>

                  <div className="shrink-0">
                    <LassezApostropheWalker
                      size={74}
                      onDark
                      mode={confirmed ? 'kick' : 'walk'}
                    />
                  </div>
                </div>
              </div>
            </div>
          </section>

          <EditorialBevelDivider />

          {/* 3. BUDGET : JAUGE & RÉPARTITION */}
          <section
            aria-label="Budget"
            className="bg-[#E9E9E5] p-6 sm:p-9 space-y-8"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 24px) 0, 100% 24px, 100% 100%, 0 100%)',
            }}
          >
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="space-y-1">
                <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                  Budget
                </span>
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
                  680 soutiens sur les 1 000 visés
                </h2>
              </div>
              <span className="text-sm font-bold text-[#0B0B0D] tabular-nums">
                68 %
              </span>
            </div>

            {/* Jauge poussée physiquement par Le Signe en Marche */}
            <div className="relative pt-10">
              <div
                aria-hidden="true"
                className="absolute top-0 -translate-x-1/2 pointer-events-none"
                style={{ left: '68%' }}
              >
                <LassezApostropheWalker size={46} mode="push" />
              </div>
              <div className="w-full h-5 bg-[#0B0B0D] overflow-hidden">
                <div
                  className="h-full bg-[#FF1E00]"
                  style={{ width: '68%' }}
                  role="progressbar"
                  aria-valuenow={68}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-label="680 soutiens sur les 1 000 visés"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 md:gap-0 md:divide-x md:divide-[#0B0B0D]/15 pt-4 border-t border-[#0B0B0D]/15">
              {BUDGET_BREAKDOWN.map((item, i) => (
                <div
                  key={item.title}
                  className={`space-y-1.5 ${
                    i === 0 ? 'md:pr-6' : i === 2 ? 'md:pl-6' : 'md:px-6'
                  }`}
                >
                  <div className="font-display font-black text-3xl text-[#FF1E00] tabular-nums">
                    {item.pct}
                  </div>
                  <h3 className="font-display font-bold text-base text-[#0B0B0D]">
                    {item.title}
                  </h3>
                  <p className="text-xs leading-relaxed text-[#45454B]">
                    {item.detail}
                  </p>
                </div>
              ))}
            </div>
          </section>

          {/* 4. FAQ CONCISE */}
          <section aria-label="Questions fréquentes" className="space-y-6">
            <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
              Questions fréquentes
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 border-t border-[#0B0B0D]/15 pt-6">
              {FAQ_ITEMS.map((item) => (
                <div key={item.q} className="space-y-2">
                  <h3 className="font-display font-bold text-lg leading-snug text-[#0B0B0D]">
                    {item.q}
                  </h3>
                  <p className="text-sm leading-relaxed text-[#45454B]">
                    {item.a}
                  </p>
                </div>
              ))}
            </div>
          </section>
    </div>
  );

  if (embedded) return content;

  return (
    <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased selection:bg-[#FF1E00] selection:text-white overflow-x-clip">
      <FinalHeader
        buttonFamily="cesure"
        activeRubric={activeRubric}
        onSelectRubric={setActiveRubric}
      />
      <main id="contenu-principal" className="flex-1">
        {content}
      </main>
      <FinalFooter />
    </div>
  );
}
