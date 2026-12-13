'use client';

import React, { useRef, useState } from 'react';
import { gsap } from 'gsap';
import { useGSAP } from '@gsap/react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconX } from '@tabler/icons-react';

export type DispatchBrief = {
  id: string;
  time: string;
  tag: string;
  headline: string;
  summary: string;
};

const DISPATCHES: DispatchBrief[] = [
  {
    id: 'd1',
    time: '10:18',
    tag: 'Énergie',
    headline: 'Tarifs de l’électricité : ce qui évolue au 1er février',
    summary:
      'La Commission de régulation de l’énergie confirme une baisse moyenne de 6 % pour les ménages au tarif réglementé, tandis que les offres de marché varient selon les options heures creuses.',
  },
  {
    id: 'd2',
    time: '09:42',
    tag: 'Transports',
    headline: 'Seine-et-Marne : une ligne de car express directe vers Massy',
    summary:
      'Vingt-deux communes rurales bénéficient désormais d’une rotation toutes les vingt minutes aux heures de pointe, incluse dans le passe Navigo.',
  },
  {
    id: 'd3',
    time: '08:55',
    tag: 'Culture',
    headline: 'Salles art et essai : +11 % de fréquentation chez les moins de 26 ans',
    summary:
      'La hausse automnale est portée par les séances débats et les festivals locaux en dehors des grands circuits commerciaux.',
  },
  {
    id: 'd4',
    time: '08:10',
    tag: 'Budget',
    headline: 'Départements : alerte sur les recettes des droits de mutation',
    summary:
      'Plusieurs collectivités révisent leur calendrier d’investissements scolaires et routiers avant le vote de la loi de finances.',
  },
  {
    id: 'd5',
    time: '07:35',
    tag: 'Climat',
    headline: 'Nappes phréatiques : bilan Contrasté avant les pluies d’hiver',
    summary:
      'Si la moitié nord retrouve des niveaux satisfaisants, le bassin méditerranéen demeure en vigilance sèche sur cinq bassins.',
  },
  {
    id: 'd6',
    time: 'Hier · 21:10',
    tag: 'Travail',
    headline: 'Semaine de quatre jours : premiers retours dans la métallurgie',
    summary:
      'Une enquête menée auprès de quatorze PME mesure une baisse nette de l’absentéisme sans recul de la production hebdomadaire.',
  },
];

export function OpticalLiveRibbon({
  onSelectBrief,
}: {
  onSelectBrief?: (brief: DispatchBrief) => void;
}) {
  const prefersReduced = useReducedMotion();
  const containerRef = useRef<HTMLDivElement | null>(null);
  const tweenRef = useRef<gsap.core.Tween | null>(null);
  const [selected, setSelected] = useState<DispatchBrief | null>(DISPATCHES[0]);

  useGSAP(
    () => {
      if (prefersReduced) return;
      const tracks = containerRef.current?.querySelectorAll('.ribbon-track');
      if (!tracks?.length) return;
      tweenRef.current = gsap.to(tracks, {
        xPercent: -50,
        duration: 38,
        ease: 'none',
        repeat: -1,
      });
    },
    { scope: containerRef, dependencies: [prefersReduced] }
  );

  const slowDown = () => {
    if (tweenRef.current) {
      gsap.to(tweenRef.current, {
        timeScale: 0,
        duration: 0.45,
        ease: 'power3.out',
      });
    }
  };

  const resume = () => {
    if (tweenRef.current) {
      gsap.to(tweenRef.current, {
        timeScale: 1,
        duration: 0.5,
        ease: 'power2.inOut',
      });
    }
  };

  const renderTrackItems = (interactive: boolean) => (
    <div className="flex items-center shrink-0">
      {[...DISPATCHES, ...DISPATCHES].map((item, i) => {
        const isCurrent = selected?.id === item.id;
        return (
          <button
            key={`${item.id}-${i}`}
            type="button"
            tabIndex={interactive ? 0 : -1}
            aria-hidden={!interactive}
            onClick={() => {
              if (!interactive) return;
              setSelected((cur) => (cur?.id === item.id ? null : item));
              onSelectBrief?.(item);
            }}
            className="inline-flex items-baseline gap-3 px-6 py-3 shrink-0 group cursor-pointer"
          >
            <span className="text-xs font-semibold tabular-nums text-[#E0241A]">
              {item.time}
            </span>
            <span className="text-xs font-bold uppercase tracking-[0.06em] text-[#52525A]">
              {item.tag}
            </span>
            <span
              className={`text-sm sm:text-base font-semibold tracking-[-0.01em] transition-colors ${
                isCurrent
                  ? 'text-[#E0241A] underline decoration-2 underline-offset-4'
                  : 'text-[#0A0A0C] group-hover:text-[#E0241A]'
              }`}
            >
              {item.headline}
            </span>
            <span aria-hidden="true" className="ml-4 text-black/20">
              /
            </span>
          </button>
        );
      })}
    </div>
  );

  return (
    <section
      id="direct"
      ref={containerRef}
      className="w-full bg-[#EFECE4] py-5 border-b border-black/10 overflow-hidden"
    >
      {/* Top quiet header inside container */}
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 flex items-center justify-between gap-4 pb-2">
        <div className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#0A0A0C]">
          <span className="w-2 h-2 rounded-full bg-[#E0241A]" />
          <span>En Direct · Le fil du jour</span>
        </div>
        <span className="text-xs text-[#52525A]">
          Survolez pour figer, touchez une brève pour lire l’essentiel
        </span>
      </div>

      {/* Double-Masked Optical Edge-Blur Ribbon */}
      {prefersReduced ? (
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-2 divide-y divide-black/10">
          {DISPATCHES.slice(0, 4).map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => setSelected(item)}
              className="w-full py-2.5 text-left flex flex-wrap items-baseline gap-3 cursor-pointer"
            >
              <span className="text-xs font-semibold tabular-nums text-[#E0241A]">
                {item.time}
              </span>
              <span className="text-xs font-bold uppercase text-[#52525A]">
                {item.tag}
              </span>
              <span className="text-sm font-semibold text-[#0A0A0C]">
                {item.headline}
              </span>
            </button>
          ))}
        </div>
      ) : (
        <div
          onMouseEnter={slowDown}
          onMouseLeave={resume}
          className="relative w-full h-12 overflow-hidden"
        >
          {/* Layer 1: Crisp Center Track */}
          <div
            className="ribbon-track flex items-center whitespace-nowrap will-change-transform"
            style={{
              maskImage:
                'linear-gradient(90deg, transparent 0%, #000 12%, #000 88%, transparent 100%)',
              WebkitMaskImage:
                'linear-gradient(90deg, transparent 0%, #000 12%, #000 88%, transparent 100%)',
            }}
          >
            {renderTrackItems(true)}
          </div>

          {/* Layer 2: Edge-Blurred Horizontal Motion Phantom */}
          <div
            aria-hidden="true"
            className="ribbon-track pointer-events-none absolute inset-0 flex items-center whitespace-nowrap will-change-transform"
            style={{
              filter: 'url(#la-x-md)',
              maskImage:
                'linear-gradient(90deg, #000 0%, #000 6%, transparent 18%, transparent 82%, #000 94%, #000 100%)',
              WebkitMaskImage:
                'linear-gradient(90deg, #000 0%, #000 6%, transparent 18%, transparent 82%, #000 94%, #000 100%)',
            }}
          >
            {renderTrackItems(false)}
          </div>
        </div>
      )}

      {/* Borderless Inline Expanded Dispatch Context */}
      <AnimatePresence initial={false}>
        {selected && (
          <motion.div
            key={selected.id}
            initial={prefersReduced ? { opacity: 0 } : { opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: 'auto' }}
            exit={prefersReduced ? { opacity: 0 } : { opacity: 0, height: 0 }}
            transition={{ duration: 0.22 }}
            className="overflow-hidden"
          >
            <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-3 pb-2">
              <div className="border-l-[3px] border-[#E0241A] pl-4 sm:pl-5 flex items-start justify-between gap-4 max-w-3xl">
                <div className="space-y-1">
                  <div className="flex items-center gap-2 text-xs">
                    <span className="font-semibold tabular-nums text-[#E0241A]">
                      {selected.time}
                    </span>
                    <span className="font-bold uppercase text-[#52525A]">
                      {selected.tag}
                    </span>
                  </div>
                  <p className="text-sm sm:text-base text-[#0A0A0C] leading-relaxed">
                    {selected.summary}
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setSelected(null)}
                  aria-label="Fermer la brève"
                  className="p-1 text-[#52525A] hover:text-[#0A0A0C] cursor-pointer shrink-0"
                >
                  <IconX size={15} />
                </button>
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </section>
  );
}
