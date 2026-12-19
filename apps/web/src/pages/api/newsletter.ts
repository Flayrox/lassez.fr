import type { APIRoute } from 'astro';
import { QoeApiError, subscribeQoeNewsletter } from '@/lib/qoe';

export const prerender = false;

const NEUTRAL_CONFIRMATION =
  'Si cette adresse peut être inscrite, vous recevrez un e-mail de confirmation.';

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

function jsonResponse(body: Record<string, unknown>, status: number) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'no-store',
    },
  });
}

export const POST: APIRoute = async ({ request }) => {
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
