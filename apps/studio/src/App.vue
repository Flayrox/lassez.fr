<template>
  <!-- Route de callback OAuth toujours accessible pour finaliser la connexion -->
  <template v-if="isAuthRoute">
    <router-view />
  </template>

  <!-- Si authentifié : affichage complet du studio -->
  <template v-else-if="auth.isAuthenticated">
    <AppShell>
      <ErrorBoundary>
        <router-view />
      </ErrorBoundary>
    </AppShell>
  </template>

  <!-- Si non authentifié : verrouillage absolu du studio -->
  <template v-else>
    <LoginGate />
  </template>

  <Toaster position="bottom-right" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from './stores/auth'
import AppShell from './AppShell.vue'
import ErrorBoundary from './components/ErrorBoundary.vue'
import LoginGate from './components/LoginGate.vue'
import { Toaster } from './components/ui/sonner'

const route = useRoute()
const auth = useAuthStore()

const isAuthRoute = computed(() => route.path === '/auth/callback')
</script>

<style>
* { font-family: 'Inter', system-ui, -apple-system, sans-serif; }
</style>