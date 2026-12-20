import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../lib/api'

export interface LegalConfig {
  siteName: string
  domain: string
  legalForm: string
  registrationNumber: string
  publicationDirector: string
  editorialEmail: string
  hostName: string
  hostAddress: string
  hostPhone: string
  rgpdEmail: string
  extraNotice: string
}

export interface LegalFieldMeta {
  key: keyof LegalConfig
  label: string
}

export const REQUIRED_LEGAL_FIELDS: readonly LegalFieldMeta[] = [
  { key: 'publicationDirector', label: 'Directeur de publication' },
  { key: 'legalForm', label: 'Statut juridique' },
  { key: 'hostName', label: 'Nom de l’hébergeur' },
  { key: 'hostAddress', label: 'Adresse de l’hébergeur' },
] as const

export const DEFAULT_LEGAL_CONFIG: LegalConfig = {
  siteName: 'L’Assez',
  domain: 'lassez.fr',
  legalForm: '',
  registrationNumber: '',
  publicationDirector: '',
  editorialEmail: 'redaction@lassez.fr',
  hostName: '',
  hostAddress: '',
  hostPhone: '',
  rgpdEmail: 'redaction@lassez.fr',
  extraNotice: '',
}

export function normalizeLegalConfig(raw: unknown): LegalConfig {
  const src = raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {}
  const str = (key: keyof LegalConfig) => {
    const val = src[key]
    return typeof val === 'string' ? val : DEFAULT_LEGAL_CONFIG[key]
  }
  return {
    siteName: str('siteName') || DEFAULT_LEGAL_CONFIG.siteName,
    domain: str('domain') || DEFAULT_LEGAL_CONFIG.domain,
    legalForm: str('legalForm'),
    registrationNumber: str('registrationNumber'),
    publicationDirector: str('publicationDirector'),
    editorialEmail: str('editorialEmail') || DEFAULT_LEGAL_CONFIG.editorialEmail,
    hostName: str('hostName'),
    hostAddress: str('hostAddress'),
    hostPhone: str('hostPhone'),
    rgpdEmail: str('rgpdEmail') || DEFAULT_LEGAL_CONFIG.rgpdEmail,
    extraNotice: str('extraNotice'),
  }
}

export function trimLegalConfig(legal: LegalConfig): LegalConfig {
  return {
    siteName: legal.siteName.trim(),
    domain: legal.domain.trim(),
    legalForm: legal.legalForm.trim(),
    registrationNumber: legal.registrationNumber.trim(),
    publicationDirector: legal.publicationDirector.trim(),
    editorialEmail: legal.editorialEmail.trim(),
    hostName: legal.hostName.trim(),
    hostAddress: legal.hostAddress.trim(),
    hostPhone: legal.hostPhone.trim(),
    rgpdEmail: legal.rgpdEmail.trim(),
    extraNotice: legal.extraNotice.trim(),
  }
}

export function getMissingLegalFields(legal: LegalConfig): LegalFieldMeta[] {
  return REQUIRED_LEGAL_FIELDS.filter((field) => !legal[field.key]?.trim())
}

export const useSiteSettingsStore = defineStore('siteSettings', () => {
  const loading = ref(false)
  const error = ref<string | null>(null)
  const raw = ref<Record<string, unknown> | null>(null)

  async function fetchSettings(): Promise<Record<string, unknown>> {
    loading.value = true
    error.value = null
    try {
      const res = await api('/api/site/settings')
      const data = await res.json()
      if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
      raw.value = data
      return data
    } catch (e: any) {
      error.value = e?.message || String(e)
      throw e
    } finally {
      loading.value = false
    }
  }

  async function patchSettings(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
    error.value = null
    const res = await api('/api/site/settings', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
    const data = await res.json()
    if (!res.ok) {
      const msg = data.error || `HTTP ${res.status}`
      error.value = msg
      throw new Error(msg)
    }
    raw.value = data
    return data
  }

  return {
    loading,
    error,
    raw,
    fetchSettings,
    patchSettings,
  }
})
