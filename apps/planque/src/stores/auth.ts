import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import {
  type OAuthUser,
  type TokenResponse,
  startOAuthLogin,
  exchangeCodeForTokens,
  fetchUserInfo,
} from '../lib/oauth'

const STORAGE_KEY_USER = 'studio_oauth_user'
const STORAGE_KEY_TOKEN = 'studio_oauth_token'
const STORAGE_KEY_ID_TOKEN = 'studio_oauth_id_token'
const STORAGE_KEY_EXPIRES_AT = 'studio_oauth_expires_at'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<OAuthUser | null>(null)
  const accessToken = ref<string | null>(null)
  const idToken = ref<string | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const isAuthenticated = computed(() => {
    return Boolean(accessToken.value && user.value && user.value.isMember)
  })

  const isOwnerOrAdmin = computed(() => {
    if (!user.value || !user.value.role) return false
    const r = user.value.role.toUpperCase()
    return r === 'OWNER' || r === 'ADMIN' || r === 'CO_OWNER'
  })

  function init() {
    try {
      const expiresAt = localStorage.getItem(STORAGE_KEY_EXPIRES_AT)
      if (expiresAt && Date.now() > Number(expiresAt)) {
        // Session expirée
        logout()
        return
      }

      const savedToken = localStorage.getItem(STORAGE_KEY_TOKEN)
      const savedIdToken = localStorage.getItem(STORAGE_KEY_ID_TOKEN)
      const savedUser = localStorage.getItem(STORAGE_KEY_USER)

      if (savedToken && savedUser) {
        const parsed = JSON.parse(savedUser)
        // Vérification de sécurité supplémentaire sur le média
        if (parsed && parsed.isMember) {
          accessToken.value = savedToken
          idToken.value = savedIdToken
          user.value = parsed
        } else {
          logout()
        }
      }
    } catch {
      logout()
    }
  }

  async function login() {
    error.value = null
    await startOAuthLogin()
  }

  async function handleCallback(code: string, state: string): Promise<boolean> {
    loading.value = true
    error.value = null

    try {
      const expectedState = sessionStorage.getItem('qoe_oauth_state')
      const verifier = sessionStorage.getItem('qoe_oauth_verifier')

      if (!expectedState || state !== expectedState) {
        throw new Error('Paramètre state invalide ou session expirée. Veuillez réessayer.')
      }

      if (!verifier) {
        throw new Error('Code verifier PKCE manquant. Veuillez relancer la connexion.')
      }

      // Échange code -> tokens
      const tokenRes: TokenResponse = await exchangeCodeForTokens(code, verifier)
      accessToken.value = tokenRes.access_token
      idToken.value = tokenRes.id_token || null

      // Récupération des infos utilisateur + statut média
      const profile = await fetchUserInfo(tokenRes.access_token)
      user.value = profile

      // Contrôle d'accès strict au média L'Assez
      if (!profile.isMember) {
        const errMsg = "Accès refusé : votre compte qoe.fi n'est pas membre de l'équipe du média L'Assez."
        error.value = errMsg
        logout(false)
        throw new Error(errMsg)
      }

      // Sauvegarde persistante
      const expiresAt = Date.now() + (tokenRes.expires_in || 3600) * 1000
      localStorage.setItem(STORAGE_KEY_EXPIRES_AT, String(expiresAt))
      localStorage.setItem(STORAGE_KEY_TOKEN, tokenRes.access_token)
      if (tokenRes.id_token) localStorage.setItem(STORAGE_KEY_ID_TOKEN, tokenRes.id_token)
      localStorage.setItem(STORAGE_KEY_USER, JSON.stringify(profile))

      // Nettoyage sessionStorage
      sessionStorage.removeItem('qoe_oauth_state')
      sessionStorage.removeItem('qoe_oauth_verifier')
      sessionStorage.removeItem('qoe_oauth_nonce')

      return true
    } catch (e: any) {
      error.value = e?.message || String(e)
      return false
    } finally {
      loading.value = false
    }
  }

  function logout(clearState = true) {
    localStorage.removeItem(STORAGE_KEY_TOKEN)
    localStorage.removeItem(STORAGE_KEY_ID_TOKEN)
    localStorage.removeItem(STORAGE_KEY_USER)
    localStorage.removeItem(STORAGE_KEY_EXPIRES_AT)
    if (clearState) {
      accessToken.value = null
      idToken.value = null
      user.value = null
      error.value = null
    }
  }

  // Initialisation immédiate au chargement du store
  init()

  return {
    user,
    accessToken,
    idToken,
    isAuthenticated,
    isOwnerOrAdmin,
    loading,
    error,
    login,
    handleCallback,
    logout,
  }
})
