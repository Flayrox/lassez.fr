'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react';
import { OpticalDissolveButton } from '@/components/lassez-ui';

export type OpenHeroArticle = {
  id: string;
  category: string;
  readTime: string;
  date: string;
  author: string;
  title: string;
  excerpt: string;
  image: string;
};

export function OpenHeroCarousel({
  articles,
  onSelectArticle,
  onJumpComprendre,
}: {
  articles: OpenHeroArticle[];
  onSelectArticle: (article: OpenHeroArticle) => void;
  onJumpComprendre: () => void;
}) {
  const totalSlides = articles.length + 1;
  const [idx, setIdx] = useState(0);
  const [paused, setPaused] = useState(false);
  const [progress, setProgress] = useState(0);
  const [wiping, setWiping] = useState(false);

  const goTo = useCallback(
    (next: number) => {
      const wrapped = ((next % totalSlides) + totalSlides) % totalSlides;
      setWiping(true);
      setIdx(wrapped);
      setProgress(0);
      setTimeout(() => setWiping(false), 260);
    },
    [totalSlides]
  );

  useEffect(() => {
    if (paused) return;
    const t = setInterval(() => {
      setProgress((prev) => {
        if (prev >= 100) {
          goTo(idx + 1);
          return 0;
        }
        return prev + 1.25;
      });
    }, 75);
    return () => clearInterval(t);
  }, [paused, idx, goTo]);

  const isComprendreSlide = idx === articles.length;
  const activeArticle = !isComprendreSlide ? articles[idx] : null;

  return (
    <section
      id="une"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      className="relative w-full pt-[72px] bg-[#0A0A0C] text-white overflow-hidden"
    >
      <div className="relative w-full min-h-[520px] lg:aspect-[21/9] lg:max-h-[700px] overflow-hidden">
        {/* Background Layer: Photo Slide vs Warm Paper Comprendre Slide */}
        {!isComprendreSlide && activeArticle ? (
          <>
            <img
              key={activeArticle.id}
              src={activeArticle.image}
              alt={activeArticle.title}
              className={`hero-ken-burns w-full h-full object-cover object-center transition-all duration-300 ${
                wiping ? 'scale-[1.03]' : ''
              }`}
              style={{
                filter: wiping ? 'url(#la-x-lg)' : 'none',
              }}
            />
            <div
              aria-hidden="true"
              className="pointer-events-none absolute inset-0"
              style={{
                background:
                  'linear-gradient(180deg, rgba(10,10,12,0.22) 0%, rgba(10,10,12,0.18) 38%, rgba(10,10,12,0.82) 100%)',
              }}
            />
          </>
        ) : (
          /* Slide 4: Signature Paper Slide ("Comprendre le système.") */
          <div className="relative w-full h-full min-h-[520px] bg-[#EFECE4] text-[#0A0A0C] flex items-center overflow-hidden">
            <img
              src="/da-preview/img/ministry-duotone.jpg"
              alt="Architecture civique"
              className="hidden md:block absolute right-0 top-0 bottom-0 w-[52%] h-full object-cover grayscale contrast-125 opacity-35"
              style={{
                maskImage:
                  'linear-gradient(90deg, transparent 0%, #000 45%, #000 100%)',
                WebkitMaskImage:
                  'linear-gradient(90deg, transparent 0%, #000 45%, #000 100%)',
              }}
            />
            <div className="relative z-10 max-w-[1400px] mx-auto w-full px-5 sm:px-8 py-14 space-y-5">
              <div className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                <span className="w-2 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
                <span>Série pédagogique · En accès libre</span>
              </div>
              <h1 className="font-display font-black text-5xl sm:text-7xl lg:text-[5.5rem] leading-[0.9] tracking-[-0.045em] max-w-3xl">
                Comprendre le système.
              </h1>
              <p className="text-base sm:text-xl text-[#404046] max-w-xl leading-relaxed">
                Budget de la Sécurité sociale, financement public, concentration des médias : des fiches claires en trois temps pour ne plus subir l’actualité.
              </p>
              <div className="pt-2">
                <OpticalDissolveButton
                  label="Explorer Comprendre"
                  dark={false}
                  onClick={onJumpComprendre}
                />
              </div>
            </div>
          </div>
        )}

        {/* Borderless Top-Right Dissolved Optical Counter & Arrows */}
        <div className="absolute top-6 right-5 sm:right-8 z-20 flex items-center gap-4 px-5 py-2">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 bg-[#0A0A0C]/55 backdrop-blur-md"
            style={{
              maskImage:
                'linear-gradient(90deg, transparent 0%, #000 20%, #000 80%, transparent 100%)',
              WebkitMaskImage:
                'linear-gradient(90deg, transparent 0%, #000 20%, #000 80%, transparent 100%)',
            }}
          />
          <button
            type="button"
            onClick={() => goTo(idx - 1)}
            aria-label="Sujet précédent"
            className="relative z-10 text-white/80 hover:text-[#E0241A] transition-colors cursor-pointer"
          >
            <IconChevronLeft size={16} />
          </button>
          <span className="relative z-10 text-xs font-semibold tabular-nums text-white">
            0{idx + 1} / 0{totalSlides}
          </span>
          <button
            type="button"
            onClick={() => goTo(idx + 1)}
            aria-label="Sujet suivant"
            className="relative z-10 text-white/80 hover:text-[#E0241A] transition-colors cursor-pointer"
          >
            <IconChevronRight size={16} />
          </button>
        </div>

        {/* Preserved EditorialHeroCarousel Signature: box-decoration-clone Title + Open CTA */}
        {!isComprendreSlide && activeArticle && (
          <div className="absolute inset-x-0 bottom-8 sm:bottom-12 z-20">
            <div className="max-w-[1400px] mx-auto px-5 sm:px-8 flex flex-col md:flex-row md:items-end justify-between gap-6">
              {/* Bottom-left: Open Dissolve CTA */}
              <div className="order-2 md:order-1">
                <OpticalDissolveButton
                  label="Lire l'article"
                  dark={true}
                  onClick={() => onSelectArticle(activeArticle)}
                />
              </div>

              {/* Bottom-right: Per-line box-decoration-clone paper strips + vermilion rule */}
              <div className="order-1 md:order-2 md:text-right max-w-2xl space-y-3">
                <div className="text-xs font-bold uppercase tracking-[0.08em] text-[#F8F7F2]/90">
                  <span className="text-[#E0241A] mr-2">/</span>
                  {activeArticle.category} · {activeArticle.readTime}
                </div>

                <h1 className="font-display font-black text-3xl sm:text-5xl lg:text-[3.3rem] leading-[1.06] tracking-[-0.03em]">
                  <span
                    className="box-decoration-clone bg-[#F8F7F2] text-[#0A0A0C] px-3 py-1"
                    style={{ boxDecorationBreak: 'clone', WebkitBoxDecorationBreak: 'clone' }}
                  >
                    {activeArticle.title}
                  </span>
                </h1>

                <div className="inline-block w-24 h-[2px] bg-[#E0241A]" />

                <p className="text-sm text-white/85">
                  {activeArticle.author} · {activeArticle.date}
                </p>
              </div>
            </div>
          </div>
        )}

        {/* Bottom 2px Optical Slide Timer Wire */}
        <div
          aria-hidden="true"
          className="absolute bottom-0 inset-x-0 h-[2px] bg-white/15 z-30"
        >
          <div
            className="h-full bg-[#E0241A] transition-[width] duration-75 ease-linear"
            style={{ width: `${progress}%` }}
          />
        </div>
      </div>
    </section>
  );
}
