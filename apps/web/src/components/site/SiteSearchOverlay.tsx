import React, { useEffect, useRef, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import {
  IconSearch,
  IconX,
} from '@tabler/icons-react';
import { LassezApostropheWalker } from '@/components/lassez/LassezSigneEnMarche';
import type { Category, Post } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
import {
  DEFAULT_FALLBACK_IMAGE,
  filterPublicCategories,
  formatCategoryLabel,
  formatFrenchShortDate,
  getPostImageUrl,
  getPrimaryCategory,
} from '@/lib/site-helpers';

const QUICK_SUGGESTIONS = [
  'université',
  'ministère',
  'enquête',
  'politique',
  'société',
];

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';

export function SiteSearchOverlay({
  open,
  onClose,
  categories,
}: {
  open: boolean;
  onClose: () => void;
  categories: Category[];
}) {
  const prefersReduced = useReducedMotion();
  const dialogRef = useRef<HTMLDivElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const prevFocusedRef = useRef<HTMLElement | null>(null);
  const [query, setQuery] = useState('');
  const [selectedSlug, setSelectedSlug] = useState<string>('all');
  const [activeIdx, setActiveIdx] = useState<number>(-1);
  const [results, setResults] = useState<Post[]>([]);
  const [loading, setLoading] = useState(false);

  const visibleCats = filterPublicCategories(categories).slice(0, 6);

  useEffect(() => {
    if (!open) return;
    prevFocusedRef.current = document.activeElement as HTMLElement | null;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    const focusTimer = window.setTimeout(() => {
      inputRef.current?.focus();
    }, 60);
    return () => {
      document.body.style.overflow = prevOverflow;
      window.clearTimeout(focusTimer);
      prevFocusedRef.current?.focus?.();
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const controller = new AbortController();
    const timer = window.setTimeout(async () => {
      setLoading(true);
      try {
        const params = new URLSearchParams({ limit: '100' });
        if (query.trim()) params.set('search', query.trim());
        if (selectedSlug !== 'all') params.set('categories', selectedSlug);

        const res = await fetch(`/api/posts?${params.toString()}`, {
          signal: controller.signal,
        });
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = await res.json();
        setResults(Array.isArray(data?.docs) ? data.docs : []);
        setActiveIdx(-1);
      } catch (err) {
        if ((err as Error)?.name !== 'AbortError') {
          setResults([]);
        }
      } finally {
        setLoading(false);
      }
    }, 180);

    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [open, query, selectedSlug]);

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
        return;
      }

      if (e.key === 'Tab') {
        const container = dialogRef.current;
        if (!container) return;
        const focusables = Array.from(
          container.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)
        ).filter((el) => el.offsetParent !== null);
        if (focusables.length === 0) return;
        const first = focusables[0];
        const last = focusables[focusables.length - 1];
        if (e.shiftKey) {
          if (document.activeElement === first || !container.contains(document.activeElement)) {
            e.preventDefault();
            last.focus();
          }
        } else {
          if (document.activeElement === last || !container.contains(document.activeElement)) {
            e.preventDefault();
            first.focus();
          }
        }
        return;
      }

      if (e.key === 'ArrowDown') {
        if (results.length === 0) return;
        e.preventDefault();
        setActiveIdx((i) => (i < 0 ? 0 : (i + 1) % results.length));
      } else if (e.key === 'ArrowUp') {
        if (results.length === 0) return;
        e.preventDefault();
        setActiveIdx((i) => (i <= 0 ? results.length - 1 : i - 1));
      } else if (
        e.key === 'Enter' &&
        activeIdx >= 0 &&
        results[activeIdx] &&
        document.activeElement === inputRef.current
      ) {
        // Only override Enter when the user explicitly selected a result with arrow keys.
        e.preventDefault();
        window.location.href = getArticleUrl(results[activeIdx]);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, results, activeIdx, onClose]);

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          role="dialog"
          aria-modal="true"
          aria-label="Rechercher dans L'Assez"
          initial={prefersReduced ? { opacity: 1 } : { opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.16 }}
          onClick={onClose}
          className="fixed inset-0 z-50 bg-[#0B0B0D]/60 flex items-start justify-center px-3 sm:px-6 pt-12 sm:pt-20 pb-8"
        >
          <motion.div
            ref={dialogRef}
            initial={
              prefersReduced ? { opacity: 1 } : { opacity: 0, y: -14, scale: 0.985 }
            }
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={prefersReduced ? { opacity: 0 } : { opacity: 0, y: -8, scale: 0.99 }}
            transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
            onClick={(e) => e.stopPropagation()}
            className="w-full max-w-[780px] max-h-[82vh] flex flex-col bg-[#FAF9F6] text-[#0B0B0D] overflow-hidden shadow-[0_24px_60px_rgba(11,11,13,0.35)]"
          >
            <div className="bg-[#0B0B0D] text-[#FAF9F6] px-5 sm:px-6 py-3 flex items-center justify-between gap-4">
              <div className="text-xs font-bold">
                Rechercher dans L’Assez
              </div>

              <button
                type="button"
                onClick={onClose}
                aria-label="Fermer la recherche"
                className="inline-flex items-center gap-1.5 text-xs font-semibold text-white/80 hover:text-[#FAF9F6] cursor-pointer focus-visible:outline-2 focus-visible:outline-white"
              >
                <span className="hidden sm:inline">Échap</span>
                <IconX size={18} />
              </button>
            </div>

            <div className="px-5 sm:px-6 pt-5 pb-4 border-b border-[#0B0B0D]/15 space-y-4">
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  if (query.trim()) {
                    window.location.href = `/search?q=${encodeURIComponent(
                      query.trim()
                    )}`;
                  }
                }}
                className="flex items-center gap-3 bg-[#EDEBE4] px-4 py-3 border-l-2 border-[#FF1E00]"
              >
                <IconSearch size={20} className="text-[#C81700] shrink-0" />
                <input
                  ref={inputRef}
                  type="text"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Un titre, un sujet, une enquête…"
                  aria-label="Rechercher un article"
                  className="flex-1 min-w-0 bg-transparent text-base sm:text-lg font-medium text-[#0B0B0D] placeholder:text-[#45454B]/70 focus:outline-none"
                />
                {query && (
                  <button
                    type="button"
                    onClick={() => {
                      setQuery('');
                      inputRef.current?.focus();
                    }}
                    aria-label="Effacer la recherche"
                    className="text-xs font-bold text-[#45454B] hover:text-[#C81700] cursor-pointer"
                  >
                    Effacer
                  </button>
                )}
              </form>

              <div role="group" aria-label="Filtrer par rubrique" className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  aria-pressed={selectedSlug === 'all'}
                  onClick={() => setSelectedSlug('all')}
                  className={`px-3 py-1 text-xs font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                    selectedSlug === 'all'
                      ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                      : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
                  }`}
                >
                  Tout
                </button>
                {visibleCats.map((cat) => (
                  <button
                    key={cat.slug}
                    type="button"
                    aria-pressed={selectedSlug === cat.slug}
                    onClick={() => setSelectedSlug(cat.slug)}
                    className={`px-3 py-1 text-xs font-bold transition-[background-color,color] duration-150 cursor-pointer ${
                      selectedSlug === cat.slug
                        ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                        : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
                    }`}
                  >
                    {formatCategoryLabel(cat.slug, cat.name)}
                  </button>
                ))}
              </div>
            </div>

            <div className="flex-1 overflow-y-auto px-5 sm:px-6 py-4">
              {!query.trim() && (
                <div className="mb-4 flex flex-wrap items-center gap-2 text-xs">
                  <span className="font-bold text-[#45454B]">Suggestions :</span>
                  {QUICK_SUGGESTIONS.map((s) => (
                    <button
                      key={s}
                      type="button"
                      onClick={() => setQuery(s)}
                      className="px-2.5 py-1 bg-[#EDEBE4] hover:bg-[#0B0B0D] hover:text-[#FAF9F6] font-semibold text-[#0B0B0D] transition-[background-color,color] duration-150 cursor-pointer"
                    >
                      {s}
                    </button>
                  ))}
                </div>
              )}

              <div className="flex items-center justify-between text-xs font-semibold text-[#45454B] pb-2 border-b border-[#0B0B0D]/10">
                <span role="status" aria-live="polite">
                  {loading
                    ? 'Recherche en cours…'
                    : query.trim()
                      ? `${results.length} résultat${results.length > 1 ? 's' : ''}`
                      : 'Publications récentes'}
                </span>
                {query.trim() && (
                  <a
                    href={`/search?q=${encodeURIComponent(query.trim())}`}
                    className="font-bold text-[#C81700] hover:underline underline-offset-4"
                  >
                    Voir la page recherche
                  </a>
                )}
              </div>

              {!loading && results.length === 0 ? (
                <div className="py-10 flex flex-col items-center text-center gap-4">
                  <LassezApostropheWalker size={72} mode="squint" />
                  <div className="space-y-1">
                    <p className="font-display font-bold text-xl text-[#0B0B0D]">
                      Aucun article trouvé
                    </p>
                    <p className="text-sm text-[#45454B]">
                      Essayez un autre mot-clé ou retirez le filtre de rubrique.
                    </p>
                  </div>
                </div>
              ) : (
                <ul className="divide-y divide-[#0B0B0D]/10">
                  {results.map((post, idx) => {
                    const cat = getPrimaryCategory(post);
                    const href = getArticleUrl(post);
                    const isActive = idx === activeIdx;
                    return (
                      <li key={post.id}>
                        <a
                          href={href}
                          onMouseEnter={() => setActiveIdx(idx)}
                          className={`group flex items-center gap-4 py-3.5 px-2 -mx-2 transition-[background-color] duration-150 ${
                            isActive ? 'bg-[#EDEBE4]' : 'hover:bg-[#EDEBE4]/70'
                          }`}
                        >
                          <div className="hidden sm:block w-20 h-14 bg-[#0B0B0D] shrink-0 overflow-hidden">
                            <img
                              src={getPostImageUrl(post)}
                              alt=""
                              width={160}
                              height={112}
                              loading="lazy"
                              onError={(e) => {
                                const img = e.currentTarget;
                                if (!img.dataset.fb) {
                                  img.dataset.fb = '1';
                                  img.src = DEFAULT_FALLBACK_IMAGE;
                                }
                              }}
                              className="w-full h-full object-cover"
                            />
                          </div>

                          <div className="flex-1 min-w-0 space-y-0.5">
                            <div className="flex items-center gap-2 text-xs font-semibold">
                              <span className="text-[#C81700]">
                                {cat ? cat.name : 'Article'}
                              </span>
                              <span className="text-[#45454B] tabular-nums">
                                {formatFrenchShortDate(
                                  post.publishedAt || post.createdAt
                                )}
                              </span>
                            </div>
                            <p className="font-display font-bold text-base sm:text-lg leading-snug text-[#0B0B0D] group-hover:text-[#C81700] line-clamp-2 transition-[color] duration-150">
                              {post.title}
                            </p>
                          </div>
                        </a>
                      </li>
                    );
                  })}
                </ul>
              )}
            </div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
