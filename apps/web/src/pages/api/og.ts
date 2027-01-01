import type { APIRoute } from 'astro';
import sharp from 'sharp';

function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

function sanitizeTextParam(value: string): string {
  // Strip control characters that can break XML/SVG rendering
  return value.replace(/[\u0000-\u001F\u007F]/g, ' ').replace(/\s+/g, ' ').trim();
}

function truncateWithEllipsis(value: string, maxChars: number): string {
  const clean = value.replace(/[.,;:!?…]+$/, '').trimEnd();
  if (clean.length <= maxChars - 1) return `${clean}…`;
  return `${clean.slice(0, Math.max(1, maxChars - 1)).trimEnd()}…`;
}

function wrapLines(text: string, maxChars = 28, maxLines = 4): string[] {
  const words = text.trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) return ["L'Assez — Journal indépendant"];

  const lines: string[] = [];
  let current = '';
  let truncated = false;

  for (let i = 0; i < words.length; i++) {
    const word = words[i];
    const candidate = current ? `${current} ${word}` : word;

    if (candidate.length <= maxChars) {
      current = candidate;
      continue;
    }

    if (lines.length === maxLines - 1) {
      // On the last allowed line, fit as much as possible then truncate cleanly.
      if (!current) {
        current = truncateWithEllipsis(word, maxChars);
      } else {
        current = truncateWithEllipsis(current, maxChars);
      }
      truncated = true;
      break;
    }

    if (current) {
      lines.push(current);
      if (word.length > maxChars) {
        if (lines.length === maxLines - 1) {
          current = truncateWithEllipsis(word, maxChars);
          truncated = true;
          break;
        }
        lines.push(word.slice(0, maxChars));
        current = '';
      } else {
        current = word;
      }
    } else {
      lines.push(word.slice(0, maxChars));
      current = '';
    }
  }

  if (current) {
    lines.push(current);
  }

  if (lines.length > maxLines) {
    lines.length = maxLines;
    truncated = true;
  }

  if (truncated && lines.length > 0 && !lines[lines.length - 1].endsWith('…')) {
    lines[lines.length - 1] = truncateWithEllipsis(lines[lines.length - 1], maxChars);
  }

  return lines;
}

const OG_RATE_WINDOW_MS = 60 * 1000;
const OG_RATE_MAX = 40;
const OG_RATE_MAX_KEYS = 5000;
const OG_CACHE_MAX = 64;

const ogRateBuckets = new Map<string, { count: number; resetAt: number }>();
const ogPngCache = new Map<string, Uint8Array>();

function getClientIp(request: Request, clientAddress?: string): string {
  const forwarded = request.headers.get('x-forwarded-for');
  if (forwarded) {
    const parts = forwarded.split(',').map((s) => s.trim()).filter(Boolean);
    const last = parts[parts.length - 1];
    if (last) return last;
  }
  const realIp = request.headers.get('x-real-ip')?.trim();
  if (realIp) return realIp;
  return clientAddress?.trim() || 'unknown';
}

function checkOgRateLimit(ip: string): { allowed: boolean; retryAfterSec: number } {
  const now = Date.now();
  const existing = ogRateBuckets.get(ip);

  if (!existing || now >= existing.resetAt) {
    if (ogRateBuckets.size >= OG_RATE_MAX_KEYS) {
      for (const [k, v] of ogRateBuckets.entries()) {
        if (now >= v.resetAt) ogRateBuckets.delete(k);
        if (ogRateBuckets.size < OG_RATE_MAX_KEYS) break;
      }
      if (ogRateBuckets.size >= OG_RATE_MAX_KEYS) {
        const oldest = ogRateBuckets.keys().next().value;
        if (oldest !== undefined) ogRateBuckets.delete(oldest);
      }
    }
    ogRateBuckets.set(ip, { count: 1, resetAt: now + OG_RATE_WINDOW_MS });
    return { allowed: true, retryAfterSec: 0 };
  }

  if (existing.count >= OG_RATE_MAX) {
    return {
      allowed: false,
      retryAfterSec: Math.max(1, Math.ceil((existing.resetAt - now) / 1000)),
    };
  }

  existing.count += 1;
  return { allowed: true, retryAfterSec: 0 };
}

export const GET: APIRoute = async ({ url, request, clientAddress }) => {
  const ip = getClientIp(request, clientAddress);
  const rate = checkOgRateLimit(ip);
  if (!rate.allowed) {
    return new Response(
      JSON.stringify({ error: 'Trop de requêtes. Réessayez dans un instant.' }),
      {
        status: 429,
        headers: {
          'Content-Type': 'application/json; charset=utf-8',
          'Cache-Control': 'no-store',
          'Retry-After': String(rate.retryAfterSec),
        },
      }
    );
  }

  const rawTitle = sanitizeTextParam(
    url.searchParams.get('title') || "L'Assez : journal indépendant"
  );
  const rawCategory = sanitizeTextParam(
    (url.searchParams.get('category') || 'ENQUÊTE').toUpperCase()
  );

  const title = rawTitle.slice(0, 140) || "L'Assez : journal indépendant";
  const category = rawCategory.slice(0, 32) || 'ENQUÊTE';
  const cacheKey = `${category}|${title}`;
  const cached = ogPngCache.get(cacheKey);
  if (cached) {
    ogPngCache.delete(cacheKey);
    ogPngCache.set(cacheKey, cached);
    return new Response(new Uint8Array(cached), {
      status: 200,
      headers: {
        'Content-Type': 'image/png',
        'Cache-Control': 'public, max-age=86400, stale-while-revalidate=604800',
        'X-Robots-Tag': 'noindex',
      },
    });
  }
  const lines = wrapLines(title, 28, 4);
  const lineHeight = 64;
  const startY = lines.length <= 2 ? 290 : 250;

  const tspans = lines
    .map(
      (line, idx) =>
        `<tspan x="72" dy="${idx === 0 ? 0 : lineHeight}">${escapeXml(line)}</tspan>`
    )
    .join('');

  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
  <rect width="1200" height="630" fill="#0B0B0D"/>
  <polygon points="0,0 1120,0 1200,80 1200,630 0,630" fill="#0B0B0D"/>
  <polygon points="1120,0 1200,0 1200,80" fill="#FF1E00"/>
  <rect x="0" y="0" width="14" height="630" fill="#FF1E00"/>

  <!-- Cartouche marque + catégorie -->
  <text x="72" y="96" font-family="system-ui, -apple-system, Helvetica, Arial, sans-serif" font-size="38" font-weight="900" fill="#FAF9F6" letter-spacing="-1.5">l’assez</text>
  <rect x="234" y="66" width="3" height="36" fill="#FF1E00"/>
  <text x="256" y="92" font-family="system-ui, -apple-system, Helvetica, Arial, sans-serif" font-size="18" font-weight="800" fill="#FF7B6B" letter-spacing="2.5">${escapeXml(category)}</text>

  <!-- Titre principal -->
  <text x="72" y="${startY}" font-family="system-ui, -apple-system, Helvetica, Arial, sans-serif" font-size="54" font-weight="900" fill="#FAF9F6" letter-spacing="-1.4">${tspans}</text>

  <!-- Pied de carte -->
  <line x1="72" y1="538" x2="1128" y2="538" stroke="#FAF9F6" stroke-opacity="0.2" stroke-width="2"/>
  <text x="72" y="580" font-family="system-ui, -apple-system, Helvetica, Arial, sans-serif" font-size="18" font-weight="700" fill="#FAF9F6" fill-opacity="0.78" letter-spacing="1.2">JOURNAL INDÉPENDANT · L’AVENIR EST ANTIFASCISTE.</text>
  <text x="1128" y="580" text-anchor="end" font-family="system-ui, -apple-system, Helvetica, Arial, sans-serif" font-size="22" font-weight="900" fill="#FF1E00">lassez.fr</text>
</svg>`;

  try {
    const png = await sharp(Buffer.from(svg), {
      limitInputPixels: 1200 * 630 * 2,
    })
      .resize(1200, 630)
      .png({ compressionLevel: 8 })
      .toBuffer();

    const bytes = new Uint8Array(png);
    if (ogPngCache.size >= OG_CACHE_MAX) {
      const oldest = ogPngCache.keys().next().value;
      if (oldest !== undefined) ogPngCache.delete(oldest);
    }
    ogPngCache.set(cacheKey, bytes);

    return new Response(new Uint8Array(bytes), {
      status: 200,
      headers: {
        'Content-Type': 'image/png',
        'Cache-Control': 'public, max-age=86400, stale-while-revalidate=604800',
        'X-Robots-Tag': 'noindex',
      },
    });
  } catch (err) {
    console.error('[og] sharp render failed:', (err as Error).message);
    return new Response(svg, {
      status: 200,
      headers: {
        'Content-Type': 'image/svg+xml; charset=utf-8',
        'Cache-Control': 'public, max-age=3600',
        'X-Robots-Tag': 'noindex',
      },
    });
  }
};
