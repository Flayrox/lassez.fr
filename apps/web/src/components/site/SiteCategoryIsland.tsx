import React, { useState } from 'react';
import { CesureButton } from '@/components/lassez/FinalButtons';
import {
  HoverCoverProvider,
  useHoverCover,
} from '@/components/lassez/HoverCoverPreview';
import { EditorialBevelDivider } from '@/components/lassez/LassezEditorialAssets';
import type { Category, Post } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
import {
  DEFAULT_FALLBACK_IMAGE,
  filterPublicCategories,
  formatCategoryLabel,
  formatFrenchDate,
  getPostAuthorName,
  getPostImageUrl,
  getPrimaryCategory,
  stripHtml,
} from '@/lib/site-helpers';

function CategoryIndexRow({ post }: { post: Post }) {
  const { showCover, moveCover, hideCover } = useHoverCover();
  const href = getArticleUrl(post);
  const cat = getPrimaryCategory(post);
  const image = getPostImageUrl(post);
  const excerpt = post.excerpt ? stripHtml(post.excerpt) : '';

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
      className="group grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-6 py-6 items-start hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2"
    >
      <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-3 md:gap-1">
        <span className="text-xs font-bold text-[#C81700]">
          {cat ? cat.name : 'Article'}
        </span>
        <span className="text-xs font-medium text-[#45454B] tabular-nums">
          {formatFrenchDate(post.publishedAt || post.createdAt)}
        </span>
      </div>

      <div className="md:col-span-7 space-y-1.5">
        <h3 className="font-display font-bold text-xl sm:text-2xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
          {post.title}
        </h3>
        {excerpt && (
          <p className="text-sm sm:text-base leading-relaxed text-[#45454B] line-clamp-2">
            {excerpt}
          </p>
        )}
      </div>

      <div className="md:col-span-3 flex items-center md:justify-end gap-2 text-xs font-semibold text-[#0B0B0D]">
        <span className="text-[#45454B]">Par {getPostAuthorName(post)}</span>
      </div>
    </a>
  );
}

export function SiteCategoryIsland({
  activeSlug,
  title,
  description,
  categories,
  initialPosts,
  totalDocs,
  categoryFilterSlug,
}: {
  activeSlug: string;
  title: string;
  description: string;
  categories: Category[];
  initialPosts: Post[];
  totalDocs: number;
  categoryFilterSlug?: string | null;
}) {
  const [posts, setPosts] = useState<Post[]>(initialPosts);
  const [page, setPage] = useState(1);
  const [loadingMore, setLoadingMore] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);

  const visibleCats = filterPublicCategories(categories);
  const lead = posts[0] ?? null;
  const rest = posts.slice(1);
  const hasMore = posts.length < totalDocs;

  const handleLoadMore = async () => {
    if (loadingMore) return;
    setLoadingMore(true);
    setLoadError(null);
    try {
      const nextPage = page + 1;
      const params = new URLSearchParams({
        page: String(nextPage),
        limit: '12',
      });
      if (categoryFilterSlug) params.set('categories', categoryFilterSlug);
      const res = await fetch(`/api/posts?${params.toString()}`);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = await res.json();
      const more = Array.isArray(data?.docs) ? (data.docs as Post[]) : [];
      if (more.length > 0) {
        setPosts((prev) => {
          const seen = new Set(prev.map((p) => String(p.id)));
          return [...prev, ...more.filter((p) => !seen.has(String(p.id)))];
        });
        setPage(nextPage);
      }
    } catch {
      setLoadError('Impossible de charger plus d’articles pour le moment. Réessayez.');
    } finally {
      setLoadingMore(false);
    }
  };

  return (
    <HoverCoverProvider>
      <div className="max-w-[1400px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-12">
        <header className="space-y-6 border-b border-[#0B0B0D]/15 pb-8">
          <div className="flex flex-wrap items-center gap-2">
            <a
              href="/enquetes"
              aria-current={activeSlug === 'enquetes' ? 'page' : undefined}
              className={`px-4 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 ${
                activeSlug === 'enquetes'
                  ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                  : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
              }`}
            >
              Toutes les enquêtes
            </a>
            {visibleCats
              .filter((c) => c.slug !== 'enquetes')
              .map((cat) => {
                const isActive = cat.slug === activeSlug;
                return (
                  <a
                    key={cat.slug}
                    href={`/${cat.slug}`}
                    aria-current={isActive ? 'page' : undefined}
                    className={`px-4 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 ${
                      isActive
                        ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                        : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
                    }`}
                  >
                    {formatCategoryLabel(cat.slug, cat.name)}
                  </a>
                );
              })}
          </div>

          <div className="flex flex-col md:flex-row md:items-end justify-between gap-4">
            <div className="space-y-2 max-w-2xl">
              <p className="text-xs font-bold text-[#C81700]">
                Rubrique
              </p>
              <h1 className="font-display font-black text-4xl sm:text-6xl leading-[0.96] tracking-[-0.035em] text-[#0B0B0D]">
                {title}
              </h1>
              <p className="text-base sm:text-lg leading-relaxed text-[#45454B]">
                {description}
              </p>
            </div>
            <span className="text-xs font-semibold text-[#45454B] tabular-nums shrink-0">
              {totalDocs} article{totalDocs > 1 ? 's' : ''} publié
              {totalDocs > 1 ? 's' : ''}
            </span>
          </div>
        </header>

        {lead ? (
          <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
            <div className="lg:col-span-7">
              <a href={getArticleUrl(lead)} className="block group">
                <div className="relative aspect-[16/10] w-full overflow-hidden bg-[#0B0B0D]">
                  <img
                    src={getPostImageUrl(lead)}
                    alt={lead.title}
                    width={1200}
                    height={750}
                    fetchPriority="high"
                    onError={(e) => {
                      const img = e.currentTarget;
                      if (!img.dataset.fb) {
                        img.dataset.fb = '1';
                        img.src = DEFAULT_FALLBACK_IMAGE;
                      }
                    }}
                    className="w-full h-full object-cover object-center transition-[transform] duration-500 ease-out group-hover:scale-[1.03]"
                  />
                  <span className="absolute top-3.5 left-3.5 bg-[#0B0B0D]/90 text-[#FAF9F6] px-2.5 py-1 text-xs font-semibold">
                    {getPrimaryCategory(lead)?.name || title}
                  </span>
                </div>
              </a>
            </div>

            <div className="lg:col-span-5 space-y-5">
              <p className="text-xs font-semibold text-[#45454B] tabular-nums">
                {formatFrenchDate(lead.publishedAt || lead.createdAt)} · Par{' '}
                {getPostAuthorName(lead)}
              </p>
              <h2 className="font-display font-black text-3xl sm:text-4xl leading-[1.05] tracking-[-0.03em] text-[#0B0B0D]">
                <a
                  href={getArticleUrl(lead)}
                  className="hover:text-[#C81700] transition-[color] duration-150"
                >
                  {lead.title}
                </a>
              </h2>
              {lead.excerpt && (
                <p className="text-base leading-relaxed text-[#45454B]">
                  {stripHtml(lead.excerpt)}
                </p>
              )}
              <div className="pt-1">
                <CesureButton
                  label="Lire l’article"
                  href={getArticleUrl(lead)}
                  variant="primary"
                  icon="arrow"
                />
              </div>
            </div>
          </section>
        ) : (
          <div className="bg-[#EDEBE4] p-8 space-y-2 border-l-4 border-[#FF1E00]">
            <p className="font-display font-bold text-xl">
              Aucun article publié dans cette rubrique pour le moment.
            </p>
            <p className="text-sm text-[#45454B]">
              Vous pouvez parcourir les autres rubriques ou revenir à la Une.
            </p>
          </div>
        )}

        {rest.length > 0 && (
          <>
            <EditorialBevelDivider />

            <section className="space-y-4">
              <div className="flex items-baseline justify-between gap-4">
                <h2 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.03em]">
                  Autres articles
                </h2>
                <span className="hidden sm:inline text-xs font-medium text-[#45454B]">
                  Survolez un titre pour voir l’image
                </span>
              </div>

              <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
                {rest.map((post) => (
                  <CategoryIndexRow key={post.id} post={post} />
                ))}
              </div>

              {hasMore && (
                <div className="pt-4 space-y-2">
                  <CesureButton
                    label={
                      loadingMore ? 'Chargement…' : 'Charger plus d’articles'
                    }
                    variant="editorial"
                    icon="arrow"
                    onClick={handleLoadMore}
                  />
                  {loadError && (
                    <p role="alert" className="text-xs font-semibold text-[#C81700]">
                      {loadError}
                    </p>
                  )}
                </div>
              )}
            </section>
          </>
        )}

        <section className="bg-[#EDEBE4] px-6 sm:px-8 py-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-l-2 border-[#FF1E00]">
          <div className="space-y-1">
            <p className="font-display font-bold text-lg text-[#0B0B0D]">
              Un média indépendant financé uniquement par ses lecteurs
            </p>
            <p className="text-sm text-[#45454B]">
              Un journal financé uniquement par ses lecteurs, sans publicité.
            </p>
          </div>
          <CesureButton
            label="Soutenir L’Assez"
            href="/soutenir"
            variant="primary"
            icon="arrow"
            compact
            className="shrink-0"
          />
        </section>
      </div>
    </HoverCoverProvider>
  );
}
