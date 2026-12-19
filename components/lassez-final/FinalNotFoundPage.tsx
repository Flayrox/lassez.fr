'use client';

import React from 'react';
import Link from 'next/link';
import { IconArrowUpRight } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import { CesureButton } from './FinalButtons';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

const RECENT_SUGGESTIONS = [
  {
    category: 'Écologie',
    title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien',
    href: '/da-preview/final/article',
  },
  {
    category: 'Économie',
    title: 'Zéro artificialisation : la fronde des maires contre le calcul des friches',
    href: '/da-preview/final/article',
  },
  {
    category: 'Podcasts',
    title: 'Ép. 48 : Le rail sous tension, qui paie vraiment la nuit ferroviaire ?',
    href: '/da-preview/final/podcasts',
  },
];

export function FinalNotFoundPage() {
  return (
    <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased">
      <FinalHeader
        buttonFamily="cesure"
        activeRubric=""
        onSelectRubric={() => {}}
        alwaysShowSoutenirTab
      />

      <main
        id="contenu-principal"
        className="flex-1 w-full flex items-center"
      >
        <div className="max-w-[1100px] mx-auto w-full px-5 sm:px-8 py-16 sm:py-24 space-y-14">
          <div className="flex flex-col md:flex-row md:items-end gap-8 justify-between border-b border-[#0B0B0D]/15 pb-12">
            <div className="space-y-5 max-w-xl">
              <div className="flex items-center gap-5">
                <p
                  aria-label="Erreur 404"
                  className="font-display font-black text-[5.5rem] sm:text-[8.5rem] leading-[0.88] tracking-[-0.04em] text-[#0B0B0D] tabular-nums"
                >
                  404
                </p>
                <LassezApostropheWalker
                  size={112}
                  mode="squint"
                  trackPointer
                />
              </div>

              <h1 className="font-display font-black text-3xl sm:text-4xl leading-[1.06] tracking-[-0.03em] text-[#0B0B0D]">
                Cette page n’existe pas ou a été déplacée.
              </h1>

              <p className="text-base leading-relaxed text-[#45454B]">
                L’adresse demandée ne correspond à aucun article ni dossier publié sur L’Assez.
              </p>

              <div className="flex flex-wrap items-center gap-3 pt-2">
                <CesureButton
                  label="Retour à la Une"
                  href="/da-preview/final"
                  variant="primary"
                  icon="arrow"
                />
                <CesureButton
                  label="Parcourir les rubriques"
                  href="/da-preview/final/rubrique?cat=politique"
                  variant="editorial"
                  icon="arrow"
                />
              </div>
            </div>
          </div>

          <section className="space-y-5">
            <h2 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
              Publications récentes
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              {RECENT_SUGGESTIONS.map((item) => (
                <Link
                  key={item.title}
                  href={item.href}
                  className="group block bg-[#EDEBE4] p-5 space-y-2 hover:bg-[#E9E9E5] transition-[background-color] duration-150"
                >
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-bold text-[#FF1E00]">
                      {item.category}
                    </span>
                    <IconArrowUpRight
                      size={15}
                      className="text-[#0B0B0D]/60 group-hover:text-[#FF1E00]"
                    />
                  </div>
                  <p className="font-display font-bold text-lg leading-snug text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                    {item.title}
                  </p>
                </Link>
              ))}
            </div>
          </section>
        </div>
      </main>

      <FinalFooter />
    </div>
  );
}
