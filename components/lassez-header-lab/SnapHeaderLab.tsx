'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconArrowRight,
  IconMenu2,
  IconSearch,
  IconX,
} from '@tabler/icons-react';
import { LassezWordmark } from '@/app/da-preview/components/LassezLogo';

type HeaderVariant = 'fusion' | 'double' | 'reading';

const VARIANTS: { id: HeaderVariant; label: string; hint: string }[] = [
  {
    id: 'fusion',
    label: 'Fusion 1-Ligne',
    hint: 'Manchette 2 étages -> 1 rail de 60 px au snap',
  },
  {
    id: 'double',
    label: 'Double-Tempo',
    hint: 'Héritier du header original, claquement net sans saut de grille',
  },
  {
    id: 'reading',
    label: 'Lecture Active',
    hint: 'Affiche titre + temps restant en descente, rubriques au retour',
  },
];

const RUBRICS = [
  'À la une',
  'Politique',
  'Société',
  'Écologie',
  'Économie',
  'Culture',
  'Podcasts',
] as const;

const LONGFORM_SECTIONS = [
  {
    title: 'Pourquoi l’hystérésis supprime le tremblement au seuil du scroll',
    lead: 'Passer à l’état compact au-dessus de 56 px et ne rouvrir qu’en dessous de 24 px empêche toute oscillation entre deux états lorsque le doigt s’arrête sur la ligne de bascule.',
    body: [
      'Sur de nombreux sites de presse, un seuil unique (par exemple 50 px) provoque un clignotement dès que le visiteur relâche le trackpad juste à la frontière. Pire encore, si la hauteur dans le flux varie en même temps que le scroll, le navigateur recalcule la position de lecture et auto-annule le franchissement du seuil.',
      'En verrouillant le header en position fixe avec un espace réservé constant en haut de page, la mécanique reste strictement prévisible : le contenu éditorial ne bouge jamais d’un pixel lors de la bascule.',
    ],
  },
  {
    title: 'Tout animer sur la couche GPU plutôt que sur la géométrie CSS',
    lead: 'Remplacer max-height, width et padding par des transitions compositor-only garantit soixante images par seconde, même sur téléphone bridé.',
    body: [
      'Animer la largeur ou la hauteur d’un champ de recherche force un recalcul de mise en page à chaque image. En privilégiant les transformations GPU sur le logo et l’indicateur actif, la bascule devient franche et instantanée.',
      'Le contraste demeure irréprochable grâce à un fond papier mat opaque (#FAF8F4) et un filet de séparation de 1 px qui empêche tout texte de l’article de chevaucher la navigation.',
    ],
  },
  {
    title: 'Trois postures possibles pour L’Assez selon le contexte de lecture',
    lead: 'Faites défiler cette page de test pour comparer en direct Fusion 1-Ligne, Double-Tempo et Lecture Active grâce au sélecteur en bas de l’écran.',
    body: [
      'La variante Fusion 1-Ligne transforme la grande manchette d’ouverture en une barre unique très fine (60 px) : idéale pour gagner de l’espace vertical sur les écrans portables tout en gardant toutes les rubriques accessibles en un clic.',
      'La variante Double-Tempo garde l’ADN graphique en deux étages du site historique (logo au-dessus, barre des rubriques dessous) tout en remplaçant les bordures lourdes et la police monospace par une grille typographique tendue et nette.',
      'Enfin, la variante Lecture Active adapte la barre compacte pendant la lecture d’une enquête : en descendant, elle affiche le titre de l’article en cours et les minutes restantes ; dès que vous remontez d’un geste vers le haut ou survolez la barre, les rubriques reviennent immédiatement.',
    ],
  },
];

const SEARCH_SAMPLES = [
  {
    rubric: 'Mobilité · Écologie',
    title: 'Trains de nuit: pourquoi les péages ferroviaires bloquent les nouvelles lignes',
    href: '/da-preview/sans-cadre/article',
  },
  {
    rubric: 'Économie · Villes',
    title: 'Loyers commerciaux: comment l’indexation chasse les librairies des centres',
    href: '/da-preview/sans-cadre/rubrique',
  },
  {
    rubric: 'Studio Audio',
    title: 'Le rail sous tension: entretien avec Camille Laurent et Jean-Marc Viala',
    href: '/da-preview/sans-cadre/podcasts',
  },
];

export function SnapHeaderLab() {
  const prefersReduced = useReducedMotion();
  const [variant, setVariant] = useState<HeaderVariant>('fusion');
  const [activeRubric, setActiveRubric] = useState<string>('À la une');
  const [isScrolled, setIsScrolled] = useState(false);
  const [scrollDirection, setScrollDirection] = useState<'down' | 'up'>('down');
  const [isHoveredHeader, setIsHoveredHeader] = useState(false);
  const [progress, setProgress] = useState(0);
  const [dateLabel, setDateLabel] = useState('Dimanche 13 décembre 2026');
  const [searchOpen, setSearchOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [query, setQuery] = useState('');

  const lastYRef = useRef(0);

  // Format live date cleanly after hydration to prevent SSR mismatch
  useEffect(() => {
    try {
      const formatted = new Intl.DateTimeFormat('fr-FR', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
      }).format(new Date());
      setDateLabel(formatted.charAt(0).toUpperCase() + formatted.slice(1));
    } catch {
      // Keep default label
    }
  }, []);

  // Binary threshold with clean hysteresis (56px down / 24px up)
  useEffect(() => {
    const syncScroll = () => {
      const y = window.scrollY;
      setIsScrolled((prev) => {
        if (!prev && y > 56) return true;
        if (prev && y < 24) return false;
        return prev;
      });

      const diff = y - lastYRef.current;
      if (diff > 6) {
        setScrollDirection('down');
        lastYRef.current = y;
      } else if (diff < -6) {
        setScrollDirection('up');
        lastYRef.current = y;
      }

      const max =
        document.documentElement.scrollHeight - window.innerHeight;
      setProgress(max > 0 ? Math.min(1, Math.max(0, y / max)) : 0);
    };

    syncScroll();
    window.addEventListener('scroll', syncScroll, { passive: true });
    return () => window.removeEventListener('scroll', syncScroll);
  }, []);

  // Keyboard shortcuts: Cmd/Ctrl+K and Escape
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setSearchOpen((v) => !v);
      } else if (e.key === 'Escape') {
        setSearchOpen(false);
        setMobileMenuOpen(false);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const filteredSearch = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return SEARCH_SAMPLES;
    return SEARCH_SAMPLES.filter(
      (item) =>
        item.title.toLowerCase().includes(q) ||
        item.rubric.toLowerCase().includes(q)
    );
  }, [query]);

  const snapTransition = prefersReduced
    ? { duration: 0 }
    : { type: 'spring' as const, stiffness: 440, damping: 36 };

  const activeVariantMeta = VARIANTS.find((v) => v.id === variant) ?? VARIANTS[0];
  const remainingMinutes = Math.max(1, Math.ceil((1 - progress) * 8));
  const showReadingTitle =
    variant === 'reading' &&
    isScrolled &&
    scrollDirection === 'down' &&
    !isHoveredHeader;

  return (
    <div className="min-h-screen bg-[#FAF8F4] text-[#0A0A0C] font-body antialiased selection:bg-[#C61D14] selection:text-white overflow-x-clip">
      {/* FIXED BINARY SNAP HEADER — Opaque surface + crisp hairline on snap */}
      <header
        onMouseEnter={() => setIsHoveredHeader(true)}
        onMouseLeave={() => setIsHoveredHeader(false)}
        className={`fixed top-0 inset-x-0 z-40 bg-[#FAF8F4] border-b transition-[border-color,box-shadow] duration-200 ${
          isScrolled
            ? 'border-[#0A0A0C]/20 shadow-[0_6px_24px_rgba(10,10,12,0.06)]'
            : 'border-[#0A0A0C]/15 shadow-none'
        }`}
      >
        {/* Reading progress hairline anchored cleanly to bottom edge when snapped */}
        <div
          aria-hidden="true"
          className={`pointer-events-none absolute inset-x-0 bottom-0 h-[2px] bg-[#C61D14] origin-left transition-opacity duration-200 ${
            isScrolled ? 'opacity-100' : 'opacity-0'
          }`}
          style={{
            transform: `scaleX(${progress.toFixed(4)})`,
          }}
        />

        {/* STAGE A: OPEN MASTHEAD (y <= 56) — Shared clean top structure */}
        {!isScrolled && (
          <div className="max-w-[1400px] mx-auto px-5 sm:px-8">
            {/* Sub-header metadata line */}
            <div className="h-9 flex items-center justify-between text-xs font-medium text-[#4A4A52] border-b border-[#0A0A0C]/10">
              <div className="flex items-center gap-3">
                <span className="font-semibold text-[#0A0A0C]">{dateLabel}</span>
                <span className="hidden sm:inline text-[#0A0A0C]/30">·</span>
                <span className="hidden sm:inline">Presse indépendante · Paris</span>
              </div>
              <div className="flex items-center gap-4">
                <span className="hidden md:inline">0 % publicité · 100 % lecteurs</span>
                <Link
                  href="/da-preview/sans-cadre"
                  className="text-xs font-semibold text-[#C61D14] hover:underline underline-offset-4"
                >
                  Retour Sans Cadre
                </Link>
              </div>
            </div>

            {/* Primary Logo + Actions row */}
            <div className="h-[68px] flex items-center justify-between gap-4">
              {/* Mobile hamburger */}
              <button
                type="button"
                onClick={() => setMobileMenuOpen(true)}
                aria-label="Ouvrir le menu"
                className="md:hidden inline-flex items-center justify-center w-10 h-10 text-[#0A0A0C] hover:text-[#C61D14] transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C61D14]"
              >
                <IconMenu2 size={22} />
              </button>

              <motion.div
                layoutId={prefersReduced ? undefined : 'snap-wordmark'}
                transition={snapTransition}
                className="shrink-0"
              >
                <Link
                  href="/da-preview/header-lab"
                  aria-label="L'Assez, retour en haut"
                  className="inline-flex items-center py-1 focus-visible:outline-2 focus-visible:outline-[#C61D14]"
                >
                  <LassezWordmark height={34} className="hidden sm:block" />
                  <LassezWordmark height={24} className="sm:hidden" />
                </Link>
              </motion.div>

              <div className="hidden lg:block text-sm font-medium text-[#4A4A52] border-l-2 border-[#C61D14] pl-4 max-w-xs">
                Comprendre ce qui tient le pays, sans bruit de chaîne continue.
              </div>

              <div className="flex items-center gap-3 sm:gap-5 shrink-0">
                <button
                  type="button"
                  onClick={() => setSearchOpen(true)}
                  aria-label="Rechercher un dossier"
                  className="inline-flex items-center gap-2 min-h-[38px] px-2 text-xs sm:text-sm font-semibold text-[#0A0A0C] hover:text-[#C61D14] transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C61D14]"
                >
                  <IconSearch size={16} />
                  <span className="hidden sm:inline">Rechercher</span>
                  <span className="hidden md:inline text-xs text-[#4A4A52]">
                    ⌘K
                  </span>
                </button>

                <Link
                  href="#soutenir-test"
                  className="inline-flex items-center justify-center min-h-[38px] px-4 sm:px-5 bg-[#0A0A0C] text-white text-xs sm:text-sm font-semibold hover:bg-[#C61D14] transition-[background-color] duration-200 whitespace-nowrap focus-visible:outline-2 focus-visible:outline-[#C61D14]"
                >
                  Soutenir
                </Link>
              </div>
            </div>

            {/* Secondary Rubric Strip (hidden on mobile; in drawer) */}
            <nav
              aria-label="Rubriques de L'Assez"
              className="hidden md:flex items-center justify-between gap-2 border-t border-[#0A0A0C]/10 h-[44px]"
            >
              <div className="flex items-center gap-6">
                {RUBRICS.map((r) => {
                  const active = activeRubric === r;
                  return (
                    <button
                      key={r}
                      type="button"
                      onClick={() => setActiveRubric(r)}
                      className={`group relative min-h-[36px] inline-flex items-center px-1 text-sm font-semibold transition-[color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#C61D14] ${
                        active ? 'text-[#C61D14]' : 'text-[#0A0A0C] hover:text-[#C61D14]'
                      }`}
                    >
                      <span>{r}</span>
                      <span
                        aria-hidden="true"
                        className={`absolute inset-x-0 bottom-0 h-[2px] bg-[#C61D14] origin-left transition-[transform] duration-200 ${
                          active ? 'scale-x-100' : 'scale-x-0 group-hover:scale-x-100'
                        }`}
                      />
                    </button>
                  );
                })}
              </div>
              <span className="text-xs font-semibold text-[#4A4A52] tabular-nums">
                Édition du jour
              </span>
            </nav>
          </div>
        )}

        {/* STAGE B1 & B3: SNAPPED SINGLE-LINE BAR (Fusion 1-Ligne & Lecture Active) */}
        {isScrolled && (variant === 'fusion' || variant === 'reading') && (
          <div className="max-w-[1400px] mx-auto px-5 sm:px-8 h-[60px] flex items-center justify-between gap-4">
            <div className="flex items-center gap-3 min-w-0">
              <button
                type="button"
                onClick={() => setMobileMenuOpen(true)}
                aria-label="Ouvrir le menu"
                className="md:hidden inline-flex items-center justify-center w-10 h-10 -ml-2 text-[#0A0A0C] hover:text-[#C61D14] transition-[color] duration-150 cursor-pointer shrink-0"
              >
                <IconMenu2 size={20} />
              </button>

              <motion.div
                layoutId={prefersReduced ? undefined : 'snap-wordmark'}
                transition={snapTransition}
                className="shrink-0"
              >
                <Link
                  href="/da-preview/header-lab"
                  aria-label="L'Assez, retour en haut"
                  className="inline-flex items-center py-1"
                >
                  <LassezWordmark height={22} />
                </Link>
              </motion.div>
            </div>

            {/* Center slot: either merged 1-line rubrics or Reading Active headline */}
            <div className="hidden md:flex flex-1 items-center justify-center min-w-0 px-4">
              <AnimatePresence mode="wait" initial={false}>
                {showReadingTitle ? (
                  <motion.div
                    key="reading-context"
                    initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
                    animate={{ opacity: 1, y: 0 }}
                    exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
                    transition={{ duration: 0.16 }}
                    className="flex items-center gap-4 min-w-0 max-w-xl"
                  >
                    <span className="text-xs font-bold uppercase tracking-[0.06em] text-[#C61D14] shrink-0">
                      Lecture
                    </span>
                    <span className="text-sm font-bold text-[#0A0A0C] truncate">
                      Trains de nuit: pourquoi l’hystérésis change le confort de lecture
                    </span>
                    <span className="text-xs font-semibold text-[#4A4A52] shrink-0 tabular-nums">
                      {remainingMinutes} min restantes
                    </span>
                  </motion.div>
                ) : (
                  <motion.nav
                    key="snapped-rubrics"
                    aria-label="Rubriques compactes"
                    initial={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -6 }}
                    animate={{ opacity: 1, y: 0 }}
                    exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: 6 }}
                    transition={{ duration: 0.16 }}
                    className="flex items-center gap-5"
                  >
                    {RUBRICS.map((r) => {
                      const active = activeRubric === r;
                      return (
                        <button
                          key={r}
                          type="button"
                          onClick={() => setActiveRubric(r)}
                          className={`group relative min-h-[36px] inline-flex items-center px-1 text-xs font-semibold transition-[color] duration-150 cursor-pointer whitespace-nowrap ${
                            active
                              ? 'text-[#C61D14]'
                              : 'text-[#4A4A52] hover:text-[#0A0A0C]'
                          }`}
                        >
                          <span>{r}</span>
                          <span
                            aria-hidden="true"
                            className={`absolute inset-x-0 bottom-0.5 h-[2px] bg-[#C61D14] origin-left transition-[transform] duration-200 ${
                              active ? 'scale-x-100' : 'scale-x-0 group-hover:scale-x-100'
                            }`}
                          />
                        </button>
                      );
                    })}
                  </motion.nav>
                )}
              </AnimatePresence>
            </div>

            <div className="flex items-center gap-3 shrink-0">
              <button
                type="button"
                onClick={() => setSearchOpen(true)}
                aria-label="Rechercher"
                className="inline-flex items-center justify-center min-h-[36px] px-2 text-xs font-semibold text-[#0A0A0C] hover:text-[#C61D14] transition-[color] duration-150 cursor-pointer"
              >
                <IconSearch size={16} />
              </button>

              <Link
                href="#soutenir-test"
                className="inline-flex items-center justify-center min-h-[36px] px-4 bg-[#0A0A0C] text-white text-xs font-semibold hover:bg-[#C61D14] transition-[background-color] duration-200 whitespace-nowrap"
              >
                Soutenir
              </Link>
            </div>
          </div>
        )}

        {/* STAGE B2: SNAPPED TWO-TIER BAR (Double-Tempo Éditorial) */}
        {isScrolled && variant === 'double' && (
          <div className="max-w-[1400px] mx-auto px-5 sm:px-8">
            <div className="h-[48px] flex items-center justify-between gap-4">
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  onClick={() => setMobileMenuOpen(true)}
                  aria-label="Ouvrir le menu"
                  className="md:hidden inline-flex items-center justify-center w-9 h-9 -ml-2 text-[#0A0A0C] cursor-pointer"
                >
                  <IconMenu2 size={20} />
                </button>
                <motion.div
                  layoutId={prefersReduced ? undefined : 'snap-wordmark'}
                  transition={snapTransition}
                >
                  <Link href="/da-preview/header-lab" className="inline-flex items-center py-1">
                    <LassezWordmark height={22} />
                  </Link>
                </motion.div>
              </div>

              <div className="flex items-center gap-4">
                <button
                  type="button"
                  onClick={() => setSearchOpen(true)}
                  aria-label="Rechercher"
                  className="inline-flex items-center gap-1.5 min-h-[34px] px-2 text-xs font-semibold text-[#0A0A0C] hover:text-[#C61D14] transition-[color] duration-150 cursor-pointer"
                >
                  <IconSearch size={15} />
                  <span className="hidden sm:inline">Rechercher</span>
                </button>

                <Link
                  href="#soutenir-test"
                  className="inline-flex items-center justify-center min-h-[34px] px-4 bg-[#0A0A0C] text-white text-xs font-semibold hover:bg-[#C61D14] transition-[background-color] duration-200"
                >
                  Soutenir
                </Link>
              </div>
            </div>

            <nav
              aria-label="Rubriques serrées"
              className="hidden md:flex items-center justify-center gap-6 border-t border-[#0A0A0C]/10 h-[36px]"
            >
              {RUBRICS.map((r) => {
                const active = activeRubric === r;
                return (
                  <button
                    key={r}
                    type="button"
                    onClick={() => setActiveRubric(r)}
                    className={`group relative min-h-[32px] inline-flex items-center px-1 text-xs font-semibold transition-[color] duration-150 cursor-pointer ${
                      active ? 'text-[#C61D14]' : 'text-[#4A4A52] hover:text-[#0A0A0C]'
                    }`}
                  >
                    <span>{r}</span>
                    {active && (
                      <motion.span
                        layoutId="double-tempo-bar"
                        aria-hidden="true"
                        className="absolute inset-x-0 bottom-0 h-[2px] bg-[#C61D14]"
                        transition={snapTransition}
                      />
                    )}
                  </button>
                );
              })}
            </nav>
          </div>
        )}
      </header>

      {/* MAIN EDITORIAL CANVAS — Constant pt preserves CLS = 0 across binary header snap */}
      <main className="pt-[136px] md:pt-[176px] pb-36">
        <article className="max-w-[1400px] mx-auto px-5 sm:px-8 space-y-14">
          <div className="max-w-4xl space-y-5 border-b border-[#0A0A0C]/15 pb-10">
            <h1 className="font-display font-black text-4xl sm:text-6xl lg:text-[4.6rem] leading-[0.96] tracking-[-0.04em]">
              Un saut binaire franc, pensé pour ne jamais faire sauter le texte
            </h1>
            <p className="text-base sm:text-lg leading-relaxed text-[#4A4A52] max-w-[65ch]">
              Descendez simplement dans la page pour voir la manchette basculer nette au-delà de 56 px puis revenir sous 24 px. Changez de variante en bas d’écran sans recharger.
            </p>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
            <div className="lg:col-span-5 lg:sticky lg:top-[92px] space-y-4">
              <div className="aspect-[4/5] w-full overflow-hidden bg-[#0A0A0C]">
                <img
                  src="/da-preview/img/hero-collage.jpg"
                  alt="Architecture parlementaire française utilisée comme visuel éditorial de test"
                  width={1000}
                  height={1250}
                  className="w-full h-full object-cover"
                />
              </div>
              <p className="text-sm text-[#4A4A52]">
                Rubrique active : <strong className="text-[#0A0A0C]">{activeRubric}</strong> · Mode : <strong className="text-[#C61D14]">{activeVariantMeta.label}</strong>
              </p>
            </div>

            <div className="lg:col-span-7 max-w-[65ch] space-y-12 text-lg leading-[1.75]">
              {LONGFORM_SECTIONS.map((sec) => (
                <section key={sec.title} className="space-y-4 border-b border-[#0A0A0C]/10 pb-10">
                  <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em] leading-tight">
                    {sec.title}
                  </h2>
                  <p className="font-medium text-[#0A0A0C]">
                    {sec.lead}
                  </p>
                  {sec.body.map((para, i) => (
                    <p key={i} className="text-[#0A0A0C]/85">
                      {para}
                    </p>
                  ))}
                </section>
              ))}

              <section id="soutenir-test" className="py-8 space-y-4">
                <h2 className="font-display font-black text-3xl tracking-[-0.03em]">
                  Zone d’ancrage Soutenir
                </h2>
                <p className="text-base text-[#4A4A52]">
                  Le défilement vers le bas garde une barre stable, lisible et jamais translucide au-dessus des titres.
                </p>
                <Link
                  href="/da-preview/sans-cadre"
                  className="inline-flex items-center gap-2 text-sm font-bold text-[#C61D14] hover:underline underline-offset-4"
                >
                  <span>Retourner sur l’édition Sans Cadre</span>
                  <IconArrowRight size={16} />
                </Link>
              </section>
            </div>
          </div>
        </article>
      </main>

      {/* LAB VARIANT BAR (Bottom floating bar to switch the 3 snap header variants live) */}
      <div className="fixed bottom-4 left-1/2 -translate-x-1/2 z-40 max-w-[94vw]">
        <div className="bg-[#0A0A0C] text-white px-3 sm:px-4 py-2 flex flex-wrap items-center justify-center gap-3 shadow-xl">
          <div className="flex items-center gap-2 text-xs text-white/75 px-1">
            <span
              className={`inline-block w-2 h-2 ${
                isScrolled ? 'bg-[#C61D14]' : 'bg-white/40'
              }`}
            />
            <span className="font-semibold tabular-nums">
              {isScrolled ? 'État snappé' : 'État ouvert'}
            </span>
          </div>

          <div
            role="tablist"
            aria-label="Variantes de header binaire"
            className="inline-flex items-center divide-x divide-white/20 border border-white/20"
          >
            {VARIANTS.map((v) => {
              const selected = variant === v.id;
              return (
                <button
                  key={v.id}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  onClick={() => setVariant(v.id)}
                  className={`px-2.5 sm:px-3 py-1.5 text-xs font-semibold transition-[background-color,color] duration-150 cursor-pointer whitespace-nowrap ${
                    selected
                      ? 'bg-white text-[#0A0A0C]'
                      : 'bg-transparent text-white/80 hover:text-white'
                  }`}
                >
                  {v.label}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      {/* MOBILE DRAWER */}
      <AnimatePresence>
        {mobileMenuOpen && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#FAF8F4] text-[#0A0A0C] p-6 flex flex-col justify-between"
          >
            <div className="space-y-8">
              <div className="flex items-center justify-between border-b border-[#0A0A0C]/15 pb-4">
                <LassezWordmark height={24} />
                <button
                  type="button"
                  onClick={() => setMobileMenuOpen(false)}
                  aria-label="Fermer le menu"
                  className="w-10 h-10 inline-flex items-center justify-center text-[#0A0A0C] cursor-pointer"
                >
                  <IconX size={22} />
                </button>
              </div>

              <nav className="flex flex-col divide-y divide-[#0A0A0C]/10">
                {RUBRICS.map((r) => (
                  <button
                    key={r}
                    type="button"
                    onClick={() => {
                      setActiveRubric(r);
                      setMobileMenuOpen(false);
                    }}
                    className={`py-4 text-left font-display font-black text-2xl tracking-[-0.02em] cursor-pointer ${
                      activeRubric === r ? 'text-[#C61D14]' : 'text-[#0A0A0C]'
                    }`}
                  >
                    {r}
                  </button>
                ))}
              </nav>
            </div>

            <Link
              href="/da-preview/sans-cadre"
              onClick={() => setMobileMenuOpen(false)}
              className="text-sm font-semibold text-[#C61D14]"
            >
              Retour sur Sans Cadre →
            </Link>
          </motion.div>
        )}
      </AnimatePresence>

      {/* FULLSCREEN SEARCH OVERLAY (Replaces cramped shrinking input) */}
      <AnimatePresence>
        {searchOpen && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            className="fixed inset-0 z-50 bg-[#FAF8F4] text-[#0A0A0C] px-5 sm:px-10 py-14 overflow-y-auto"
          >
            <div className="max-w-3xl mx-auto space-y-10">
              <div className="flex items-center justify-between">
                <span className="text-sm font-bold text-[#C61D14]">
                  Rechercher dans L’Assez
                </span>
                <button
                  type="button"
                  onClick={() => setSearchOpen(false)}
                  aria-label="Fermer la recherche"
                  className="inline-flex items-center gap-2 text-sm font-semibold text-[#4A4A52] hover:text-[#0A0A0C] cursor-pointer"
                >
                  <span>Fermer</span>
                  <IconX size={18} />
                </button>
              </div>

              <input
                type="text"
                autoFocus
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Saisir un sujet, une ville, un thème..."
                className="w-full bg-transparent border-b border-[#0A0A0C]/25 focus:border-[#C61D14] pb-4 font-display font-black text-3xl sm:text-5xl tracking-[-0.03em] focus:outline-none"
              />

              <div className="divide-y divide-[#0A0A0C]/10">
                {filteredSearch.map((item) => (
                  <Link
                    key={item.title}
                    href={item.href}
                    onClick={() => setSearchOpen(false)}
                    className="py-5 flex items-baseline justify-between gap-4 group"
                  >
                    <div className="space-y-1">
                      <div className="text-xs font-bold text-[#C61D14]">
                        {item.rubric}
                      </div>
                      <div className="font-display font-black text-xl sm:text-2xl group-hover:text-[#C61D14] transition-[color] duration-150">
                        {item.title}
                      </div>
                    </div>
                    <IconArrowRight size={18} className="text-[#4A4A52] shrink-0" />
                  </Link>
                ))}
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
