'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowRight, IconCheck } from '@tabler/icons-react';
import { LassezStandaloneLogo } from './LassezRibbonLogo';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

const FOOTER_RUBRICS: { label: string; href: string }[] = [
  { label: 'À la une', href: '/da-preview/final' },
  { label: 'Politique', href: '/da-preview/final/rubrique?cat=politique' },
  { label: 'Société', href: '/da-preview/final/rubrique?cat=societe' },
  { label: 'Écologie', href: '/da-preview/final/rubrique?cat=ecologie' },
  { label: 'Économie', href: '/da-preview/final/rubrique?cat=economie' },
  { label: 'Culture', href: '/da-preview/final/rubrique?cat=culture' },
  { label: 'Podcasts', href: '/da-preview/final/podcasts' },
];

export function FinalFooter() {
  const [email, setEmail] = useState('');
  const [subscribed, setSubscribed] = useState(false);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!email.trim()) return;
    setSubscribed(true);
    setEmail('');
  };

  return (
    <footer className="bg-[#0B0B0D] text-[#FAF9F6] border-t-2 border-[#FF1E00]">
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-14 space-y-12">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-12 gap-10 lg:gap-8 items-start">
          {/* Colonne 1 : Marque + Manifeste + Mascotte */}
          <div className="lg:col-span-4 space-y-5">
            <div className="inline-flex items-center gap-4 select-none">
              <LassezStandaloneLogo
                height={28}
                inkColor="#FAF9F6"
                accentColor="#FF1E00"
              />
              <span
                aria-hidden="true"
                className="w-[2px] h-9 bg-[#FF1E00] shrink-0"
              />
              <div className="flex flex-col justify-center font-display font-bold text-[10px] leading-[1.3] tracking-[0.14em] text-[#FAF9F6]/90">
                <span>ENQUÊTES</span>
                <span>RÉCIT</span>
                <span>RÉEL</span>
              </div>
            </div>
            <p className="text-sm leading-relaxed text-white/75 max-w-xs">
              0 % milliardaire, 0 % publicité, 100 % lecteurs. Journalisme d’enquête, récits documentés et décryptages indépendants.
            </p>
            <div className="pt-1">
              <LassezApostropheWalker
                size={54}
                onDark
                mode="idle"
                trackPointer
              />
            </div>
          </div>

          {/* Colonne 2 : Rubriques */}
          <div className="lg:col-span-2 space-y-4">
            <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
              Rubriques
            </h3>
            <ul className="space-y-2.5 text-sm">
              {FOOTER_RUBRICS.map((rubric) => (
                <li key={rubric.label}>
                  <Link
                    href={rubric.href}
                    className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                  >
                    {rubric.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Colonne 3 : Le Média */}
          <div className="lg:col-span-2 space-y-4">
            <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
              Le Média
            </h3>
            <ul className="space-y-2.5 text-sm">
              <li>
                <Link
                  href="/da-preview/final/article"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Enquête en Une
                </Link>
              </li>
              <li>
                <Link
                  href="/da-preview/final/comprendre"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Comprendre
                </Link>
              </li>
              <li>
                <Link
                  href="/da-preview/soutenir"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Soutenir L’Assez
                </Link>
              </li>
              <li>
                <Link
                  href="/da-preview/charte"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Charte & Kit Identitaire
                </Link>
              </li>
              <li>
                <Link
                  href="/da-preview/final/maintenance"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Disponibilité & Maintenance
                </Link>
              </li>
              <li>
                <Link
                  href="/da-preview/final/404"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Page 404
                </Link>
              </li>
            </ul>
          </div>

          {/* Colonne 4 : Newsletter */}
          <div className="lg:col-span-4 space-y-4">
            <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
              La dépêche du matin
            </h3>
            <p className="text-sm leading-relaxed text-white/75">
              Chaque semaine, nos nouvelles enquêtes et sources vérifiées directement par e-mail. Zéro spam.
            </p>

            {subscribed ? (
              <div
                className="inline-flex items-center gap-2 bg-[#1A1A1F] border border-[#FF1E00]/60 px-4 py-3 text-sm font-semibold text-[#FAF9F6]"
                style={{
                  clipPath:
                    'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                }}
              >
                <IconCheck size={16} className="text-[#FF7B6B] shrink-0" />
                <span>Inscription enregistrée</span>
              </div>
            ) : (
              <form
                onSubmit={handleSubmit}
                className="flex flex-col sm:flex-row gap-2.5"
              >
                <label htmlFor="footer-newsletter-email" className="sr-only">
                  Adresse e-mail
                </label>
                <input
                  id="footer-newsletter-email"
                  type="email"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="vous@exemple.fr"
                  className="flex-1 min-w-0 bg-white/10 border border-white/20 focus:border-[#FF1E00] px-3.5 py-2.5 text-sm text-[#FAF9F6] placeholder:text-white/50 focus:outline-none"
                />
                <button
                  type="submit"
                  className="inline-flex items-center justify-center gap-2 bg-[#FF1E00] hover:bg-[#FAF9F6] text-[#FAF9F6] hover:text-[#0B0B0D] px-5 py-2.5 text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer shrink-0 focus-visible:outline-2 focus-visible:outline-white"
                  style={{
                    clipPath:
                      'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                  }}
                >
                  <span>S’inscrire</span>
                  <IconArrowRight size={15} />
                </button>
              </form>
            )}
          </div>
        </div>

        {/* Colophon */}
        <div className="pt-6 border-t border-white/15 flex flex-wrap items-center justify-between gap-3 text-xs text-white/60">
          <span>© 2026 L’Assez · Média indépendant</span>
          <span className="font-display font-bold tracking-[0.04em] uppercase text-[#FAF9F6]/90">
            L’avenir est antifasciste.
          </span>
          <span>Paris</span>
        </div>
      </div>
    </footer>
  );
}
