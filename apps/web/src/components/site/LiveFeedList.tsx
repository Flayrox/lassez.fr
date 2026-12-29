import React, { useState } from 'react';
import {
  formatFrenchWireTime,
  formatRelativeFrenchTime,
  type LiveFeedItem,
} from '@/lib/liveFeedFormat';

export interface LiveFeedListProps {
  initialItems: LiveFeedItem[];
  initialTotal: number;
  initialHasMore: boolean;
  pageSize?: number;
  sort: 'recent' | 'important';
  type: 'all' | 'alerte' | 'flash' | 'analyse';
  days?: 7 | 14 | 30;
}

function getCategoryStyle(category: string): {
  textClass: string;
  showDot: boolean;
} {
  const norm = category.trim().toLowerCase();
  if (norm === 'alerte') {
    return { textClass: 'text-[#C81700]', showDot: true };
  }
  if (norm === 'analyse') {
    return { textClass: 'text-[#45454B]', showDot: false };
  }
  return { textClass: 'text-[#0B0B0D]', showDot: false };
}

export function LiveFeedList({
  initialItems,
  initialTotal,
  initialHasMore,
  pageSize = 20,
  sort,
  type,
  days,
}: LiveFeedListProps) {
  const [items, setItems] = useState<LiveFeedItem[]>(initialItems);
  const [total, setTotal] = useState<number>(initialTotal);
  const [hasMore, setHasMore] = useState<boolean>(initialHasMore);
  const [loading, setLoading] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>('');

  const remaining = Math.max(0, total - items.length);

  const loadMore = async () => {
    if (loading || !hasMore) return;
    setLoading(true);
    setErrorMsg('');
    try {
      const params = new URLSearchParams({
        limit: String(pageSize),
        offset: String(items.length),
        sort,
        type,
      });
      if (sort === 'important' && days) {
        params.set('days', String(days));
      }
      const res = await fetch(`/api/live-feed?${params.toString()}`);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = await res.json();
      const incoming: LiveFeedItem[] = Array.isArray(data?.items)
        ? data.items
        : [];
      setItems((prev) => {
        const seen = new Set(prev.map((it) => it.id));
        const merged = [...prev];
        for (const nextItem of incoming) {
          if (!seen.has(nextItem.id)) {
            seen.add(nextItem.id);
            merged.push(nextItem);
          }
        }
        return merged;
      });
      if (typeof data?.total === 'number' && Number.isFinite(data.total)) {
        setTotal(Math.max(0, Math.floor(data.total)));
      }
      if (typeof data?.hasMore === 'boolean') {
        setHasMore(data.hasMore);
      } else {
        setHasMore(incoming.length >= pageSize);
      }
    } catch {
      setErrorMsg('Impossible de charger les dépêches suivantes. Réessayez.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-8">
      <ol className="divide-y divide-[#0B0B0D]/20 border-b border-[#0B0B0D]/20">
        {items.map((item) => {
          const exactTime = formatFrenchWireTime(item.publishedAt);
          const relTime = formatRelativeFrenchTime(item.publishedAt);
          const catStyle = getCategoryStyle(item.category);
          const paragraphs = item.summary
            ? item.summary
                .split(/\n{2,}/)
                .map((p) => p.trim())
                .filter(Boolean)
            : [];

          return (
            <li
              key={item.id}
              id={item.id}
              className="py-7 grid grid-cols-1 md:grid-cols-12 gap-3 md:gap-8 scroll-mt-24"
            >
              <div className="md:col-span-3 space-y-1 text-xs">
                <p className={`font-bold inline-flex items-center gap-1.5 ${catStyle.textClass}`}>
                  {catStyle.showDot && (
                    <span
                      aria-hidden="true"
                      className="inline-block w-1.5 h-1.5 rounded-full bg-[#FF1E00]"
                    />
                  )}
                  <span>{item.category}</span>
                </p>
                {relTime && (
                  <p className="font-semibold text-[#0B0B0D] tabular-nums">
                    {relTime}
                  </p>
                )}
                {exactTime && (
                  <p className="text-[#45454B] tabular-nums">{exactTime}</p>
                )}
                {item.sourceCount > 1 && (
                  <p className="text-[#45454B] tabular-nums pt-0.5">
                    {item.sourceCount} sources
                  </p>
                )}
              </div>

              <div className="md:col-span-9 space-y-2.5">
                {item.parentId && (
                  <p className="text-xs text-[#45454B]">
                    <a
                      href={`#${item.parentId}`}
                      className="hover:underline underline-offset-4 lassez-focus"
                    >
                      En réponse à : {item.parentTitle || 'la dépêche'}
                    </a>
                  </p>
                )}
                <h2 className="font-display font-bold text-xl sm:text-2xl leading-snug tracking-[-0.02em] text-[#0B0B0D]">
                  {item.title}
                </h2>
                {paragraphs.length > 0 && (
                  <div className="space-y-3 text-sm sm:text-base leading-relaxed text-[#45454B]">
                    {paragraphs.map((para, idx) => (
                      <p key={idx} className="whitespace-pre-line">
                        {para}
                      </p>
                    ))}
                  </div>
                )}
                {(item.url || item.sourceName) && (
                  <div className="pt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
                    {item.sourceName && (
                      <span className="font-medium text-[#45454B]">
                        {item.sourceName}
                      </span>
                    )}
                    {item.url && (
                      <a
                        href={item.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-bold text-[#C81700] hover:underline underline-offset-4 lassez-focus"
                      >
                        Lire la source
                      </a>
                    )}
                  </div>
                )}
              </div>
            </li>
          );
        })}
      </ol>

      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pt-1">
        <p className="text-xs font-semibold text-[#45454B] tabular-nums">
          Affichage de {items.length} sur {Math.max(total, items.length)} dépêche
          {Math.max(total, items.length) > 1 ? 's' : ''}
        </p>

        {hasMore && (
          <button
            type="button"
            onClick={loadMore}
            disabled={loading}
            data-loading={loading || undefined}
            aria-busy={loading || undefined}
            className="lassez-btn lassez-btn-editorial lassez-btn-md self-start sm:self-auto"
          >
            {loading
              ? 'Chargement…'
              : remaining > 0
                ? `Charger plus (${remaining} restante${remaining > 1 ? 's' : ''})`
                : 'Charger plus'}
          </button>
        )}
      </div>

      {errorMsg && (
        <p role="alert" className="text-xs font-semibold text-[#C81700]">
          {errorMsg}
        </p>
      )}
    </div>
  );
}
