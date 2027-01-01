import React, { useEffect, useId, useRef, useState } from 'react';
import { IconSearch, IconX } from '@tabler/icons-react';
import {
  buildCommuneHref,
  buildDeptHref,
  formatPct,
  getNuanceMeta,
  parseCandidateLabel,
} from '@/lib/electionGeo';
import type { ElectionSuggestItem } from '@/lib/elections';

interface Props {
  electionSlug: string;
  deptCode?: string;
  deptName?: string;
  placeholder?: string;
  compact?: boolean;
}

export function ElectionSearchBox({
  electionSlug,
  deptCode,
  deptName,
  placeholder,
  compact = false,
}: Props) {
  const inputId = useId();
  const listboxId = useId();
  const wrapperRef = useRef<HTMLDivElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);

  const [query, setQuery] = useState('');
  const [items, setItems] = useState<ElectionSuggestItem[]>([]);
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [activeIdx, setActiveIdx] = useState(-1);
  const [searched, setSearched] = useState(false);

  const resolvedPlaceholder =
    placeholder ||
    (deptCode && deptName
      ? `Rechercher une commune (${deptName}, ${deptCode})…`
      : 'Rechercher une commune, un code postal ou un département (ex. Paris, 59000, 93100…)');

  useEffect(() => {
    const trimmed = query.trim();
    if (!trimmed) {
      setItems([]);
      setSearched(false);
      setLoading(false);
      setActiveIdx(-1);
      return;
    }

    const controller = new AbortController();
    const timer = window.setTimeout(async () => {
      setLoading(true);
      try {
        const params = new URLSearchParams({
          slug: electionSlug,
          q: trimmed,
          limit: '10',
        });
        if (deptCode) params.set('dept', deptCode);
        const res = await fetch(`/api/elections-suggest?${params.toString()}`, {
          signal: controller.signal,
          headers: { Accept: 'application/json' },
        });
        if (!res.ok) {
          setItems([]);
          setSearched(true);
          return;
        }
        const data = (await res.json()) as { items?: ElectionSuggestItem[] };
        setItems(Array.isArray(data.items) ? data.items : []);
        setActiveIdx(-1);
        setSearched(true);
        setOpen(true);
      } catch (err) {
        if ((err as Error).name !== 'AbortError') {
          setItems([]);
          setSearched(true);
        }
      } finally {
        setLoading(false);
      }
    }, 180);

    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [query, electionSlug, deptCode]);

  useEffect(() => {
    const onOutsideClick = (e: MouseEvent) => {
      if (wrapperRef.current && !wrapperRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', onOutsideClick);
    return () => document.removeEventListener('mousedown', onOutsideClick);
  }, []);

  const navigateToItem = (item: ElectionSuggestItem) => {
    window.location.href = buildCommuneHref(
      electionSlug,
      item.codeDepartement,
      item.ville,
      item.insee5
    );
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = query.trim();
    if (!trimmed) return;
    if (activeIdx >= 0 && items[activeIdx]) {
      navigateToItem(items[activeIdx]);
      return;
    }
    if (items.length > 0) {
      const exact = items.find(
        (it) =>
          it.ville.toLowerCase() === trimmed.toLowerCase() ||
          it.insee5.toLowerCase() === trimmed.toLowerCase() ||
          Boolean(it.codesPostaux?.includes(trimmed))
      );
      if (exact) {
        navigateToItem(exact);
        return;
      }
      if (items.length === 1) {
        navigateToItem(items[0]);
        return;
      }
    }
    if (deptCode) {
      window.location.href = `${buildDeptHref(electionSlug, deptCode)}?q=${encodeURIComponent(trimmed)}`;
      return;
    }
    if (items.length > 0) {
      navigateToItem(items[0]);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Escape') {
      setOpen(false);
      setActiveIdx(-1);
      return;
    }
    if (!open || items.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActiveIdx((prev) => (prev + 1) % items.length);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActiveIdx((prev) => (prev <= 0 ? items.length - 1 : prev - 1));
    }
  };

  const showDropdown = open && query.trim().length > 0 && (loading || searched);

  return (
    <div ref={wrapperRef} className="relative w-full">
      <form
        onSubmit={handleSubmit}
        role="search"
        className="flex w-full items-stretch border-2 border-[#0B0B0D] bg-[#FFFFFF]"
      >
        <label htmlFor={inputId} className="sr-only">
          {resolvedPlaceholder}
        </label>
        <div className={`flex items-center justify-center pl-3.5 text-[#0B0B0D]/60 ${compact ? 'pl-3' : 'pl-4'}`}>
          <IconSearch size={compact ? 17 : 20} stroke={2} aria-hidden="true" />
        </div>
        <input
          ref={inputRef}
          id={inputId}
          type="text"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            if (!open) setOpen(true);
          }}
          onFocus={() => {
            if (query.trim()) setOpen(true);
          }}
          onKeyDown={handleKeyDown}
          placeholder={resolvedPlaceholder}
          autoComplete="off"
          role="combobox"
          aria-expanded={showDropdown}
          aria-controls={listboxId}
          aria-autocomplete="list"
          aria-activedescendant={activeIdx >= 0 ? `${listboxId}-opt-${activeIdx}` : undefined}
          className={`w-full min-w-0 bg-transparent px-3 text-[#0B0B0D] placeholder:text-[#45454B]/70 focus:outline-none ${
            compact ? 'h-11 text-sm' : 'h-13 text-base'
          }`}
        />
        {query && (
          <button
            type="button"
            onClick={() => {
              setQuery('');
              setItems([]);
              setSearched(false);
              setOpen(false);
              inputRef.current?.focus();
            }}
            aria-label="Effacer la recherche"
            className="flex items-center justify-center px-2.5 text-[#45454B] hover:text-[#0B0B0D] cursor-pointer"
          >
            <IconX size={16} aria-hidden="true" />
          </button>
        )}
        <button
          type="submit"
          className={`shrink-0 bg-[#0B0B0D] text-[#FAF9F6] font-bold hover:bg-[#FF1E00] transition-colors cursor-pointer whitespace-nowrap ${
            compact ? 'px-4 text-xs' : 'px-5 sm:px-6 text-sm'
          }`}
        >
          Rechercher
        </button>
      </form>

      {showDropdown && (
        <div
          id={listboxId}
          role="listbox"
          className="absolute left-0 right-0 top-full z-30 border-x-2 border-b-2 border-[#0B0B0D] bg-[#FFFFFF] shadow-[0_12px_28px_rgba(11,11,13,0.14)] max-h-[380px] overflow-y-auto"
        >
          {loading && items.length === 0 ? (
            <p className="px-4 py-3 text-sm text-[#45454B]">Recherche en cours…</p>
          ) : items.length === 0 ? (
            <p className="px-4 py-3 text-sm text-[#45454B]">
              Aucune commune trouvée pour « {query.trim()} ».
            </p>
          ) : (
            <ul className="divide-y divide-[#0B0B0D]/10">
              {items.map((item, idx) => {
                const href = buildCommuneHref(
                  electionSlug,
                  item.codeDepartement,
                  item.ville,
                  item.insee5
                );
                const nuance = getNuanceMeta(item.winnerNuance);
                const cand = parseCandidateLabel(item.winnerName);
                const isActive = idx === activeIdx;
                return (
                  <li key={`${item.codeInsee}-${idx}`} role="option" aria-selected={isActive} id={`${listboxId}-opt-${idx}`}>
                    <a
                      href={href}
                      onMouseEnter={() => setActiveIdx(idx)}
                      className={`flex items-center justify-between gap-4 px-4 py-2.5 text-sm transition-colors ${
                        isActive ? 'bg-[#F3F1EA]' : 'hover:bg-[#F3F1EA]'
                      }`}
                    >
                      <div className="min-w-0">
                        <span className="font-bold text-[#0B0B0D]">{item.ville}</span>
                        <span className="ml-2 text-xs text-[#45454B] tabular-nums">
                          {item.codesPostaux && item.codesPostaux.length > 0
                            ? `${item.codesPostaux[0]} · ${item.codeDepartement}`
                            : `(${item.codeDepartement})`}
                        </span>
                        {item.winnerName && (
                          <p className="truncate text-xs text-[#45454B] mt-0.5 flex items-center gap-1.5">
                            <span
                              className="inline-block w-2 h-2 shrink-0"
                              style={{ backgroundColor: nuance.color }}
                              aria-hidden="true"
                            />
                            <span className="truncate">
                              {cand.name}
                              {item.winnerNuance ? ` (${nuance.shortLabel})` : ''}
                            </span>
                          </p>
                        )}
                      </div>
                      <div className="shrink-0 text-right tabular-nums">
                        <span className="font-bold text-[#0B0B0D]">
                          {formatPct(item.winnerPct)}
                        </span>
                        <p className="text-[11px] text-[#45454B]">
                          {item.maxTour >= 2 ? '2nd tour' : '1er tour'}
                        </p>
                      </div>
                    </a>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
