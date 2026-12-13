'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowLeft } from '@tabler/icons-react';
import LogoLab, { ConceptLockup, type LogoConceptId } from './LogoLab';
import ButtonLab from './ButtonLab';

export default function LassezLabPage() {
  const [activeLogo, setActiveLogo] = useState<LogoConceptId>('massicot');
  const [toast, setToast] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2000);
  };

  return (
    <div className="min-h-screen bg-[#FAFAF8] text-[#0B0B0D] font-body">
      {/* Sticky Live Header testing the selected Logo Concept */}
      <header className="sticky top-0 z-40 bg-[#FAFAF8]/95 backdrop-blur-md border-b-2 border-[#0B0B0D]">
        <div className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 h-[76px] flex items-center justify-between gap-4">
          <div className="flex items-center gap-5">
            <ConceptLockup id={activeLogo} height={30} />
            <span className="hidden md:inline-block pl-5 border-l border-[#0B0B0D]/20 text-sm text-[#52525B]">
              Labo Identité &amp; Interactions
            </span>
          </div>

          <div className="flex items-center gap-3">
            <Link
              href="/da-preview/atelier"
              className="inline-flex items-center gap-2 h-9 px-3.5 rounded-[6px] bg-[#0B0B0D] text-[#FAFAF8] hover:bg-[#DC2620] text-sm font-medium transition-colors duration-150"
            >
              <span>Ouvrir l&apos;Atelier →</span>
            </Link>
            <Link
              href="/da-preview"
              className="inline-flex items-center gap-2 h-9 px-3.5 rounded-[6px] border border-[#0B0B0D]/20 bg-white hover:border-[#0B0B0D] text-sm font-medium transition-colors duration-150"
            >
              <IconArrowLeft size={15} />
              <span>Retour à la Une</span>
            </Link>
          </div>
        </div>
      </header>

      <main className="max-w-[1320px] mx-auto px-4 sm:px-6 lg:px-8 py-12 space-y-16">
        <div className="max-w-2xl space-y-3">
          <h1 className="font-display font-black text-4xl sm:text-5xl tracking-[-0.035em] leading-[0.98]">
            Logos &amp; boutons à flou directionnel.
          </h1>
          <p className="text-base sm:text-lg text-[#52525B] leading-relaxed">
            Testez les 4 pistes de logo directement dans le header ci-dessus, puis survolez et cliquez les 4 mécaniques de boutons à flou horizontal pur (X uniquement, bords haut/bas tranchants).
          </p>
        </div>

        <LogoLab
          activeLogo={activeLogo}
          onSelectLogo={(id) => {
            setActiveLogo(id);
            notify(`Logo « ${id} » activé dans le header`);
          }}
        />

        <ButtonLab onNotify={notify} />
      </main>

      {toast && (
        <div className="fixed bottom-5 right-5 z-50 rounded-[6px] bg-[#0B0B0D] text-white px-4 py-2.5 text-sm font-medium shadow-xl border border-white/15">
          {toast}
        </div>
      )}
    </div>
  );
}
