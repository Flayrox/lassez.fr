import React, { useState } from 'react';
import { IconArrowRight, IconArrowUpRight } from '@tabler/icons-react';
import {
  FinalHeroCarousel,
  type FinalHeroArticle,
} from '@/components/lassez/FinalHeroCarousel';
import {
  HoverCoverProvider,
  useHoverCover,
} from '@/components/lassez/HoverCoverPreview';
import {
  AcousticNeedleRibbon,
  EditorialBevelDivider,
} from '@/components/lassez/LassezEditorialAssets';
import { LassezMicCartouche } from '@/components/lassez/LassezSigneEnMarche';
import type { Post, SupportConfig } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
import {
  formatFrenchDate,
  formatFrenchShortDate,
  getPostAuthorName,
  getPostImageUrl,
  getPrimaryCategory,
  stripHtml,
} from '@/lib/site-helpers';

const FALLBACK_IMAGES = [
  '/img/hero-collage.jpg',
  '/img/paris-defense.jpg',
  '/img/ministry-duotone.jpg',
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
      <a href={href} className={`group block space-y-3 ${positionClass}`}>
        <div
          className="relative aspect-[16/10] w-full overflow-hidden bg-[#0B0B0D]"
          style={{
            clipPath:
              'polygon(0 0, calc(100% - 16px) 0, 100% 16px, 100% 100%, 0 100%)',
          }}
        >
          <img
            src={image}
            alt={post.title}
            width={800}
            height={500}
            className="w-full h-full object-cover object-center transition-[transform] duration-500 ease-out group-hover:scale-[1.03]"
          />
        </div>
        <div className="space-y-1.5">
          <p className="text-xs font-bold text-[#FF1E00]">
            {cat ? cat.name : 'Enquête'}
          </p>
          <h3 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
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
      className={`group block space-y-2 ${positionClass}`}
    >
      <p className="text-xs font-bold text-[#FF1E00]">
        {cat ? cat.name : 'Enquête'}
      </p>
      <h3 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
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
      className="group grid grid-cols-1 md:grid-cols-12 gap-2 md:gap-6 py-5 items-center hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2"
    >
      <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-2 md:gap-0.5 text-xs">
        <span className="font-bold text-[#FF1E00]">
          {cat ? cat.name : 'Dossier'}
        </span>
        <span className="text-[#45454B] tabular-nums">
          {formatFrenchShortDate(post.publishedAt || post.createdAt)}
        </span>
      </div>
      <div className="md:col-span-8">
        <h3 className="font-display font-bold text-lg sm:text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
          {post.title}
        </h3>
      </div>
      <div className="md:col-span-2 flex md:justify-end">
        <IconArrowUpRight
          size={17}
          className="text-[#FF1E00] transition-[transform] duration-150 group-hover:translate-x-0.5 group-hover:-translate-y-0.5"
        />
      </div>
    </a>
  );
}

export function SiteHomeIsland({
  posts,
  featuredCategory = null,
  support = null,
}: {
  posts: Post[];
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

  const continuousItems = (
    posts.length > 3 ? posts.slice(3, 8) : posts.slice(1, 5)
  ).map((p) => {
    const cat = getPrimaryCategory(p);
    return {
      key: String(p.id),
      category: cat ? cat.name : 'En continu',
      meta: formatFrenchShortDate(p.publishedAt || p.createdAt),
      title: p.title,
      summary: p.excerpt ? stripHtml(p.excerpt).slice(0, 120) : '',
      href: getArticleUrl(p),
    };
  });

  const lowerInvestigations = posts.length >= 4 ? posts.slice(3, 6) : [];
  const archiveRows = posts.length > 6 ? posts.slice(6, 14) : [];

  return (
    <HoverCoverProvider>
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-6 pb-20 space-y-14">
        {featuredCategory && (
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#0B0B0D]/15 pb-3">
            <span className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.08em] text-[#0B0B0D]">
              <span
                aria-hidden="true"
                className="inline-block w-2 h-2 bg-[#FF1E00]"
              />
              <span>Dossier à la une : {featuredCategory.name}</span>
            </span>
            <a
              href={`/${featuredCategory.slug}`}
              className="inline-flex items-center gap-1 text-xs font-bold text-[#FF1E00] hover:underline underline-offset-4"
            >
              <span>Voir toute la rubrique</span>
              <IconArrowRight size={13} />
            </a>
          </div>
        )}
        <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-start">
          <div className="order-2 lg:order-1 lg:col-span-3 space-y-4">
            <div className="flex items-center justify-between pb-2.5 border-b-2 border-[#0B0B0D]">
              <h2 className="inline-flex items-center gap-2 font-display font-black text-lg tracking-[-0.02em]">
                <span
                  aria-hidden="true"
                  className="inline-block w-2 h-2 bg-[#FF1E00]"
                />
                <span>En continu</span>
              </h2>
              <span className="text-xs font-semibold text-[#45454B]">
                Derniers sujets
              </span>
            </div>

            <div className="divide-y divide-[#0B0B0D]/15">
              {continuousItems.length > 0 ? (
                continuousItems.map((item) => (
                  <a
                    key={item.key}
                    href={item.href}
                    className="block py-3.5 group space-y-1"
                  >
                    <div className="flex items-center justify-between text-xs font-semibold">
                      <span className="text-[#FF1E00]">{item.category}</span>
                      <span className="text-[#45454B] tabular-nums">
                        {item.meta}
                      </span>
                    </div>
                    <h3 className="font-display font-bold text-base leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                      {item.title}
                    </h3>
                    {item.summary && (
                      <p className="text-sm leading-relaxed text-[#45454B] line-clamp-2">
                        {item.summary}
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
                buttonFamily="cesure"
                onSupportSelect={notify}
                comprendreHref="/comprendre"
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

        <EditorialBevelDivider />

        {lowerInvestigations.length > 0 ? (
          <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
            <div className="lg:col-span-3">
              <a
                href="/podcasts"
                className="group block bg-[#E9E9E5] p-5 space-y-4 border-l-2 border-[#FF1E00]"
                style={{
                  clipPath:
                    'polygon(0 0, 100% 0, 100% calc(100% - 16px), calc(100% - 16px) 100%, 0 100%)',
                }}
              >
                <div className="flex items-center justify-between gap-2">
                  <LassezMicCartouche logoHeight={16} />
                  <span className="inline-flex items-center gap-1.5 text-xs font-bold text-[#FF1E00]">
                    <span>Audio</span>
                    <IconArrowRight size={14} />
                  </span>
                </div>
                <AcousticNeedleRibbon />
                <h2 className="font-display font-black text-xl leading-tight tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                  Podcasts et entretiens sonores de la rédaction
                </h2>
                <p className="text-xs font-medium text-[#45454B]">
                  Retrouver tous les épisodes et le flux RSS
                </p>
              </a>
            </div>

            <div className="lg:col-span-9 space-y-6">
              <div className="flex items-baseline justify-between gap-4">
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                  Enquêtes et dossiers récents
                </h2>
                <a
                  href="/enquetes"
                  className="text-xs font-semibold text-[#FF1E00] hover:underline underline-offset-4"
                >
                  Tout voir →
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
            </div>
          </section>
        ) : (
          <section className="grid grid-cols-1 md:grid-cols-12 gap-6 items-stretch">
            <a
              href="/podcasts"
              className="md:col-span-7 group bg-[#E9E9E5] p-6 sm:p-8 flex flex-col justify-between gap-5 border-l-2 border-[#FF1E00]"
              style={{
                clipPath:
                  'polygon(0 0, calc(100% - 18px) 0, 100% 18px, 100% 100%, 0 100%)',
              }}
            >
              <div className="flex items-center justify-between gap-3">
                <LassezMicCartouche logoHeight={18} />
                <span className="inline-flex items-center gap-1.5 text-xs font-bold text-[#FF1E00]">
                  <span>Audio</span>
                  <IconArrowRight size={14} />
                </span>
              </div>
              <AcousticNeedleRibbon />
              <div className="space-y-1.5">
                <h2 className="font-display font-black text-2xl sm:text-3xl leading-tight tracking-[-0.025em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
                  Podcasts et entretiens sonores
                </h2>
                <p className="text-sm text-[#45454B]">
                  Écouter nos formats longs, reportages audio et retrouver le flux RSS.
                </p>
              </div>
            </a>

            <a
              href="/comprendre"
              className="md:col-span-5 group bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-8 flex flex-col justify-between gap-5"
              style={{
                clipPath:
                  'polygon(0 0, 100% 0, 100% calc(100% - 18px), calc(100% - 18px) 100%, 0 100%)',
              }}
            >
              <span className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF7B6B]">
                Dossiers pédagogiques
              </span>
              <div className="space-y-2">
                <h2 className="font-display font-black text-2xl leading-tight tracking-[-0.025em]">
                  Comprendre les mécanismes derrière l’actu
                </h2>
                <p className="text-sm text-white/75">
                  Fiches claires, sources publiques et repères pour suivre les grands dossiers.
                </p>
              </div>
              <span className="inline-flex items-center gap-1.5 text-xs font-bold text-[#FF7B6B] group-hover:translate-x-1 transition-[transform] duration-150">
                <span>Explorer Comprendre</span>
                <IconArrowRight size={14} />
              </span>
            </a>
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
                className="text-xs font-semibold text-[#0B0B0D] hover:text-[#FF1E00] underline underline-offset-4"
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
          <div className="fixed bottom-5 right-5 z-50 bg-[#0B0B0D] text-white px-4 py-2 text-xs font-semibold">
            {toastMsg}
          </div>
        )}
      </div>
    </HoverCoverProvider>
  );
}
