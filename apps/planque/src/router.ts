import { createRouter, createWebHistory } from 'vue-router'
import { defineAsyncComponent } from 'vue'
import EmploiDuTemps from './views/EmploiDuTemps.vue' // Hub Signaux — calendrier + onglets par composant de la chaîne
import Signaux from './views/Signaux.vue'
import Dossiers from './views/Dossiers.vue'
import SitePublic from './views/SitePublic.vue'
import Sources from './views/Sources.vue'
import Diffusion from './views/Diffusion.vue'
import Elections from './views/Elections.vue'
// Slide : chunk séparé (Tiptap + export pèsent ~1Mo — pas sur la home).
const Slide = defineAsyncComponent(() => import('./views/Slide.vue'))
import Systeme from './views/Systeme.vue' // page « Système » du produit Paramètres
import AuthCallback from './views/AuthCallback.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    // ── Authentification OAuth qoe.fi ──
    { path: '/auth/callback', component: AuthCallback },
    // ── Produit Signaux ──
    { path: '/', component: Signaux },
    { path: '/signaux', redirect: '/' },
    { path: '/dossiers', component: Dossiers },
    { path: '/agenda', component: EmploiDuTemps },
    { path: '/sources', component: Sources },
    { path: '/diffusion', component: Diffusion },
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
