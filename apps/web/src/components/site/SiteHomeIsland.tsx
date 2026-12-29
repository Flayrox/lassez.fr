import React, { useState } from 'react';
import {
  FinalHeroCarousel,
  type FinalHeroArticle,
} from '@/components/lassez/FinalHeroCarousel';
import {
  HoverCoverProvider,
  useHoverCover,
} from '@/components/lassez/HoverCoverPreview';
import type { Post, SupportConfig } from '@/lib/types';
import type { LiveFeedItem } from '@/lib/liveFeed';
import { getArticleUrl } from '@/lib/getArticleUrl';

function formatSignalTime(iso?: string | null): string {
  if (!iso) return 'À l’instant';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  const diffMin = Math.floor((Date.now() - date.getTime()) / 60_000);
  if (diffMin < 1) return 'À l’instant';
  if (diffMin < 60) return `Il y a ${diffMin} min`;
  const diffHours = Math.floor(diffMin / 60);
  if (diffHours < 24) return `Il y a ${diffHours} h`;
  try {
    return new Intl.DateTimeFormat('fr-FR', {
      day: 'numeric',
      month: 'short',
    }).format(date);
  } catch {
    return '';
  }
}
import {
  DEFAULT_FALLBACK_IMAGE,
  formatFrenchDate,
  formatFrenchShortDate,
  getPostAuthorName,
  getPostImageUrl,
  getPrimaryCategory,
  stripHtml,
} from '@/lib/site-helpers';

const FALLBACK_IMAGES = [
  '/img/hero-collage.webp',
  '/img/paris-defense.webp',
  '/img/ministry-duotone.webp',
];

function InvestigationCard({
  post,
  index,
  positionClass,
}: {
  post: Post;
  index: number;
  positionClass: string;
}) {
  const { showCover, moveCover, hideCover } = useHoverCover();
  const href = getArticleUrl(post);
  const cat = getPrimaryCategory(post);
  const image = getPostImageUrl(post, FALLBACK_IMAGES[index % FALLBACK_IMAGES.length]);
  const showImage = index === 0 && Boolean(post.featuredImage?.url);
  const dateLabel = formatFrenchShortDate(post.publishedAt || post.createdAt);
  const author = getPostAuthorName(post);
  const excerpt = post.excerpt ? stripHtml(post.excerpt) : '';

  if (showImage) {
    return (
      <a href={href} className={`group block space-y-3 lassez-focus ${positionClass}`}>
        <div className="relative aspect-[16/10] w-full overflow-hidden bg-[#0B0B0D]">
          <img
            src={image}
            alt={post.title}
            width={800}
            height={500}
            loading="lazy"
            onError={(e) => {
              const img = e.currentTarget;
              if (!img.dataset.fb) {
                img.dataset.fb = '1';
                img.src = DEFAULT_FALLBACK_IMAGE;
              }
            }}
            className="w-full h-full object-cover object-center transition-[transform] duration-500 ease-out group-hover:scale-[1.03]"
          />
        </div>
        <div className="space-y-1.5">
          <p className="text-xs font-bold text-[#C81700]">
            {cat ? cat.name : 'Enquête'}
          </p>
          <h3 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
            {post.title}
          </h3>
          {excerpt && (
            <p className="text-sm leading-relaxed text-[#45454B] line-clamp-3">
              {excerpt}
            </p>
          )}
          <p className="text-xs font-medium text-[#45454B] tabular-nums pt-1">
            {author} · {dateLabel}
          </p>
        </div>
      </a>
    );
  }

  return (
    <a
      href={href}
      onMouseEnter={(e) =>
        showCover(
          { image, category: cat ? cat.name : 'Enquête', title: post.title },
          e.clientX,
          e.clientY
        )
      }
      onMouseMove={(e) => moveCover(e.clientX, e.clientY)}
      onMouseLeave={hideCover}
      onFocus={(e) => {
        const rect = e.currentTarget.getBoundingClientRect();
        showCover(
          { image, category: cat ? cat.name : 'Enquête', title: post.title },
          rect.left + rect.width * 0.5,
          rect.top
        );
      }}
      onBlur={hideCover}
      className={`group block space-y-2 lassez-focus ${positionClass}`}
    >
      <p className="text-xs font-bold text-[#C81700]">
        {cat ? cat.name : 'Enquête'}
      </p>
      <h3 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
        {post.title}
      </h3>
      {excerpt && (
        <p className="text-sm leading-relaxed text-[#45454B] line-clamp-4">
          {excerpt}
        </p>
      )}
      <p className="text-xs font-medium text-[#45454B] tabular-nums pt-1">
        {author} · {dateLabel}
      </p>
    </a>
  );
}

function MoreArticleRow({ post, index }: { post: Post; index: number }) {
  const { showCover, moveCover, hideCover } = useHoverCover();
  const href = getArticleUrl(post);
  const cat = getPrimaryCategory(post);
  const image = getPostImageUrl(post, FALLBACK_IMAGES[index % FALLBACK_IMAGES.length]);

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
      className="group grid grid-cols-1 md:grid-cols-12 gap-2 md:gap-6 py-5 items-center hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2 lassez-focus"
    >
      <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-2 md:gap-0.5 text-xs">
        <span className="font-bold text-[#C81700]">
          {cat ? cat.name : 'Dossier'}
        </span>
        <span className="text-[#45454B] tabular-nums">
          {formatFrenchShortDate(post.publishedAt || post.createdAt)}
        </span>
      </div>
      <div className="md:col-span-10">
        <h3 className="font-display font-bold text-lg sm:text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
          {post.title}
        </h3>
      </div>
    </a>
  );
}

export function SiteHomeIsland({
  posts,
  liveItems = [],
  featuredCategory = null,
  support = null,
}: {
  posts: Post[];
  liveItems?: LiveFeedItem[];
  featuredCategory?: { name: string; slug: string } | null;
  support?: SupportConfig | null;
}) {
  const [toastMsg, setToastMsg] = useState<string | null>(null);

  const notify = (msg: string) => {
    setToastMsg(msg);
    window.setTimeout(() => {
      setToastMsg((curr) => (curr === msg ? null : curr));
    }, 2400);
  };

  const heroSource = posts.slice(0, 3);
  const heroArticles: FinalHeroArticle[] = heroSource.map((post, i) => {
    const cat = getPrimaryCategory(post);
    const href = getArticleUrl(post);
    const related = posts
      .filter((p) => p.id !== post.id)
      .slice(0, 2)
      .map((p) => ({ label: p.title, href: getArticleUrl(p) }));
    return {
      id: String(post.id),
      category: cat ? cat.name : 'Enquête',
      date: formatFrenchDate(post.publishedAt || post.createdAt),
      author: getPostAuthorName(post),
      title: post.title,
      excerpt: post.excerpt ? stripHtml(post.excerpt) : '',
      image: getPostImageUrl(post, FALLBACK_IMAGES[i % FALLBACK_IMAGES.length]),
      href,
      related,
    };
  });

  const hasLiveSignals = liveItems.length > 0;
  const continuousItems = hasLiveSignals
    ? liveItems.map((item) => ({
        key: item.id,
        category: item.category || 'En continu',
        meta: formatSignalTime(item.publishedAt),
        title: item.title,
        summary: item.summary ? item.summary.slice(0, 120) : '',
        sourceCount: item.sourceCount > 1 ? item.sourceCount : 0,
        href: `/en-continu#${encodeURIComponent(item.id)}`,
      }))
    : posts.slice(3, 8).map((p) => {
        const cat = getPrimaryCategory(p);
        return {
          key: String(p.id),
          category: cat ? cat.name : 'En continu',
          meta: formatFrenchShortDate(p.publishedAt || p.createdAt),
          title: p.title,
          summary: p.excerpt ? stripHtml(p.excerpt).slice(0, 120) : '',
          sourceCount: 0,
          href: getArticleUrl(p),
        };
      });

  const lowerInvestigations = posts.length > 8 ? posts.slice(8, 11) : [];
  const archiveRows = posts.length > 11 ? posts.slice(11, 19) : [];

  return (
    <HoverCoverProvider>
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-6 pb-20 space-y-14">
        {featuredCategory && (
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#0B0B0D]/15 pb-3">
            <span className="text-xs font-bold text-[#0B0B0D]">
              À la une : {featuredCategory.name}
            </span>
            <a
              href={`/${featuredCategory.slug}`}
              className="text-xs font-bold text-[#C81700] hover:underline underline-offset-4 lassez-focus"
            >
              Voir toute la rubrique
            </a>
          </div>
        )}
        <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-start">
          <div className="order-2 lg:order-1 lg:col-span-3 bg-[#F3F1EA]/75 px-4 py-4 border-t-2 border-[#0B0B0D] space-y-4">
            <div className="pb-2.5 border-b border-[#0B0B0D]/15 flex items-baseline justify-between gap-2">
              <h2 className="font-display font-black text-lg tracking-[-0.02em]">
                En continu
              </h2>
              <a
                href="/en-continu"
                className="text-xs font-bold text-[#C81700] hover:underline underline-offset-4 lassez-focus"
              >
                Tout voir
              </a>
            </div>

            <div className="divide-y divide-[#0B0B0D]/15">
              {continuousItems.length > 0 ? (
                continuousItems.map((item) => (
                  <a
                    key={item.key}
                    href={item.href}
                    className="block py-3.5 group space-y-1 lassez-focus"
                  >
                    <div className="flex items-center justify-between gap-2 text-xs">
                      <span className="font-bold text-[#C81700]">
                        {item.category}
                      </span>
                      <span className="text-[#45454B] font-medium tabular-nums shrink-0">
                        {item.meta}
                      </span>
                    </div>
                    <h3 className="font-display font-bold text-base leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
                      {item.title}
                    </h3>
                    {item.summary && (
                      <p className="text-sm leading-relaxed text-[#45454B] line-clamp-2">
                        {item.summary}
                      </p>
                    )}
                    {item.sourceCount > 1 && (
                      <p className="text-xs font-medium text-[#45454B] tabular-nums pt-0.5">
                        {item.sourceCount} sources
                      </p>
                    )}
                  </a>
                ))
              ) : (
                <p className="py-4 text-sm text-[#45454B]">
                  Les prochains sujets apparaîtront ici dès leur publication.
                </p>
              )}
            </div>
          </div>

          <div className="order-1 lg:order-2 lg:col-span-9">
            {heroArticles.length > 0 ? (
              <FinalHeroCarousel
                articles={heroArticles}
                onSupportSelect={notify}
                soutenirHref="/soutenir"
                support={support}
              />
            ) : (
              <div className="bg-[#EDEBE4] p-10 space-y-3 border-l-4 border-[#FF1E00]">
                <h1 className="font-display font-black text-3xl tracking-[-0.03em]">
                  Aucun article disponible pour le moment
                </h1>
                <p className="text-sm text-[#45454B]">
                  La connexion éditoriale est temporairement vide. Réessayez dans quelques instants.
                </p>
              </div>
            )}
          </div>
        </section>

        {lowerInvestigations.length > 0 && (
          <section className="border-t border-[#0B0B0D]/15 pt-10 space-y-6">
            <div className="flex items-baseline justify-between gap-4">
              <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                Enquêtes et dossiers récents
              </h2>
              <a
                href="/enquetes"
                className="text-xs font-semibold text-[#C81700] hover:underline underline-offset-4 lassez-focus"
              >
                Tout voir
              </a>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-0 md:divide-x md:divide-[#0B0B0D]/15">
              {lowerInvestigations.map((post, i) => (
                <InvestigationCard
                  key={post.id}
                  post={post}
                  index={i}
                  positionClass={
                    i === 0 ? 'md:pr-6' : i === 2 ? 'md:pl-6' : 'md:px-6'
                  }
                />
              ))}
            </div>
          </section>
        )}

        {archiveRows.length > 0 && (
          <section className="space-y-4">
            <div className="flex items-baseline justify-between gap-4">
              <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                Dernières publications
              </h2>
              <a
                href="/enquetes"
                className="text-xs font-semibold text-[#0B0B0D] hover:text-[#C81700] underline underline-offset-4 lassez-focus"
              >
                Parcourir les archives
              </a>
            </div>
            <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
              {archiveRows.map((post, i) => (
                <MoreArticleRow key={post.id} post={post} index={i} />
              ))}
            </div>
          </section>
        )}

        {toastMsg && (
          <div role="status" className="fixed bottom-5 right-5 z-50 bg-[#0B0B0D] text-white px-4 py-2 text-xs font-semibold">
            {toastMsg}
          </div>
        )}
      </div>
    </HoverCoverProvider>
  );
}
