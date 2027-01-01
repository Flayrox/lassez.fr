import React, { useState } from 'react';
import { IconCheck, IconLoader2 } from '@tabler/icons-react';
import {
  APOSTROPHE_PATH,
  buildUnifiedRibbonPath,
  LOGO_VIEW_H,
  LOGO_VIEW_W,
} from '@/components/lassez/mastheadGeometry';
import { LassezApostropheWalker } from '@/components/lassez/LassezSigneEnMarche';
import type { Category, SocialLink } from '@/lib/types';
import { filterPublicCategories, formatCategoryLabel } from '@/lib/site-helpers';

const FOOTER_WORDMARK_PATH = buildUnifiedRibbonPath(0, 1583);

const COLOPHON_LINKS = [
  { label: 'Charte éditoriale', href: '/charte-editoriale' },
  { label: 'Corrections', href: '/politique-corrections' },
  { label: 'Vérification', href: '/methodologie-verification' },
  { label: 'Financement', href: '/financement-independance' },
  { label: 'Mentions légales', href: '/mentions-legales' },
  { label: 'Plan du site', href: '/plan-du-site' },
] as const;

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
  const [emailFocused, setEmailFocused] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [confirmMsg, setConfirmMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const mascotMode = confirmMsg
    ? 'kick'
    : submitting
      ? 'sprint'
      : emailFocused
        ? 'squint'
        : 'idle';

  const rubricLinks = [
    { label: 'À la une', href: '/' },
    ...filterPublicCategories(categories)
      .slice(0, 4)
      .map((c) => ({
        label: formatCategoryLabel(c.slug, c.name),
        href: `/${c.slug}`,
      })),
    { label: 'En continu', href: '/en-continu' },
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
    <footer className="lassez-ink-surface text-[#FAF9F6] border-t-2 border-[#FF1E00]">
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-14 pb-10 space-y-10">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-12 gap-10 lg:gap-8 items-start">
          <div className="lg:col-span-4 space-y-4">
            <p className="text-sm leading-relaxed text-white/80 max-w-xs">
              Journal indépendant. Enquêtes, reportages et actualité sans actionnaires ni publicité.
            </p>
            {socials.length > 0 && (
              <ul className="flex flex-wrap gap-2" aria-label="Réseaux sociaux">
                {socials.map((s) => (
                  <li key={s.id}>
                    <a
                      href={s.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center min-h-[32px] border border-white/20 hover:border-[#FF1E00] hover:bg-[#FF1E00] px-2.5 py-1 text-xs font-bold text-white/85 hover:text-[#FAF9F6] transition-[border-color,background-color,color] duration-150 lassez-focus-dark"
                    >
                      {s.label}
                    </a>
                  </li>
                ))}
              </ul>
            )}
            <div>
              <a
                href="/soutenir"
                className="inline-block text-xs font-bold text-[#FF7B6B] hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150 lassez-focus-dark"
              >
                Soutenir L’Assez
              </a>
            </div>
          </div>

          <div className="lg:col-span-4 grid grid-cols-2 gap-6">
            <div className="space-y-3.5">
              <h3 className="font-display text-sm font-bold text-[#FF7B6B]">
                Rubriques
              </h3>
              <ul className="space-y-2 text-sm">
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

            <div className="space-y-3.5">
              <h3 className="font-display text-sm font-bold text-[#FF7B6B]">
                Le journal
              </h3>
              <ul className="space-y-2 text-sm">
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
                    href="/elections"
                    className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                  >
                    Résultats électoraux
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
                    href="/rss.xml"
                    className="text-white/80 hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                  >
                    Flux RSS
                  </a>
                </li>
              </ul>
            </div>
          </div>

          <div className="lg:col-span-4 space-y-4">
            {hideNewsletter ? (
              <>
                <h3 className="font-display text-sm font-bold text-[#FF7B6B]">
                  Le journal
                </h3>
                <p className="text-sm leading-relaxed text-white/75">
                  Faites connaître nos articles autour de vous et retrouvez la rédaction sur nos réseaux.
                </p>
                <a
                  href="/enquetes"
                  className="text-sm font-bold text-[#FAF9F6] hover:text-[#FF7B6B] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  Parcourir nos enquêtes
                </a>
              </>
            ) : (
              <>
                <h3 className="font-display text-sm font-bold text-[#FF7B6B]">
                  Newsletter
                </h3>
                <p className="text-sm leading-relaxed text-white/75">
                  Les nouveaux articles de la rédaction, envoyés par e-mail chaque semaine.
                </p>

                {confirmMsg ? (
                  <div
                    role="status"
                    className="inline-flex items-start gap-2.5 bg-[#1A1A1F] border border-[#FF1E00]/60 px-4 py-3 text-sm leading-snug font-medium text-[#FAF9F6]"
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
                        onFocus={() => setEmailFocused(true)}
                        onBlur={() => setEmailFocused(false)}
                        placeholder="vous@exemple.fr"
                        className="lassez-input lassez-input-dark flex-1 min-w-0"
                      />
                      <button
                        type="submit"
                        disabled={submitting}
                        data-loading={submitting || undefined}
                        aria-busy={submitting || undefined}
                        className="lassez-btn lassez-btn-accent lassez-btn-md shrink-0"
                      >
                        {submitting && (
                          <IconLoader2 size={15} className="shrink-0 lassez-spin" aria-hidden="true" />
                        )}
                        <span>{submitting ? 'Envoi…' : 'S’inscrire'}</span>
                      </button>
                    </div>
                    {errorMsg && (
                      <p role="alert" className="text-xs text-[#FF7B6B] font-medium">
                        {errorMsg}
                      </p>
                    )}
                  </form>
                )}
              </>
            )}
          </div>
        </div>

        {/* Bandeau mot-marque monumental gravé ton-sur-ton */}
        <div className="relative border-t border-white/10 pt-8 pb-2 overflow-hidden">
          <svg
            viewBox={`0 0 ${LOGO_VIEW_W} ${LOGO_VIEW_H}`}
            aria-hidden="true"
            className="w-full h-auto block select-none pointer-events-none"
          >
            <path
              d={FOOTER_WORDMARK_PATH}
              fill="#0F0F13"
              stroke="rgba(255,255,255,0.055)"
              strokeWidth="2.5"
              fillRule="evenodd"
              style={{
                filter: 'drop-shadow(0 1px 0 rgba(255,255,255,0.055))',
              }}
            />
            <path d={APOSTROPHE_PATH} fill="#FF1E00" fillRule="evenodd" />
          </svg>
          <div className="hidden sm:block absolute bottom-1 right-6 z-10">
            <LassezApostropheWalker
              size={58}
              onDark
              mode={mascotMode}
              trackPointer
              interactive
              scrollReactive
            />
          </div>
        </div>

        {/* Ours horizontal d'imprimeur */}
        <div className="pt-5 border-t border-white/15 space-y-3 text-xs">
          <nav
            aria-label="Mentions et transparence"
            className="flex flex-wrap items-center gap-x-2.5 gap-y-1.5 text-white/65"
          >
            {COLOPHON_LINKS.map((link, idx) => (
              <React.Fragment key={link.href}>
                {idx > 0 && (
                  <span aria-hidden="true" className="text-white/25">
                    ·
                  </span>
                )}
                <a
                  href={link.href}
                  className="hover:text-[#FAF9F6] hover:underline underline-offset-4 transition-[color] duration-150"
                >
                  {link.label}
                </a>
              </React.Fragment>
            ))}
          </nav>

          <div className="flex flex-wrap items-center justify-between gap-3 text-white/60">
            <span>© 2026 L’Assez · Média indépendant · Paris</span>
            <span className="font-display font-bold text-[#FAF9F6]/90">
              L’avenir est antifasciste.
            </span>
          </div>
        </div>
      </div>
    </footer>
  );
}
