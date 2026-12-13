'use client';

import React, { useState, useEffect, useCallback, useRef } from 'react';
import { IconChevronLeft, IconChevronRight, IconArrowRight } from '@tabler/icons-react';
import { SoftButton } from '@/components/uibrik/soft-button/soft-button';
import type { ArticleItem } from '../data';

interface EditorialHeroCarouselProps {
  articles: ArticleItem[];
  onSelectArticle: (article: ArticleItem) => void;
  onOpenComprendre: () => void;
}

export default function EditorialHeroCarousel({
  articles,
  onSelectArticle,
  onOpenComprendre,
}: EditorialHeroCarouselProps) {
  const totalSlides = articles.length + 1;
  const [currentIndex, setCurrentIndex] = useState(0);
  const [isHovered, setIsHovered] = useState(false);
  const [progress, setProgress] = useState(0);
  const [isAnimating, setIsAnimating] = useState(false);
  const animatingRef = useRef(false);

  const goTo = useCallback((idx: number) => {
    if (animatingRef.current) return;
    animatingRef.current = true;
    setIsAnimating(true);
    setCurrentIndex(idx);
    window.setTimeout(() => {
      animatingRef.current = false;
      setIsAnimating(false);
    }, 580);
  }, []);

  useEffect(() => {
    setProgress(0);
  }, [currentIndex]);

  useEffect(() => {
    if (totalSlides <= 1 || isHovered) return;
    const interval = setInterval(() => {
      setProgress((prev) => Math.min(100, prev + (50 / 6000) * 100));
    }, 50);
    return () => clearInterval(interval);
  }, [totalSlides, isHovered]);

  useEffect(() => {
    if (progress >= 100) {
      setProgress(0);
      goTo((currentIndex + 1) % totalSlides);
    }
  }, [progress, currentIndex, totalSlides, goTo]);

  if (!articles || articles.length === 0) return null;

  const handleNext = () => goTo((currentIndex + 1) % totalSlides);
  const handlePrev = () => goTo((currentIndex - 1 + totalSlides) % totalSlides);

  return (
    <div
      className="relative w-full min-h-[420px] sm:min-h-[400px] md:min-h-0 aspect-[4/5] sm:aspect-video md:aspect-[21/9] lg:h-[500px] rounded-[6px] overflow-visible bg-[#0B0B0D] border border-[#0B0B0D]/15 shadow-[0_18px_40px_-20px_rgba(11,11,13,0.45)]"
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      {/* Top-left À la une flag */}
      <div className="absolute top-3.5 left-3.5 sm:top-5 sm:left-5 z-30 pointer-events-none flex items-center gap-2 rounded-[4px] bg-[#DC2620] text-white px-3 py-1.5 text-[13px] font-semibold shadow-md">
        <span className="w-1.5 h-1.5 rounded-full bg-white shrink-0" />
        <span>À la une</span>
        <span className="opacity-85 tabular-nums">
          {currentIndex + 1}/{totalSlides}
        </span>
      </div>

      {/* Top-right unified carousel control bar: Prev + Progress Pills + Next (keeps center photo 100% clear) */}
      <div className="absolute top-3.5 right-3.5 sm:top-5 sm:right-5 z-30 flex items-center gap-1.5 rounded-[6px] bg-[#0B0B0D]/75 backdrop-blur-md p-1 border border-white/15">
        <button
          type="button"
          onClick={handlePrev}
          aria-label="Article précédent"
          className="w-7 h-7 rounded-[4px] flex items-center justify-center text-white/85 hover:text-white hover:bg-white/15 transition-colors duration-150 cursor-pointer"
        >
          <IconChevronLeft size={16} stroke={2.2} />
        </button>

        <div className="flex items-center gap-1.5 px-1">
          {Array.from({ length: totalSlides }).map((_, i) => {
            const active = i === currentIndex;
            return (
              <button
                key={i}
                type="button"
                onClick={() => goTo(i)}
                aria-label={`Aller à la diapositive ${i + 1}`}
                className="relative h-1.5 rounded-full overflow-hidden transition-[width] duration-300 cursor-pointer bg-white/30"
                style={{ width: active ? 26 : 7 }}
              >
                {active && (
                  <span
                    className="absolute inset-y-0 left-0 bg-white rounded-full transition-[width] duration-75"
                    style={{ width: `${progress}%` }}
                  />
                )}
              </button>
            );
          })}
        </div>

        <button
          type="button"
          onClick={handleNext}
          aria-label="Article suivant"
          className="w-7 h-7 rounded-[4px] flex items-center justify-center text-white/85 hover:text-white hover:bg-white/15 transition-colors duration-150 cursor-pointer"
        >
          <IconChevronRight size={16} stroke={2.2} />
        </button>
      </div>

      {/* Inner Clip: Slides + Bottom Timer Bar */}
      <div className="absolute inset-0 overflow-hidden rounded-[5px]">
        <div
          className="absolute inset-0 flex"
          style={{
            width: `${totalSlides * 100}%`,
            transform: `translateX(-${(currentIndex * 100) / totalSlides}%)`,
            transition: isAnimating
              ? 'transform 580ms cubic-bezier(0.77, 0, 0.175, 1)'
              : 'none',
          }}
        >
          {articles.map((article, idx) => {
            const isActive = idx === currentIndex;
            return (
              <div
                key={article.id}
                className="relative shrink-0 h-full bg-[#0B0B0D]"
                style={{ width: `${100 / totalSlides}%` }}
              >
                <img
                  src={article.image}
                  alt={article.title}
                  className={`w-full h-full object-cover ${isActive ? 'hero-ken-burns' : ''}`}
                />
                <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-black/15 to-black/25 pointer-events-none" />
              </div>
            );
          })}

          {/* Comprendre final slide — authentic press archive collage aesthetic (no SaaS radial glow) */}
          <div
            key="comprendre-slide"
            className="relative shrink-0 h-full bg-[#F0F0EC] overflow-hidden"
            style={{ width: `${100 / totalSlides}%` }}
          >
            <img
              src="/da-preview/img/hero-collage.jpg"
              alt=""
              className="hidden sm:block absolute right-6 top-1/2 -translate-y-1/2 h-[82%] w-auto object-contain mix-blend-multiply opacity-90 pointer-events-none"
            />
            <div className="hidden sm:block absolute inset-y-0 left-0 w-[62%] bg-gradient-to-r from-[#F0F0EC] via-[#F0F0EC]/95 to-transparent pointer-events-none" />
          </div>
        </div>

        {/* Bottom Timer Bar */}
        <div className="absolute bottom-0 left-0 right-0 z-30 h-[3px] bg-white/15">
          <div
            className="h-full bg-[#DC2620] transition-[width] duration-75 ease-linear"
            style={{ width: `${progress}%` }}
          />
        </div>
      </div>

      {/* Text Overlays OUTSIDE inner clip so box-decoration-clone renders crisply */}
      {articles.map((article, idx) => {
        const isActive = idx === currentIndex;
        return (
          <div
            key={`overlay-${article.id}`}
            onClick={() => onSelectArticle(article)}
            role="button"
            tabIndex={isActive ? 0 : -1}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                onSelectArticle(article);
              }
            }}
            aria-hidden={!isActive}
            className={`absolute inset-0 z-20 cursor-pointer group/card focus:outline-none ${
              isActive ? 'pointer-events-auto' : 'pointer-events-none'
            }`}
          >
            {/* Bottom-right: Per-line stacked title + Vermilion rule + Mobile-inclusive Action Bar */}
            <div
              className={`absolute bottom-4 left-3.5 right-3.5 sm:left-auto sm:bottom-6 sm:right-6 md:bottom-8 md:right-8 sm:max-w-[76%] md:max-w-xl flex flex-col items-end transition-[transform,opacity] duration-500 delay-100 ${
                isActive ? 'translate-y-0 opacity-100' : 'translate-y-5 opacity-0'
              }`}
            >
              <h2
                className="text-right font-display font-extrabold tracking-[-0.025em]"
                style={{ lineHeight: '1.48' }}
              >
                <span className="inline bg-[#FAFAF8] group-hover/card:bg-white text-[#0B0B0D] text-[17px] sm:text-2xl md:text-[30px] lg:text-[33px] px-2.5 py-0.5 sm:px-3.5 sm:py-1 box-decoration-clone rounded-[3px] shadow-[0_8px_24px_rgba(0,0,0,0.35)] transition-colors duration-200">
                  {article.title}
                </span>
              </h2>

              <div className="w-full h-[2px] bg-[#DC2620] mt-1.5" />

              {/* Bottom bar: on mobile includes Lire l'article on left + Category/Date on right */}
              <div className="w-full sm:w-auto flex items-center justify-between gap-2 pt-1.5 sm:pt-0">
                <span className="sm:hidden inline-flex items-center gap-1.5 rounded-[4px] bg-[#FAFAF8] text-[#0B0B0D] px-2.5 py-1.5 text-[12px] font-semibold shadow-md">
                  <IconArrowRight size={14} stroke={2.4} className="text-[#DC2620]" />
                  <span>Lire l&apos;article</span>
                </span>

                <div className="inline-flex items-center overflow-hidden rounded-[4px] sm:rounded-t-none sm:rounded-b-[4px] shadow-md text-[12px] sm:text-[13px] font-semibold">
                  <span className="bg-[#FAFAF8] text-[#0B0B0D] px-2.5 sm:px-3 py-1.5">
                    {article.category}
                  </span>
                  <span className="bg-[#0B0B0D] text-[#FAFAF8] px-2.5 sm:px-3 py-1.5 tabular-nums">
                    {article.date}
                  </span>
                </div>
              </div>
            </div>

            {/* Desktop bottom-left: Tactile "Lire l'article" button */}
            <div
              className={`hidden sm:block absolute bottom-6 left-6 md:bottom-8 md:left-8 transition-[transform,opacity] duration-500 delay-150 ${
                isActive ? 'translate-y-0 opacity-100' : 'translate-y-5 opacity-0'
              }`}
            >
              <span className="inline-flex items-center gap-2 rounded-[5px] bg-[#FAFAF8] group-hover/card:bg-[#DC2620] text-[#0B0B0D] group-hover/card:text-white px-4 py-2 text-[13px] font-semibold shadow-lg transition-colors duration-200">
                <IconArrowRight
                  size={15}
                  stroke={2.4}
                  className="text-[#DC2620] group-hover/card:text-white group-hover/card:translate-x-1 transition-[transform,color] duration-200"
                />
                <span>Lire l&apos;article</span>
              </span>
            </div>
          </div>
        );
      })}

      {/* Final Comprendre Slide Overlay (Paper archive editorial style) */}
      {(() => {
        const isActive = currentIndex === articles.length;
        return (
          <div
            onClick={onOpenComprendre}
            role="button"
            tabIndex={isActive ? 0 : -1}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                onOpenComprendre();
              }
            }}
            aria-hidden={!isActive}
            className={`absolute inset-0 z-20 flex flex-col justify-between p-6 sm:p-10 md:p-14 cursor-pointer focus:outline-none ${
              isActive ? 'pointer-events-auto' : 'pointer-events-none'
            }`}
          >
            <div className="h-7" />

            <div
              className={`my-auto max-w-xl space-y-4 transition-[transform,opacity] duration-500 delay-150 ${
                isActive ? 'translate-y-0 opacity-100' : 'translate-y-4 opacity-0'
              }`}
            >
              <p className="text-sm font-semibold text-[#52525B]">
                Le monde est complexe.
              </p>
              <h2 className="font-display font-black text-3xl sm:text-5xl text-[#0B0B0D] tracking-[-0.03em] leading-[0.98]">
                Comprendre{' '}
                <span className="relative inline-block">
                  le système.
                  <span
                    aria-hidden="true"
                    className="block w-full h-[3px] bg-[#DC2620] mt-1"
                  />
                </span>
              </h2>
              <p className="text-[15px] sm:text-base text-[#27272A] leading-relaxed border-l-2 border-[#DC2620] pl-4 max-w-md">
                Fisc, lobbies, dette : nos dossiers pédagogiques et pièces publiques pour lire les rouages du pouvoir.
              </p>
            </div>

            <div
              className={`transition-[transform,opacity] duration-500 delay-200 ${
                isActive ? 'translate-y-0 opacity-100' : 'translate-y-4 opacity-0'
              }`}
            >
              <SoftButton
                variant="primary"
                size="md"
                radius={6}
                onClick={(e) => {
                  e.stopPropagation();
                  onOpenComprendre();
                }}
              >
                Accéder aux dossiers
              </SoftButton>
            </div>
          </div>
        );
      })()}
    </div>
  );
}
