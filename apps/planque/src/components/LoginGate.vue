<script setup lang="ts">
import { useAuthStore } from '../stores/auth'
import { Button } from './ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from './ui/card'
import { Badge } from './ui/badge'
import { ShieldCheckIcon, LockIcon, ArrowRightIcon, AlertTriangleIcon } from '@lucide/vue'

const auth = useAuthStore()

function handleLogin() {
  auth.login()
}
</script>

<template>
  <div class="relative flex min-h-screen w-full items-center justify-center overflow-hidden bg-background p-6">
    <!-- Fond décoratif avec halo subtil -->
    <div class="pointer-events-none absolute -top-40 left-1/2 -translate-x-1/2 h-[500px] w-[600px] rounded-full bg-primary/10 blur-[120px] dark:bg-primary/5"></div>
    <div class="pointer-events-none absolute -bottom-40 right-10 h-[300px] w-[400px] rounded-full bg-emerald-500/10 blur-[100px] dark:bg-emerald-500/5"></div>

    <div class="relative z-10 w-full max-w-md space-y-6">
      <!-- En-tête marque L'Assez -->
      <div class="text-center space-y-2">
        <div class="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-primary to-emerald-500 shadow-md shadow-primary/20">
          <span class="text-2xl font-black text-primary-foreground tracking-tighter">L</span>
        </div>
        <h1 class="text-2xl font-bold tracking-tight text-foreground">La Planque</h1>
        <p class="text-xs text-muted-foreground">Cockpit éditorial & pilotage automatisé des dépêches</p>
      </div>

      <!-- Carte de verrouillage -->
      <Card class="border-border/80 bg-card/90 shadow-2xl backdrop-blur-md">
        <CardHeader class="pt-6 pb-4 text-center">
          <div class="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <LockIcon class="h-5 w-5" />
          </div>
          <CardTitle class="text-base font-bold">Authentification requise</CardTitle>
          <CardDescription class="text-xs leading-relaxed">
            La Planque est strictement réservée aux membres de la rédaction accrédités sur <strong>qoe.fi</strong>.
          </CardDescription>
        </CardHeader>

        <CardContent class="space-y-5 pb-6">
          <!-- Alerte d'erreur si accès refusé -->
          <div v-if="auth.error" class="flex items-start gap-2.5 rounded-xl border border-destructive/40 bg-destructive/10 p-3 text-xs text-destructive">
            <AlertTriangleIcon class="h-4 w-4 shrink-0 mt-0.5" />
            <div class="space-y-0.5">
              <p class="font-semibold">Accès refusé</p>
              <p class="text-[11px] leading-tight text-destructive/90">{{ auth.error }}</p>
            </div>
          </div>

          <!-- Bouton Connexion principal -->
          <Button
            size="lg"
            class="w-full gap-2 font-semibold shadow-md cursor-pointer transition-all active:scale-[0.99]"
            @click="handleLogin"
          >
            <ShieldCheckIcon class="h-4 w-4" />
            <span>Se connecter avec qoe.fi</span>
            <ArrowRightIcon class="ml-auto h-4 w-4 opacity-70" />
          </Button>

          <!-- Badges de sécurité -->
          <div class="pt-2 border-t border-border/60">
            <div class="flex flex-wrap items-center justify-center gap-2 text-[10px] text-muted-foreground font-medium">
              <Badge variant="outline" class="border-border/80 bg-muted/30 text-[10px] font-mono">
                OAuth 2.1 PKCE
              </Badge>
              <Badge variant="outline" class="border-border/80 bg-muted/30 text-[10px]">
                Contrôle d'accès média
              </Badge>
              <Badge variant="outline" class="border-border/80 bg-muted/30 text-[10px]">
                Session chiffrée
              </Badge>
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Note de bas de page -->
      <p class="text-center text-[11px] text-muted-foreground/80">
        Si vous faites partie de la rédaction et ne parvenez pas à vous connecter, contactez l'administrateur du média.
      </p>
    </div>
  </div>
</template>
