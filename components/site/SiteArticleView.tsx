'use client';

import React, { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { IconArrowRight, IconChevronRight } from '@tabler/icons-react';
import { CesureButton } from '@/components/lassez-final/FinalButtons';
import { useHoverCover } from '@/components/lassez-final/HoverCoverPreview';
import { LassezApostropheWalker } from '@/components/lassez-final/LassezSigneEnMarche';
import type { Post } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { parseQoeHtmlWithNotes } from '@/lib/parseQoeNotes';
import {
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
    <Link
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
      className="group block py-3.5 space-y-1"
    >
      <div className="flex items-center justify-between text-xs font-semibold">
        <span className="text-[#FF1E00]">{cat ? cat.name : 'Enquête'}</span>
        <span className="text-[#45454B] tabular-nums">
          {formatFrenchShortDate(post.publishedAt || post.createdAt)}
        </span>
      </div>
      <p className="font-display font-bold text-base leading-snug text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
        {post.title}
      </p>
    </Link>
  );
}

export function SiteArticleView({
  post: initialPost,
  relatedPosts,
  isPreview = false,
}: {
  post: Post;
  relatedPosts: Post[];
  isPreview?: boolean;
}) {
  const [post, setPost] = useState<Post>(initialPost);
  const [activeNoteNum, setActiveNoteNum] = useState<number | null>(null);
  const [copied, setCopied] = useState(false);
  const articleBodyRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    setPost(initialPost);
  }, [initialPost]);

  // Conserve le live preview postMessage du studio
  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (event.data && event.data.type === 'content-live-preview' && event.data.data) {
        setPost((prev) => ({ ...prev, ...event.data.data }));
      }
    };
    window.addEventListener('message', handleMessage);
    const parent = window.opener || window.parent;
    if (parent && parent !== window) {
      parent.postMessage({ type: 'content-live-preview', ready: true }, '*');
    }
    return () => window.removeEventListener('message', handleMessage);
  }, []);

  const cat = getPrimaryCategory(post);
  const author = getPostAuthorName(post);
  const dateLabel = formatFrenchDate(post.publishedAt || post.createdAt);
  const excerpt = post.excerpt ? stripHtml(post.excerpt) : '';
  const hasImage = Boolean(typeof post.featuredImage === 'object' && post.featuredImage?.url);
  const imageUrl = getPostImageUrl(post);

  const { html: proseHtml, notes } = useMemo(
    () => parseQoeHtmlWithNotes(post.content_html || ''),
    [post.content_html]
  );

  // Synchronise le surlignage actif dans le texte HTML qoe.fi
  useEffect(() => {
    const container = articleBodyRef.current;
    if (!container) return;

    const marks = container.querySelectorAll<HTMLElement>('mark.lassez-qoe-mark');
    marks.forEach((mark) => {
      const n = Number(mark.dataset.noteNum || '0');
      mark.dataset.active = activeNoteNum === n ? 'true' : 'false';
    });
  }, [activeNoteNum, proseHtml]);

  // Interaction clic / survol sur les annotations qoe.fi
  useEffect(() => {
    const container = articleBodyRef.current;
    if (!container) return;

    const onClick = (e: MouseEvent) => {
      const target = (e.target as HTMLElement)?.closest<HTMLElement>('mark.lassez-qoe-mark');
      if (!target) return;
      const num = Number(target.dataset.noteNum || '0');
      if (!num) return;
      setActiveNoteNum((prev) => (prev === num ? null : num));
    };

    const onPointerOver = (e: PointerEvent) => {
      if (e.pointerType !== 'mouse') return;
      const target = (e.target as HTMLElement)?.closest<HTMLElement>('mark.lassez-qoe-mark');
      if (!target) return;
      const num = Number(target.dataset.noteNum || '0');
      if (num) setActiveNoteNum(num);
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Enter' && e.key !== ' ') return;
      const target = (e.target as HTMLElement)?.closest<HTMLElement>('mark.lassez-qoe-mark');
      if (!target) return;
      e.preventDefault();
      const num = Number(target.dataset.noteNum || '0');
      if (num) setActiveNoteNum((prev) => (prev === num ? null : num));
    };

    container.addEventListener('click', onClick);
    container.addEventListener('pointerover', onPointerOver);
    container.addEventListener('keydown', onKeyDown);
    return () => {
      container.removeEventListener('click', onClick);
      container.removeEventListener('pointerover', onPointerOver);
      container.removeEventListener('keydown', onKeyDown);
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
      // Utilisateur a annulé le partage
    }
  };

  const activeNote = notes.find((n) => n.num === activeNoteNum) ?? null;

  return (
    <div className="max-w-[1180px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-12">
      {isPreview && (
        <div className="inline-flex items-center gap-2 bg-[#FDE047] text-[#0B0B0D] px-3 py-1 text-xs font-bold uppercase tracking-[0.06em]">
          <span>Prévisualisation brouillon</span>
        </div>
      )}

      {/* Fil d'Ariane */}
      <nav
        aria-label="Fil d'Ariane"
        className="flex flex-wrap items-center gap-1.5 text-xs font-semibold text-[#45454B]"
      >
        <Link href="/" className="hover:text-[#FF1E00]">
          À la une
        </Link>
        {cat && (
          <>
            <IconChevronRight size={13} />
            <Link href={`/${cat.slug}`} className="text-[#FF1E00] hover:underline underline-offset-4">
              {cat.name}
            </Link>
          </>
        )}
      </nav>

      {/* En-tête de l'article */}
      <header className="max-w-4xl space-y-5">
        {cat && (
          <p className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
            <span
              aria-hidden="true"
              className="inline-block w-1.5 h-3 bg-[#FF1E00] -skew-x-[18deg]"
            />
            <span>{cat.name}</span>
          </p>
        )}

        <h1 className="font-display font-black text-3xl sm:text-5xl lg:text-[3.4rem] leading-[1.03] tracking-[-0.035em] text-[#0B0B0D]">
          {post.title}
        </h1>

        {excerpt && (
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

      {/* Image à la une biseautée */}
      {hasImage && (
        <figure className="space-y-2">
          <div
            className="w-full aspect-[16/9] max-h-[540px] overflow-hidden bg-[#0B0B0D]"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 28px) 0, 100% 28px, 100% 100%, 0 100%)',
            }}
          >
            <img
              src={imageUrl}
              alt={post.title}
              width={1400}
              height={788}
              className="w-full h-full object-cover object-center"
            />
          </div>
          {typeof post.featuredImage === 'object' && post.featuredImage?.caption && (
            <figcaption className="text-xs text-[#45454B]">
              {post.featuredImage.caption}
            </figcaption>
          )}
        </figure>
      )}

      {/* Corps 8/4 centré */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 xl:gap-12 items-start">
        <article className="lg:col-span-8 min-w-0 space-y-6">
          {/* Tiroir mobile de la note active */}
          {activeNote && (
            <div className="lg:hidden bg-[#EDEBE4] border-l-4 border-[#FF1E00] p-4 space-y-1.5">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-bold uppercase tracking-[0.06em] text-[#FF1E00]">
                  Note [{activeNote.num}]
                </span>
                <button
                  type="button"
                  onClick={() => setActiveNoteNum(null)}
                  className="text-xs font-bold text-[#0B0B0D] cursor-pointer"
                >
                  Fermer
                </button>
              </div>
              <p className="text-sm leading-relaxed text-[#0B0B0D]">
                {activeNote.note}
              </p>
            </div>
          )}

          <div
            ref={articleBodyRef}
            className="lassez-prose"
            dangerouslySetInnerHTML={{
              __html: proseHtml || `<p>${excerpt}</p>`,
            }}
          />

          {/* Bloc Soutenir fin d'article */}
          <section
            className="mt-12 bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center justify-between gap-6 border-l-4 border-[#FF1E00]"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
            }}
          >
            <div className="flex items-center gap-4">
              <LassezApostropheWalker size={58} onDark mode="kick" />
              <div className="space-y-1">
                <p className="font-display font-black text-xl tracking-[-0.02em]">
                  Cet article vous a été utile ?
                </p>
                <p className="text-sm text-white/75">
                  L’Assez vit sans publicité ni actionnaire. Votre soutien permet de publier la suite.
                </p>
              </div>
            </div>
            <CesureButton
              label="Soutenir"
              href="/soutenir"
              onDark
              icon="arrow"
              compact
              className="shrink-0"
            />
          </section>
        </article>

        {/* Colonne droite sticky : Notes de la rédaction (qoe.fi) + À lire aussi */}
        <aside className="lg:col-span-4 lg:sticky lg:top-24 space-y-8">
          {notes.length > 0 && (
            <div className="bg-[#EDEBE4] p-5 space-y-4 border-t-2 border-[#0B0B0D]">
              <div className="flex items-center justify-between gap-2">
                <h2 className="font-display font-black text-lg tracking-[-0.02em]">
                  Notes de la rédaction
                </h2>
                <span className="text-xs font-bold text-[#FF1E00] tabular-nums">
                  {notes.length}
                </span>
              </div>

              <div className="space-y-3 divide-y divide-[#0B0B0D]/10">
                {notes.map((n) => {
                  const isActive = activeNoteNum === n.num;
                  return (
                    <button
                      key={n.num}
                      type="button"
                      onClick={() =>
                        setActiveNoteNum((prev) => (prev === n.num ? null : n.num))
                      }
                      className={`w-full text-left pt-3 first:pt-0 space-y-1 transition-[opacity] duration-150 cursor-pointer ${
                        isActive ? 'opacity-100' : 'opacity-85 hover:opacity-100'
                      }`}
                    >
                      <div className="flex items-center gap-2 text-xs font-bold">
                        <span
                          className={`px-1.5 py-0.5 tabular-nums ${
                            isActive
                              ? 'bg-[#FF1E00] text-[#FAF9F6]'
                              : 'bg-[#FDE047] text-[#0B0B0D]'
                          }`}
                        >
                          [{n.num}]
                        </span>
                        {n.isOfficial && (
                          <span className="text-[#45454B]">Source / précision</span>
                        )}
                      </div>
                      <p className="text-xs sm:text-sm leading-relaxed text-[#0B0B0D]">
                        {n.note}
                      </p>
                    </button>
                  );
                })}
              </div>
            </div>
          )}

          {relatedPosts.length > 0 && (
            <div className="space-y-3 border-t border-[#0B0B0D]/15 pt-5">
              <h2 className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                À lire aussi
              </h2>
              <div className="divide-y divide-[#0B0B0D]/15">
                {relatedPosts.map((rel) => (
                  <RelatedCoverLink key={rel.id} post={rel} />
                ))}
              </div>
              <Link
                href={cat ? `/${cat.slug}` : '/enquetes'}
                className="inline-flex items-center gap-1.5 text-xs font-bold text-[#0B0B0D] hover:text-[#FF1E00] pt-1"
              >
                <span>Voir plus d’articles</span>
                <IconArrowRight size={14} />
              </Link>
            </div>
          )}
        </aside>
      </div>
    </div>
  );
}
