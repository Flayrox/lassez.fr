'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowLeft, IconExternalLink } from '@tabler/icons-react';
import { FinalHeader } from './FinalHeader';
import { FinalFooter } from './FinalFooter';
import { CesureButton } from './FinalButtons';
import {
  HoverCoverProvider,
  InlineArticleHoverLink,
  useHoverCover,
} from './HoverCoverPreview';
import { EditorialBevelDivider } from './LassezEditorialAssets';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

const SUPPORT_TIERS = [5, 10, 15] as const;

interface EditorialNote {
  id: string;
  num: string;
  shortIndex: string;
  title: string;
  body: string;
  source: string;
}

const EDITORIAL_NOTES: EditorialNote[] = [
  {
    id: 'note-1',
    num: '01',
    shortIndex: '1',
    title: 'Redevances d’infrastructure (péages)',
    body: 'Facturées au train-kilomètre par SNCF Réseau pour financer l’entretien de la voie, les gares et la régulation des circulations. Sur un train couchette à faible capacité commerciale, elles atteignent jusqu’à 38 % du coût d’exploitation.',
    source: 'Barème ART 2025',
  },
  {
    id: 'note-2',
    num: '02',
    shortIndex: '2',
    title: 'Exonération fiscale du kérosène',
    body: 'Héritée de la convention de Chicago (1944) pour les vols internationaux et prolongée sur les liaisons intérieures européennes, elle exempte le carburant aérien d’accise équivalente à celle qui pèse sur l’électricité ferroviaire.',
    source: 'Convention de Chicago / Cour des comptes',
  },
  {
    id: 'note-3',
    num: '03',
    shortIndex: '3',
    title: 'Conventions pluriannuelles (modèle ÖBB)',
    body: 'En Autriche, l’État contractualise les lignes Nightjet sur 15 ans, ce qui sécurise l’amortissement des voitures neuves et permet de maintenir une desserte continue hors pics saisonniers.',
    source: 'Bilan public ÖBB 2025',
  },
];

const PUBLIC_SOURCES = [
  {
    label: 'Autorité de régulation des transports (ART)',
    detail:
      'Rapport annuel sur le marché ferroviaire et les péages d’infrastructure — édition 2025.',
    href: 'https://www.autorite-transports.fr',
  },
  {
    label: 'SNCF Réseau — Document de référence du réseau',
    detail:
      'Barèmes horaires nocturnes et plages de travaux sur les corridors Paris–Nice, Paris–Vienne et Paris–Toulouse.',
    href: 'https://www.sncf-reseau.com',
  },
  {
    label: 'Cour des comptes — Bilan des lignes de nuit',
    detail:
      'Analyse comparative du coût au kilomètre entre lignes nocturnes subventionnées et vols intérieurs court-courriers.',
    href: 'https://www.ccomptes.fr',
  },
];

interface RelatedArticle {
  category: string;
  title: string;
  excerpt: string;
  author: string;
  image?: string;
  hoverImage?: string;
  href: string;
}

const RELATED_ARTICLES: RelatedArticle[] = [
  {
    category: 'Politique budgétaire',
    title:
      'Les Régions réclament une part directe de la taxe aérienne pour rénover les petites lignes',
    excerpt:
      'Le besoin annuel est chiffré à un milliard et demi d’euros pour maintenir les tronçons menacés de fermeture.',
    author: 'Camille Laurent · 10 décembre',
    image: '/da-preview/img/paris-defense.jpg',
    href: '/da-preview/final/article',
  },
  {
    category: 'Société · Entretien',
    title:
      '« Réduire la semaine de travail change d’abord le rapport au temps »',
    excerpt:
      'Trois ans après son passage à quatre jours dans douze PME industrielles, le bilan dépasse le seul salaire.',
    author: 'Nadia Benali · 11 décembre',
    hoverImage: '/da-preview/img/ministry-duotone.jpg',
    href: '/da-preview/final/article',
  },
  {
    category: 'Logement',
    title:
      'Encadrement des loyers : quatre ans de contrôles municipaux passés au crible',
    excerpt:
      'Lorsque les villes instruisent elles-mêmes les signalements, le taux de mise en conformité double.',
    author: 'Sonia Benali · 09 décembre',
    hoverImage: '/da-preview/img/hero-collage.jpg',
    href: '/da-preview/final/article',
  },
];

function EditorialHighlight({
  note,
  active,
  onHover,
  onToggle,
  children,
}: {
  note: EditorialNote;
  active: boolean;
  onHover: (id: string) => void;
  onToggle: (id: string) => void;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      onPointerEnter={(e) => {
        if (e.pointerType === 'mouse') onHover(note.id);
      }}
      onClick={() => onToggle(note.id)}
      aria-label={`Afficher la note de la rédaction ${note.shortIndex} : ${note.title}`}
      className={`inline text-left px-0.5 border-b border-[#0B0B0D]/30 transition-[background-color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
        active
          ? 'bg-[#FDE047]/80'
          : 'bg-[#FDE047]/40 hover:bg-[#FDE047]/80'
      }`}
    >
      {children}
      <sup className="ml-0.5 font-bold text-[11px] text-[#FF1E00] tabular-nums">
        [{note.shortIndex}]
      </sup>
    </button>
  );
}

function MobileInlineNote({ note }: { note: EditorialNote }) {
  return (
    <div
      className="lg:hidden bg-[#E9E9E5] border-l-2 border-[#FF1E00] px-4 py-3.5 text-sm space-y-1.5"
      style={{
        clipPath:
          'polygon(0 0, 100% 0, 100% calc(100% - 12px), calc(100% - 12px) 100%, 0 100%)',
      }}
    >
      <div className="flex items-center justify-between gap-2 text-[11px] font-bold">
        <span className="text-[#FF1E00]">
          Note {note.num} · Rédaction
        </span>
        <span className="text-[#45454B]">{note.source}</span>
      </div>
      <div className="font-display font-bold text-[#0B0B0D] leading-snug">
        {note.title}
      </div>
      <p className="text-xs leading-relaxed text-[#45454B]">{note.body}</p>
    </div>
  );
}

function RelatedCard({
  item,
  positionClass,
}: {
  item: RelatedArticle;
  positionClass: string;
}) {
  const { showCover, moveCover, hideCover } = useHoverCover();
  const hasHoverCover = !item.image && Boolean(item.hoverImage);

  return (
    <Link
      href={item.href}
      onPointerEnter={(e) => {
        if (hasHoverCover && item.hoverImage) {
          showCover(
            {
              image: item.hoverImage,
              category: item.category,
              title: item.title,
            },
            e.clientX,
            e.clientY
          );
        }
      }}
      onPointerMove={(e) => {
        if (hasHoverCover) moveCover(e.clientX, e.clientY);
      }}
      onPointerLeave={() => {
        if (hasHoverCover) hideCover();
      }}
      onFocus={() => {
        if (hasHoverCover) hideCover();
      }}
      className={`group block space-y-3 ${positionClass}`}
    >
      {item.image && (
        <div
          className="aspect-[16/9] w-full overflow-hidden bg-[#E9E9E5]"
          style={{
            clipPath:
              'polygon(0 0, 100% 0, 100% calc(100% - 14px), calc(100% - 14px) 100%, 0 100%)',
          }}
        >
          <img
            src={item.image}
            alt={item.title}
            width={480}
            height={270}
            className="w-full h-full object-cover transition-[transform] duration-500 group-hover:scale-[1.03]"
          />
        </div>
      )}
      <div className="flex items-center justify-between gap-2">
        <p className="text-xs font-bold text-[#FF1E00]">{item.category}</p>
        {hasHoverCover && (
          <span className="hidden md:inline text-[11px] font-semibold text-[#45454B] opacity-0 group-hover:opacity-100 transition-[opacity] duration-150">
            Aperçu ↗
          </span>
        )}
      </div>
      <h3 className="font-display font-black text-xl leading-tight tracking-[-0.02em] group-hover:text-[#FF1E00] transition-[color] duration-150">
        {item.title}
      </h3>
      <p className="text-sm leading-relaxed text-[#45454B]">{item.excerpt}</p>
      <p className="text-xs font-medium text-[#0B0B0D]">{item.author}</p>
    </Link>
  );
}

export function FinalArticlePage() {
  const [activeRubric, setActiveRubric] = useState<string>('Écologie');
  const [supportTier, setSupportTier] =
    useState<(typeof SUPPORT_TIERS)[number]>(10);
  const [activeNoteId, setActiveNoteId] = useState<string>('note-1');
  const [mobileOpenNoteId, setMobileOpenNoteId] = useState<string | null>(null);
  const [toastMsg, setToastMsg] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToastMsg(msg);
    setTimeout(() => setToastMsg(null), 2000);
  };

  const handleHoverNote = (id: string) => {
    setActiveNoteId(id);
  };

  const handleToggleNote = (id: string) => {
    setActiveNoteId(id);
    setMobileOpenNoteId((prev) => (prev === id ? null : id));
  };

  const handleShare = async () => {
    try {
      await navigator.clipboard.writeText(
        typeof window !== 'undefined'
          ? window.location.href
          : 'https://lassez.fr'
      );
    } catch {
      // Ignorer si clipboard bloqué
    }
    notify('Lien de l’enquête copié');
  };

  const note1 = EDITORIAL_NOTES[0];
  const note2 = EDITORIAL_NOTES[1];
  const note3 = EDITORIAL_NOTES[2];

  return (
    <HoverCoverProvider>
      <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased selection:bg-[#FF1E00] selection:text-white overflow-x-clip">
        <FinalHeader
          buttonFamily="cesure"
          activeRubric={activeRubric}
          onSelectRubric={setActiveRubric}
          alwaysShowSoutenirTab
        />

        <main id="contenu-principal" className="flex-1 pb-20">
          <article className="max-w-[1180px] mx-auto px-5 sm:px-8 pt-8 sm:pt-12">
            {/* En-tête éditorial centré optiquement dans le 1180px */}
            <header className="max-w-[900px] space-y-6">
              <div className="flex flex-wrap items-center gap-3 text-xs font-bold">
                <Link
                  href="/da-preview/final"
                  className="inline-flex items-center gap-1.5 text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150"
                >
                  <IconArrowLeft size={14} />
                  <span>À la une</span>
                </Link>
                <span aria-hidden="true" className="text-[#45454B]">
                  /
                </span>
                <span className="text-[#FF1E00]">Mobilité · Écologie</span>
              </div>

              <h1 className="font-display font-black text-4xl sm:text-5xl lg:text-[54px] leading-[1.02] tracking-[-0.03em]">
                Trains de nuit : pourquoi la relance cale encore face à l’aérien
              </h1>

              <p className="text-lg sm:text-xl leading-relaxed text-[#45454B] max-w-[66ch]">
                Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes absorbés par les chantiers de régénération : plongée dans les chiffres qui bloquent le retour du rail de nuit en Europe.
              </p>

              <div className="flex flex-wrap items-center justify-between gap-4 pt-4 border-t border-[#0B0B0D]/15">
                <div className="text-xs sm:text-sm text-[#45454B]">
                  <span className="font-semibold text-[#0B0B0D]">
                    Par Camille Laurent
                  </span>
                  <span className="mx-2">·</span>
                  <span>Publié le 13 décembre 2026</span>
                </div>

                <CesureButton
                  label="Partager l’enquête"
                  activeLabel="Lien copié"
                  variant="editorial"
                  icon="share"
                  compact
                  onClick={handleShare}
                />
              </div>
            </header>

            {/* Grande photographie pleine largeur du cadre 1180px */}
            <figure className="mt-8 sm:mt-10 space-y-2.5 w-full">
              <div
                className="aspect-[16/9] max-h-[540px] w-full overflow-hidden bg-[#0B0B0D]"
                style={{
                  clipPath:
                    'polygon(0 0, calc(100% - 28px) 0, 100% 28px, 100% 100%, 0 100%)',
                }}
              >
                <img
                  src="/da-preview/img/hero-collage.jpg"
                  alt="Façade institutionnelle et décideurs face aux enjeux du rail nocturne"
                  width={1200}
                  height={675}
                  className="w-full h-full object-cover"
                />
              </div>
              <figcaption className="text-xs text-[#45454B]">
                Montage éditorial L’Assez — Les arbitrages tarifaires entre rail et aviation restent décidés dans l’opacité des annexes budgétaires.
              </figcaption>
            </figure>

            {/* Architecture 8 / 4 équilibrée en 16:9 : Corps d'enquête + Notes de la rédaction sticky */}
            <div className="mt-12 grid grid-cols-1 lg:grid-cols-12 gap-10 xl:gap-12 items-start">
              {/* Colonne de lecture principale (8 cols) */}
              <div className="lg:col-span-8 max-w-[68ch] space-y-7 text-[17px] leading-[1.72] text-[#0B0B0D]">
                <p>
                  Sur le papier, la promesse semblait simple : remettre dix lignes de nuit en circulation d’ici la fin de la décennie pour offrir une alternative crédible aux vols intérieurs. Dans les faits, les opérateurs se heurtent à un verrou discret mais implacable — le prix payé chaque kilomètre pour emprunter le réseau ferré national.
                </p>

                <p>
                  D’après les documents tarifaires que nous avons compilés, les{' '}
                  <EditorialHighlight
                    note={note1}
                    active={activeNoteId === note1.id}
                    onHover={handleHoverNote}
                    onToggle={handleToggleNote}
                  >
                    redevances d’infrastructure représentent jusqu’à 38 % du coût d’exploitation
                  </EditorialHighlight>{' '}
                  d’un train couchette entre Paris et Nice. À l’inverse,{' '}
                  <EditorialHighlight
                    note={note2}
                    active={activeNoteId === note2.id}
                    onHover={handleHoverNote}
                    onToggle={handleToggleNote}
                  >
                    le kérosène consommé par un vol concurrent reste exonéré de taxe intérieure
                  </EditorialHighlight>
                  . Un déséquilibre déjà documenté dans notre dossier sur{' '}
                  <InlineArticleHoverLink
                    href="/da-preview/final/article"
                    category="Politique budgétaire"
                    title="Les Régions réclament une part directe de la taxe aérienne pour rénover les petites lignes"
                    image="/da-preview/img/paris-defense.jpg"
                  >
                    la fiscalité aérienne et le financement des petites lignes
                  </InlineArticleHoverLink>
                  , où les exécutifs locaux demandent une réaffectation directe des recettes.
                </p>

                {mobileOpenNoteId === note1.id && <MobileInlineNote note={note1} />}
                {mobileOpenNoteId === note2.id && <MobileInlineNote note={note2} />}

                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em] pt-3">
                  Des créneaux grignotés par les travaux de nuit
                </h2>

                <p>
                  L’autre goulot d’étranglement se joue sur les horaires. Parce que la maintenance lourde du réseau est concentrée entre 22 h 30 et 5 h 30, les itinéraires nocturnes sont régulièrement détournés ou annulés plusieurs semaines par an. Pour les voyageurs réguliers comme pour les exploitants, cette instabilité fragilise tout le modèle économique.
                </p>

                {/* Citation chanfreinée simple prête pour le CMS */}
                <blockquote
                  className="bg-[#E9E9E5] p-6 sm:p-7 border-l-2 border-[#FF1E00] space-y-2.5 my-8"
                  style={{
                    clipPath:
                      'polygon(0 0, 100% 0, 100% calc(100% - 16px), calc(100% - 16px) 100%, 0 100%)',
                  }}
                >
                  <p className="font-display font-bold text-xl sm:text-2xl leading-snug tracking-[-0.02em] text-[#0B0B0D]">
                    « On demande au train de nuit de prouver sa rentabilité alors qu’on lui facture la voie plus cher que l’avion ne paie son carburant. »
                  </p>
                  <footer className="text-xs font-bold text-[#45454B]">
                    Jean-Marc Viala · Économiste des transports
                  </footer>
                </blockquote>

                <p>
                  Chez les voisins européens, l’approche diffère sensiblement. L’opérateur autrichien Nightjet a sécurisé des commandes pluriannuelles de voitures neuves adossées à des{' '}
                  <EditorialHighlight
                    note={note3}
                    active={activeNoteId === note3.id}
                    onHover={handleHoverNote}
                    onToggle={handleToggleNote}
                  >
                    conventions stables de service public sur quinze ans
                  </EditorialHighlight>
                  . Un modèle qui rappelle ce que nous observions dans notre entretien sur{' '}
                  <InlineArticleHoverLink
                    href="/da-preview/final/article"
                    category="Société · Entretien"
                    title="« Réduire la semaine de travail change d’abord le rapport au temps »"
                    image="/da-preview/img/ministry-duotone.jpg"
                  >
                    la réorganisation du temps long dans les entreprises industrielles
                  </InlineArticleHoverLink>
                  : sans visibilité sur cinq à dix ans, aucun investissement lourd ne tient.
                </p>

                {mobileOpenNoteId === note3.id && <MobileInlineNote note={note3} />}

                <p>
                  Reste la question du foncier et de la desserte des gares secondaires. Là encore, les choix d’aménagement pèsent autant que le matériel roulant, comme le montre notre suivi consacré à{' '}
                  <InlineArticleHoverLink
                    href="/da-preview/final/article"
                    category="Économie · Villes"
                    title="Zéro artificialisation : la fronde des maires contre le calcul des friches"
                    image="/da-preview/img/hero-collage.jpg"
                  >
                    la fronde des maires ruraux autour des friches ferroviaires
                  </InlineArticleHoverLink>
                  . Dépolluer les anciens faisceaux de triage permettrait pourtant de créer des pôles d’entretien à proximité immédiate des bassins d’emploi.
                </p>

                {/* Encadré Sources & Méthode signé Fact-check (pose squint) */}
                <aside
                  className="bg-[#E9E9E5] p-6 sm:p-7 space-y-5 mt-10"
                  style={{
                    clipPath:
                      'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
                  }}
                >
                  <div className="flex flex-col sm:flex-row sm:items-center gap-5 pb-4 border-b border-[#0B0B0D]/15">
                    <div className="shrink-0 flex items-center justify-center bg-[#FAF9F6] p-2">
                      <LassezApostropheWalker size={78} mode="squint" />
                    </div>
                    <div className="space-y-1">
                      <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                        Fact-check · Vérification
                      </span>
                      <h2 className="font-display font-black text-2xl tracking-[-0.025em]">
                        Sources & méthode
                      </h2>
                      <p className="text-sm text-[#45454B]">
                        Trois documents publics consultés et recoupés pour établir les écarts de péages présentés dans cette enquête.
                      </p>
                    </div>
                  </div>

                  <ul className="space-y-3.5 text-sm">
                    {PUBLIC_SOURCES.map((src) => (
                      <li
                        key={src.label}
                        className="flex items-start justify-between gap-4 border-b border-[#0B0B0D]/10 pb-3 last:border-b-0 last:pb-0"
                      >
                        <div className="space-y-0.5">
                          <div className="font-bold text-[#0B0B0D]">
                            {src.label}
                          </div>
                          <div className="text-[#45454B] text-xs leading-relaxed">
                            {src.detail}
                          </div>
                        </div>
                        <a
                          href={src.href}
                          target="_blank"
                          rel="noreferrer"
                          className="inline-flex items-center gap-1 text-xs font-bold text-[#FF1E00] hover:underline underline-offset-4 shrink-0"
                        >
                          <span>Consulter</span>
                          <IconExternalLink size={13} />
                        </a>
                      </li>
                    ))}
                  </ul>
                </aside>

                {/* Callout Soutenir en fin de lecture signé Casser (pose kick) */}
                <aside
                  className="bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center gap-6 mt-8"
                  style={{
                    clipPath:
                      'polygon(0 0, calc(100% - 22px) 0, 100% 22px, 100% 100%, 0 100%)',
                  }}
                >
                  <div className="shrink-0 flex items-center justify-center">
                    <LassezApostropheWalker size={88} onDark mode="kick" />
                  </div>

                  <div className="flex-1 space-y-4">
                    <div className="space-y-1">
                      <span className="text-xs font-bold text-[#FF7B6B]">
                        Vous venez de lire une enquête libre d’accès
                      </span>
                      <h2 className="font-display font-black text-2xl leading-tight tracking-[-0.02em]">
                        Aidez-nous à sortir du cadre des médias financés par la pub.
                      </h2>
                    </div>

                    <div
                      role="group"
                      aria-label="Montant mensuel de soutien"
                      className="grid grid-cols-3 border border-white/20 divide-x divide-white/20 max-w-xs"
                    >
                      {SUPPORT_TIERS.map((tier) => {
                        const selected = supportTier === tier;
                        return (
                          <button
                            key={tier}
                            type="button"
                            onClick={() => setSupportTier(tier)}
                            className={`py-1.5 text-xs font-bold tabular-nums transition-[background-color,color] duration-150 cursor-pointer ${
                              selected
                                ? 'bg-[#FF1E00] text-white'
                                : 'text-white/80 hover:bg-white/10'
                            }`}
                          >
                            {tier} € / mois
                          </button>
                        );
                      })}
                    </div>

                    <div className="flex flex-wrap items-center gap-4">
                      <CesureButton
                        label={`Soutenir · ${supportTier} €`}
                        onDark
                        icon="arrow"
                        href="/da-preview/soutenir"
                        compact
                        onClick={() =>
                          notify(`Soutien ${supportTier} € / mois sélectionné`)
                        }
                      />
                      <span className="text-xs text-white/70">
                        Sans engagement
                      </span>
                    </div>
                  </div>
                </aside>
              </div>

              {/* Marge éditoriale sticky à droite (4 cols desktop) — Notes de la rédaction toujours visibles */}
              <aside
                aria-label="Notes de la rédaction"
                className="hidden lg:block lg:col-span-4 lg:sticky lg:top-24 space-y-4"
              >
                <div className="flex items-center justify-between border-b border-[#0B0B0D]/20 pb-2.5">
                  <h2 className="font-display font-black text-base tracking-[-0.02em] inline-flex items-center gap-2">
                    <span className="inline-block w-2 h-3 bg-[#FDE047] border border-[#0B0B0D]/20 -skew-x-[12deg]" />
                    <span>Notes de la rédaction</span>
                  </h2>
                  <span className="text-[11px] font-bold text-[#45454B] tabular-nums">
                    {EDITORIAL_NOTES.length} repères
                  </span>
                </div>

                <div className="space-y-3">
                  {EDITORIAL_NOTES.map((note) => {
                    const isActive = activeNoteId === note.id;
                    return (
                      <button
                        key={note.id}
                        type="button"
                        onClick={() => setActiveNoteId(note.id)}
                        className={`w-full text-left p-4 space-y-1.5 transition-[background-color,border-color] duration-150 cursor-pointer border-l-2 ${
                          isActive
                            ? 'bg-[#E9E9E5] border-[#FF1E00]'
                            : 'bg-[#FAF9F6] border-[#0B0B0D]/15 hover:bg-[#E9E9E5]/75'
                        }`}
                      >
                        <div className="flex items-center justify-between gap-2 text-[11px] font-bold">
                          <span
                            className={
                              isActive ? 'text-[#FF1E00]' : 'text-[#45454B]'
                            }
                          >
                            [{note.shortIndex}] · {note.num}
                          </span>
                          <span className="text-[#45454B] font-medium">
                            {note.source}
                          </span>
                        </div>
                        <div className="font-display font-bold text-sm leading-snug text-[#0B0B0D]">
                          {note.title}
                        </div>
                        <p className="text-xs leading-relaxed text-[#45454B]">
                          {note.body}
                        </p>
                      </button>
                    );
                  })}
                </div>
              </aside>
            </div>

            <div className="my-14">
              <EditorialBevelDivider />
            </div>

            {/* Poursuivre l'enquête */}
            <section className="space-y-6">
              <div className="flex items-baseline justify-between gap-4">
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                  Poursuivre l’enquête
                </h2>
                <Link
                  href="/da-preview/final"
                  className="text-xs font-semibold text-[#FF1E00] hover:underline underline-offset-4"
                >
                  Toute la Une →
                </Link>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-0 md:divide-x md:divide-[#0B0B0D]/15">
                {RELATED_ARTICLES.map((item, i) => (
                  <RelatedCard
                    key={item.title}
                    item={item}
                    positionClass={
                      i === 0 ? 'md:pr-6' : i === 2 ? 'md:pl-6' : 'md:px-6'
                    }
                  />
                ))}
              </div>
            </section>
          </article>
        </main>

        <FinalFooter />

        {toastMsg && (
          <div className="fixed bottom-5 right-5 z-50 bg-[#0B0B0D] text-white px-4 py-2 text-xs font-semibold">
            {toastMsg}
          </div>
        )}
      </div>
    </HoverCoverProvider>
  );
}
