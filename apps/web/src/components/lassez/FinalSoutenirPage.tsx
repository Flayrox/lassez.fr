import React, { useState } from 'react';
import {
  IconArrowLeft,
  IconArrowRight,
  IconArrowUpRight,
  IconCheck,
  IconCopy,
  IconShare,
} from '@tabler/icons-react';
import type { QoeBillingTier, SocialLink, SupportConfig } from '@/lib/types';
import { CesureButton } from './FinalButtons';
import { EditorialBevelDivider } from './LassezEditorialAssets';
import { LassezStandaloneLogo } from './LassezRibbonLogo';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

const DEFAULT_SUPPORT: SupportConfig = {
  mode: 'communaute',
  eyebrow: 'Rejoindre L’Assez',
  headline: 'Un journal indépendant, ça se porte ensemble.',
  intro:
    'Nos enquêtes sont en accès libre, sans pub ni actionnaire. Avant l’ouverture des abonnements, la meilleure manière de nous aider est de nous suivre, vous inscrire à la dépêche et partager nos articles.',
  showSocials: true,
  showNewsletter: true,
  showShareBlock: true,
  showBudget: false,
  showFaq: true,
};

const PRESET_AMOUNTS = [5, 10, 25] as const;

const BUDGET_BREAKDOWN = [
  {
    pct: '58 %',
    title: 'La rédaction',
    detail: 'Salaires, déplacements et temps de reportage.',
  },
  {
    pct: '26 %',
    title: 'Vérification et juridique',
    detail:
      'Relecture, frais d’avocats et demandes d’accès aux documents publics.',
  },
  {
    pct: '16 %',
    title: 'Technique et audio',
    detail: 'Hébergement du site, outils de publication et studio podcast.',
  },
];

const FAQ_ITEMS = [
  {
    q: 'Pourquoi pas de publicité ?',
    a: 'Pour ne dépendre d’aucun annonceur ni d’aucun groupe industriel. Les lecteurs restent notre seule source de financement.',
  },
  {
    q: 'Comment soutenir sans payer ?',
    a: 'S’inscrire à la dépêche, nous suivre sur nos réseaux et partager les enquêtes autour de vous change déjà beaucoup de choses.',
  },
  {
    q: 'Les articles restent-ils gratuits ?',
    a: 'Oui. L’accès libre est au cœur de notre projet, pour que chacun puisse lire et vérifier nos sources.',
  },
];

export function FinalSoutenirPage({
  homeHref = '/',
  qoeUrl = 'https://assez.qoe.fi',
  tiers = [],
  support = DEFAULT_SUPPORT,
  socials = [],
}: {
  embedded?: boolean;
  homeHref?: string;
  qoeUrl?: string;
  tiers?: QoeBillingTier[];
  support?: SupportConfig;
  socials?: SocialLink[];
} = {}) {
  const mode = support.mode || 'communaute';
  const [frequency, setFrequency] = useState<'monthly' | 'once'>('monthly');
  const [billingInterval, setBillingInterval] = useState<'month' | 'year'>('month');
  const [selectedTierId, setSelectedTierId] = useState<string>(tiers[0]?.id ?? '');
  const [selectedPreset, setSelectedPreset] = useState<number | 'custom'>(10);
  const [customAmount, setCustomAmount] = useState('15');
  const [memberName, setMemberName] = useState('');
  const [confirmed, setConfirmed] = useState(false);

  const [notifyEmail, setNotifyEmail] = useState('');
  const [notifyWebsite, setNotifyWebsite] = useState('');
  const [notifySubmitting, setNotifySubmitting] = useState(false);
  const [notifyDone, setNotifyDone] = useState<string | null>(null);
  const [notifyError, setNotifyError] = useState<string | null>(null);

  const [copied, setCopied] = useState(false);

  const hasTiers = tiers.length > 0;
  const hasYearlyTier = tiers.some(
    (t) => typeof t.yearlyPriceCents === 'number' && t.yearlyPriceCents > 0
  );
  const selectedTier = hasTiers
    ? tiers.find((t) => t.id === selectedTierId) ?? tiers[0]
    : null;

  const formatEuro = (cents: number) => {
    const value = cents / 100;
    return Number.isInteger(value)
      ? `${value} €`
      : `${value.toFixed(2).replace('.', ',')} €`;
  };

  const tierPriceCents = selectedTier
    ? billingInterval === 'year' && selectedTier.yearlyPriceCents
      ? selectedTier.yearlyPriceCents
      : selectedTier.monthlyPriceCents
    : 0;

  const amount =
    selectedPreset === 'custom'
      ? Math.max(1, Number.parseInt(customAmount, 10) || 1)
      : selectedPreset;

  const displayName = memberName.trim() || 'Votre nom';
  const cardBadge = selectedTier
    ? `${selectedTier.name} · ${formatEuro(tierPriceCents)} / ${
        billingInterval === 'year' && selectedTier.yearlyPriceCents ? 'an' : 'mois'
      }`
    : frequency === 'monthly'
      ? `${amount} € / mois`
      : `${amount} € · ponctuel`;

  const tierCheckoutUrl = selectedTier
    ? `${qoeUrl}?tier=${encodeURIComponent(selectedTier.id)}&interval=${encodeURIComponent(
        billingInterval === 'year' && selectedTier.yearlyPriceCents ? 'year' : 'month'
      )}`
    : qoeUrl;

  const handleConfirm = () => {
    if (selectedTier) {
      window.open(tierCheckoutUrl, '_blank', 'noopener,noreferrer');
    }
    setConfirmed(true);
  };

  const handleNotifySubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const cleaned = notifyEmail.trim();
    if (!cleaned || notifySubmitting) return;
    setNotifySubmitting(true);
    setNotifyError(null);
    try {
      const res = await fetch('/api/newsletter', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: cleaned, website: notifyWebsite }),
      });
      const data = (await res.json().catch(() => ({}))) as {
        message?: string;
        error?: string;
      };
      if (!res.ok) {
        setNotifyError(
          data.error || 'Inscription impossible pour le moment. Réessayez.'
        );
        return;
      }
      setNotifyDone(
        data.message ||
          'Si cette adresse peut être inscrite, vous recevrez un e-mail de confirmation.'
      );
      setNotifyEmail('');
    } catch {
      setNotifyError('Connexion interrompue. Réessayez dans un instant.');
    } finally {
      setNotifySubmitting(false);
    }
  };

  const shareUrl = 'https://lassez.fr';
  const handleCopyLink = async () => {
    try {
      await navigator.clipboard.writeText(shareUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2400);
    } catch {
      setCopied(false);
    }
  };

  const handleNativeShare = async () => {
    if (typeof navigator !== 'undefined' && typeof navigator.share === 'function') {
      try {
        await navigator.share({
          title: "L'Assez · Média indépendant",
          text: "Enquêtes, récits documentés et décryptages sans pub ni actionnaire.",
          url: shareUrl,
        });
      } catch {
        // Annulation utilisateur
      }
    }
  };

  const canNativeShare =
    typeof navigator !== 'undefined' && typeof navigator.share === 'function';

  const newsletterCard = (
    <div
      className="bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-8 space-y-4"
      style={{
        clipPath:
          'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
      }}
    >
      <div className="space-y-1.5">
        <span className="text-[11px] font-bold uppercase tracking-[0.1em] text-[#FF7B6B]">
          La dépêche du matin
        </span>
        <h3 className="font-display font-black text-2xl leading-tight tracking-[-0.02em]">
          Recevez nos enquêtes directement par e-mail
        </h3>
        <p className="text-sm leading-relaxed text-white/75">
          Envoi direct via qoe.fi avec confirmation par e-mail. Zéro spam, désinscription en un clic.
        </p>
      </div>

      {notifyDone ? (
        <div className="flex items-start gap-2.5 bg-[#1A1A1F] border border-[#FF1E00]/60 px-4 py-3 text-sm leading-snug font-medium text-[#FAF9F6]">
          <IconCheck size={16} className="text-[#FF7B6B] shrink-0 mt-0.5" />
          <span>{notifyDone}</span>
        </div>
      ) : (
        <form onSubmit={handleNotifySubmit} className="space-y-2.5">
          <input
            type="text"
            name="website"
            value={notifyWebsite}
            onChange={(e) => setNotifyWebsite(e.target.value)}
            tabIndex={-1}
            autoComplete="off"
            aria-hidden="true"
            className="hidden"
          />
          <div className="flex flex-col sm:flex-row gap-2.5">
            <label htmlFor="soutenir-notify-email" className="sr-only">
              Adresse e-mail
            </label>
            <input
              id="soutenir-notify-email"
              type="email"
              required
              disabled={notifySubmitting}
              value={notifyEmail}
              onChange={(e) => {
                setNotifyEmail(e.target.value);
                if (notifyError) setNotifyError(null);
              }}
              placeholder="vous@exemple.fr"
              className="flex-1 min-w-0 bg-white/10 border border-white/20 focus:border-[#FF1E00] px-3.5 py-2.5 text-sm text-[#FAF9F6] placeholder:text-white/50 focus:outline-none disabled:opacity-60"
            />
            <button
              type="submit"
              disabled={notifySubmitting}
              className="inline-flex items-center justify-center gap-2 bg-[#FF1E00] hover:bg-[#FAF9F6] text-[#FAF9F6] hover:text-[#0B0B0D] px-5 py-2.5 text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer shrink-0 disabled:opacity-60 disabled:cursor-wait"
              style={{
                clipPath:
                  'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
              }}
            >
              <span>{notifySubmitting ? 'Envoi…' : 'S’inscrire'}</span>
              <IconArrowRight size={15} />
            </button>
          </div>
          {notifyError && (
            <p role="alert" className="text-xs text-[#FF7B6B] font-medium">
              {notifyError}
            </p>
          )}
        </form>
      )}
    </div>
  );

  const shareCard = (
    <div
      className="bg-[#E9E9E5] p-6 sm:p-8 flex flex-col justify-between gap-5"
      style={{
        clipPath:
          'polygon(0 0, 100% 0, 100% calc(100% - 20px), calc(100% - 20px) 100%, 0 100%)',
      }}
    >
      <div className="space-y-1.5">
        <span className="text-[11px] font-bold uppercase tracking-[0.1em] text-[#FF1E00]">
          Bouche-à-oreille
        </span>
        <h3 className="font-display font-black text-2xl leading-tight tracking-[-0.02em] text-[#0B0B0D]">
          Faire connaître L’Assez
        </h3>
        <p className="text-sm leading-relaxed text-[#45454B]">
          Sans budget pub, chaque article envoyé à un proche ou relayé dans un groupe compte vraiment.
        </p>
      </div>
      <div className="flex flex-wrap items-center gap-2.5">
        <button
          type="button"
          onClick={handleCopyLink}
          className="inline-flex items-center gap-2 bg-[#0B0B0D] hover:bg-[#FF1E00] text-[#FAF9F6] px-5 py-2.5 text-sm font-bold transition-[background-color] duration-150 cursor-pointer"
          style={{
            clipPath: 'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
          }}
        >
          {copied ? <IconCheck size={15} /> : <IconCopy size={15} />}
          <span>{copied ? 'Lien copié' : 'Copier lassez.fr'}</span>
        </button>
        {canNativeShare && (
          <button
            type="button"
            onClick={handleNativeShare}
            className="inline-flex items-center gap-2 border border-[#0B0B0D]/25 bg-[#FAF9F6] hover:border-[#FF1E00] text-[#0B0B0D] hover:text-[#FF1E00] px-4 py-2.5 text-sm font-bold transition-[border-color,color] duration-150 cursor-pointer"
          >
            <IconShare size={15} />
            <span>Partager</span>
          </button>
        )}
      </div>
    </div>
  );

  const socialsSection = support.showSocials ? (
    <section aria-label="Nous suivre sur les réseaux" className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="space-y-1">
          <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
            Réseaux & canaux
          </span>
          <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
            Nous suivre et relayer
          </h2>
        </div>
        {socials.length <= 1 && (
          <span className="text-xs text-[#45454B]">
            Nos autres comptes arrivent ici bientôt.
          </span>
        )}
      </div>

      {socials.length > 0 ? (
        <div
          className={`grid gap-4 ${
            socials.length === 1
              ? 'grid-cols-1 max-w-2xl'
              : socials.length === 2
                ? 'grid-cols-1 sm:grid-cols-2'
                : 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3'
          }`}
        >
          {socials.map((item) => (
            <a
              key={item.id}
              href={item.url}
              target="_blank"
              rel="noopener noreferrer"
              className="group bg-[#FAF9F6] border border-[#0B0B0D]/15 hover:border-[#FF1E00] p-6 flex flex-col justify-between gap-4 transition-[border-color,transform] duration-150 hover:-translate-y-0.5"
              style={{
                clipPath:
                  'polygon(0 0, calc(100% - 16px) 0, 100% 16px, 100% 100%, 0 100%)',
              }}
            >
              <div className="space-y-2">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <h3 className="font-display font-black text-xl text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                      {item.label}
                    </h3>
                    {item.handle && (
                      <p className="text-xs font-semibold text-[#45454B]">
                        {item.handle}
                      </p>
                    )}
                  </div>
                  <IconArrowUpRight
                    size={18}
                    className="text-[#0B0B0D]/60 group-hover:text-[#FF1E00] transition-[color] duration-150 shrink-0"
                  />
                </div>
                {item.description && (
                  <p className="text-sm leading-relaxed text-[#45454B]">
                    {item.description}
                  </p>
                )}
              </div>
              <span className="text-xs font-bold text-[#0B0B0D] group-hover:text-[#FF1E00] inline-flex items-center gap-1">
                <span>Ouvrir {item.label}</span>
                <IconArrowRight size={13} />
              </span>
            </a>
          ))}
        </div>
      ) : (
        <div className="bg-[#E9E9E5] p-6 text-sm text-[#45454B]">
          Nos liens officiels arrivent bientôt. En attendant, vous pouvez vous inscrire à la dépêche ci-dessous.
        </div>
      )}
    </section>
  ) : null;

  return (
    <div className="max-w-[1180px] mx-auto px-5 sm:px-8 pt-8 sm:pt-10 pb-24 space-y-14">
      <div>
        <a
          href={homeHref}
          className="inline-flex items-center gap-1.5 py-2 text-xs font-bold text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150"
        >
          <IconArrowLeft size={14} />
          <span>Retour à la Une</span>
        </a>
      </div>

      {/* 1. AFFICHE PLEIN ROUGE #FF1E00 */}
      <section
        aria-label="Soutenir L'Assez"
        className="bg-[#FF1E00] text-[#FAF9F6] p-7 sm:p-11 lg:p-14 grid grid-cols-1 lg:grid-cols-12 gap-8 items-center"
        style={{
          clipPath:
            'polygon(0 0, calc(100% - 28px) 0, 100% 28px, 100% 100%, 0 100%)',
        }}
      >
        <div className="lg:col-span-8 space-y-5">
          <span className="inline-block bg-[#0B0B0D] text-[#FAF9F6] px-3 py-1 text-xs font-bold uppercase tracking-[0.08em]">
            {support.eyebrow || DEFAULT_SUPPORT.eyebrow}
          </span>
          <h1 className="font-display font-black text-4xl sm:text-5xl lg:text-[54px] leading-[1.0] tracking-[-0.03em]">
            {support.headline || DEFAULT_SUPPORT.headline}
          </h1>
          <p className="text-base sm:text-lg leading-relaxed text-[#FAF9F6]/95 max-w-[58ch]">
            {support.intro || DEFAULT_SUPPORT.intro}
          </p>
        </div>

        <div className="lg:col-span-4 flex justify-start lg:justify-end">
          <div
            className="bg-[#0B0B0D] px-8 py-7 flex items-center justify-center"
            style={{
              clipPath:
                'polygon(0 0, 100% 0, 100% calc(100% - 18px), calc(100% - 18px) 100%, 0 100%)',
            }}
          >
            <LassezApostropheWalker size={114} onDark mode="push" />
          </div>
        </div>
      </section>

      {/* 2. CORPS PRINCIPAL SELON LE MODE */}
      {mode === 'campagne' && support.campaignUrl && (
        <section
          aria-label="Campagne en cours"
          className="bg-[#0B0B0D] text-[#FAF9F6] p-7 sm:p-10 flex flex-col sm:flex-row sm:items-center justify-between gap-6"
          style={{
            clipPath:
              'polygon(0 0, calc(100% - 24px) 0, 100% 24px, 100% 100%, 0 100%)',
          }}
        >
          <div className="space-y-2 max-w-xl">
            <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
              Campagne de soutien
            </span>
            <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.02em]">
              Contribuer directement au média
            </h2>
            {support.campaignNote && (
              <p className="text-sm leading-relaxed text-white/75">
                {support.campaignNote}
              </p>
            )}
          </div>
          <a
            href={support.campaignUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center justify-center gap-2 bg-[#FF1E00] hover:bg-[#FAF9F6] text-[#FAF9F6] hover:text-[#0B0B0D] px-6 py-3.5 text-sm font-bold transition-[background-color,color] duration-150 shrink-0"
            style={{
              clipPath:
                'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
            }}
          >
            <span>{support.campaignCtaLabel || 'Participer à la campagne'}</span>
            <IconArrowUpRight size={16} />
          </a>
        </section>
      )}

      {mode === 'qoe_tiers' && (
        <section
          aria-label="Choisir votre contribution"
          className="grid grid-cols-1 lg:grid-cols-12 gap-8 xl:gap-12 items-start"
        >
          <div className="lg:col-span-7 space-y-6">
            <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
              Choisir votre contribution
            </h2>

            {hasTiers ? (
              <>
                {hasYearlyTier && (
                  <div
                    role="group"
                    aria-label="Cadence d'abonnement"
                    className="inline-grid grid-cols-2 border border-[#0B0B0D]/20 bg-[#E9E9E5] p-1"
                  >
                    <button
                      type="button"
                      onClick={() => {
                        setBillingInterval('month');
                        setConfirmed(false);
                      }}
                      className={`px-5 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                        billingInterval === 'month'
                          ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                          : 'text-[#0B0B0D] hover:text-[#FF1E00]'
                      }`}
                    >
                      Mensuel
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setBillingInterval('year');
                        setConfirmed(false);
                      }}
                      className={`px-5 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                        billingInterval === 'year'
                          ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                          : 'text-[#0B0B0D] hover:text-[#FF1E00]'
                      }`}
                    >
                      Annuel
                    </button>
                  </div>
                )}
                <div
                  role="group"
                  aria-label="Formules de soutien qoe.fi"
                  className="grid grid-cols-1 sm:grid-cols-2 gap-3"
                >
                  {tiers.map((tier) => {
                    const active = selectedTier?.id === tier.id;
                    const cents =
                      billingInterval === 'year' && tier.yearlyPriceCents
                        ? tier.yearlyPriceCents
                        : tier.monthlyPriceCents;
                    const unit =
                      billingInterval === 'year' && tier.yearlyPriceCents
                        ? 'an'
                        : 'mois';
                    return (
                      <button
                        key={tier.id}
                        type="button"
                        onClick={() => {
                          setSelectedTierId(tier.id);
                          setConfirmed(false);
                        }}
                        className={`text-left border p-4 transition-[background-color,color,border-color] duration-150 cursor-pointer space-y-1.5 ${
                          active
                            ? 'bg-[#0B0B0D] text-[#FAF9F6] border-[#0B0B0D]'
                            : 'bg-[#FAF9F6] text-[#0B0B0D] border-[#0B0B0D]/20 hover:border-[#FF1E00]'
                        }`}
                      >
                        <div className="flex items-baseline justify-between gap-2">
                          <span className="font-display font-black text-base">
                            {tier.name}
                          </span>
                          <span
                            className={`text-sm font-bold tabular-nums shrink-0 ${
                              active ? 'text-[#FF7B6B]' : 'text-[#FF1E00]'
                            }`}
                          >
                            {formatEuro(cents)} / {unit}
                          </span>
                        </div>
                        {tier.description && (
                          <p
                            className={`text-xs leading-snug ${
                              active ? 'text-white/75' : 'text-[#45454B]'
                            }`}
                          >
                            {tier.description}
                          </p>
                        )}
                      </button>
                    );
                  })}
                </div>
              </>
            ) : (
              <>
                <div
                  role="group"
                  aria-label="Fréquence de soutien"
                  className="inline-grid grid-cols-2 border border-[#0B0B0D]/20 bg-[#E9E9E5] p-1"
                >
                  <button
                    type="button"
                    onClick={() => {
                      setFrequency('monthly');
                      setConfirmed(false);
                    }}
                    className={`px-5 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                      frequency === 'monthly'
                        ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                        : 'text-[#0B0B0D] hover:text-[#FF1E00]'
                    }`}
                  >
                    Mensuel
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setFrequency('once');
                      setConfirmed(false);
                    }}
                    className={`px-5 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                      frequency === 'once'
                        ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                        : 'text-[#0B0B0D] hover:text-[#FF1E00]'
                    }`}
                  >
                    Ponctuel
                  </button>
                </div>

                <div className="space-y-3">
                  <div
                    role="group"
                    aria-label="Montant de soutien"
                    className="grid grid-cols-2 sm:grid-cols-4 border border-[#0B0B0D]/20 divide-x divide-y sm:divide-y-0 divide-[#0B0B0D]/20 bg-[#FAF9F6]"
                  >
                    {PRESET_AMOUNTS.map((val) => {
                      const active = selectedPreset === val;
                      return (
                        <button
                          key={val}
                          type="button"
                          onClick={() => {
                            setSelectedPreset(val);
                            setConfirmed(false);
                          }}
                          className={`py-3.5 text-sm font-bold tabular-nums transition-[background-color,color] duration-150 cursor-pointer ${
                            active
                              ? 'bg-[#FF1E00] text-[#FAF9F6]'
                              : 'text-[#0B0B0D] hover:bg-[#E9E9E5]'
                          }`}
                        >
                          {val} €
                        </button>
                      );
                    })}
                    <button
                      type="button"
                      onClick={() => {
                        setSelectedPreset('custom');
                        setConfirmed(false);
                      }}
                      className={`py-3.5 text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                        selectedPreset === 'custom'
                          ? 'bg-[#FF1E00] text-[#FAF9F6]'
                          : 'text-[#0B0B0D] hover:bg-[#E9E9E5]'
                      }`}
                    >
                      Libre
                    </button>
                  </div>

                  {selectedPreset === 'custom' && (
                    <div className="flex items-center gap-3 bg-[#E9E9E5] px-4 py-3">
                      <label
                        htmlFor="soutenir-custom-amount"
                        className="text-xs font-bold text-[#0B0B0D] shrink-0"
                      >
                        Montant libre (€)
                      </label>
                      <input
                        id="soutenir-custom-amount"
                        type="number"
                        min={1}
                        step={1}
                        value={customAmount}
                        onChange={(e) => {
                          setCustomAmount(e.target.value);
                          setConfirmed(false);
                        }}
                        className="w-28 bg-[#FAF9F6] border border-[#0B0B0D]/20 px-3 py-1.5 text-sm font-bold tabular-nums text-[#0B0B0D] focus:border-[#FF1E00] focus:outline-none"
                      />
                    </div>
                  )}
                </div>
              </>
            )}

            <div className="space-y-1.5">
              <label
                htmlFor="soutenir-member-name"
                className="block text-xs font-bold text-[#0B0B0D]"
              >
                Nom affiché sur votre carte
              </label>
              <input
                id="soutenir-member-name"
                type="text"
                maxLength={32}
                value={memberName}
                onChange={(e) => setMemberName(e.target.value)}
                placeholder="Ex. Camille"
                className="w-full sm:max-w-sm bg-[#FAF9F6] border border-[#0B0B0D]/25 focus:border-[#FF1E00] px-4 py-2.5 text-sm text-[#0B0B0D] placeholder:text-[#45454B]/70 focus:outline-none"
              />
            </div>

            <div className="pt-2 space-y-3">
              {selectedTier ? (
                <>
                  <CesureButton
                    label={`Continuer sur qoe.fi · ${formatEuro(tierPriceCents)} / ${
                      billingInterval === 'year' && selectedTier.yearlyPriceCents
                        ? 'an'
                        : 'mois'
                    }`}
                    variant="primary"
                    icon="arrow"
                    onClick={handleConfirm}
                  />
                  <p className="text-xs text-[#45454B]">
                    Paiement sécurisé via Stripe sur{' '}
                    <a
                      href={qoeUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="underline underline-offset-4 hover:text-[#FF1E00]"
                    >
                      {qoeUrl.replace(/^https?:\/\//, '')}
                    </a>
                    . Sans engagement, arrêt en un clic.
                  </p>
                </>
              ) : (
                <div className="space-y-3">
                  <a
                    href={qoeUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-2 bg-[#FF1E00] hover:bg-[#0B0B0D] text-[#FAF9F6] px-6 py-3.5 text-sm font-bold transition-[background-color,color] duration-150"
                    style={{
                      clipPath:
                        'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                    }}
                  >
                    <span>Rejoindre L’Assez sur qoe.fi</span>
                    <IconArrowRight size={16} />
                  </a>
                  <p className="text-xs text-[#45454B]">
                    Les paliers payants Stripe s’afficheront ici automatiquement dès leur activation sur qoe.fi.
                  </p>
                </div>
              )}
            </div>
          </div>

          <div className="lg:col-span-5">
            <div
              aria-label="Aperçu de la carte de soutien L'Assez"
              className="relative bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-7 space-y-7 overflow-hidden"
              style={{
                clipPath:
                  'polygon(0 0, calc(100% - 26px) 0, 100% 26px, 100% 100%, 0 100%)',
              }}
            >
              <span
                aria-hidden="true"
                className="pointer-events-none absolute -right-10 -top-10 w-36 h-36 bg-[#FF1E00]/20 -rotate-12"
              />
              <div className="relative z-10 flex items-start justify-between gap-4">
                <div className="space-y-2">
                  <LassezStandaloneLogo
                    height={22}
                    inkColor="#FAF9F6"
                    accentColor="#FF1E00"
                  />
                  <div className="text-[10px] font-bold uppercase tracking-[0.14em] text-[#FF7B6B]">
                    Carte de soutien
                  </div>
                </div>
                <span className="text-xs font-bold tabular-nums text-white/75">
                  N° 2026-0418
                </span>
              </div>
              <div className="relative z-10 flex items-end justify-between gap-4 pt-3 border-t border-white/15">
                <div className="space-y-3 min-w-0">
                  <div className="space-y-0.5">
                    <div className="text-[10px] font-semibold uppercase tracking-[0.1em] text-white/60">
                      Titulaire
                    </div>
                    <div className="font-display font-black text-xl sm:text-2xl tracking-[-0.02em] truncate">
                      {displayName}
                    </div>
                  </div>
                  <div className="inline-flex items-center bg-[#FF1E00] text-[#FAF9F6] px-3 py-1 text-xs font-bold tabular-nums">
                    <span>{cardBadge}</span>
                  </div>
                </div>
                <div className="shrink-0">
                  <LassezApostropheWalker
                    size={74}
                    onDark
                    mode={confirmed ? 'kick' : 'walk'}
                  />
                </div>
              </div>
            </div>
          </div>
        </section>
      )}

      {/* BLOCS MODULABLES : RÉSEAUX, NEWSLETTER, PARTAGE */}
      {socialsSection}

      {(support.showNewsletter || support.showShareBlock) && (
        <section
          aria-label="S'inscrire et partager"
          className={`grid grid-cols-1 gap-6 ${
            support.showNewsletter && support.showShareBlock ? 'lg:grid-cols-2' : ''
          }`}
        >
          {support.showNewsletter && newsletterCard}
          {support.showShareBlock && shareCard}
        </section>
      )}

      {/* 3. BUDGET (masqué par défaut tant que non activé dans La Planque) */}
      {support.showBudget && (
        <>
          <EditorialBevelDivider />
          <section
            aria-label="Budget"
            className="bg-[#E9E9E5] p-6 sm:p-9 space-y-8"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 24px) 0, 100% 24px, 100% 100%, 0 100%)',
            }}
          >
            <div className="space-y-1">
              <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                Répartition prévue
              </span>
              <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
                Comment sera utilisé chaque euro
              </h2>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 md:gap-0 md:divide-x md:divide-[#0B0B0D]/15 pt-4 border-t border-[#0B0B0D]/15">
              {BUDGET_BREAKDOWN.map((item, i) => (
                <div
                  key={item.title}
                  className={`space-y-1.5 ${
                    i === 0 ? 'md:pr-6' : i === 2 ? 'md:pl-6' : 'md:px-6'
                  }`}
                >
                  <div className="font-display font-black text-3xl text-[#FF1E00] tabular-nums">
                    {item.pct}
                  </div>
                  <h3 className="font-display font-bold text-base text-[#0B0B0D]">
                    {item.title}
                  </h3>
                  <p className="text-xs leading-relaxed text-[#45454B]">
                    {item.detail}
                  </p>
                </div>
              ))}
            </div>
          </section>
        </>
      )}

      {/* 4. FAQ CONCISE */}
      {support.showFaq && (
        <section aria-label="Questions fréquentes" className="space-y-6">
          <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em]">
            Questions fréquentes
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6 border-t border-[#0B0B0D]/15 pt-6">
            {FAQ_ITEMS.map((item) => (
              <div key={item.q} className="space-y-2">
                <h3 className="font-display font-bold text-lg leading-snug text-[#0B0B0D]">
                  {item.q}
                </h3>
                <p className="text-sm leading-relaxed text-[#45454B]">
                  {item.a}
                </p>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
