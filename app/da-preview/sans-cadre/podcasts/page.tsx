'use client';

import React, { useState } from 'react';
import {
  LassezOpticsDefs,
  VelocityCometProgress,
  ProgressiveBlurMasthead,
  DissolvedBottomCompass,
  OpenPodcastsExperience,
} from '@/components/lassez-open';

const PODCAST_CHAPTERS = [
  { id: 'studio-top', label: '01 Studio & Onde' },
  { id: 'transcription', label: '02 Transcription' },
];

export default function SansCadrePodcastsPage() {
  const [toast, setToast] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 2200);
  };

  return (
    <div className="min-h-screen bg-[#FAF8F4] text-[#0A0A0C] font-body antialiased selection:bg-[#E0241A] selection:text-white overflow-x-clip">
      <LassezOpticsDefs />
      <VelocityCometProgress />

      <ProgressiveBlurMasthead activePath="podcasts" />

      <main className="pt-[108px] md:pt-[76px] pb-16">
        <OpenPodcastsExperience />
      </main>

      <DissolvedBottomCompass
        activeChapter="studio-top"
        chapterMap={PODCAST_CHAPTERS}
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
