'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowLeft } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import {
  BUTTON_FAMILIES,
  ButtonFamily,
  FinalActionButton,
} from './FinalButtons';
import {
  LassezApostropheWalker,
  LassezBreakingStrip,
  LassezEditorialLockup,
  LassezFaviconMark,
  LassezLivingLogo,
  LassezMascotFavicon,
  LassezMascotWordmark,
  LassezMicCartouche,
  LassezMonogramAvatar,
  LassezVerticalSpine,
  type WalkerMode,
} from './LassezSigneEnMarche';

export function FinalChartePage() {
  const [buttonFamily, setButtonFamily] = useState<ButtonFamily>('cesure');
  const [activeRubric, setActiveRubric] = useState<string>('À la une');
  const [mascotMode, setMascotMode] = useState<WalkerMode>('walk');
  const [toastMsg, setToastMsg] = useState<string | null>(null);

  const MASCOT_STATES: { id: WalkerMode; label: string; note: string }[] = [
    {
      id: 'walk',
      label: 'En marche',
      note: 'Allure éditoriale continue pour les transitions de rubriques et chargements.',
    },
    {
      id: 'sprint',
      label: 'En course',
      note: 'Direct et alerte rapide : foulée lancée au-dessus du rail d’information.',
    },
    {
      id: 'push',
      label: 'Pousser',
      note: 'Contre-pouvoir et investigation : pèse contre l’obstacle vertical.',
    },
    {
      id: 'kick',
      label: 'Casser',
      note: 'Coupure nette hors du cadre : idéal en fin de lecture ou carte Soutenir.',
    },
    {
      id: 'alert',
      label: 'Alerte !',
      note: 'Point d’exclamation arrimé au dos pour les dépêches et breaking news.',
    },
    {
      id: 'squint',
      label: 'Fact-check',
      note: 'Œil plissé dans le sceau de vérification : lecture critique des sources.',
    },
  ];
  const activePose =
    MASCOT_STATES.find((s) => s.id === mascotMode) ?? MASCOT_STATES[0];

  const notify = (msg: string) => {
    setToastMsg(msg);
    setTimeout(() => setToastMsg(null), 1800);
  };

  const handleShareTest = async (familyName: string) => {
    try {
      await navigator.clipboard.writeText(
        typeof window !== 'undefined'
          ? window.location.href
          : 'https://lassez.fr'
      );
    } catch {
      // Ignorer si clipboard bloqué
    }
    notify(`Lien copié (${familyName})`);
  };

  return (
    <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased selection:bg-[#FF1E00] selection:text-white overflow-x-clip">
      <FinalHeader
        buttonFamily={buttonFamily}
        activeRubric={activeRubric}
        onSelectRubric={setActiveRubric}
        alwaysShowSoutenirTab
      />

      <main id="contenu-principal" className="flex-1 pb-24">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-8 sm:pt-10 space-y-14">
          {/* En-tête de la page Charte */}
          <div className="space-y-4 border-b border-[#0B0B0D]/15 pb-6">
            <Link
              href="/da-preview/final"
              className="inline-flex items-center gap-2 text-xs font-bold text-[#FF1E00] hover:underline underline-offset-4"
            >
              <IconArrowLeft size={14} />
              <span>Retour à la Une</span>
            </Link>
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="space-y-1.5">
                <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#45454B]">
                  Système identitaire · Version 6izq
                </span>
                <h1 className="font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] leading-[1.02]">
                  Charte graphique & kit interactif
                </h1>
              </div>
              <p className="text-sm text-[#45454B] max-w-md">
                Mascotte constructiviste, favicons officiels, déclinaisons broadcast et banc des 4 familles de boutons regroupés hors de la page d’accueil.
              </p>
            </div>
          </div>

          {/* SECTION 1 : IDENTITÉ VIVANTE */}
          <section
            id="identite-vivante"
            aria-label="Identité vivante et variantes graphiques de L'Assez"
            className="space-y-6"
          >
            <div className="flex flex-wrap items-baseline justify-between gap-4 border-b border-[#0B0B0D]/15 pb-3">
              <div className="space-y-1">
                <span className="text-xs font-bold text-[#FF1E00]">
                  Système identitaire · L’apostrophe incarnée
                </span>
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                  Le Signe en Marche & variantes éditoriales
                </h2>
              </div>
              <p className="text-xs sm:text-sm text-[#45454B]">
                Déplace ton curseur pour tester le suivi du regard ou bascule d’état.
              </p>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
              {/* Planche interactive de la mascotte riggée (5 cols) */}
              <div
                className="lg:col-span-5 bg-[#E9E9E5] p-6 sm:p-7 flex flex-col justify-between gap-6"
                style={{
                  clipPath:
                    'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
                }}
              >
                <div className="space-y-1">
                  <span className="text-xs font-bold text-[#FF1E00]">
                    01 / Le Signe en Marche
                  </span>
                  <h3 className="font-display font-black text-xl tracking-[-0.02em]">
                    Mascotte éditoriale GPU
                  </h3>
                  <p className="text-xs text-[#45454B] max-w-xs leading-relaxed">
                    {activePose.note}
                  </p>
                </div>

                <div className="flex items-center justify-center py-4 bg-[#FAF9F6]/85">
                  <LassezApostropheWalker
                    size={156}
                    mode={mascotMode}
                    trackPointer
                  />
                </div>

                <div
                  role="group"
                  aria-label="Tester les états du Signe en Marche"
                  className="grid grid-cols-3 border border-[#0B0B0D]/15 bg-[#FAF9F6]"
                >
                  {MASCOT_STATES.map((st, idx) => {
                    const active = mascotMode === st.id;
                    return (
                      <button
                        key={st.id}
                        type="button"
                        onClick={() => setMascotMode(st.id)}
                        className={`py-2 px-1 text-xs font-bold transition-[background-color,color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
                          idx % 3 !== 0 ? 'border-l border-[#0B0B0D]/15' : ''
                        } ${idx >= 3 ? 'border-t border-[#0B0B0D]/15' : ''} ${
                          active
                            ? 'bg-[#FF1E00] text-[#FAF9F6]'
                            : 'text-[#0B0B0D] hover:bg-[#0B0B0D] hover:text-[#FAF9F6]'
                        }`}
                      >
                        {st.label}
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* Déclinaisons Favicons & Logos Mascotte + variantes 6izq (7 cols) */}
              <div className="lg:col-span-7 grid grid-cols-1 sm:grid-cols-2 gap-6">
                {/* 02 / Favicons Mascotte */}
                <div className="bg-[#FAF9F6] border border-[#0B0B0D]/15 p-5 flex flex-col justify-between gap-4">
                  <div className="w-full flex items-center justify-between text-xs font-bold gap-2">
                    <span className="text-[#FF1E00]">02 / Favicons Mascotte</span>
                    <span className="bg-[#0B0B0D] text-[#FAF9F6] px-2 py-0.5 text-[10px] font-bold">
                      eye actif
                    </span>
                  </div>

                  <div className="flex items-center justify-center gap-4">
                    <div className="flex flex-col items-center gap-1.5">
                      <LassezMascotFavicon size={54} variant="eye" />
                      <span className="text-[10px] font-bold text-[#FF1E00]">
                        Actif sur le site
                      </span>
                    </div>
                    <div className="flex flex-col items-center gap-1.5">
                      <LassezMascotFavicon size={54} variant="walker" />
                      <span className="text-[10px] font-semibold text-[#45454B]">
                        Avatar
                      </span>
                    </div>
                    <div className="flex flex-col items-center gap-1.5">
                      <LassezMascotFavicon size={54} variant="red" />
                      <span className="text-[10px] font-semibold text-[#45454B]">
                        Onglet vif
                      </span>
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center justify-center gap-2 pt-1">
                    <span className="inline-flex items-center gap-2 bg-[#E9E9E5] px-2.5 py-1 text-[11px] font-semibold text-[#0B0B0D]">
                      <LassezMascotFavicon size={16} variant="eye" />
                      <span>L’Assez — À la une</span>
                    </span>
                    <span className="inline-flex items-center gap-2 bg-[#0B0B0D] px-2.5 py-1 text-[11px] font-semibold text-[#FAF9F6]">
                      <LassezMascotFavicon size={16} variant="red" />
                      <span>L’Assez</span>
                    </span>
                  </div>
                </div>

                {/* 03 / Logos avec Mascotte */}
                <div className="bg-[#FAF9F6] border border-[#0B0B0D]/15 p-5 flex flex-col justify-between gap-4">
                  <div className="w-full flex items-center justify-between text-xs font-bold">
                    <span className="text-[#FF1E00]">03 / Logos Mascotte</span>
                    <span className="text-[#45454B]">Survol interactif</span>
                  </div>
                  <div className="flex flex-col items-center justify-center gap-4 py-1">
                    <LassezLivingLogo height={34} />
                    <LassezMascotWordmark height={24} />
                  </div>
                  <p className="text-xs text-[#45454B] text-center">
                    Apostrophe éveillée dans le tracé 6izq & manchette hybride en marche.
                  </p>
                </div>

                {/* 04 / Monogrammes */}
                <div className="bg-[#FAF9F6] border border-[#0B0B0D]/15 p-5 flex flex-col items-center justify-between gap-4 text-center">
                  <div className="w-full flex items-center justify-between text-xs font-bold">
                    <span className="text-[#FF1E00]">04 / Monogrammes</span>
                    <span className="text-[#45454B]">l’a · Favicon l’</span>
                  </div>
                  <div className="flex items-center justify-center gap-3.5">
                    <LassezMonogramAvatar size={76} />
                    <LassezMonogramAvatar size={76} inverted />
                    <LassezFaviconMark size={52} />
                  </div>
                  <p className="text-xs text-[#45454B]">
                    Extraction réelle 6izq du l’a social et du l’ lisible à 16 px.
                  </p>
                </div>

                {/* 05 / Broadcast */}
                <div className="bg-[#FAF9F6] border border-[#0B0B0D]/15 p-5 flex flex-col justify-between gap-4">
                  <div className="flex items-center justify-between text-xs font-bold">
                    <span className="text-[#FF1E00]">05 / Broadcast</span>
                    <span className="text-[#45454B]">Micro & Alerte</span>
                  </div>
                  <div className="flex flex-col items-start gap-3 w-full">
                    <LassezMicCartouche logoHeight={18} />
                    <LassezBreakingStrip className="w-full" />
                  </div>
                  <p className="text-xs text-[#45454B]">
                    Cartouche vidéo à filet rouge et bandeau direct à apostrophe noire.
                  </p>
                </div>

                {/* 06 / Tranche & Une noire */}
                <div className="sm:col-span-2 bg-[#E9E9E5] p-5 flex flex-wrap items-center justify-between gap-5">
                  <div className="flex items-center gap-4">
                    <LassezVerticalSpine height={92} />
                    <div className="space-y-1">
                      <span className="text-xs font-bold text-[#FF1E00]">
                        06 / Tranche & Une noire
                      </span>
                      <p className="text-xs text-[#45454B] max-w-[230px]">
                        Ruban vertical pour dossiers PDF / carrousels et cartouche sombre éditorial.
                      </p>
                    </div>
                  </div>
                  <LassezEditorialLockup />
                </div>
              </div>
            </div>
          </section>

          {/* SECTION 2 : BANC DES 4 FAMILLES DE BOUTONS */}
          <section
            id="boutons"
            className="bg-[#E9E9E5] p-6 sm:p-8 space-y-8"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 22px) 0, 100% 22px, 100% 100%, 0 100%)',
            }}
          >
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="space-y-1.5 max-w-xl">
                <h2 className="font-display font-black text-2xl tracking-[-0.025em]">
                  Banc des 4 familles de boutons
                </h2>
                <p className="text-sm text-[#45454B]">
                  La famille retenue sur la Une et les articles est <strong className="text-[#0B0B0D]">Césure Oblique</strong>. Compare les 4 variantes ci-dessous.
                </p>
              </div>
              <FinalActionButton
                family={buttonFamily}
                label="Soutenir le média"
                variant="primary"
                icon="arrow"
              />
            </div>

            <div className="divide-y divide-[#0B0B0D]/10 border-t border-[#0B0B0D]/15">
              {BUTTON_FAMILIES.map((fam) => {
                const isApplied = buttonFamily === fam.id;
                return (
                  <div
                    key={fam.id}
                    className="py-6 grid grid-cols-1 lg:grid-cols-12 gap-6 items-center"
                  >
                    <div className="lg:col-span-5 space-y-1">
                      <div className="flex items-center justify-between gap-3">
                        <h3 className="font-display font-bold text-lg">
                          {fam.name}
                        </h3>
                        <button
                          type="button"
                          onClick={() => setButtonFamily(fam.id)}
                          className={`text-xs font-semibold px-3 py-1.5 transition-[background-color,color] duration-150 cursor-pointer ${
                            isApplied
                              ? 'bg-[#FF1E00] text-white'
                              : 'border border-[#0B0B0D]/25 bg-white text-[#0B0B0D] hover:bg-[#0B0B0D] hover:text-white'
                          }`}
                        >
                          {isApplied ? 'Active' : 'Tester'}
                        </button>
                      </div>
                      <p className="text-xs text-[#45454B]">{fam.tagline}</p>
                    </div>

                    <div className="lg:col-span-7 flex flex-wrap items-center gap-4 sm:gap-6">
                      <FinalActionButton
                        family={fam.id}
                        label="Soutenir"
                        variant="primary"
                        icon="arrow"
                        compact
                      />
                      <FinalActionButton
                        family={fam.id}
                        label="Lire l’enquête"
                        variant="editorial"
                        icon="arrow"
                        href="/da-preview/final/article"
                        compact
                      />
                      <FinalActionButton
                        family={fam.id}
                        label="Partager"
                        activeLabel="Lien copié"
                        variant="utility"
                        icon="share"
                        onClick={() => handleShareTest(fam.name)}
                        compact
                      />
                    </div>
                  </div>
                );
              })}
            </div>
          </section>
        </div>
      </main>

      <FinalFooter />

      {toastMsg && (
        <div className="fixed bottom-5 right-5 z-50 bg-[#0B0B0D] text-white px-4 py-2 text-xs font-semibold">
          {toastMsg}
        </div>
      )}
    </div>
  );
}
