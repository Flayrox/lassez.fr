import { createRouter, createWebHistory } from 'vue-router'
import RedactionWorkspace from './views/RedactionWorkspace.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    // Authentification OAuth qoe.fi
    { path: '/auth/callback', component: () => import('./views/AuthCallback.vue') },
    // Cockpit Rédaction unifié
    { path: '/', component: RedactionWorkspace },
    { path: '/dossiers', component: RedactionWorkspace },
    { path: '/sources', component: RedactionWorkspace },
    { path: '/diffusion', component: RedactionWorkspace },
    // Produits secondaires
    { path: '/site', component: () => import('./views/SitePublic.vue') },
    { path: '/elections', component: () => import('./views/Elections.vue') },
    { path: '/slide', component: () => import('./views/Slide.vue') },
    { path: '/settings', component: () => import('./views/Systeme.vue') },
    // Anciens alias conservés pour les favoris
    { path: '/signaux', redirect: '/' },
    { path: '/agenda', redirect: '/' },
    { path: '/partage', redirect: '/diffusion' },
    { path: '/systeme', redirect: '/settings' },
    // Repli catch-all
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})
