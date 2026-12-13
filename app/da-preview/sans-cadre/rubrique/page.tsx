'use client';

import React, { useState } from 'react';
import {
  LassezOpticsDefs,
  VelocityCometProgress,
  ProgressiveBlurMasthead,
  DissolvedBottomCompass,
  OpenRubriqueExperience,
} from '@/components/lassez-open';

const RUBRIQUE_CHAPTERS = [
  { id: 'rubrique-top', label: '01 Écologie & Société' },
];

export default function SansCadreRubriquePage() {
  const [toast, setToast] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2200);
  };

  return (
    <div className="min-h-screen bg-[#FAF8F4] text-[#0A0A0C] font-body antialiased selection:bg-[#E0241A] selection:text-white overflow-x-clip">
      <LassezOpticsDefs />
      <VelocityCometProgress />

      <ProgressiveBlurMasthead activePath="rubrique" />

      <main className="pt-[108px] md:pt-[76px] pb-16">
        <OpenRubriqueExperience />
      </main>

      <DissolvedBottomCompass
        activeChapter="rubrique-top"
        chapterMap={RUBRIQUE_CHAPTERS}
        onNotify={notify}
      />

      {toast && (
        <div className="fixed bottom-16 right-5 z-50 bg-[#0A0A0C] text-white px-4 py-2 text-xs font-semibold shadow-xl">
          {toast}
        </div>
      )}
    </div>
  );
}
