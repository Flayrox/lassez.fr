<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { Button } from '../components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../components/ui/card'
import { Loader2Icon, CheckCircle2Icon, ShieldAlertIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const status = ref<'loading' | 'success' | 'error'>('loading')
const errorMessage = ref<string | null>(null)

onMounted(async () => {
  const code = route.query.code as string | undefined
  const state = route.query.state as string | undefined
  const errorParam = route.query.error as string | undefined
  const errorDesc = route.query.error_description as string | undefined

  if (errorParam) {
    status.value = 'error'
    errorMessage.value = errorDesc || `Erreur d'autorisation (${errorParam}).`
    return
  }

  if (!code || !state) {
    status.value = 'error'
    errorMessage.value = 'Paramètres de retour OAuth manquants (code ou state absent).'
    return
  }

  try {
    const success = await auth.handleCallback(code, state)
    if (success && auth.user) {
      status.value = 'success'
      toast.success(`Bienvenue, ${auth.user.name} ! (${auth.user.role || 'Membre'})`)
      setTimeout(() => {
        router.replace('/')
      }, 800)
    } else {
      status.value = 'error'
      errorMessage.value = auth.error || "Impossible de valider l'authentification."
    }
  } catch (err: any) {
    status.value = 'error'
    errorMessage.value = err?.message || String(err)
  }
})

function retryLogin() {
  auth.login()
}

function goHome() {
  router.replace('/')
}
</script>

<template>
  <div class="flex min-h-[80vh] items-center justify-center p-6">
    <!-- Chargement en cours -->
    <Card v-if="status === 'loading'" class="w-full max-w-md border-border/80 text-center shadow-lg">
      <CardHeader class="pt-8 pb-4">
        <div class="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary/10 text-primary">
          <Loader2Icon class="h-7 w-7 animate-spin" />
        </div>
        <CardTitle class="text-lg font-bold">Connexion à qoe.fi</CardTitle>
        <CardDescription>Vérification de votre identité et de vos droits au sein du média...</CardDescription>
      </CardHeader>
      <CardContent class="pb-8">
        <p class="text-muted-foreground text-xs">Échange sécurisé des jetons OAuth 2.1 via PKCE en cours.</p>
      </CardContent>
    </Card>

    <!-- Succès -->
    <Card v-else-if="status === 'success'" class="w-full max-w-md border-emerald-500/30 text-center shadow-lg">
      <CardHeader class="pt-8 pb-4">
        <div class="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-emerald-500/10 text-emerald-500">
          <CheckCircle2Icon class="h-7 w-7" />
        </div>
        <CardTitle class="text-lg font-bold text-foreground">Accès autorisé</CardTitle>
        <CardDescription class="text-emerald-500">Connexion réussie ! Redirection vers le studio...</CardDescription>
      </CardHeader>
      <CardContent class="pb-8">
        <div v-if="auth.user" class="bg-muted/40 rounded-xl border border-border p-3 text-xs text-left">
          <p class="font-semibold">{{ auth.user.name }}</p>
          <p class="text-muted-foreground">{{ auth.user.email }}</p>
          <span class="mt-1.5 inline-block rounded bg-primary/10 px-2 py-0.5 text-[10px] font-semibold text-primary uppercase">
            {{ auth.user.role }}
          </span>
        </div>
      </CardContent>
    </Card>

    <!-- Erreur / Refus d'accès -->
    <Card v-else class="w-full max-w-md border-destructive/30 text-center shadow-lg">
      <CardHeader class="pt-8 pb-4">
        <div class="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-destructive/10 text-destructive">
          <ShieldAlertIcon class="h-7 w-7" />
        </div>
        <CardTitle class="text-lg font-bold text-foreground">Accès non autorisé</CardTitle>
        <CardDescription class="text-destructive font-medium">
          {{ errorMessage }}
        </CardDescription>
      </CardHeader>
      <CardContent class="space-y-4 pb-8">
        <p class="text-muted-foreground text-xs leading-relaxed">
          Seuls les membres de la rédaction de <strong>L'Assez</strong> disposant d'un compte qoe.fi autorisé peuvent piloter le Studio.
        </p>
        <div class="flex items-center justify-center gap-3 pt-2">
          <Button variant="outline" size="sm" @click="goHome">
            Retour au studio
          </Button>
          <Button size="sm" @click="retryLogin">
            Réessayer la connexion
          </Button>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
