'use client';

import React, { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { motion, useReducedMotion } from 'motion/react';
import { IconCheck } from '@tabler/icons-react';
import { LassezWordmark } from '@/app/da-preview/components/LassezLogo';
import { OpticalDissolveButton } from '@/components/lassez-ui';

const SUPPORT_AMOUNTS = [5, 10, 15, 25] as const;

export function OpenSupportAndNewsletter({
  onNotify,
}: {
  onNotify?: (msg: string) => void;
}) {
  const prefersReduced = useReducedMotion();
  const [freq, setFreq] = useState<'quotidienne' | 'hebdo'>('quotidienne');
  const [email, setEmail] = useState('');
  const [subscribed, setSubscribed] = useState(false);

  const [amount, setAmount] = useState<number>(10);
  const [holdPct, setHoldPct] = useState(0);
  const [pledged, setPledged] = useState(false);
  const holdTimerRef = useRef<number | null>(null);

  const netCost = (amount * 0.34).toFixed(2).replace('.', ',');

  const stopHold = () => {
    if (holdTimerRef.current !== null) {
      window.clearInterval(holdTimerRef.current);
      holdTimerRef.current = null;
    }
    setHoldPct(0);
  };

  const startHold = () => {
    if (pledged || holdTimerRef.current !== null) return;
    const startTime = Date.now();
    const duration = prefersReduced ? 100 : 850;
    holdTimerRef.current = window.setInterval(() => {
      const pct = Math.min(100, ((Date.now() - startTime) / duration) * 100);
      setHoldPct(pct);
      if (pct >= 100) {
        stopHold();
        setPledged(true);
        onNotify?.(`Merci ! Soutien de ${amount} €/mois enregistré (${netCost} € net).`);
      }
    }, 16);
  };

  useEffect(() => () => stopHold(), []);

  const handleSubscribe = (e: React.FormEvent) => {
    e.preventDefault();
    if (!email.trim()) return;
    setSubscribed(true);
    onNotify?.(`Réveil L’Assez (${freq}) activé pour ${email}`);
  };

  return (
    <>
      {/* ========================================================================
          OPEN MORNING BRIEF STRIP (#FAF8F4 — Zero Boxed Card)
         ======================================================================== */}
      <section className="w-full bg-[#FAF8F4] text-[#0A0A0C] py-16 sm:py-24 border-t border-black/10">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 grid grid-cols-1 lg:grid-cols-12 gap-10 items-end">
          <div className="lg:col-span-6 space-y-4">
            <div className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
              <span className="w-1.5 h-3.5 bg-[#E0241A] -skew-x-[18deg]" />
              <span>Le Réveil L’Assez · 7h30</span>
            </div>
            <h2 className="font-display font-black text-3xl sm:text-5xl leading-[0.98] tracking-[-0.035em]">
              L’essentiel de l’actu, sans bruit, chaque matin.
            </h2>
            <p className="text-base text-[#52525A] max-w-xl leading-relaxed">
              Trois faits marquants expliqués en quatre minutes, nos lectures du jour et la sélection culture — directement dans votre messagerie, sans publicité.
            </p>
          </div>

          <div className="lg:col-span-6 space-y-6">
            {/* Bare Underline Frequency Switch */}
            <div className="flex items-center gap-6">
              {(
                [
                  ['quotidienne', 'Quotidienne · 7h30'],
                  ['hebdo', 'Hebdo · Dimanche'],
                ] as const
              ).map(([id, label]) => {
                const active = freq === id;
                return (
                  <button
                    key={id}
                    type="button"
                    onClick={() => setFreq(id)}
                    className={`relative pb-1 text-xs font-semibold transition-colors cursor-pointer ${
                      active
                        ? 'text-[#0A0A0C]'
                        : 'text-[#52525A] hover:text-[#0A0A0C]'
                    }`}
                  >
                    <span>{label}</span>
                    {active && (
                      <motion.span
                        layoutId="open-nl-line"
                        className="absolute left-0 right-0 bottom-0 h-[2px] bg-[#E0241A]"
                      />
                    )}
                  </button>
                );
              })}
            </div>

            {subscribed ? (
              <div className="border-l-[3px] border-[#E0241A] pl-4 py-1 flex items-center justify-between gap-4">
                <div className="flex items-center gap-2.5 text-sm font-medium">
                  <IconCheck size={16} className="text-[#E0241A]" />
                  <span>
                    Inscription confirmée ({freq}) pour <strong>{email}</strong>.
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    setSubscribed(false);
                    setEmail('');
                  }}
                  className="text-xs underline text-[#52525A] hover:text-[#0A0A0C] cursor-pointer"
                >
                  Modifier
                </button>
              </div>
            ) : (
              <form
                onSubmit={handleSubscribe}
                className="flex flex-col sm:flex-row sm:items-center gap-5"
              >
                <input
                  type="email"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="vous@exemple.fr"
                  aria-label="Votre adresse e-mail"
                  className="flex-1 h-12 bg-transparent border-b border-black/30 focus:border-[#E0241A] text-base text-[#0A0A0C] placeholder:text-[#52525A]/70 focus:outline-none transition-colors"
                />
                <OpticalDissolveButton type="submit" label="S'inscrire" />
              </form>
            )}
          </div>
        </div>
      </section>

      {/* ========================================================================
          ACT 7: FULL-BLEED VERMILION SUPPORT MANIFESTO (#C41E1A)
         ======================================================================== */}
      <section
        id="soutien"
        className="w-full bg-[#C41E1A] text-white py-20 sm:py-28"
      >
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 space-y-10">
          <div className="text-xs font-bold uppercase tracking-[0.1em] text-white/85">
            Indépendance · 0 % milliardaire · 0 % publicité · 100 % lecteurs
          </div>

          {/* Inline Giant Typography Amount Selector (NO Pricing Cards) */}
          <div className="font-display font-black text-3xl sm:text-5xl lg:text-[3.6rem] leading-[1.08] tracking-[-0.035em] max-w-5xl">
            <span>Je soutiens L’Assez à hauteur de </span>
            <span className="inline-flex flex-wrap items-baseline gap-x-4 gap-y-2 mx-1 align-baseline">
              {SUPPORT_AMOUNTS.map((val) => {
                const active = amount === val;
                return (
                  <button
                    key={val}
                    type="button"
                    onClick={() => {
                      setAmount(val);
                      setPledged(false);
                    }}
                    className={`relative pb-1 tabular-nums transition-colors cursor-pointer ${
                      active
                        ? 'text-[#0A0A0C]'
                        : 'text-white/70 hover:text-white'
                    }`}
                  >
                    <span>{val} €</span>
                    {active && (
                      <motion.span
                        layoutId="support-inline-line"
                        className="absolute left-0 right-0 bottom-0 h-[3px] bg-white"
                        transition={
                          prefersReduced
                            ? { duration: 0 }
                            : { type: 'spring', stiffness: 420, damping: 30 }
                        }
                      />
                    )}
                  </button>
                );
              })}
            </span>
            <span> par mois.</span>
          </div>

          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-6 pt-2">
            <p className="text-base sm:text-lg text-white/90">
              Soit{' '}
              <strong className="text-[#0A0A0C] bg-white px-2 py-0.5 tabular-nums">
                {netCost} €
              </strong>{' '}
              par mois après crédit d’impôt de 66 %.
            </p>

            {/* Kokonut-inspired Press-and-Hold Open Control */}
            {pledged ? (
              <div className="inline-flex items-center gap-2.5 text-base font-bold text-white">
                <IconCheck size={20} />
                <span>Merci pour votre soutien ({amount} €/mois)</span>
              </div>
            ) : (
              <button
                type="button"
                onPointerDown={startHold}
                onPointerUp={stopHold}
                onPointerLeave={stopHold}
                onPointerCancel={stopHold}
                onKeyDown={(e) => {
                  if ((e.key === 'Enter' || e.key === ' ') && !e.repeat) {
                    e.preventDefault();
                    startHold();
                  }
                }}
                onKeyUp={stopHold}
                className="relative inline-flex items-center justify-center px-9 h-12 overflow-hidden select-none cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-white"
              >
                {/* Resting soft dissolved backing */}
                <span
                  aria-hidden="true"
                  className="pointer-events-none absolute inset-0 bg-[#0A0A0C]/35"
                  style={{
                    maskImage:
                      'linear-gradient(90deg, transparent 0%, #000 14%, #000 86%, transparent 100%)',
                    WebkitMaskImage:
                      'linear-gradient(90deg, transparent 0%, #000 14%, #000 86%, transparent 100%)',
                  }}
                />
                {/* Active press-and-hold solid obsidian progress sweep */}
                <span
                  aria-hidden="true"
                  className="pointer-events-none absolute inset-0 bg-[#0A0A0C] transition-opacity duration-150"
                  style={{
                    opacity: holdPct > 0 ? 1 : 0,
                    transformOrigin: '0% 50%',
                    transform: `scaleX(${holdPct / 100})`,
                  }}
                />
                <span
                  aria-hidden="true"
                  className="pointer-events-none absolute inset-x-0 bottom-0 h-[1.5px] bg-white/85"
                  style={{
                    maskImage:
                      'linear-gradient(90deg, transparent 0%, #000 14%, #000 86%, transparent 100%)',
                    WebkitMaskImage:
                      'linear-gradient(90deg, transparent 0%, #000 14%, #000 86%, transparent 100%)',
                  }}
                />
                <span className="relative z-10 text-sm font-semibold tracking-[-0.01em] text-white">
                  {holdPct > 0
                    ? `Maintenir… ${Math.round(holdPct)} %`
                    : 'Maintenir pour soutenir →'}
                </span>
              </button>
            )}
          </div>

          {/* Edge-to-edge Minimal Transparency Line */}
          <div className="pt-4 space-y-2.5">
            <div className="flex h-[3px] w-full bg-white/25">
              <div className="bg-white h-full" style={{ width: '65%' }} />
              <div className="bg-[#0A0A0C] h-full" style={{ width: '20%' }} />
              <div className="bg-white/50 h-full" style={{ width: '15%' }} />
            </div>
            <div className="flex flex-wrap gap-6 text-xs text-white/85">
              <span>65 % Rédaction &amp; piges</span>
              <span>20 % Podcasts &amp; formats</span>
              <span>15 % Infrastructure libre · 0 % pub</span>
            </div>
          </div>
        </div>
      </section>

      {/* ========================================================================
          FINITE EDITION COLOPHON & MONUMENTAL FOOTER (#0A0A0C)
         ======================================================================== */}
      <footer className="w-full bg-[#0A0A0C] text-[#FAF8F4] pt-16 pb-12 overflow-hidden">
        <div className="max-w-[1400px] mx-auto px-5 sm:px-8 space-y-14">
          <div className="grid grid-cols-1 md:grid-cols-12 gap-8 border-b border-white/15 pb-12">
            <div className="md:col-span-6 space-y-3">
              <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#E0241A]">
                Édition du jour terminée
              </p>
              <p className="font-display font-black text-2xl sm:text-3xl leading-tight tracking-[-0.025em]">
                Vous avez parcouru l’édition du dimanche 13 décembre. Prochaine édition demain matin à 7h30.
              </p>
            </div>

            <div className="md:col-span-3 space-y-2 text-sm text-white/70">
              <div className="text-xs font-bold uppercase tracking-[0.08em] text-white pb-1">
                Rubriques
              </div>
              <a href="#une" className="block hover:text-white">
                À la une
              </a>
              <a href="#direct" className="block hover:text-white">
                En Direct
              </a>
              <a href="#audio" className="block hover:text-white">
                Podcasts
              </a>
              <a href="#comprendre" className="block hover:text-white">
                Comprendre
              </a>
            </div>

            <div className="md:col-span-3 space-y-2 text-sm text-white/70">
              <div className="text-xs font-bold uppercase tracking-[0.08em] text-white pb-1">
                Prototypes DA
              </div>
              <Link href="/da-preview" className="block hover:text-white">
                Une classique (/da-preview)
              </Link>
              <Link href="/da-preview/atelier" className="block hover:text-white">
                Système UI (/da-preview/atelier)
              </Link>
              <Link href="/da-preview/lab" className="block hover:text-white">
                Labo Logos (/da-preview/lab)
              </Link>
            </div>
          </div>

          <div className="w-full flex justify-center pt-2">
            <LassezWordmark dark={true} height={92} className="w-full max-w-[920px] h-auto" />
          </div>
        </div>
      </footer>
    </>
  );
}
