import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react';
import { CesureButton } from '@/components/lassez/FinalButtons';
import {
  HoverCoverProvider,
  useHoverCover,
} from '@/components/lassez/HoverCoverPreview';
import { LassezApostropheWalker } from '@/components/lassez/LassezSigneEnMarche';
import type { Post } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { formatRelativeFrenchTime, type LiveFeedItem } from '@/lib/liveFeedFormat';
import type { QoeNote } from '@/lib/parseQoeNotes';
import {
  DEFAULT_FALLBACK_IMAGE,
  formatFrenchDate,
  formatFrenchShortDate,
  getPostAuthorName,
  getPostImageUrl,
  getPrimaryCategory,
  stripHtml,
} from '@/lib/site-helpers';

function RelatedCoverLink({ post }: { post: Post }) {
  const { showCover, moveCover, hideCover } = useHoverCover();
  const href = getArticleUrl(post);
  const cat = getPrimaryCategory(post);
  const image = getPostImageUrl(post);

  return (
    <a
      href={href}
      onMouseEnter={(e) =>
        showCover(
          { image, category: cat ? cat.name : 'Article', title: post.title },
          e.clientX,
          e.clientY
        )
      }
      onMouseMove={(e) => moveCover(e.clientX, e.clientY)}
      onMouseLeave={hideCover}
      className="group block py-3.5 space-y-1 lassez-focus"
    >
      <div className="flex items-center justify-between text-xs font-semibold">
        <span className="text-[#C81700]">{cat ? cat.name : 'Enquête'}</span>
        <span className="text-[#45454B] tabular-nums">
          {formatFrenchShortDate(post.publishedAt || post.createdAt)}
        </span>
      </div>
      <p className="font-display font-bold text-base leading-snug text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
        {post.title}
      </p>
    </a>
  );
}

export function SiteArticleIsland({
  post,
  relatedPosts,
  recentLiveItems = [],
  sanitizedHtml = '',
  notes = [],
}: {
  post: Post;
  relatedPosts: Post[];
  recentLiveItems?: LiveFeedItem[];
  sanitizedHtml?: string;
  notes?: QoeNote[];
}) {
  const prefersReduced = useReducedMotion();
  const [activeNoteNum, setActiveNoteNum] = useState<number | null>(
    notes.length > 0 ? notes[0].num : null
  );
  const [noteDir, setNoteDir] = useState<1 | -1>(1);
  const [mobileNoteOpen, setMobileNoteOpen] = useState(false);
  const [showAllNotes, setShowAllNotes] = useState(false);
  const [copied, setCopied] = useState(false);
  const articleBodyRef = useRef<HTMLDivElement | null>(null);
  const manualLockUntilRef = useRef<number>(0);

  const selectNote = useCallback(
    (num: number, scrollToMark = false) => {
      manualLockUntilRef.current = Date.now() + 1200;
      setActiveNoteNum((prev) => {
        if (prev !== null && num !== prev) {
          setNoteDir(num > prev ? 1 : -1);
        }
        return num;
      });
      if (scrollToMark) {
        const target = articleBodyRef.current?.querySelector<HTMLElement>(
          `mark.lassez-qoe-mark[data-note-num="${num}"]`
        );
        if (target) {
          target.scrollIntoView({ behavior: 'smooth', block: 'center' });
          delete target.dataset.flash;
          void target.offsetWidth;
          target.dataset.flash = 'true';
          window.setTimeout(() => {
            if (target.dataset.flash === 'true') {
              delete target.dataset.flash;
            }
          }, 500);
        }
      }
    },
    []
  );

  const cat = getPrimaryCategory(post);
  const author = getPostAuthorName(post);
  const dateLabel = formatFrenchDate(post.publishedAt || post.createdAt);
  const excerpt = post.excerpt ? stripHtml(post.excerpt) : '';
  const hasImage = Boolean(post.featuredImage?.url);
  const imageUrl = getPostImageUrl(post);

  const proseHtml = sanitizedHtml;

  // Deduplicate chapeau when it is merely an auto-generated prefix of content_html
  const showHeaderExcerpt = useMemo(() => {
    if (!excerpt) return false;
    if (!proseHtml) return true;
    const normExcerpt = excerpt.replace(/[….\s]+$/g, '').replace(/\s+/g, ' ').trim().toLowerCase();
    const normBody = stripHtml(proseHtml).replace(/\s+/g, ' ').trim().toLowerCase();
    if (normExcerpt.length >= 40 && normBody.startsWith(normExcerpt)) {
      return false;
    }
    return true;
  }, [excerpt, proseHtml]);

  useEffect(() => {
    const container = articleBodyRef.current;
    if (!container) return;
    const imgs = container.querySelectorAll<HTMLImageElement>('img');
    const onImgError = (e: Event) => {
      const img = e.currentTarget as HTMLImageElement;
      if (!img.dataset.fb) {
        img.dataset.fb = '1';
        img.src = DEFAULT_FALLBACK_IMAGE;
      }
    };
    imgs.forEach((img) => img.addEventListener('error', onImgError));
    return () => {
      imgs.forEach((img) => img.removeEventListener('error', onImgError));
    };
  }, [proseHtml]);

  useEffect(() => {
    const container = articleBodyRef.current;
    if (!container) return;
    const marks = container.querySelectorAll<HTMLElement>('mark.lassez-qoe-mark');
    marks.forEach((mark) => {
      const n = Number(mark.dataset.noteNum || '0');
      mark.dataset.active = activeNoteNum === n ? 'true' : 'false';
    });
  }, [activeNoteNum, proseHtml]);

  useEffect(() => {
    const container = articleBodyRef.current;
    if (!container) return;

    const onClick = (e: MouseEvent) => {
      const target = (e.target as HTMLElement)?.closest<HTMLElement>(
        'mark.lassez-qoe-mark'
      );
      if (!target) return;
      const num = Number(target.dataset.noteNum || '0');
      if (!num) return;
      manualLockUntilRef.current = Date.now() + 1200;
      setActiveNoteNum(num);
      setMobileNoteOpen(true);
    };

    const onPointerOver = (e: PointerEvent) => {
      if (e.pointerType !== 'mouse') return;
      if (Date.now() < manualLockUntilRef.current) return;
      const target = (e.target as HTMLElement)?.closest<HTMLElement>(
        'mark.lassez-qoe-mark'
      );
      if (!target) return;
      const num = Number(target.dataset.noteNum || '0');
      if (num) setActiveNoteNum(num);
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Enter' && e.key !== ' ') return;
      const target = (e.target as HTMLElement)?.closest<HTMLElement>(
        'mark.lassez-qoe-mark'
      );
      if (!target) return;
      e.preventDefault();
      const num = Number(target.dataset.noteNum || '0');
      if (num) {
        manualLockUntilRef.current = Date.now() + 1200;
        setActiveNoteNum(num);
        setMobileNoteOpen(true);
      }
    };

    container.addEventListener('click', onClick);
    container.addEventListener('pointerover', onPointerOver);
    container.addEventListener('keydown', onKeyDown);

    // Synchronise la note affichée avec le passage visible pendant le scroll
    let observer: IntersectionObserver | null = null;
    if (typeof IntersectionObserver !== 'undefined') {
      const marks = Array.from(
        container.querySelectorAll<HTMLElement>('mark.lassez-qoe-mark')
      );
      if (marks.length > 0) {
        const visible = new Set<HTMLElement>();
        observer = new IntersectionObserver(
          (entries) => {
            for (const entry of entries) {
              const el = entry.target as HTMLElement;
              if (entry.isIntersecting) visible.add(el);
              else visible.delete(el);
            }
            if (Date.now() < manualLockUntilRef.current || visible.size === 0) {
              return;
            }
            const topMark = Array.from(visible).sort(
              (a, b) => a.getBoundingClientRect().top - b.getBoundingClientRect().top
            )[0];
            const num = Number(topMark?.dataset.noteNum || '0');
            if (num) setActiveNoteNum(num);
          },
          { rootMargin: '-18% 0px -55% 0px', threshold: 0.1 }
        );
        marks.forEach((m) => observer?.observe(m));
      }
    }

    return () => {
      container.removeEventListener('click', onClick);
      container.removeEventListener('pointerover', onPointerOver);
      container.removeEventListener('keydown', onKeyDown);
      observer?.disconnect();
    };
  }, [proseHtml]);

  const handleShare = async () => {
    try {
      const url = window.location.href;
      if (navigator.share) {
        await navigator.share({ title: post.title, url });
      } else {
        await navigator.clipboard.writeText(url);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1800);
      }
    } catch {
      // Partage annulé
    }
  };

  const activeNoteIdx = useMemo(() => {
    if (notes.length === 0) return -1;
    const idx = notes.findIndex((n) => n.num === activeNoteNum);
    return idx >= 0 ? idx : 0;
  }, [notes, activeNoteNum]);

  const displayedNote = activeNoteIdx >= 0 ? notes[activeNoteIdx] : null;
  const activeNote = notes.find((n) => n.num === activeNoteNum) ?? null;

  return (
    <HoverCoverProvider>
      <div className="max-w-[1180px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-12">
        <nav
          aria-label="Fil d'Ariane"
          className="flex flex-wrap items-center gap-1.5 text-xs font-semibold text-[#45454B]"
        >
          <a href="/" className="hover:text-[#C81700] lassez-focus">
            À la une
          </a>
          {cat && (
            <>
              <IconChevronRight size={13} aria-hidden="true" />
              <a
                href={`/${cat.slug}`}
                className="text-[#C81700] hover:underline underline-offset-4 lassez-focus"
              >
                {cat.name}
              </a>
            </>
          )}
        </nav>

        <header className="max-w-4xl space-y-5">
          {cat && (
            <p className="text-xs font-bold text-[#C81700]">
              {cat.name}
            </p>
          )}

          <h1 className="font-display font-black text-3xl sm:text-5xl lg:text-[3.4rem] leading-[1.03] tracking-[-0.035em] text-[#0B0B0D]">
            {post.title}
          </h1>

          {showHeaderExcerpt && (
            <p className="text-lg sm:text-xl leading-relaxed text-[#45454B]">
              {excerpt}
            </p>
          )}

          <div className="flex flex-wrap items-center justify-between gap-4 pt-4 border-t border-[#0B0B0D]/15">
            <p className="text-xs sm:text-sm font-semibold text-[#0B0B0D] tabular-nums">
              Par {author} · {dateLabel}
            </p>

            <CesureButton
              label={copied ? 'Lien copié' : 'Partager l’article'}
              activeLabel="Lien copié"
              variant="editorial"
              icon="share"
              compact
              onClick={handleShare}
            />
          </div>
        </header>

        {hasImage && (
          <figure className="space-y-2">
            <div className="relative w-full aspect-[16/9] max-h-[540px] overflow-hidden bg-[#0B0B0D]">
              <img
                src={imageUrl}
                alt={post.title}
                width={1400}
                height={788}
                fetchPriority="high"
                onError={(e) => {
                  const img = e.currentTarget;
                  if (!img.dataset.fb) {
                    img.dataset.fb = '1';
                    img.src = DEFAULT_FALLBACK_IMAGE;
                  }
                }}
                className="w-full h-full object-cover object-center lassez-photo-print"
              />
              <div
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 ring-1 ring-inset ring-[#0B0B0D]/12"
              />
            </div>
            {post.featuredImage?.caption && (
              <figcaption className="text-xs text-[#45454B]">
                {post.featuredImage.caption}
              </figcaption>
            )}
          </figure>
        )}

        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 xl:gap-12 items-start">
          <article className="lg:col-span-8 min-w-0 space-y-6">
            {mobileNoteOpen && activeNote && (
              <div
                role="status"
                aria-live="polite"
                className="lg:hidden bg-[#EDEBE4] border-l-4 border-[#FF1E00] p-4 space-y-1.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-bold text-[#C81700]">
                    Note [{activeNote.num}]
                  </span>
                  <button
                    type="button"
                    onClick={() => setMobileNoteOpen(false)}
                    className="lassez-btn lassez-btn-ghost lassez-btn-sm"
                  >
                    Fermer
                  </button>
                </div>
                <p className="text-sm leading-relaxed text-[#0B0B0D]">
                  {activeNote.note}
                </p>
              </div>
            )}

            {proseHtml ? (
              <div
                ref={articleBodyRef}
                className="lassez-prose"
                dangerouslySetInnerHTML={{ __html: proseHtml }}
              />
            ) : (
              !showHeaderExcerpt && excerpt ? (
                <div ref={articleBodyRef} className="lassez-prose">
                  <p>{excerpt}</p>
                </div>
              ) : null
            )}

            {notes.length > 0 && (
              <details className="lg:hidden bg-[#EDEBE4] border-t-2 border-[#0B0B0D] p-5 space-y-3">
                <summary className="cursor-pointer font-display font-black text-base tracking-[-0.02em] text-[#0B0B0D]">
                  Notes de la rédaction ({notes.length})
                </summary>
                <ol className="pt-3 space-y-3 divide-y divide-[#0B0B0D]/10">
                  {notes.map((n) => (
                    <li key={n.num} className="pt-3 first:pt-0 space-y-1">
                      <span className="inline-block px-1.5 py-0.5 text-xs font-bold bg-[#FAF9F6] text-[#0B0B0D] border border-[#0B0B0D]/15 tabular-nums">
                        [{n.num}]
                      </span>
                      <p className="text-sm leading-relaxed text-[#0B0B0D]">
                        {n.note}
                      </p>
                    </li>
                  ))}
                </ol>
              </details>
            )}

            <section className="mt-12 lassez-ink-surface text-[#FAF9F6] p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center justify-between gap-6 border-l-4 border-[#FF1E00]">
              <div className="flex items-center gap-4">
                <LassezApostropheWalker size={58} onDark mode="kick" interactive />
                <div className="space-y-1">
                  <p className="font-display font-black text-xl tracking-[-0.02em]">
                    Cet article vous a été utile{'\u00A0'}?
                  </p>
                  <p className="text-sm text-white/75">
                    Ce journal existe grâce à ses lecteurs.
                  </p>
                </div>
              </div>
              <CesureButton
                label="Soutenir"
                href="/soutenir"
                onDark
                icon="none"
                compact
                className="shrink-0"
              />
            </section>
          </article>

          <aside className="lg:col-span-4 lg:sticky lg:top-24 space-y-6">
            {notes.length > 0 && displayedNote && (
              <div className="hidden lg:block bg-[#EDEBE4] p-5 space-y-4 border-t-2 border-[#0B0B0D]">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="font-display font-black text-lg tracking-[-0.02em]">
                    Notes de la rédaction
                  </h2>
                  <div className="flex items-center gap-1 shrink-0">
                    <span className="text-xs font-bold text-[#C81700] tabular-nums mr-1">
                      {activeNoteIdx + 1} / {notes.length}
                    </span>
                    <button
                      type="button"
                      aria-label="Note précédente"
                      disabled={activeNoteIdx <= 0}
                      onClick={() => {
                        const prev = notes[activeNoteIdx - 1];
                        if (prev) selectNote(prev.num, true);
                      }}
                      className="inline-flex items-center justify-center w-7 h-7 bg-[#FAF9F6] border border-[#0B0B0D]/15 text-[#0B0B0D] hover:border-[#FF1E00] disabled:opacity-35 disabled:cursor-not-allowed cursor-pointer lassez-focus"
                    >
                      <IconChevronLeft size={14} aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      aria-label="Note suivante"
                      disabled={activeNoteIdx >= notes.length - 1}
                      onClick={() => {
                        const next = notes[activeNoteIdx + 1];
                        if (next) selectNote(next.num, true);
                      }}
                      className="inline-flex items-center justify-center w-7 h-7 bg-[#FAF9F6] border border-[#0B0B0D]/15 text-[#0B0B0D] hover:border-[#FF1E00] disabled:opacity-35 disabled:cursor-not-allowed cursor-pointer lassez-focus"
                    >
                      <IconChevronRight size={14} aria-hidden="true" />
                    </button>
                  </div>
                </div>

                <div className="bg-[#FAF9F6] p-3.5 border-l-2 border-[#FF1E00] overflow-hidden">
                  <AnimatePresence mode="wait" initial={false}>
                    <motion.div
                      key={displayedNote.num}
                      initial={
                        prefersReduced
                          ? { opacity: 1, y: 0 }
                          : { opacity: 0, y: noteDir * 6 }
                      }
                      animate={{ opacity: 1, y: 0 }}
                      exit={
                        prefersReduced
                          ? { opacity: 0, y: 0 }
                          : { opacity: 0, y: -noteDir * 6 }
                      }
                      transition={
                        prefersReduced
                          ? { duration: 0 }
                          : { duration: 0.15, ease: [0.22, 1, 0.36, 1] }
                      }
                      className="space-y-2.5"
                    >
                      <div className="flex items-center justify-between gap-2 text-xs font-bold">
                        <div className="flex items-center gap-2">
                          <span className="px-1.5 py-0.5 tabular-nums bg-[#FF1E00] text-[#FAF9F6]">
                            [{displayedNote.num}]
                          </span>
                          {displayedNote.isOfficial && (
                            <span className="text-[#45454B]">
                              Source / précision
                            </span>
                          )}
                        </div>
                        <button
                          type="button"
                          onClick={() => selectNote(displayedNote.num, true)}
                          className="text-[#C81700] hover:underline underline-offset-4 cursor-pointer lassez-focus"
                        >
                          Aller au passage
                        </button>
                      </div>
                      <p className="text-sm leading-relaxed text-[#0B0B0D]">
                        {displayedNote.note}
                      </p>
                    </motion.div>
                  </AnimatePresence>
                </div>

                {notes.length > 1 && (
                  <div className="flex flex-wrap gap-1.5 pt-2 border-t border-[#0B0B0D]/10">
                    {notes.map((n) => {
                      const isActive = n.num === displayedNote.num;
                      return (
                        <button
                          key={n.num}
                          type="button"
                          aria-pressed={isActive}
                          aria-label={`Afficher la note ${n.num}`}
                          onClick={() => selectNote(n.num, true)}
                          className={`min-w-[28px] h-7 px-1.5 border text-xs font-bold tabular-nums transition-[background-color,color,border-color] duration-150 cursor-pointer lassez-focus ${
                            isActive
                              ? 'bg-[#FF1E00] border-[#FF1E00] text-[#FAF9F6]'
                              : 'bg-[#FAF9F6] border-[#0B0B0D]/15 text-[#0B0B0D] hover:border-[#C81700] hover:text-[#C81700]'
                          }`}
                        >
                          {n.num}
                        </button>
                      );
                    })}
                  </div>
                )}

                {notes.length > 1 && (
                  <div className="space-y-3 pt-1">
                    <button
                      type="button"
                      aria-expanded={showAllNotes}
                      onClick={() => setShowAllNotes((v) => !v)}
                      className="text-xs font-bold text-[#0B0B0D] hover:text-[#C81700] underline underline-offset-4 cursor-pointer lassez-focus"
                    >
                      {showAllNotes
                        ? 'Masquer la liste des notes'
                        : `Afficher toutes les notes (${notes.length})`}
                    </button>

                    {showAllNotes && (
                      <div className="max-h-[38vh] overflow-y-auto pr-1 space-y-2.5 divide-y divide-[#0B0B0D]/10 border-t border-[#0B0B0D]/10 pt-2">
                        {notes.map((n) => {
                          const isActive = n.num === displayedNote.num;
                          return (
                            <button
                              key={n.num}
                              type="button"
                              onClick={() => selectNote(n.num, true)}
                              className={`w-full text-left pt-2.5 first:pt-0 space-y-1 cursor-pointer lassez-focus ${
                                isActive ? 'opacity-100' : 'opacity-80 hover:opacity-100'
                              }`}
                            >
                              <span
                                className={`inline-block px-1.5 py-0.5 border text-[11px] font-bold tabular-nums ${
                                  isActive
                                    ? 'bg-[#FF1E00] border-[#FF1E00] text-[#FAF9F6]'
                                    : 'bg-[#FAF9F6] border-[#0B0B0D]/15 text-[#0B0B0D]'
                                }`}
                              >
                                [{n.num}]
                              </span>
                              <p className="text-xs leading-relaxed text-[#0B0B0D]">
                                {n.note}
                              </p>
                            </button>
                          );
                        })}
                      </div>
                    )}
                  </div>
                )}
              </div>
            )}

            {relatedPosts.length > 0 ? (
              <div className="space-y-3 border-t border-[#0B0B0D]/15 pt-5">
                <h2 className="font-display text-sm font-bold text-[#C81700]">
                  À lire aussi
                </h2>
                <div className="divide-y divide-[#0B0B0D]/15">
                  {relatedPosts.map((rel) => (
                    <RelatedCoverLink key={rel.id} post={rel} />
                  ))}
                </div>
                <a
                  href={cat ? `/${cat.slug}` : '/enquetes'}
                  className="inline-block text-xs font-bold text-[#0B0B0D] hover:text-[#C81700] hover:underline underline-offset-4 pt-1 lassez-focus"
                >
                  Voir plus d’articles
                </a>
              </div>
            ) : recentLiveItems.length > 0 ? (
              <div className="space-y-3 border-t border-[#0B0B0D]/15 pt-5">
                <h2 className="font-display text-sm font-bold text-[#C81700]">
                  En continu
                </h2>
                <div className="divide-y divide-[#0B0B0D]/15">
                  {recentLiveItems.map((item) => (
                    <a
                      key={item.id}
                      href={`/en-continu#${item.id}`}
                      className="group block py-3 space-y-1 lassez-focus"
                    >
                      <div className="flex items-center justify-between gap-2 text-xs font-semibold">
                        <span className="text-[#C81700]">{item.category}</span>
                        <span className="text-[#45454B] tabular-nums">
                          {formatRelativeFrenchTime(item.publishedAt)}
                        </span>
                      </div>
                      <p className="font-display font-bold text-sm leading-snug text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150 line-clamp-2">
                        {item.title}
                      </p>
                    </a>
                  ))}
                </div>
                <a
                  href="/en-continu"
                  className="inline-block text-xs font-bold text-[#0B0B0D] hover:text-[#C81700] hover:underline underline-offset-4 pt-1 lassez-focus"
                >
                  Tout le fil en continu
                </a>
              </div>
            ) : null}
          </aside>
        </div>
      </div>
    </HoverCoverProvider>
  );
}
