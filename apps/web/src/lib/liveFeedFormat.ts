export interface LiveFeedItem {
  id: string;
  title: string;
  summary: string;
  category: string;
  publishedAt: string;
  sourceCount: number;
  sourceName?: string;
  url?: string;
  parentId?: string;
  parentTitle?: string;
}

export function formatRelativeFrenchTime(iso?: string | null): string {
  if (!iso) return 'À l’instant';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';

  const diffMs = Date.now() - date.getTime();
  const diffMin = Math.floor(diffMs / 60_000);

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

export function formatFrenchWireTime(iso?: string | null): string {
  if (!iso) return '';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  try {
    return new Intl.DateTimeFormat('fr-FR', {
      day: 'numeric',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
    }).format(date);
  } catch {
    return '';
  }
}

export function buildWireItemSlug(id: string, title?: string): string {
  const cleanId = String(id || '').trim();
  if (!title) return cleanId;
  const normalized = title
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/['’]/g, '-')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
  if (!normalized) return cleanId;
  const maxLen = 64;
  let clipped = normalized;
  if (clipped.length > maxLen) {
    clipped = clipped.slice(0, maxLen);
    const lastDash = clipped.lastIndexOf('-');
    if (lastDash >= 24) {
      clipped = clipped.slice(0, lastDash);
    }
    clipped = clipped.replace(/-+$/g, '');
  }
  return clipped ? `${cleanId}-${clipped}` : cleanId;
}

export function buildWireItemHref(id: string, title?: string): string {
  return `/en-continu/${encodeURIComponent(buildWireItemSlug(id, title))}`;
}
