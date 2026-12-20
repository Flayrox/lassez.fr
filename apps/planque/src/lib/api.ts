// Bascule de pipeline : La Planque parle à UN pipeline à la fois, mais chaque
// instance a son port (registre daemon/config/pipelines.yaml). Le pipeline
// primaire (:4406) reste accessible en relatif (/api → proxy vite/nginx) ;
// les autres instances sont jointes en absolu (http://localhost:<port>).
let base = ''

export const DAEMON_TOKEN_KEY = 'planque_daemon_token'

export function setApiBase(b: string) {
  base = (b ?? '').replace(/\/+$/, '')
}

export function getApiBase() {
  return base
}

export function getDaemonToken(): string {
  const envToken = (import.meta as unknown as { env?: Record<string, string | undefined> }).env?.VITE_DAEMON_API_TOKEN
  if (envToken && envToken.trim()) return envToken.trim()
  if (typeof window !== 'undefined') {
    const stored = window.localStorage.getItem(DAEMON_TOKEN_KEY)
    if (stored && stored.trim()) return stored.trim()
  }
  return ''
}

export function getStoredDaemonToken(): string {
  if (typeof window === 'undefined') return ''
  return (window.localStorage.getItem(DAEMON_TOKEN_KEY) ?? '').trim()
}

export function setDaemonToken(token: string) {
  if (typeof window === 'undefined') return
  const trimmed = token.trim()
  if (trimmed) window.localStorage.setItem(DAEMON_TOKEN_KEY, trimmed)
  else window.localStorage.removeItem(DAEMON_TOKEN_KEY)
}

export function withDaemonAuthQuery(url: string): string {
  const token = getDaemonToken()
  if (!token) return url
  const sep = url.includes('?') ? '&' : '?'
  return `${url}${sep}token=${encodeURIComponent(token)}`
}

// apiFor(targetBase, path, init) — fetch authentifié vers une instance précise.
export function apiFor(targetBase: string, path: string, init?: RequestInit): Promise<Response> {
  const normalizedBase = (targetBase ?? '').replace(/\/+$/, '')
  const headers = new Headers(init?.headers || undefined)
  if (!headers.has('Authorization')) {
    const token = getDaemonToken()
    if (token) headers.set('Authorization', `Bearer ${token}`)
  }
  return fetch(normalizedBase + path, { ...init, headers })
}

// api(path, init) — fetch relatif ou absolu selon le pipeline actif,
// avec injection automatique du Bearer token si configuré.
export function api(path: string, init?: RequestInit): Promise<Response> {
  return apiFor(base, path, init)
}

// pipelineApiBase — URL de base (sans /api) pour rejoindre une instance du
// registre : relatif pour le primaire (:4406), absolu sinon.
export function pipelineApiBase(port: number): string {
  if (!port || port === 4406) return ''
  return `http://localhost:${port}`
}
