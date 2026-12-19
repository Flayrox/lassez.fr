import { sanitizeHtmlForRender } from './sanitizeHtmlForRender';

export interface QoeNote {
  num: number;
  quote: string;
  note: string;
  isOfficial: boolean;
}

function decodeHtmlEntities(input: string): string {
  return input
    .replace(/&quot;/g, '"')
    .replace(/&#39;|&apos;/g, "'")
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&');
}

function stripTags(input: string): string {
  return decodeHtmlEntities(input.replace(/<[^>]*>/g, ' '))
    .replace(/\s+/g, ' ')
    .trim();
}

function formatQuote(inner: string): string {
  const quote = stripTags(inner);
  return quote.length > 140 ? `${quote.slice(0, 140).trimEnd()}…` : quote;
}

/**
 * Fallback pour les annotations brutes `{passage}(note avec (parenthèses))`
 * que le parseur amont qoe.fi n'a pas encore converties en `<mark>`.
 */
function parseFallbackBraceNotes(
  html: string,
  notes: QoeNote[]
): string {
  let out = '';
  let i = 0;

  while (i < html.length) {
    if (html[i] !== '{') {
      out += html[i];
      i += 1;
      continue;
    }

    const closeBrace = html.indexOf('}(', i + 1);
    if (closeBrace === -1) {
      out += html[i];
      i += 1;
      continue;
    }

    const quoteRaw = html.slice(i + 1, closeBrace);
    // Vérifie qu'on ne traverse pas une fermeture de paragraphe
    if (quoteRaw.includes('</p>') || quoteRaw.length === 0) {
      out += html[i];
      i += 1;
      continue;
    }

    // Parcours avec compteur de parenthèses imbriquées
    let depth = 0;
    let j = closeBrace + 1;
    let closeParen = -1;
    while (j < html.length) {
      const ch = html[j];
      if (ch === '(') depth += 1;
      else if (ch === ')') {
        depth -= 1;
        if (depth === 0) {
          closeParen = j;
          break;
        }
      }
      j += 1;
    }

    if (closeParen === -1) {
      out += html[i];
      i += 1;
      continue;
    }

    const rawNote = decodeHtmlEntities(html.slice(closeBrace + 2, closeParen))
      .replace(/\$([^$]+)\$/g, '$1')
      .replace(/\\text\{([^}]*)\}/g, '$1')
      .replace(/\\max/g, 'max')
      .trim();

    if (!rawNote) {
      out += html[i];
      i += 1;
      continue;
    }

    const num = notes.length + 1;
    notes.push({
      num,
      quote: formatQuote(quoteRaw),
      note: rawNote,
      isOfficial: true,
    });

    out += `<mark class="lassez-qoe-mark" data-note-num="${num}" role="button" tabindex="0" aria-label="Note de la rédaction ${num}">${quoteRaw}<sup class="lassez-note-ref">[${num}]</sup></mark>`;
    i = closeParen + 1;
  }

  return out;
}

/**
 * Parse et sanitise le HTML issu de qoe.fi afin d'extraire les annotations
 * natives `<mark class="qoe-mark..." data-annotation-note="...">` (ainsi que
 * le fallback `{passage}(note)` à parenthèses imbriquées) vers la colonne
 * sticky « Notes de la rédaction ».
 */
export function parseQoeHtmlWithNotes(rawHtml: unknown): {
  html: string;
  notes: QoeNote[];
} {
  const safe = sanitizeHtmlForRender(rawHtml);
  if (!safe) return { html: '', notes: [] };

  const notes: QoeNote[] = [];

  const markRegex = /<mark\b([^>]*)>([\s\S]*?)<\/mark>/gi;
  const afterMarks = safe.replace(
    markRegex,
    (fullMatch, attrs: string, inner: string) => {
      const noteMatch =
        attrs.match(/data-annotation-note="([^"]*)"/i) ||
        attrs.match(/data-annotation-note='([^']*)'/i) ||
        attrs.match(/title="Annotation[^:]*:\s*([^"]*)"/i);

      const rawNote = noteMatch?.[1]
        ? decodeHtmlEntities(noteMatch[1]).trim()
        : '';
      if (!rawNote) return fullMatch;

      const num = notes.length + 1;
      const isOfficial = /data-is-official=["']?true["']?/i.test(attrs);

      notes.push({
        num,
        quote: formatQuote(inner),
        note: rawNote,
        isOfficial,
      });

      return `<mark class="lassez-qoe-mark" data-note-num="${num}" role="button" tabindex="0" aria-label="Note de la rédaction ${num}">${inner}<sup class="lassez-note-ref">[${num}]</sup></mark>`;
    }
  );

  const html = afterMarks.includes('}(')
    ? parseFallbackBraceNotes(afterMarks, notes)
    : afterMarks;

  return { html, notes };
}
