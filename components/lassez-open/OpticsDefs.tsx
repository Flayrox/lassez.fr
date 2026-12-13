'use client';

import React, { useRef } from 'react';
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { useGSAP } from '@gsap/react';

gsap.registerPlugin(ScrollTrigger, useGSAP);

/**
 * Single static GPU 60fps 1D horizontal blur filter bank.
 * Never animate stdDeviation per frame — only animate opacity/transform on phantom layers.
 */
export function LassezOpticsDefs() {
  return (
    <svg
      className="pointer-events-none fixed h-0 w-0 overflow-hidden"
      aria-hidden="true"
    >
      <defs>
        <filter
          id="la-x-micro"
          colorInterpolationFilters="sRGB"
          x="-40%"
          y="-15%"
          width="180%"
          height="130%"
        >
          <feGaussianBlur in="SourceGraphic" stdDeviation="3.5 0" />
        </filter>
        <filter
          id="la-x-sm"
          colorInterpolationFilters="sRGB"
          x="-50%"
          y="-15%"
          width="200%"
          height="130%"
        >
          <feGaussianBlur in="SourceGraphic" stdDeviation="9 0" />
        </filter>
        <filter
          id="la-x-md"
          colorInterpolationFilters="sRGB"
          x="-60%"
          y="-15%"
          width="220%"
          height="130%"
        >
          <feGaussianBlur in="SourceGraphic" stdDeviation="16 0" />
        </filter>
        <filter
          id="la-x-lg"
          colorInterpolationFilters="sRGB"
          x="-70%"
          y="-20%"
          width="240%"
          height="140%"
        >
          <feGaussianBlur in="SourceGraphic" stdDeviation="28 0" />
        </filter>
        <filter
          id="la-x-xl"
          colorInterpolationFilters="sRGB"
          x="-80%"
          y="-20%"
          width="260%"
          height="140%"
        >
          <feGaussianBlur in="SourceGraphic" stdDeviation="36 0" />
        </filter>
      </defs>
    </svg>
  );
}

/**
 * Borderless full-bleed horizontal silkscreen transition seam weaving two adjacent color chapters.
 */
export function OpticalHorizonSeam({
  topColor = '#FAF8F4',
  bottomColor = '#0A0A0C',
}: {
  topColor?: string;
  bottomColor?: string;
}) {
  const seamRef = useRef<HTMLDivElement | null>(null);

  useGSAP(
    () => {
      if (
        typeof window !== 'undefined' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches
      ) {
        return;
      }
      const bands = seamRef.current?.querySelectorAll('.horizon-sliver');
      if (!bands?.length) return;
      bands.forEach((band, i) => {
        gsap.fromTo(
          band,
          { xPercent: i % 2 === 0 ? -12 : 12 },
          {
            xPercent: 0,
            ease: 'none',
            scrollTrigger: {
              trigger: seamRef.current,
              start: 'top 95%',
              end: 'top 45%',
              scrub: 0.4,
            },
          }
        );
      });
    },
    { scope: seamRef }
  );

  return (
    <div
      ref={seamRef}
      aria-hidden="true"
      className="relative h-14 w-full overflow-hidden pointer-events-none select-none"
      style={{ backgroundColor: bottomColor }}
    >
      <div
        className="absolute inset-0"
        style={{ filter: 'url(#la-x-lg)' }}
      >
        <div
          className="horizon-sliver h-3.5 w-[112%] -ml-[6%]"
          style={{
            backgroundColor: topColor,
            clipPath: 'polygon(0 0, 100% 0, 97% 100%, 2% 100%)',
          }}
        />
        <div
          className="horizon-sliver h-2.5 w-[88%] ml-[6%] mt-1"
          style={{
            backgroundColor: topColor,
            clipPath: 'polygon(3% 0, 99% 0, 96% 100%, 0 100%)',
          }}
        />
        <div
          className="horizon-sliver h-1.5 w-[64%] ml-[22%] mt-1 opacity-75"
          style={{ backgroundColor: '#E0241A' }}
        />
        <div
          className="horizon-sliver h-2 w-[54%] ml-[12%] mt-1 opacity-75"
          style={{ backgroundColor: topColor }}
        />
      </div>
    </div>
  );
}
