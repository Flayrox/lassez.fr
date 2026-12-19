import React from 'react';
import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { CesureButton } from '@/components/lassez-final/FinalButtons';
import { LassezApostropheWalker } from '@/components/lassez-final/LassezSigneEnMarche';

export const metadata: Metadata = {
  title: "Page introuvable (404) | L'Assez",
  description: "Cette page n'existe pas ou a été déplacée sur L'Assez.",
};

export default function NotFound() {
  return (
    <Layout>
      <div className="max-w-[1100px] mx-auto w-full px-5 sm:px-8 py-16 sm:py-24">
        <div className="space-y-6 max-w-xl">
          <div className="flex items-center gap-5">
            <p
              aria-label="Erreur 404"
              className="font-display font-black text-[5.5rem] sm:text-[8.5rem] leading-[0.88] tracking-[-0.04em] text-[#0B0B0D] tabular-nums"
            >
              404
            </p>
            <LassezApostropheWalker size={112} mode="squint" trackPointer />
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
              href="/"
              variant="primary"
              icon="arrow"
            />
            <CesureButton
              label="Toutes les enquêtes"
              href="/enquetes"
              variant="editorial"
              icon="arrow"
            />
          </div>
        </div>
      </div>
    </Layout>
  );
}
