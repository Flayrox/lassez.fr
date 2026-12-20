<script setup lang="ts">
import { useAuthStore } from '../stores/auth'
import { Button } from './ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from './ui/card'
import { Badge } from './ui/badge'
import MascotLoader from '@/components/MascotLoader.vue'
import { ShieldCheckIcon, LockIcon, ArrowRightIcon, AlertTriangleIcon } from '@lucide/vue'

const auth = useAuthStore()

function handleLogin() {
  auth.login()
}
</script>

<template>
  <div class="relative flex min-h-screen w-full items-center justify-center overflow-hidden bg-background p-6">
    <!-- Halo subtil en arrière-plan -->
    <div class="pointer-events-none absolute -top-40 left-1/2 h-[420px] w-[520px] -translate-x-1/2 rounded-full bg-primary/5 blur-[120px]"></div>

    <div class="relative z-10 w-full max-w-sm space-y-5">
      <!-- En-tête marque L'Assez avec mascotte discrète -->
      <div class="space-y-2 text-center">
        <div class="flex justify-center">
          <MascotLoader :size="44" mode="idle" :on-dark="true" />
        </div>
        <h1 class="text-xl font-semibold tracking-tight text-foreground">La Planque</h1>
        <p class="text-xs text-muted-foreground">Cockpit éditorial et pilotage automatisé des dépêches</p>
      </div>

      <!-- Carte de verrouillage Linear-flat -->
      <Card class="rounded-lg border border-border/80 bg-card shadow-none">
        <CardHeader class="px-5 pt-5 pb-3 text-center">
          <div class="mx-auto mb-2.5 flex size-9 items-center justify-center rounded-md border border-border bg-muted/40 text-foreground">
            <LockIcon class="size-4" />
          </div>
          <CardTitle class="text-sm font-semibold">Authentification requise</CardTitle>
          <CardDescription class="text-xs leading-relaxed">
            La Planque est réservée aux membres accrédités de la rédaction sur <strong class="font-medium text-foreground">qoe.fi</strong>.
          </CardDescription>
        </CardHeader>

        <CardContent class="space-y-4 px-5 pb-5">
          <!-- Alerte d'erreur si accès refusé -->
          <div v-if="auth.error" class="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/10 p-2.5 text-xs text-destructive">
            <AlertTriangleIcon class="mt-0.5 size-4 shrink-0" />
            <div class="space-y-0.5">
              <p class="font-medium">Accès refusé</p>
              <p class="text-[11px] leading-snug text-destructive/90">{{ auth.error }}</p>
            </div>
          </div>

          <!-- Bouton Connexion principal -->
          <Button
            size="lg"
            class="w-full"
            @click="handleLogin"
          >
            <ShieldCheckIcon class="size-4" />
            <span>Se connecter avec qoe.fi</span>
            <ArrowRightIcon class="ml-auto size-4 opacity-70" />
          </Button>

          <!-- Badges de sécurité -->
          <div class="border-t border-border/60 pt-3">
            <div class="flex flex-wrap items-center justify-center gap-1.5 text-[10px] font-medium text-muted-foreground">
              <Badge variant="outline" class="rounded-md border-border/80 bg-muted/30 font-mono text-[10px]">
                OAuth 2.1 PKCE
              </Badge>
              <Badge variant="outline" class="rounded-md border-border/80 bg-muted/30 text-[10px]">
                Accès média
              </Badge>
              <Badge variant="outline" class="rounded-md border-border/80 bg-muted/30 text-[10px]">
                Session chiffrée
              </Badge>
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Note de bas de page -->
      <p class="text-center text-[11px] leading-relaxed text-muted-foreground/80">
        Si vous faites partie de la rédaction et ne parvenez pas à vous connecter, contactez l’administrateur du média.
      </p>
    </div>
  </div>
</template>
