import React, { useEffect, useState } from 'react';
import {
  buildWireItemHref,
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
  dossier?: string;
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
  dossier,
}: LiveFeedListProps) {
  const [items, setItems] = useState<LiveFeedItem[]>(initialItems);
  const [total, setTotal] = useState<number>(initialTotal);
  const [hasMore, setHasMore] = useState<boolean>(initialHasMore);
  const [loading, setLoading] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [pendingItems, setPendingItems] = useState<LiveFeedItem[]>([]);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const remaining = Math.max(0, total - items.length);

  // Vérifie discrètement les nouvelles dépêches toutes les 60s quand l'onglet est visible.
  useEffect(() => {
    if (sort !== 'recent') return;
    let cancelled = false;

    const pollLatest = async () => {
      if (cancelled || document.visibilityState !== 'visible') return;
      try {
        const params = new URLSearchParams({
          limit: '10',
          offset: '0',
          sort: 'recent',
          type,
        });
        if (dossier) params.set('dossier', dossier);
        const res = await fetch(`/api/live-feed?${params.toString()}`);
        if (!res.ok) return;
        const data = await res.json();
        const incoming: LiveFeedItem[] = Array.isArray(data?.items)
          ? data.items
          : [];
        if (cancelled || incoming.length === 0) return;

        setItems((currentItems) => {
          const seenIds = new Set(currentItems.map((it) => it.id));
          const newer = incoming.filter((it) => !seenIds.has(it.id));
          if (newer.length > 0) {
            setPendingItems((prevPending) => {
              const prevSeen = new Set(prevPending.map((it) => it.id));
              const merged = [...newer.filter((it) => !prevSeen.has(it.id)), ...prevPending];
              return merged.slice(0, 30);
            });
          }
          return currentItems;
        });
      } catch {
        // Silence réseau transitoire en arrière-plan
      }
    };

    const interval = window.setInterval(pollLatest, 60_000);
    return () => {
      cancelled = true;
      window.clearInterval(interval);
    };
  }, [sort, type, dossier]);

  const showPendingItems = () => {
    if (pendingItems.length === 0) return;
    const toPrepend = pendingItems;
    setItems((prev) => {
      const seen = new Set(prev.map((it) => it.id));
      const uniqueNew = toPrepend.filter((it) => !seen.has(it.id));
      if (uniqueNew.length > 0) {
        setTotal((prevTotal) => prevTotal + uniqueNew.length);
      }
      return [...uniqueNew, ...prev];
    });
    setPendingItems([]);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const handleCopyLink = async (item: LiveFeedItem) => {
    const shareUrl = `${window.location.origin}${buildWireItemHref(item.id, item.title)}`;
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(shareUrl);
      } else {
        const input = document.createElement('input');
        input.value = shareUrl;
        document.body.appendChild(input);
        input.select();
        document.execCommand('copy');
        document.body.removeChild(input);
      }
      setCopiedId(item.id);
      window.setTimeout(() => {
        setCopiedId((cur) => (cur === item.id ? null : cur));
      }, 2000);
    } catch {
      setCopiedId(null);
    }
  };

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
      if (dossier) {
        params.set('dossier', dossier);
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
      {pendingItems.length > 0 && (
        <div className="sticky top-[72px] z-20 lassez-no-print">
          <button
            type="button"
            onClick={showPendingItems}
            className="w-full bg-[#0B0B0D] text-[#FAF9F6] border-l-4 border-[#FF1E00] px-4 py-3 text-left text-xs sm:text-sm font-bold flex items-center justify-between gap-4 hover:bg-[#1A1A1F] transition-colors cursor-pointer lassez-focus-dark"
          >
            <span>
              {pendingItems.length} nouvelle{pendingItems.length > 1 ? 's' : ''} dépêche
              {pendingItems.length > 1 ? 's' : ''}
            </span>
            <span className="text-[#FF7B6B] underline underline-offset-4">
              Afficher
            </span>
          </button>
        </div>
      )}

      <ol className="divide-y divide-[#0B0B0D]/20 border-b border-[#0B0B0D]/20">
        {items.map((item) => {
          const exactTime = formatFrenchWireTime(item.publishedAt);
          const relTime = formatRelativeFrenchTime(item.publishedAt);
          const catStyle = getCategoryStyle(item.category);
          const itemHref = buildWireItemHref(item.id, item.title);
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
                      href={buildWireItemHref(item.parentId, item.parentTitle)}
                      className="hover:underline underline-offset-4 lassez-focus"
                    >
                      En réponse à : {item.parentTitle || 'la dépêche'}
                    </a>
                  </p>
                )}
                <h2 className="font-display font-bold text-xl sm:text-2xl leading-snug tracking-[-0.02em] text-[#0B0B0D]">
                  <a
                    href={itemHref}
                    className="hover:text-[#C81700] hover:underline underline-offset-4 transition-colors lassez-focus"
                  >
                    {item.title}
                  </a>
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
                <div className="pt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs lassez-no-print">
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
                  <button
                    type="button"
                    onClick={() => handleCopyLink(item)}
                    className="font-semibold text-[#45454B] hover:text-[#0B0B0D] hover:underline underline-offset-4 cursor-pointer lassez-focus"
                  >
                    {copiedId === item.id ? 'Lien copié' : 'Copier le lien'}
                  </button>
                </div>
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
