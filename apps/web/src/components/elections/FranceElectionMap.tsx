import React, { useMemo, useState } from 'react';
import franceDepartments from '@svg-maps/france.departments';
import {
  BLOCK_META,
  buildDeptHref,
  getDepartmentByCode,
} from '@/lib/electionGeo';
import type { ElectionDeptStat } from '@/lib/elections';

type MapMetric = 'dominant' | 'left' | 'lfi' | 'far_right';

const METRICS: ReadonlyArray<{ id: MapMetric; label: string }> = [
  { id: 'dominant', label: 'Bloc en tête' },
  { id: 'left', label: 'Gauche & Écolos' },
  { id: 'lfi', label: 'LFI' },
  { id: 'far_right', label: 'Extrême droite' },
];

const OUTRE_MER_CODES = ['971', '972', '973', '974', '975', '976', '988'] as const;

const RAMPS: Record<Exclude<MapMetric, 'dominant'>, { steps: string[]; thresholds: number[]; labels: string[] }> = {
  left: {
    steps: ['#FDE7EC', '#F8B4C4', '#EC6D8A', '#E11D48', '#9F1239'],
    thresholds: [15, 28, 40, 52],
    labels: ['< 15 %', '15–28 %', '28–40 %', '40–52 %', '52 %+'],
  },
  lfi: {
    steps: ['#FEE8E4', '#FBB6A8', '#F87158', '#E02E14', '#991B00'],
    thresholds: [2, 5, 9, 13],
    labels: ['< 2 %', '2–5 %', '5–9 %', '9–13 %', '13 %+'],
  },
  far_right: {
    steps: ['#E2E8F0', '#94A3B8', '#64748B', '#334155', '#0F172A'],
    thresholds: [5, 12, 20, 28],
    labels: ['< 5 %', '5–12 %', '12–20 %', '20–28 %', '28 %+'],
  },
};

function getMetricFill(stat: ElectionDeptStat | undefined, metric: MapMetric): string {
  if (!stat || !stat.nuancedVotes) return '#E5E3DC';
  if (metric === 'dominant') {
    const key = stat.dominantBlock || 'other';
    return BLOCK_META[key]?.color || '#6B7280';
  }
  const value =
    metric === 'left'
      ? stat.leftPct ?? 0
      : metric === 'lfi'
        ? stat.lfiPct ?? 0
        : stat.farRightPct ?? 0;
  const ramp = RAMPS[metric];
  for (let i = 0; i < ramp.thresholds.length; i++) {
    if (value < ramp.thresholds[i]) return ramp.steps[i];
  }
  return ramp.steps[ramp.steps.length - 1];
}

function fmtPct1(val?: number): string {
  const n = Number.isFinite(val) ? (val as number) : 0;
  return `${n.toLocaleString('fr-FR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })} %`;
}

export function FranceElectionMap({
  electionSlug,
  departmentStats,
}: {
  electionSlug: string;
  departmentStats: ElectionDeptStat[];
}) {
  const [metric, setMetric] = useState<MapMetric>('dominant');

  const statByCode = useMemo(() => {
    const m = new Map<string, ElectionDeptStat>();
    for (const ds of departmentStats) {
      m.set(ds.code.toUpperCase(), ds);
    }
    return m;
  }, [departmentStats]);

  const defaultCode = statByCode.has('75')
    ? '75'
    : departmentStats[0]?.code.toUpperCase() || '75';
  const [selectedCode, setSelectedCode] = useState<string>(defaultCode);
  const [hoveredCode, setHoveredCode] = useState<string | null>(null);

  const activeCode = hoveredCode || selectedCode;
  const activeDept = getDepartmentByCode(activeCode);
  const activeStat = statByCode.get(activeCode);
  const activeBlock = activeStat?.dominantBlock
    ? BLOCK_META[activeStat.dominantBlock] || BLOCK_META.other
    : null;

  const mapDef = franceDepartments;
  const goToDept = (code: string) => {
    window.location.href = buildDeptHref(electionSlug, code);
  };

  return (
    <div className="space-y-5">
      {/* Filtres de lecture */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap gap-1.5" role="group" aria-label="Indicateur affiché sur la carte">
          {METRICS.map((m) => {
            const active = metric === m.id;
            return (
              <button
                key={m.id}
                type="button"
                aria-pressed={active}
                data-active={active ? 'true' : 'false'}
                onClick={() => setMetric(m.id)}
                className="lassez-filter-tab"
              >
                {m.label}
              </button>
            );
          })}
        </div>

        <p className="text-xs text-[#45454B]">
          Survolez pour comparer · cliquez pour ouvrir le département
        </p>
      </div>

      {/* Grille carte + panneau d'inspection */}
      <div className="grid grid-cols-1 lg:grid-cols-[minmax(0,1.45fr)_minmax(280px,1fr)] border-t border-l border-[#0B0B0D]/20 bg-[#FAF9F6]">
        {/* Colonne gauche : carte SVG + Outre-mer */}
        <div className="border-r border-b border-[#0B0B0D]/20 p-4 sm:p-6 flex flex-col gap-5">
          <div className="w-full max-w-[540px] mx-auto">
            <svg
              viewBox={mapDef.viewBox}
              role="img"
              aria-label="Carte des résultats électoraux par département"
              className="w-full h-auto block select-none"
            >
              {mapDef.locations.map((loc) => {
                const code = loc.id.toUpperCase();
                const stat = statByCode.get(code);
                const fill = getMetricFill(stat, metric);
                const isActive = activeCode === code;
                return (
                  <path
                    key={code}
                    d={loc.path}
                    fill={fill}
                    stroke={isActive ? '#0B0B0D' : '#FAF9F6'}
                    strokeWidth={isActive ? 2.2 : 0.85}
                    className="cursor-pointer transition-[fill,stroke] duration-150 focus:outline-none"
                    tabIndex={0}
                    role="link"
                    aria-label={`${loc.name} (${code})`}
                    onMouseEnter={() => setHoveredCode(code)}
                    onMouseLeave={() => setHoveredCode(null)}
                    onFocus={() => setSelectedCode(code)}
                    onClick={() => goToDept(code)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        goToDept(code);
                      }
                    }}
                  />
                );
              })}
            </svg>
          </div>

          {/* Bandeau Outre-mer */}
          <div className="border-t border-[#0B0B0D]/12 pt-4">
            <p className="text-[11px] font-bold uppercase tracking-[0.06em] text-[#45454B] mb-2">
              Outre-mer
            </p>
            <div className="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-7 gap-1.5">
              {OUTRE_MER_CODES.map((code) => {
                const d = getDepartmentByCode(code);
                const st = statByCode.get(code);
                const fill = getMetricFill(st, metric);
                const isActive = activeCode === code;
                if (!d) return null;
                return (
                  <a
                    key={code}
                    href={buildDeptHref(electionSlug, code)}
                    onMouseEnter={() => setHoveredCode(code)}
                    onMouseLeave={() => setHoveredCode(null)}
                    onFocus={() => setSelectedCode(code)}
                    className={`block p-2 border transition-colors ${
                      isActive ? 'border-[#0B0B0D] bg-[#F3F1EA]' : 'border-[#0B0B0D]/15 hover:border-[#0B0B0D]'
                    }`}
                  >
                    <span
                      className="block h-2.5 w-full mb-1.5"
                      style={{ backgroundColor: fill }}
                      aria-hidden="true"
                    />
                    <span className="block text-[11px] font-bold text-[#0B0B0D] tabular-nums">
                      {code}
                    </span>
                    <span className="block text-[10px] leading-tight text-[#45454B] truncate">
                      {d.name}
                    </span>
                  </a>
                );
              })}
            </div>
          </div>

          {/* Légende */}
          <div className="border-t border-[#0B0B0D]/12 pt-3 flex flex-wrap items-center justify-between gap-3">
            {metric === 'dominant' ? (
              <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-[#45454B]">
                {['left', 'center', 'right', 'far_right', 'other'].map((k) => {
                  const bm = BLOCK_META[k];
                  return (
                    <span key={k} className="inline-flex items-center gap-1.5">
                      <span
                        className="inline-block w-2.5 h-2.5 shrink-0"
                        style={{ backgroundColor: bm.color }}
                        aria-hidden="true"
                      />
                      <span>{bm.shortLabel}</span>
                    </span>
                  );
                })}
                <span className="inline-flex items-center gap-1.5">
                  <span className="inline-block w-2.5 h-2.5 shrink-0 bg-[#E5E3DC]" aria-hidden="true" />
                  <span>Sans nuance</span>
                </span>
              </div>
            ) : (
              <div className="flex flex-wrap items-center gap-2 text-xs text-[#45454B]">
                <span className="font-semibold text-[#0B0B0D]">
                  {METRICS.find((m) => m.id === metric)?.label} :
                </span>
                <div className="flex items-center">
                  {RAMPS[metric].steps.map((color, idx) => (
                    <span
                      key={color}
                      title={RAMPS[metric].labels[idx]}
                      className="inline-block w-7 h-3 border border-[#FAF9F6]"
                      style={{ backgroundColor: color }}
                    />
                  ))}
                </div>
                <span className="tabular-nums">
                  {RAMPS[metric].labels[0]} → {RAMPS[metric].labels[RAMPS[metric].labels.length - 1]}
                </span>
              </div>
            )}
          </div>
        </div>

        {/* Colonne droite : fiche département actif */}
        <aside className="border-r border-b border-[#0B0B0D]/20 p-5 sm:p-6 flex flex-col justify-between gap-6 bg-[#F3F1EA]/55">
          <div className="space-y-5">
            <div className="space-y-1 border-b border-[#0B0B0D]/15 pb-3.5">
              <p className="text-[11px] font-bold uppercase tracking-[0.06em] text-[#45454B]">
                {activeDept?.region || 'Département'}
              </p>
              <h3 className="font-display font-black text-2xl sm:text-3xl tracking-[-0.025em] text-[#0B0B0D] leading-tight">
                {activeDept ? `${activeDept.name} (${activeDept.code})` : activeCode}
              </h3>
              {activeStat && (
                <p className="text-xs text-[#45454B] tabular-nums pt-0.5">
                  {activeStat.communes.toLocaleString('fr-FR')} communes
                  {activeStat.tour2Communes > 0 && ` · ${activeStat.tour2Communes} seconds tours`}
                </p>
              )}
            </div>

            {activeStat && activeStat.nuancedVotes ? (
              <div className="space-y-4">
                {activeBlock && (
                  <div className="flex items-center gap-2 text-sm">
                    <span
                      className="inline-block w-2.5 h-2.5 shrink-0"
                      style={{ backgroundColor: activeBlock.color }}
                      aria-hidden="true"
                    />
                    <span className="text-[#45454B]">En tête (1er tour) :</span>
                    <strong className="text-[#0B0B0D]">{activeBlock.shortLabel}</strong>
                  </div>
                )}

                <div className="space-y-2.5">
                  {[
                    { label: 'Gauche & Écologistes', pct: activeStat.leftPct ?? 0, color: '#E11D48' },
                    { label: 'dont La France insoumise', pct: activeStat.lfiPct ?? 0, color: '#C81700', indent: true },
                    { label: 'Centre', pct: activeStat.centerPct ?? 0, color: '#D97706' },
                    { label: 'Droite', pct: activeStat.rightPct ?? 0, color: '#1D4ED8' },
                    { label: 'Extrême droite', pct: activeStat.farRightPct ?? 0, color: '#1E293B' },
                  ].map((row) => (
                    <div key={row.label} className={row.indent ? 'pl-3 space-y-1' : 'space-y-1'}>
                      <div className="flex items-baseline justify-between gap-2 text-xs">
                        <span className={row.indent ? 'text-[#45454B]' : 'font-semibold text-[#0B0B0D]'}>
                          {row.label}
                        </span>
                        <span className={`tabular-nums ${row.indent ? 'text-[#45454B]' : 'font-bold text-[#0B0B0D]'}`}>
                          {fmtPct1(row.pct)}
                        </span>
                      </div>
                      <div className="h-1.5 w-full bg-[#E5E3DC]">
                        <div
                          className="h-full transition-[width] duration-200"
                          style={{
                            width: `${Math.max(row.pct > 0 ? 1.5 : 0, Math.min(100, row.pct))}%`,
                            backgroundColor: row.color,
                          }}
                        />
                      </div>
                    </div>
                  ))}
                </div>

                <p className="text-[11px] text-[#45454B] leading-snug tabular-nums">
                  Calculé sur {activeStat.nuancedVotes.toLocaleString('fr-FR')} voix des listes nuancées au 1er tour (hors communes sans étiquette).
                </p>
              </div>
            ) : (
              <p className="text-sm text-[#45454B]">
                Peu ou pas de listes nuancées officiellement dans ce département. Consultez directement la liste des communes pour voir les résultats détaillés.
              </p>
            )}
          </div>

          <a
            href={buildDeptHref(electionSlug, activeCode)}
            className="lassez-btn lassez-btn-primary lassez-btn-md w-full justify-between"
          >
            <span>Voir {activeDept ? activeDept.name : activeCode}</span>
            <span aria-hidden="true">→</span>
          </a>
        </aside>
      </div>

      <p className="text-[11px] text-[#45454B]">
        1er tour · listes nuancées · Source : ministère de l’Intérieur · Fond de carte : SVG Maps (CC-BY-4.0).
      </p>
    </div>
  );
}
