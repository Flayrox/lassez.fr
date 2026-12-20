import sanitizeHtml from 'sanitize-html';
import { normalizeMediaUrl } from './site-helpers';

const ALLOWED_TAGS = [
  'p',
  'br',
  'hr',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'strong',
  'b',
  'em',
  'i',
  'u',
  's',
  'del',
  'ins',
  'sub',
  'sup',
  'small',
  'mark',
  'blockquote',
  'pre',
  'code',
  'ul',
  'ol',
  'li',
  'dl',
  'dt',
  'dd',
  'a',
  'img',
  'figure',
  'figcaption',
  'table',
  'thead',
  'tbody',
  'tfoot',
  'tr',
  'th',
  'td',
  'caption',
  'span',
  'div',
];

function isExternalUrl(href?: string): boolean {
  if (!href) return false;
  const trimmed = href.trim();
  if (!/^https?:\/\//i.test(trimmed)) return false;
  try {
    const parsed = new URL(trimmed);
    return parsed.hostname !== 'lassez.fr' && parsed.hostname !== 'www.lassez.fr';
  } catch {
    return false;
  }
}

export function sanitizeHtmlForRender(value: unknown): string {
  const raw = typeof value === 'string' ? value : '';
  if (!raw) return '';

  return sanitizeHtml(raw, {
    allowedTags: ALLOWED_TAGS,
    allowedAttributes: {
      a: ['href', 'title', 'target', 'rel'],
      img: ['src', 'alt', 'title', 'width', 'height', 'loading'],
      mark: [
        'class',
        'data-annotation-note',
        'data-is-official',
        'title',
        'role',
        'tabindex',
        'aria-label',
      ],
      sup: ['class'],
      th: ['colspan', 'rowspan', 'scope'],
      td: ['colspan', 'rowspan'],
      ol: ['start', 'type'],
      code: ['class'],
    },
    allowedSchemes: ['http', 'https', 'mailto'],
    allowedSchemesByTag: {
      img: ['http', 'https'],
      a: ['http', 'https', 'mailto'],
    },
    allowProtocolRelative: false,
    transformTags: {
      a: (_tagName, attribs) => {
        const next: Record<string, string> = { ...attribs };
        if (next.target === '_blank' || isExternalUrl(next.href)) {
          const tokens = new Set(
            (next.rel || '')
              .split(/\s+/)
              .map((t) => t.trim().toLowerCase())
              .filter(Boolean)
          );
          tokens.add('noopener');
          tokens.add('noreferrer');
          next.rel = Array.from(tokens).join(' ');
        }
        return { tagName: 'a', attribs: next };
      },
      img: (_tagName, attribs) => {
        const next: Record<string, string> = { ...attribs };
        if (next.src) {
          next.src = normalizeMediaUrl(next.src);
        }
        if (!next.loading) {
          next.loading = 'lazy';
        }
        return { tagName: 'img', attribs: next };
      },
    },
  });
}
