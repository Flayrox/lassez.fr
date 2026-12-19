import React, { useEffect, useState } from 'react';
import { IconArrowUpRight, IconSearch } from '@tabler/icons-react';
import {
  HoverCoverProvider,
  useHoverCover,
} from '@/components/lassez/HoverCoverPreview';
import { LassezApostropheWalker } from '@/components/lassez/LassezSigneEnMarche';
import type { Category, Post } from '@/lib/types';
import { getArticleUrl } from '@/lib/getArticleUrl';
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
      className="group grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-6 py-5 items-start hover:bg-[#EDEBE4]/50 transition-[background-color] duration-150 px-2 -mx-2"
    >
      <div className="md:col-span-2 flex md:flex-col items-center md:items-start gap-2 text-xs">
        <span className="font-bold text-[#FF1E00]">
          {cat ? cat.name : 'Article'}
        </span>
        <span className="text-[#45454B] tabular-nums">
          {formatFrenchDate(post.publishedAt || post.createdAt)}
        </span>
      </div>
      <div className="md:col-span-9 space-y-1">
        <h2 className="font-display font-bold text-xl leading-snug tracking-[-0.02em] text-[#0B0B0D] group-hover:text-[#FF1E00] transition-[color] duration-150">
          {post.title}
        </h2>
        {excerpt && (
          <p className="text-sm text-[#45454B] line-clamp-2">{excerpt}</p>
        )}
      </div>
      <div className="md:col-span-1 flex md:justify-end">
        <IconArrowUpRight size={17} className="text-[#FF1E00]" />
      </div>
    </a>
  );
}

export function SiteSearchIsland({
  categories,
  initialQuery = '',
  initialResults = [],
}: {
  categories: Category[];
  initialQuery?: string;
  initialResults?: Post[];
}) {
  const [query, setQuery] = useState(initialQuery);
  const [activeQuery, setActiveQuery] = useState(initialQuery);
  const [selectedSlug, setSelectedSlug] = useState('all');
  const [results, setResults] = useState<Post[]>(initialResults);
  const [loading, setLoading] = useState(false);

  const visibleCats = filterPublicCategories(categories);

  useEffect(() => {
    if (selectedSlug === 'all' && activeQuery === initialQuery) {
      setResults(initialResults);
      return;
    }

    const controller = new AbortController();
    const run = async () => {
      setLoading(true);
      try {
        const params = new URLSearchParams({ limit: '24' });
        if (activeQuery.trim()) params.set('search', activeQuery.trim());
        if (selectedSlug !== 'all') params.set('categories', selectedSlug);
        const res = await fetch(`/api/posts?${params.toString()}`, {
          signal: controller.signal,
        });
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = await res.json();
        setResults(Array.isArray(data?.docs) ? data.docs : []);
      } catch (err) {
        if ((err as Error)?.name !== 'AbortError') setResults([]);
      } finally {
        setLoading(false);
      }
    };
    run();
    return () => controller.abort();
  }, [activeQuery, selectedSlug, initialQuery, initialResults]);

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
          <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
            Recherche
          </p>
          <h1 className="font-display font-black text-4xl sm:text-5xl leading-[0.98] tracking-[-0.035em]">
            Rechercher dans L’Assez
          </h1>

          <form
            onSubmit={handleSubmit}
            className="flex flex-col sm:flex-row gap-3"
          >
            <div className="flex-1 flex items-center gap-3 bg-[#EDEBE4] px-4 py-3 border-l-2 border-[#FF1E00]">
              <IconSearch size={19} className="text-[#FF1E00] shrink-0" />
              <input
                type="text"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Un titre, un thème, une enquête..."
                aria-label="Terme de recherche"
                className="flex-1 min-w-0 bg-transparent text-base font-medium text-[#0B0B0D] placeholder:text-[#45454B]/70 focus:outline-none"
              />
            </div>
            <button
              type="submit"
              className="bg-[#0B0B0D] hover:bg-[#FF1E00] text-[#FAF9F6] px-7 py-3 text-sm font-bold transition-[background-color] duration-150 cursor-pointer shrink-0"
              style={{
                clipPath:
                  'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
              }}
            >
              Rechercher
            </button>
          </form>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => setSelectedSlug('all')}
              className={`px-3.5 py-1.5 text-xs font-bold cursor-pointer ${
                selectedSlug === 'all'
                  ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                  : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
              }`}
              style={{
                clipPath:
                  'polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%)',
              }}
            >
              Tout
            </button>
            {visibleCats.map((cat) => (
              <button
                key={cat.slug}
                type="button"
                onClick={() => setSelectedSlug(cat.slug)}
                className={`px-3.5 py-1.5 text-xs font-bold cursor-pointer ${
                  selectedSlug === cat.slug
                    ? 'bg-[#0B0B0D] text-[#FAF9F6]'
                    : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#FF1E00] hover:text-[#FAF9F6]'
                }`}
                style={{
                  clipPath:
                    'polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%)',
                }}
              >
                {formatCategoryLabel(cat.slug, cat.name)}
              </button>
            ))}
          </div>
        </header>

        <div className="space-y-4">
          <p className="text-xs font-semibold text-[#45454B]">
            {loading
              ? 'Recherche en cours...'
              : `${results.length} résultat${results.length > 1 ? 's' : ''}${
                  activeQuery.trim() ? ` pour « ${activeQuery.trim()} »` : ''
                }`}
          </p>

          {!loading && results.length === 0 ? (
            <div className="py-12 flex flex-col items-center text-center gap-4 bg-[#EDEBE4]/60">
              <LassezApostropheWalker size={80} mode="squint" />
              <p className="font-display font-bold text-2xl">
                Aucun résultat trouvé
              </p>
              <p className="text-sm text-[#45454B]">
                Essayez un mot-clé plus large ou retirez le filtre de rubrique.
              </p>
            </div>
          ) : (
            <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
              {results.map((post) => (
                <SearchResultRow key={post.id} post={post} />
              ))}
            </div>
          )}
        </div>
      </div>
    </HoverCoverProvider>
  );
}
