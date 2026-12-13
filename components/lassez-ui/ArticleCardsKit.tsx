'use client';

import React, { useId, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconArrowRight,
  IconBookmark,
  IconBookmarkFilled,
  IconChevronDown,
  IconClock,
} from '@tabler/icons-react';

export function FeaturedArticleCard({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const [saved, setSaved] = useState(false);

  return (
    <article className="group rounded-[14px] bg-white border border-black/20 shadow-[0_14px_38px_-20px_rgba(0,0,0,0.16)] overflow-hidden grid grid-cols-1 lg:grid-cols-12">
      {/* 7 cols Edge-to-Edge Full-Bleed Photo */}
      <div className="lg:col-span-7 relative min-h-[260px] sm:min-h-[360px] bg-[#0A0A0C] overflow-hidden">
        <img
          src="/da-preview/img/hero-collage.jpg"
          alt="Trains de nuit et mobilité européenne"
          className="w-full h-full object-cover transition-transform duration-500 ease-out group-hover:scale-[1.035]"
        />
        <div
          className="absolute inset-0 pointer-events-none"
          style={{
            background:
              'linear-gradient(180deg, rgba(10,10,12,0.08) 0%, rgba(10,10,12,0.38) 100%)',
          }}
        />

        {/* Corner optical crop marks on hover */}
        <span
          aria-hidden="true"
          className="pointer-events-none absolute top-4 left-4 w-4 h-4 border-t border-l border-white opacity-0 group-hover:opacity-100 transition-opacity duration-200"
        />
        <span
          aria-hidden="true"
          className="pointer-events-none absolute bottom-4 right-4 w-4 h-4 border-b border-r border-[#E0241A] opacity-0 group-hover:opacity-100 transition-opacity duration-200"
        />

        {/* Obsidian Badge with signature diagonal vermilion slash */}
        <span className="absolute top-4 left-4 inline-flex items-center gap-2 rounded-[6px] bg-[#0A0A0C] text-white px-3 py-1.5 text-xs font-semibold shadow-lg group-hover:translate-x-1.5 transition-transform duration-200">
          <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
          <span>À la une · Grand format</span>
        </span>
      </div>

      {/* 5 cols Crisp Editorial Typography */}
      <div className="lg:col-span-5 p-6 sm:p-8 flex flex-col justify-between gap-6 bg-white">
        <div className="space-y-4">
          <div className="flex items-start justify-between gap-2">
            <div className="flex items-center gap-3 text-xs">
              <span className="font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                Mobilité · Écologie
              </span>
              <span className="inline-flex items-center gap-1 text-[#57534E] tabular-nums">
                <IconClock size={13} />
                <span>6 min</span>
              </span>
            </div>
            <span className="font-display font-black text-3xl leading-none text-black/15 tabular-nums select-none">
              01
            </span>
          </div>

          <h3 className="font-display font-black text-2xl sm:text-3xl leading-[1.02] tracking-[-0.03em] text-[#0A0A0C]">
            <span className="link-rise">
              Trains de nuit : pourquoi la relance cale encore face à l’aérien
            </span>
          </h3>

          <p className="text-sm sm:text-base text-[#404046] leading-relaxed">
            Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes saturés par les travaux : état des lieux d’une promesse climatique très attendue mais sous-équipée.
          </p>
        </div>

        <div className="border-t border-black/15 pt-4 flex items-center justify-between gap-3">
          <div className="text-xs text-[#57534E]">
            <span className="font-semibold text-[#0A0A0C]">Camille Laurent</span> · Aujourd’hui
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => {
                setSaved(!saved);
                onNotify?.(
                  !saved ? 'Article ajouté à votre liste de lecture' : 'Retiré de la liste'
                );
              }}
              aria-label="Enregistrer l'article"
              className="h-9 w-9 rounded-[8px] inline-flex items-center justify-center border border-black/15 bg-[#F8F7F3] hover:border-[#0A0A0C] text-[#0A0A0C] transition-colors cursor-pointer"
            >
              {saved ? (
                <IconBookmarkFilled size={16} className="text-[#E0241A]" />
              ) : (
                <IconBookmark size={16} />
              )}
            </button>
            <button
              type="button"
              onClick={() => onNotify?.('Lecture : Trains de nuit')}
              className="inline-flex items-center gap-1.5 h-9 px-4 rounded-[8px] bg-[#0A0A0C] group-hover:bg-[#E0241A] text-white text-xs font-semibold transition-colors cursor-pointer"
            >
              <span>Lire l&apos;article</span>
              <IconArrowRight size={14} />
            </button>
          </div>
        </div>
      </div>
    </article>
  );
}

export function StandardArticleCardsGrid({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const uid = useId().replace(/:/g, '');
  const flareId = `card-flare-${uid}`;

  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
      <svg className="pointer-events-none fixed h-0 w-0 overflow-hidden" aria-hidden="true">
        <defs>
          <filter id={flareId} x="-60%" y="-20%" width="220%" height="140%">
            <feGaussianBlur in="SourceGraphic" stdDeviation="12 0" />
          </filter>
        </defs>
      </svg>

      {/* Variant 1: Edge-to-Edge Photo Card + 1D Vermilion Horizontal Bottom Streak */}
      <article
        onClick={() => onNotify?.('Ouverture : Télétravail et La Défense')}
        className="group rounded-[14px] bg-white border border-black/15 overflow-hidden flex flex-col justify-between transition-[transform,border-color,box-shadow] duration-300 hover:-translate-y-0.5 hover:border-[#0A0A0C] hover:shadow-[0_14px_34px_-18px_rgba(0,0,0,0.18)] cursor-pointer"
      >
        <div>
          <div className="relative h-52 overflow-hidden bg-[#0A0A0C]">
            <img
              src="/da-preview/img/paris-defense.jpg"
              alt="Tours de bureaux à La Défense"
              className="w-full h-full object-cover transition-transform duration-500 ease-out group-hover:scale-[1.04]"
            />
            <div
              aria-hidden="true"
              className="pointer-events-none absolute -bottom-0.5 inset-x-0 h-[3px] opacity-0 group-hover:opacity-100 transition-opacity duration-200"
              style={{
                background:
                  'linear-gradient(90deg, transparent 5%, #E0241A 50%, transparent 95%)',
                filter: `url(#${flareId})`,
              }}
            />
            <div
              aria-hidden="true"
              className="pointer-events-none absolute bottom-0 inset-x-0 h-[2px] bg-[#E0241A] scale-x-0 group-hover:scale-x-100 transition-transform duration-300 origin-left"
            />
          </div>

          <div className="p-5 space-y-2.5">
            <div className="flex items-center justify-between text-xs">
              <span className="font-bold uppercase tracking-[0.06em] text-[#E0241A]">
                Économie
              </span>
              <span className="text-[#57534E] tabular-nums">5 min</span>
            </div>
            <h4 className="font-display font-black text-xl leading-[1.06] tracking-[-0.025em] text-[#0A0A0C] group-hover:text-[#E0241A] transition-colors">
              Télétravail et bureaux vides : la recomposition silencieuse de La Défense
            </h4>
            <p className="text-sm text-[#404046] line-clamp-2 leading-relaxed">
              Tours semi-occupées, reconversions en logements étudiants et nouveaux rythmes de semaine dans le premier quartier d’affaires européen.
            </p>
          </div>
        </div>

        <div className="px-5 py-3.5 border-t border-black/10 flex items-center justify-between text-xs font-medium text-[#57534E]">
          <span>Lucas Meyer</span>
          <IconArrowRight
            size={14}
            className="text-[#0A0A0C] group-hover:translate-x-1 transition-transform"
          />
        </div>
      </article>

      {/* Variant 2: DEEP OBSIDIAN #0A0A0C STATEMENT CARD (Sans photo — high contrast anchor) */}
      <article
        onClick={() => onNotify?.('Ouverture : Festivals indépendants')}
        className="group rounded-[14px] bg-[#0A0A0C] text-white border border-[#0A0A0C] hover:border-[#E0241A] p-6 flex flex-col justify-between transition-[transform,border-color,box-shadow] duration-300 hover:-translate-y-0.5 hover:shadow-[0_18px_40px_-18px_rgba(224,36,26,0.35)] cursor-pointer"
      >
        <div className="space-y-5">
          <div className="flex items-center justify-between text-xs">
            <span className="rounded-[6px] bg-white text-[#0A0A0C] px-2.5 py-0.5 font-bold">
              Culture · Chronique
            </span>
            <span className="text-white/60 tabular-nums">4 min</span>
          </div>

          <div className="flex items-center gap-3 pt-1">
            <span className="w-3 h-7 bg-[#E0241A] -skew-x-[18deg] shrink-0" />
            <div className="h-[1px] flex-1 bg-white/15" />
          </div>

          <h4 className="font-display font-black text-2xl sm:text-[1.65rem] leading-[1.03] tracking-[-0.03em] text-white">
            Festivals indépendants : la carte culturelle qui résiste loin des métropoles
          </h4>

          <p className="text-sm text-white/75 leading-relaxed">
            Face à la concentration des grands tourneurs, des dizaines d’événements associatifs réinventent les programmations locales à taille humaine.
          </p>
        </div>

        <div className="pt-4 mt-4 border-t border-white/15 flex items-center justify-between text-xs">
          <span className="text-white/65">Clara Vasseur</span>
          <span className="font-semibold text-white group-hover:text-[#E0241A] transition-colors">
            Lire la chronique →
          </span>
        </div>
      </article>

      {/* Variant 3: Entretien Card with Crisp Vermilion Quote Rule */}
      <article
        onClick={() => onNotify?.('Ouverture : Entretien Semaine de travail')}
        className="group rounded-[14px] bg-white border border-black/15 overflow-hidden flex flex-col justify-between transition-[transform,border-color,box-shadow] duration-300 hover:-translate-y-0.5 hover:border-[#0A0A0C] hover:shadow-[0_14px_34px_-18px_rgba(0,0,0,0.18)] cursor-pointer"
      >
        <div>
          <div className="relative h-52 overflow-hidden bg-[#0A0A0C]">
            <img
              src="/da-preview/img/ministry-duotone.jpg"
              alt="Architecture et vie active"
              className="w-full h-full object-cover grayscale contrast-125 transition-transform duration-500 ease-out group-hover:scale-[1.04]"
            />
            <span className="absolute bottom-3 left-3 rounded-[6px] bg-[#E0241A] text-white px-2.5 py-0.5 text-xs font-bold shadow-md">
              Grand entretien
            </span>
          </div>

          <div className="p-5">
            <div className="flex items-center justify-between text-xs mb-3">
              <span className="font-bold uppercase tracking-[0.06em] text-[#0A0A0C]">
                Société
              </span>
              <span className="text-[#57534E] tabular-nums">8 min</span>
            </div>

            <div className="border-l-[3px] border-[#E0241A] pl-3.5 space-y-2">
              <h4 className="font-display font-black text-xl leading-[1.06] tracking-[-0.025em] text-[#0A0A0C]">
                « Réduire la semaine de travail change d’abord notre rapport au temps »
              </h4>
              <p className="text-sm text-[#404046] line-clamp-2 leading-relaxed">
                Trois ans après les premiers retours de la semaine en quatre jours dans les PME françaises, entretien avec la sociologue Nadia Benali.
              </p>
            </div>
          </div>
        </div>

        <div className="px-5 py-3.5 border-t border-black/10 flex items-center justify-between text-xs font-medium text-[#57534E]">
          <span>Propos recueillis</span>
          <IconArrowRight
            size={14}
            className="text-[#0A0A0C] group-hover:translate-x-1 transition-transform"
          />
        </div>
      </article>
    </div>
  );
}

const LIVE_BRIEFS = [
  {
    id: 'b1',
    time: '10:18',
    tag: 'Énergie',
    title: 'Tarifs réglementés de l’électricité : ce qui bouge au 1er février',
    summary:
      'La Commission de régulation de l’énergie confirme une baisse moyenne de 6 % pour les ménages au tarif bleu. Les offres de marché restent plus contrastées selon les contrats heures creuses.',
  },
  {
    id: 'b2',
    time: '09:42',
    tag: 'Transports',
    title: 'Île-de-France : ouverture d’une nouvelle ligne de car express entre Seine-et-Marne et Massy',
    summary:
      'Vingt-deux communes rurales gagnent une liaison directe toutes les 20 minutes aux heures de pointe, intégrée au passe Navigo sans surcoût.',
  },
  {
    id: 'b3',
    time: '08:55',
    tag: 'Culture',
    title: 'Cinéma : les salles art et essai enregistrent leur meilleur automne depuis 2019',
    summary:
      'Portée par la fréquentation des moins de 26 ans et les séances accompagnées, la hausse atteint +11 % sur le trimestre.',
  },
  {
    id: 'b4',
    time: 'Hier · 21:10',
    tag: 'Budget',
    title: 'Finances locales : les départements alertent sur l’effet ciseaux des droits de mutation',
    summary:
      'Plusieurs collectivités ajustent leurs investissements scolaires et routiers en attendant le vote de la loi de finances.',
  },
];

export function LiveFeedRail({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [openId, setOpenId] = useState<string>('b1');

  return (
    <div className="rounded-[14px] bg-white border border-black/15 p-6 sm:p-8 shadow-[0_8px_28px_-18px_rgba(0,0,0,0.12)]">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-black/15 pb-4 mb-5">
        <div className="flex items-center gap-2.5">
          <span className="w-2.5 h-2.5 rounded-full bg-[#E0241A]" />
          <h4 className="font-display font-black text-xl tracking-[-0.02em] text-[#0A0A0C]">
            En Direct · Le fil du jour
          </h4>
        </div>
        <span className="text-xs font-medium text-[#57534E]">
          Cliquez une brève pour la déplier
        </span>
      </div>

      {/* High-Contrast Inverting Timeline Rail */}
      <div className="relative pl-5 border-l border-black/15 space-y-2.5">
        {LIVE_BRIEFS.map((brief) => {
          const isOpen = openId === brief.id;
          return (
            <div
              key={brief.id}
              className={`relative rounded-[10px] px-4 py-3 transition-colors duration-200 ${
                isOpen
                  ? 'bg-[#0A0A0C] text-white shadow-md'
                  : 'bg-[#F8F7F3] text-[#0A0A0C] border border-black/10 hover:border-black/30'
              }`}
            >
              <span
                aria-hidden="true"
                className={`absolute -left-[25px] top-4 w-2.5 h-2.5 rounded-full ring-2 ring-white transition-colors ${
                  isOpen ? 'bg-[#E0241A]' : 'bg-[#0A0A0C]/35'
                }`}
              />

              <button
                type="button"
                onClick={() => setOpenId(isOpen ? '' : brief.id)}
                className="w-full text-left group cursor-pointer"
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="space-y-1">
                    <div className="flex items-center gap-2.5 text-xs">
                      <span
                        className={`font-bold tabular-nums ${
                          isOpen ? 'text-[#E0241A]' : 'text-[#0A0A0C]'
                        }`}
                      >
                        {brief.time}
                      </span>
                      <span
                        className={`rounded-[5px] px-2 py-0.5 text-[11px] font-bold uppercase tracking-[0.04em] ${
                          isOpen
                            ? 'bg-white/15 text-white'
                            : 'bg-white text-[#404046] border border-black/10'
                        }`}
                      >
                        {brief.tag}
                      </span>
                    </div>
                    <div className="text-sm sm:text-base font-bold leading-snug">
                      {brief.title}
                    </div>
                  </div>
                  <IconChevronDown
                    size={16}
                    className={`shrink-0 mt-1 transition-transform duration-200 ${
                      isOpen
                        ? 'rotate-180 text-[#E0241A]'
                        : 'text-[#57534E] group-hover:text-[#0A0A0C]'
                    }`}
                  />
                </div>
              </button>

              <AnimatePresence initial={false}>
                {isOpen && (
                  <motion.div
                    initial={prefersReduced ? { opacity: 0 } : { opacity: 0, height: 0 }}
                    animate={{ opacity: 1, height: 'auto' }}
                    exit={prefersReduced ? { opacity: 0 } : { opacity: 0, height: 0 }}
                    transition={{ duration: 0.2 }}
                    className="overflow-hidden"
                  >
                    <div className="pt-3 pb-0.5 space-y-2.5">
                      <p className="text-sm text-white/80 leading-relaxed">
                        {brief.summary}
                      </p>
                      <button
                        type="button"
                        onClick={() => onNotify?.(`Brève ouverte : ${brief.tag}`)}
                        className="text-xs font-bold text-[#E0241A] hover:underline cursor-pointer"
                      >
                        Lire la brève complète →
                      </button>
                    </div>
                  </motion.div>
                )}
              </AnimatePresence>
            </div>
          );
        })}
      </div>
    </div>
  );
}
