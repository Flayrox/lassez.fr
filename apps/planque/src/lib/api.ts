// Bascule de pipeline : La Planque parle à UN pipeline à la fois, mais chaque
// instance a son port (registre daemon/config/pipelines.yaml). Le pipeline
// primaire (:4406) reste accessible en relatif (/api → proxy vite/nginx) ;
// les autres instances sont jointes en absolu (http://localhost:<port>).
let base = ''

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
    const stored = window.localStorage.getItem('planque_daemon_token')
    if (stored && stored.trim()) return stored.trim()
  }
  return ''
}

// api(path, init) — fetch relatif ou absolu selon le pipeline actif,
// avec injection automatique du Bearer token si configuré.
export function api(path: string, init?: RequestInit): Promise<Response> {
  const headers = new Headers(init?.headers || undefined)
  if (!headers.has('Authorization')) {
    const token = getDaemonToken()
    if (token) headers.set('Authorization', `Bearer ${token}`)
  }
  return fetch(base + path, { ...init, headers })
}

// pipelineApiBase — URL de base (sans /api) pour rejoindre une instance du
// registre : relatif pour le primaire (:4406), absolu sinon.
export function pipelineApiBase(port: number): string {
  if (!port || port === 4406) return ''
  return `http://localhost:${port}`
}
