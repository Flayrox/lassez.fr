import { createRouter, createWebHistory } from 'vue-router'
import { defineAsyncComponent } from 'vue'
import RedactionWorkspace from './views/RedactionWorkspace.vue' // Cockpit unifié (Signaux)
// Vues secondaires en lazy-load pour garder le démarrage instantané.
const SitePublic = defineAsyncComponent(() => import('./views/SitePublic.vue'))
const Elections = defineAsyncComponent(() => import('./views/Elections.vue'))
const Slide = defineAsyncComponent(() => import('./views/Slide.vue'))
const Systeme = defineAsyncComponent(() => import('./views/Systeme.vue'))
const AuthCallback = defineAsyncComponent(() => import('./views/AuthCallback.vue'))

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    // ── Authentification OAuth qoe.fi ──
    { path: '/auth/callback', component: AuthCallback },
    // ── Cockpit Rédaction unifié (veille temps réel + signaux) ──
    { path: '/', component: RedactionWorkspace },
    { path: '/signaux', redirect: '/' },
    { path: '/dossiers', component: RedactionWorkspace },
    { path: '/agenda', redirect: '/' },
    { path: '/sources', component: RedactionWorkspace },
    { path: '/diffusion', component: RedactionWorkspace },
    // ── Produit Site public ──
    { path: '/site', component: SitePublic },
    // Pipeline + Écriture sont fusionnés dans le hub (onglets de l'Emploi du temps / agenda)
    { path: '/pipeline', redirect: '/agenda' },
    { path: '/ecriture', redirect: '/agenda' },
    // ── Autres produits ──
    { path: '/elections', component: Elections },
    { path: '/slide', component: Slide },
    { path: '/settings', component: Systeme },
    // ── Anciens chemins ──
    { path: '/emploi-du-temps', redirect: '/agenda' },
    { path: '/atelier', redirect: '/agenda' },
    { path: '/filtres', redirect: '/agenda' },
    { path: '/ia', redirect: '/agenda' },
    { path: '/formats', redirect: '/agenda' },
    { path: '/partage', redirect: '/diffusion' },
    { path: '/planning', redirect: '/agenda' },
    { path: '/schedule', redirect: '/agenda' },
    { path: '/hub', redirect: '/agenda' },
    { path: '/systeme', redirect: '/settings' },
    { path: '/users', redirect: '/settings' },
  ],
})
