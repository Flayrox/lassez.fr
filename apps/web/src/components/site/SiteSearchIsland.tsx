import React, { useEffect, useState } from 'react';
import { IconSearch } from '@tabler/icons-react';
import {
  HoverCoverProvider,
  useHoverCover,
} from '@/components/lassez/HoverCoverPreview';
import { LassezApostropheWalker } from '@/components/lassez/LassezSigneEnMarche';
import type { Category, Post } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
import { formatFrenchWireTime, type LiveFeedItem } from '@/lib/liveFeedFormat';
import {
  filterPublicCategories,
  formatCategoryLabel,
  formatFrenchDate,
  getPostImageUrl,
  getPrimaryCategory,
  stripHtml,
} from '@/lib/site-helpers';

function SearchResultRow({ post }: { post: Post }) {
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
      className="group grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-6 py-5 items-start hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2 lassez-focus"
    >
      <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-2 text-xs">
        <span className="font-bold text-[#C81700]">
          {cat ? cat.name : 'Article'}
        </span>
        <span className="text-[#45454B] tabular-nums">
          {formatFrenchDate(post.publishedAt || post.createdAt)}
        </span>
      </div>
      <div className="md:col-span-10 space-y-1">
        <h2 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
          {post.title}
        </h2>
        {excerpt && (
          <p className="text-sm text-[#45454B] line-clamp-2">{excerpt}</p>
        )}
      </div>
    </a>
  );
}

export function SiteSearchIsland({
  categories,
  initialQuery = '',
  initialResults = [],
  initialLiveResults = [],
}: {
  categories: Category[];
  initialQuery?: string;
  initialResults?: Post[];
  initialLiveResults?: LiveFeedItem[];
}) {
  const [query, setQuery] = useState(initialQuery);
  const [activeQuery, setActiveQuery] = useState(initialQuery);
  const [selectedSlug, setSelectedSlug] = useState('all');
  const [results, setResults] = useState<Post[]>(initialResults);
  const [liveResults, setLiveResults] = useState<LiveFeedItem[]>(initialLiveResults);
  const [loading, setLoading] = useState(false);

  const visibleCats = filterPublicCategories(categories);
  const totalCount = results.length + liveResults.length;

  useEffect(() => {
    if (selectedSlug === 'all' && activeQuery === initialQuery) {
      setResults(initialResults);
      setLiveResults(initialLiveResults);
      return;
    }

    const controller = new AbortController();
    const run = async () => {
      setLoading(true);
      try {
        const trimmed = activeQuery.trim();
        const wantsPosts = selectedSlug !== 'en-continu';
        const wantsLive = selectedSlug === 'all' || selectedSlug === 'en-continu';

        const postsPromise = wantsPosts
          ? (async () => {
              const params = new URLSearchParams({ limit: '100' });
              if (trimmed) params.set('search', trimmed);
              if (selectedSlug !== 'all') params.set('categories', selectedSlug);
              const res = await fetch(`/api/posts?${params.toString()}`, {
                signal: controller.signal,
              });
              if (!res.ok) return [] as Post[];
              const data = await res.json();
              return Array.isArray(data?.docs) ? (data.docs as Post[]) : [];
            })()
          : Promise.resolve([] as Post[]);

        const livePromise = wantsLive
          ? (async () => {
              const params = new URLSearchParams({ limit: '30' });
              if (trimmed) params.set('q', trimmed);
              const res = await fetch(`/api/live-feed?${params.toString()}`, {
                signal: controller.signal,
              });
              if (!res.ok) return [] as LiveFeedItem[];
              const data = await res.json();
              return Array.isArray(data?.items)
                ? (data.items as LiveFeedItem[])
                : [];
            })()
          : Promise.resolve([] as LiveFeedItem[]);

        const [nextPosts, nextLive] = await Promise.all([
          postsPromise,
          livePromise,
        ]);
        setResults(nextPosts);
        setLiveResults(nextLive);
      } catch (err) {
        if ((err as Error)?.name !== 'AbortError') {
          setResults([]);
          setLiveResults([]);
        }
      } finally {
        setLoading(false);
      }
    };
    run();
    return () => controller.abort();
  }, [activeQuery, selectedSlug, initialQuery, initialResults, initialLiveResults]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const q = query.trim();
    setActiveQuery(q);
    const nextUrl = q ? `/search?q=${encodeURIComponent(q)}` : '/search';
    window.history.replaceState({}, '', nextUrl);
  };

  return (
    <HoverCoverProvider>
      <div className="max-w-[1180px] mx-auto px-5 sm:px-8 pt-8 pb-20 space-y-10">
        <header className="space-y-5 border-b border-[#0B0B0D]/15 pb-8">
          <p className="text-xs font-bold text-[#C81700]">
            Recherche
          </p>
          <h1 className="font-display font-black text-4xl sm:text-5xl leading-[0.98] tracking-[-0.035em]">
            Rechercher dans L’Assez
          </h1>

          <form
            onSubmit={handleSubmit}
            className="flex flex-col sm:flex-row gap-3"
          >
            <div className="flex-1 flex items-center gap-3 bg-[#EDEBE4] px-4 min-h-[2.75rem] border-l-2 border-[#FF1E00] focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-[#FF1E00]">
              <IconSearch size={19} className="text-[#C81700] shrink-0" aria-hidden="true" />
              <input
                type="text"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Un titre, un thème, une enquête…"
                aria-label="Terme de recherche"
                className="flex-1 min-w-0 bg-transparent text-base font-medium text-[#0B0B0D] placeholder:text-[#45454B]/70 focus:outline-none"
              />
            </div>
            <button
              type="submit"
              disabled={loading}
              data-loading={loading || undefined}
              aria-busy={loading || undefined}
              className="lassez-btn lassez-btn-primary lassez-btn-md shrink-0 px-7"
            >
              Rechercher
            </button>
          </form>

          <div role="group" aria-label="Filtrer par rubrique" className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              aria-pressed={selectedSlug === 'all'}
              onClick={() => setSelectedSlug('all')}
              className="lassez-filter-tab"
            >
              Tout
            </button>
            <button
              type="button"
              aria-pressed={selectedSlug === 'en-continu'}
              onClick={() => setSelectedSlug('en-continu')}
              className="lassez-filter-tab"
            >
              En continu
            </button>
            {visibleCats.map((cat) => (
              <button
                key={cat.slug}
                type="button"
                aria-pressed={selectedSlug === cat.slug}
                onClick={() => setSelectedSlug(cat.slug)}
                className="lassez-filter-tab"
              >
                {formatCategoryLabel(cat.slug, cat.name)}
              </button>
            ))}
          </div>
        </header>

        <div className="space-y-8">
          <p role="status" aria-live="polite" className="text-xs font-semibold text-[#45454B]">
            {loading
              ? 'Recherche en cours…'
              : `${totalCount} résultat${totalCount > 1 ? 's' : ''}${
                  activeQuery.trim() ? ` pour « ${activeQuery.trim()} »` : ''
                }`}
          </p>

          {!loading && totalCount === 0 ? (
            <div className="py-12 flex flex-col items-center text-center gap-4 bg-[#EDEBE4]/60">
              <LassezApostropheWalker size={88} mode="squint" trackPointer interactive />
              <p className="font-display font-bold text-2xl">
                Aucun résultat trouvé
              </p>
              <p className="text-sm text-[#45454B]">
                Essayez un mot-clé plus large ou retirez le filtre de rubrique.
              </p>
            </div>
          ) : (
            <div className="space-y-10">
              {results.length > 0 && (
                <section className="space-y-3">
                  <h2 className="text-xs font-bold text-[#C81700]">
                    Articles &amp; enquêtes
                  </h2>
                  <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
                    {results.map((post) => (
                      <SearchResultRow key={post.id} post={post} />
                    ))}
                  </div>
                </section>
              )}

              {liveResults.length > 0 && (
                <section className="space-y-3">
                  <div className="flex items-center justify-between gap-4">
                    <h2 className="text-xs font-bold text-[#C81700]">
                      Fil en continu
                    </h2>
                    <a
                      href="/en-continu"
                      className="text-xs font-bold text-[#0B0B0D] hover:text-[#C81700] hover:underline underline-offset-4 lassez-focus"
                    >
                      Voir tout le fil
                    </a>
                  </div>
                  <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
                    {liveResults.map((item) => (
                      <a
                        key={item.id}
                        href={`/en-continu#${item.id}`}
                        className="group grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-6 py-5 items-start hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2 lassez-focus"
                      >
                        <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-2 text-xs">
                          <span className="font-bold text-[#C81700]">
                            {item.category}
                          </span>
                          <span className="text-[#45454B] tabular-nums">
                            {formatFrenchWireTime(item.publishedAt)}
                          </span>
                        </div>
                        <div className="md:col-span-10 space-y-1">
                          <h3 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#C81700] transition-[color] duration-150">
                            {item.title}
                          </h3>
                          {item.summary && (
                            <p className="text-sm text-[#45454B] line-clamp-2">
                              {item.summary}
                            </p>
                          )}
                        </div>
                      </a>
                    ))}
                  </div>
                </section>
              )}
            </div>
          )}
        </div>
      </div>
    </HoverCoverProvider>
  );
}
