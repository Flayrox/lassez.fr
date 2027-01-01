import type { APIRoute } from 'astro';
import { QoeApiError, subscribeQoeNewsletter } from '@/lib/qoe';

export const prerender = false;

const NEUTRAL_CONFIRMATION =
  'Si cette adresse peut être inscrite, vous recevrez un e-mail de confirmation.';

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

const RATE_WINDOW_MS = 10 * 60 * 1000;
const RATE_MAX_REQUESTS = 5;
const MAX_RATE_KEYS = 5000;
const rateBuckets = new Map<string, { count: number; resetAt: number }>();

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

function checkRateLimit(ip: string): { allowed: boolean; retryAfterSec: number } {
  const now = Date.now();
  const existing = rateBuckets.get(ip);

  if (!existing || now >= existing.resetAt) {
    if (rateBuckets.size >= MAX_RATE_KEYS) {
      for (const [k, v] of rateBuckets.entries()) {
        if (now >= v.resetAt) rateBuckets.delete(k);
        if (rateBuckets.size < MAX_RATE_KEYS) break;
      }
      if (rateBuckets.size >= MAX_RATE_KEYS) {
        const oldest = rateBuckets.keys().next().value;
        if (oldest !== undefined) rateBuckets.delete(oldest);
      }
    }
    rateBuckets.set(ip, { count: 1, resetAt: now + RATE_WINDOW_MS });
    return { allowed: true, retryAfterSec: 0 };
  }

  if (existing.count >= RATE_MAX_REQUESTS) {
    return {
      allowed: false,
      retryAfterSec: Math.max(1, Math.ceil((existing.resetAt - now) / 1000)),
    };
  }

  existing.count += 1;
  return { allowed: true, retryAfterSec: 0 };
}

function jsonResponse(
  body: Record<string, unknown>,
  status: number,
  extraHeaders?: Record<string, string>
) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'no-store',
      ...extraHeaders,
    },
  });
}

export const POST: APIRoute = async ({ request, clientAddress }) => {
  const ip = getClientIp(request, clientAddress);
  const rate = checkRateLimit(ip);
  if (!rate.allowed) {
    return jsonResponse(
      { error: 'Trop de tentatives. Réessayez dans quelques minutes.' },
      429,
      { 'Retry-After': String(rate.retryAfterSec) }
    );
  }

  let rawEmail = '';
  let website = '';

  const contentType = request.headers.get('content-type') || '';
  try {
    if (contentType.includes('application/json')) {
      const payload = (await request.json()) as { email?: unknown; website?: unknown };
      rawEmail = typeof payload.email === 'string' ? payload.email : '';
      website = typeof payload.website === 'string' ? payload.website : '';
    } else {
      const form = await request.formData();
      rawEmail = String(form.get('email') ?? '');
      website = String(form.get('website') ?? '');
    }
  } catch {
    return jsonResponse({ error: 'Requête invalide.' }, 400);
  }

  // Honeypot anti-bot : réponse neutre silencieuse sans appeler qoe.fi.
  if (website.trim() !== '') {
    return jsonResponse({ ok: true, message: NEUTRAL_CONFIRMATION }, 200);
  }

  const email = rawEmail.trim().toLowerCase();
  if (!email || !EMAIL_RE.test(email)) {
    return jsonResponse({ error: 'Adresse e-mail invalide.' }, 400);
  }

  try {
    await subscribeQoeNewsletter(email);
    return jsonResponse({ ok: true, message: NEUTRAL_CONFIRMATION }, 200);
  } catch (err) {
    if (err instanceof QoeApiError) {
      if (err.status === 400) {
        return jsonResponse({ error: 'Adresse e-mail invalide.' }, 400);
      }
      if (err.status === 429) {
        return jsonResponse(
          { error: 'Trop de tentatives. Réessayez dans quelques minutes.' },
          429
        );
      }
      if (err.status === 503) {
        return jsonResponse(
          { error: 'Les inscriptions sont momentanément suspendues. Réessayez plus tard.' },
          503
        );
      }
    }
    console.error('[api/newsletter] error:', (err as Error).message);
    return jsonResponse(
      { error: 'Service temporairement indisponible. Réessayez dans un instant.' },
      502
    );
  }
};
