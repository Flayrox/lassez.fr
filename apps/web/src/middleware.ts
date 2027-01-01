import { defineMiddleware } from 'astro:middleware';
import { getSiteSettings } from './lib/settings';

const BYPASS_PREFIXES = [
  '/_astro/',
  '/fonts/',
  '/img/',
  '/favicon',
  '/icon-192.png',
  '/icon-512.png',
  '/api/health',
  '/api/og',
  '/maintenance',
  '/robots.txt',
];

const STATIC_EXT_RE = /\.(?:png|jpe?g|webp|gif|svg|ico|woff2?|ttf|eot|css|js|mjs|map|xml|txt)$/i;

const INDEXNOW_KEY_RE = /^[a-zA-Z0-9-]{8,128}$/;

function getIndexNowKey(): string | null {
  const raw = (
    (typeof process !== 'undefined' && process.env?.INDEXNOW_KEY) ||
    import.meta.env.INDEXNOW_KEY ||
    ''
  ).trim();
  return INDEXNOW_KEY_RE.test(raw) ? raw : null;
}

const SERVICE_PATHS: Record<string, string[]> = {
  search: ['/search', '/api/posts'],
  soutenir: ['/soutenir'],
  podcasts: ['/podcasts'],
  comprendre: ['/comprendre'],
};

const CONTENT_SECURITY_POLICY = [
  "default-src 'self'",
  "script-src 'self' 'unsafe-inline'",
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: blob: https:",
  "font-src 'self' data:",
  "media-src 'self' https:",
  "connect-src 'self'",
  "frame-src 'self' https://www.youtube.com https://www.youtube-nocookie.com https://player.vimeo.com https://open.spotify.com",
  "object-src 'none'",
  "base-uri 'self'",
  "form-action 'self'",
  "frame-ancestors 'self'",
  'upgrade-insecure-requests',
].join('; ');

function applySecurityHeaders(headers: Headers) {
  headers.set('X-Content-Type-Options', 'nosniff');
  headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
  headers.set('X-Frame-Options', 'SAMEORIGIN');
  headers.set('Strict-Transport-Security', 'max-age=31536000; includeSubDomains');
  headers.set('Permissions-Policy', 'camera=(), microphone=(), geolocation=(), interest-cohort=()');
  headers.set('Content-Security-Policy', CONTENT_SECURITY_POLICY);
  headers.set('Content-Language', 'fr');
}

function isBlockedByGranularFlag(
  pathname: string,
  disabledServices: string[],
  disabledCategories: string[]
): boolean {
  for (const service of disabledServices) {
    const prefixes = SERVICE_PATHS[service] || [];
    if (prefixes.some((p) => pathname === p || pathname.startsWith(`${p}/`))) {
      return true;
    }
  }
  const firstSegment = pathname.split('/').filter(Boolean)[0]?.toLowerCase() || '';
  if (firstSegment && disabledCategories.includes(firstSegment)) {
    return true;
  }
  return false;
}

export const onRequest = defineMiddleware(async (context, next) => {
  const { pathname } = context.url;
  const indexNowKey = getIndexNowKey();
  if (indexNowKey && pathname === `/${indexNowKey}.txt`) {
    const headers = new Headers({
      'Content-Type': 'text/plain; charset=utf-8',
      'Cache-Control': 'public, s-maxage=3600',
    });
    applySecurityHeaders(headers);
    return new Response(indexNowKey, {
      status: 200,
      headers,
    });
  }

  const shouldBypass =
    BYPASS_PREFIXES.some((prefix) => pathname.startsWith(prefix)) ||
    STATIC_EXT_RE.test(pathname);

  if (shouldBypass) {
    const response = await next();
    applySecurityHeaders(response.headers);
    return response;
  }

  const settings = await getSiteSettings();
  context.locals.settings = settings;

  const globalDown =
    settings.mode === 'maintenance' || settings.mode === 'incident';
  const granularDown = isBlockedByGranularFlag(
    pathname,
    settings.disabledServices,
    settings.disabledCategories
  );

  if (globalDown || granularDown) {
    const target = new URL('/maintenance', context.url.origin);
    const res = await context.rewrite(target);
    const headers = new Headers(res.headers);
    headers.set('Retry-After', '600');
    headers.set('Cache-Control', 'no-store');
    applySecurityHeaders(headers);
    return new Response(res.body, {
      status: 503,
      headers,
    });
  }

  const response = await next();
  applySecurityHeaders(response.headers);

  const isHtmlGet =
    context.request.method === 'GET' &&
    !pathname.startsWith('/api/') &&
    !pathname.startsWith('/search') &&
    !pathname.startsWith('/maintenance') &&
    response.status === 200 &&
    (response.headers.get('content-type') || '').includes('text/html');

  if (isHtmlGet && !response.headers.has('Cache-Control')) {
    response.headers.set(
      'Cache-Control',
      'public, s-maxage=60, stale-while-revalidate=300'
    );
  }

  const isPublicIndexableHtml =
    isHtmlGet &&
    pathname !== '/404' &&
    !pathname.startsWith('/404/') &&
    pathname !== '/kit' &&
    !pathname.startsWith('/kit/');

  if (isPublicIndexableHtml && !response.headers.has('X-Robots-Tag')) {
    response.headers.set(
      'X-Robots-Tag',
      'max-image-preview:large, max-snippet:-1, max-video-preview:-1'
    );
  }

  return response;
});
