import React, { useState } from 'react';
import { IconArrowRight, IconCheck } from '@tabler/icons-react';
import { LassezStandaloneLogo } from '@/components/lassez/LassezRibbonLogo';
import { LassezApostropheWalker } from '@/components/lassez/LassezSigneEnMarche';
import type { Category, SocialLink } from '@/lib/types';
import { filterPublicCategories, formatCategoryLabel } from '@/lib/site-helpers';

export function SiteFooter({
  categories = [],
  socials = [],
  hideNewsletter = false,
}: {
  categories?: Category[];
  socials?: SocialLink[];
  hideNewsletter?: boolean;
}) {
  const [email, setEmail] = useState('');
  const [website, setWebsite] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [confirmMsg, setConfirmMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const rubricLinks = [
    { label: 'À la une', href: '/' },
    ...filterPublicCategories(categories)
      .slice(0, 5)
      .map((c) => ({
        label: formatCategoryLabel(c.slug, c.name),
        href: `/${c.slug}`,
      })),
    { label: 'Podcasts', href: '/podcasts' },
  ];

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const cleaned = email.trim();
    if (!cleaned || submitting) return;
    setSubmitting(true);
    setErrorMsg(null);
    try {
      const res = await fetch('/api/newsletter', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: cleaned, website }),
      });
      const data = (await res.json().catch(() => ({}))) as {
        message?: string;
        error?: string;
      };
      if (!res.ok) {
        setErrorMsg(
          data.error || 'Inscription impossible pour le moment. Réessayez.'
        );
        return;
      }
      setConfirmMsg(
        data.message ||
          'Si cette adresse peut être inscrite, vous recevrez un e-mail de confirmation.'
      );
      setEmail('');
    } catch {
      setErrorMsg('Connexion interrompue. Réessayez dans un instant.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <footer className="bg-[#0B0B0D] text-[#FAF9F6] border-t-2 border-[#FF1E00]">
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 py-14 space-y-12">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-12 gap-10 lg:gap-8 items-start">
          <div className="lg:col-span-4 space-y-5">
            <a href="/" className="inline-flex items-center gap-4 select-none">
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
            </a>
            <p className="text-sm leading-relaxed text-white/75 max-w-xs">
              0 % milliardaire, 0 % publicité, 100 % lecteurs. Journalisme d’enquête, récits documentés et décryptages indépendants.
            </p>
            {socials.length > 0 && (
              <ul className="flex flex-wrap gap-2" aria-label="Réseaux sociaux">
                {socials.map((s) => (
                  <li key={s.id}>
                    <a
                      href={s.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center border border-white/20 hover:border-[#FF1E00] hover:bg-[#FF1E00] px-2.5 py-1 text-[11px] font-bold text-white/85 hover:text-[#FAF9F6] transition-[border-color,background-color,color] duration-150"
                    >
                      {s.label}
                    </a>
                  </li>
                ))}
              </ul>
            )}
            <div className="pt-1">
              <LassezApostropheWalker
                size={54}
                onDark
                mode="idle"
                trackPointer
              />
            </div>
          </div>

          <div className="lg:col-span-2 space-y-4">
            <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
              Rubriques
            </h3>
            <ul className="space-y-2.5 text-sm">
              {rubricLinks.map((rubric) => (
                <li key={rubric.href}>
                  <a
                    href={rubric.href}
                    className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                  >
                    {rubric.label}
                  </a>
                </li>
              ))}
            </ul>
          </div>

          <div className="lg:col-span-2 space-y-4">
            <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
              Le Média
            </h3>
            <ul className="space-y-2.5 text-sm">
              <li>
                <a
                  href="/enquetes"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Toutes les enquêtes
                </a>
              </li>
              <li>
                <a
                  href="/comprendre"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Comprendre
                </a>
              </li>
              <li>
                <a
                  href="/soutenir"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Soutenir L’Assez
                </a>
              </li>
              <li>
                <a
                  href="/a-propos"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  À propos
                </a>
              </li>
              <li>
                <a
                  href="/mentions-legales"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Mentions légales
                </a>
              </li>
              <li>
                <a
                  href="/plan-du-site"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Plan du site
                </a>
              </li>
              <li>
                <a
                  href="/rss.xml"
                  className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Flux RSS
                </a>
              </li>
            </ul>
          </div>

          <div className="lg:col-span-4 space-y-4">
            {hideNewsletter ? (
              <>
                <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
                  Indépendance
                </h3>
                <p className="text-sm leading-relaxed text-white/75">
                  L’Assez vit sans publicité ni actionnaire. Merci de faire circuler nos enquêtes et de nous suivre sur nos canaux officiels.
                </p>
                <a
                  href="/enquetes"
                  className="inline-flex items-center gap-2 text-sm font-bold text-[#FAF9F6] hover:text-[#FF7B6B] transition-[color] duration-150"
                >
                  <span>Parcourir nos enquêtes</span>
                  <IconArrowRight size={15} />
                </a>
              </>
            ) : (
              <>
                <h3 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
                  La dépêche du matin
                </h3>
                <p className="text-sm leading-relaxed text-white/75">
                  Chaque semaine, nos nouvelles enquêtes et sources vérifiées directement par e-mail. Zéro spam.
                </p>

                {confirmMsg ? (
                  <div
                    className="inline-flex items-start gap-2.5 bg-[#1A1A1F] border border-[#FF1E00]/60 px-4 py-3 text-sm leading-snug font-medium text-[#FAF9F6]"
                    style={{
                      clipPath:
                        'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                    }}
                  >
                    <IconCheck size={16} className="text-[#FF7B6B] shrink-0 mt-0.5" />
                    <span>{confirmMsg}</span>
                  </div>
                ) : (
                  <form
                    onSubmit={handleSubmit}
                    className="space-y-2.5"
                  >
                    <div className="flex flex-col sm:flex-row gap-2.5">
                      <label htmlFor="astro-footer-email" className="sr-only">
                        Adresse e-mail
                      </label>
                      <input
                        type="text"
                        name="website"
                        value={website}
                        onChange={(e) => setWebsite(e.target.value)}
                        tabIndex={-1}
                        autoComplete="off"
                        aria-hidden="true"
                        className="hidden"
                      />
                      <input
                        id="astro-footer-email"
                        type="email"
                        required
                        disabled={submitting}
                        value={email}
                        onChange={(e) => {
                          setEmail(e.target.value);
                          if (errorMsg) setErrorMsg(null);
                        }}
                        placeholder="vous@exemple.fr"
                        className="flex-1 min-w-0 bg-white/10 border border-white/20 focus:border-[#FF1E00] px-3.5 py-2.5 text-sm text-[#FAF9F6] placeholder:text-white/50 focus:outline-none disabled:opacity-60"
                      />
                      <button
                        type="submit"
                        disabled={submitting}
                        className="inline-flex items-center justify-center gap-2 bg-[#FF1E00] hover:bg-[#FAF9F6] text-[#FAF9F6] hover:text-[#0B0B0D] px-5 py-2.5 text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer shrink-0 focus-visible:outline-2 focus-visible:outline-white disabled:opacity-60 disabled:cursor-wait"
                        style={{
                          clipPath:
                            'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                        }}
                      >
                        <span>{submitting ? 'Envoi…' : 'S’inscrire'}</span>
                        <IconArrowRight size={15} />
                      </button>
                    </div>
                    {errorMsg && (
                      <p role="alert" className="text-xs text-[#FF7B6B] font-medium">
                        {errorMsg}
                      </p>
                    )}
                  </form>
                )}
                <a
                  href="https://assez.qoe.fi"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-1.5 text-xs text-white/65 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  <span>Ou suivre L’Assez sur qoe.fi</span>
                  <IconArrowRight size={12} />
                </a>
              </>
            )}
          </div>
        </div>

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
