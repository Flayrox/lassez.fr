// ─── OAuth 2.1 PKCE Client pour qoe.fi (Studio L'Assez) ─────────────────

export interface OAuthUser {
  id: string
  email: string
  name: string
  avatar?: string
  preferredUsername?: string
  isMember: boolean
  role?: string
  permissions?: string[]
  publicationId?: string
}

export interface TokenResponse {
  access_token: string
  token_type: string
  expires_in: number
  refresh_token?: string
  id_token?: string
}

export const QOE_CLIENT_ID =
  import.meta.env.VITE_QOE_OAUTH_CLIENT_ID || 'qoe_oauth_68f8ca5981ae6d14767fa07c599ca5a3'

export const QOE_AUTHORIZE_URL =
  import.meta.env.VITE_QOE_OAUTH_AUTHORIZE_URL || 'https://qoe.fi/oauth/authorize'

export const QOE_SCOPES = 'openid profile email media'

export function getRedirectUri(): string {
  if (typeof window === 'undefined') return ''
  // Sur les domaines locaux (.test) ou de production, l'URL enregistrée sur qoe.fi est en HTTPS
  if (window.location.hostname === 'studio.lassez.test') {
    return 'https://studio.lassez.test/auth/callback'
  }
  return `${window.location.origin}/auth/callback`
}

function base64UrlEncode(bytes: Uint8Array): string {
  let binary = ''
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '')
}

/**
 * Implémentation pure TypeScript de SHA-256 (FIPS 180-4).
 * Indispensable car `window.crypto.subtle` est désactivé par les navigateurs
 * sur les contextes HTTP non-localhost (ex: http://studio.lassez.test).
 */
export function sha256Fallback(bytes: Uint8Array): Uint8Array {
  const K = [
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
  ]

  let H0 = 0x6a09e667, H1 = 0xbb67ae85, H2 = 0x3c6ef372, H3 = 0xa54ff53a
  let H4 = 0x510e527f, H5 = 0x9b05688c, H6 = 0x1f83d9ab, H7 = 0x5be0cd19

  const bitLength = bytes.length * 8
  const newLen = (((bytes.length + 8) >> 6) + 1) << 6
  const padded = new Uint8Array(newLen)
  padded.set(bytes)
  padded[bytes.length] = 0x80

  const view = new DataView(padded.buffer)
  view.setBigUint64(newLen - 8, BigInt(bitLength), false)

  const W = new Int32Array(64)
  for (let i = 0; i < newLen; i += 64) {
    for (let t = 0; t < 16; t++) {
      W[t] = view.getInt32(i + t * 4, false)
    }
    for (let t = 16; t < 64; t++) {
      const s0 = ((W[t - 15] >>> 7) | (W[t - 15] << 25)) ^ ((W[t - 15] >>> 18) | (W[t - 15] << 14)) ^ (W[t - 15] >>> 3)
      const s1 = ((W[t - 2] >>> 17) | (W[t - 2] << 15)) ^ ((W[t - 2] >>> 19) | (W[t - 2] << 13)) ^ (W[t - 2] >>> 10)
      W[t] = (W[t - 16] + s0 + W[t - 7] + s1) | 0
    }

    let a = H0, b = H1, c = H2, d = H3, e = H4, f = H5, g = H6, h = H7

    for (let t = 0; t < 64; t++) {
      const S1 = ((e >>> 6) | (e << 26)) ^ ((e >>> 11) | (e << 21)) ^ ((e >>> 25) | (e << 7))
      const ch = (e & f) ^ ((~e) & g)
      const temp1 = (h + S1 + ch + K[t] + W[t]) | 0
      const S0 = ((a >>> 2) | (a << 30)) ^ ((a >>> 13) | (a << 19)) ^ ((a >>> 22) | (a << 10))
      const maj = (a & b) ^ (a & c) ^ (b & c)
      const temp2 = (S0 + maj) | 0

      h = g
      g = f
      f = e
      e = (d + temp1) | 0
      d = c
      c = b
      b = a
      a = (temp1 + temp2) | 0
    }

    H0 = (H0 + a) | 0
    H1 = (H1 + b) | 0
    H2 = (H2 + c) | 0
    H3 = (H3 + d) | 0
    H4 = (H4 + e) | 0
    H5 = (H5 + f) | 0
    H6 = (H6 + g) | 0
    H7 = (H7 + h) | 0
  }

  const out = new Uint8Array(32)
  const outView = new DataView(out.buffer)
  outView.setInt32(0, H0, false)
  outView.setInt32(4, H1, false)
  outView.setInt32(8, H2, false)
  outView.setInt32(12, H3, false)
  outView.setInt32(16, H4, false)
  outView.setInt32(20, H5, false)
  outView.setInt32(24, H6, false)
  outView.setInt32(28, H7, false)
  return out
}

export function generateRandomString(length = 32): string {
  const bytes = new Uint8Array(length)
  if (typeof window !== 'undefined' && window.crypto?.getRandomValues) {
    window.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < length; i++) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  return base64UrlEncode(bytes)
}

export async function generateCodeChallenge(verifier: string): Promise<string> {
  const encoder = new TextEncoder()
  const data = encoder.encode(verifier)

  // Utilise l'API native si disponible (HTTPS ou localhost)
  if (typeof window !== 'undefined' && window.crypto?.subtle?.digest) {
    try {
      const hash = await window.crypto.subtle.digest('SHA-256', data)
      return base64UrlEncode(new Uint8Array(hash))
    } catch {
      // Fallback si indisponible
    }
  }

  // Fallback universel (HTTP sur domaine custom .test)
  const hash = sha256Fallback(data)
  return base64UrlEncode(hash)
}

/**
 * Lance la redirection OAuth PKCE vers l'écran de consentement qoe.fi.
 */
export async function startOAuthLogin(): Promise<void> {
  const verifier = generateRandomString(48)
  const challenge = await generateCodeChallenge(verifier)
  const state = generateRandomString(24)
  const nonce = generateRandomString(24)
  const redirectUri = getRedirectUri()

  sessionStorage.setItem('qoe_oauth_verifier', verifier)
  sessionStorage.setItem('qoe_oauth_state', state)
  sessionStorage.setItem('qoe_oauth_nonce', nonce)

  const params = new URLSearchParams({
    response_type: 'code',
    client_id: QOE_CLIENT_ID,
    redirect_uri: redirectUri,
    scope: QOE_SCOPES,
    state,
    nonce,
    code_challenge: challenge,
    code_challenge_method: 'S256',
  })

  window.location.href = `${QOE_AUTHORIZE_URL}?${params.toString()}`
}

/**
 * Échange le code d'autorisation contre des tokens via le proxy daemon /api/oauth/token.
 */
export async function exchangeCodeForTokens(code: string, verifier: string): Promise<TokenResponse> {
  const redirectUri = getRedirectUri()
  const body = new URLSearchParams({
    grant_type: 'authorization_code',
    code,
    redirect_uri: redirectUri,
    code_verifier: verifier,
    client_id: QOE_CLIENT_ID,
  })

  const res = await fetch('/api/oauth/token', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/x-www-form-urlencoded',
    },
    body: body.toString(),
  })

  if (!res.ok) {
    let message = `Erreur HTTP ${res.status}`
    try {
      const err = await res.json()
      if (err?.error_description) message = err.error_description
      else if (err?.error) message = err.error
    } catch { /* pas de JSON */ }
    throw new Error(message)
  }

  return res.json()
}

/**
 * Récupère le profil OIDC et les droits média de l'utilisateur.
 */
export async function fetchUserInfo(accessToken: string): Promise<OAuthUser> {
  const res = await fetch('/api/oauth/userinfo', {
    headers: {
      Authorization: `Bearer ${accessToken}`,
    },
  })

  if (!res.ok) {
    throw new Error(`Impossible de récupérer les informations de l'utilisateur (HTTP ${res.status})`)
  }

  const data = await res.json()
  const media = data?.media || {}

  return {
    id: data.sub || '',
    email: data.email || '',
    name: data.name || data.preferred_username || 'Membre de l’équipe',
    preferredUsername: data.preferred_username,
    avatar: data.picture,
    isMember: Boolean(media.isMember),
    role: media.role || 'MEMBER',
    permissions: Array.isArray(media.permissions) ? media.permissions : [],
    publicationId: media.publicationId,
  }
}
