import React from 'react';

/**
 * Séparateur de planche entaillé d'une césure oblique (-14deg).
 */
export function EditorialBevelDivider({ className = '' }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={`relative flex items-center gap-3 w-full py-1 ${className}`}
    >
      <span className="h-[1px] flex-1 bg-[#0B0B0D]/20" />
      <svg viewBox="0 0 44 12" fill="none" className="w-11 h-3 shrink-0">
        <polygon points="8,0 16,0 11,12 3,12" fill="#FF1E00" />
        <polygon points="22,0 28,0 23,12 17,12" fill="#0B0B0D" />
        <polygon points="34,0 38,0 33,12 29,12" fill="#45454B" fillOpacity="0.45" />
      </svg>
      <span className="h-[1px] flex-1 bg-[#0B0B0D]/20" />
    </div>
  );
}
