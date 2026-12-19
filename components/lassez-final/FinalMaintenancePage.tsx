'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { IconArrowLeft, IconMail, IconRss } from '@tabler/icons-react';
import { LassezStandaloneLogo } from './LassezRibbonLogo';
import { LassezApostropheWalker } from './LassezSigneEnMarche';

type MaintenanceMode = 'maintenance' | 'incident' | 'degrade';
type ServiceState =
  | 'Disponible'
  | 'Mode lecture seule'
  | 'Maintenance'
  | 'Perturbé';

interface ServiceStatusRow {
  service: string;
  detail: string;
  status: ServiceState;
}

interface ModeConfig {
  id: MaintenanceMode;
  tabLabel: string;
  badge: string;
  badgeClass: string;
  mascotMode: 'push' | 'alert' | 'sprint';
  title: string;
  message: string;
  windowLabel: string;
  services: ServiceStatusRow[];
}

const MODES: Record<MaintenanceMode, ModeConfig> = {
  maintenance: {
    id: 'maintenance',
    tabLabel: 'Maintenance programmée',
    badge: 'Maintenance programmée',
    badgeClass: 'bg-[#0B0B0D] text-[#FAF9F6]',
    mascotMode: 'push',
    title: 'Nous mettons à jour L’Assez',
    message:
      'Une opération de maintenance est en cours sur nos serveurs et notre base d’articles. Le site reviendra dans son état habituel dès la fin de l’intervention.',
    windowLabel: 'Reprise estimée : 02h30 (heure de Paris)',
    services: [
      {
        service: 'Articles & Enquêtes',
        detail: 'Consultation de la Une et des archives',
        status: 'Maintenance',
      },
      {
        service: 'Podcasts & Audio',
        detail: 'Lecteur web et flux RSS externe',
        status: 'Disponible',
      },
      {
        service: 'Recherche',
        detail: 'Indexation plein texte',
        status: 'Maintenance',
      },
      {
        service: 'Espace Soutien',
        detail: 'Paiements mensuels et ponctuels',
        status: 'Maintenance',
      },
      {
        service: 'Rédaction / CMS',
        detail: 'Publication et mises à jour internes',
        status: 'Maintenance',
      },
    ],
  },
  incident: {
    id: 'incident',
    tabLabel: 'Incident technique',
    badge: 'Incident technique en cours',
    badgeClass: 'bg-[#FF1E00] text-[#FAF9F6]',
    mascotMode: 'alert',
    title: 'Le site rencontre une interruption temporaire',
    message:
      'Une panne inattendue affecte actuellement l’accès à certains contenus. Notre équipe technique est mobilisée pour rétablir le service le plus vite possible.',
    windowLabel: 'Dernier point : il y a 4 minutes',
    services: [
      {
        service: 'Articles & Enquêtes',
        detail: 'Consultation de la Une et des archives',
        status: 'Perturbé',
      },
      {
        service: 'Podcasts & Audio',
        detail: 'Flux RSS accessible via les applications',
        status: 'Disponible',
      },
      {
        service: 'Recherche',
        detail: 'Indexation plein texte',
        status: 'Perturbé',
      },
      {
        service: 'Espace Soutien',
        detail: 'Paiements mensuels et ponctuels',
        status: 'Perturbé',
      },
      {
        service: 'Rédaction / CMS',
        detail: 'Accès de secours actif',
        status: 'Mode lecture seule',
      },
    ],
  },
  degrade: {
    id: 'degrade',
    tabLabel: 'Mode allégé · Prévention',
    badge: 'Mode allégé actif',
    badgeClass: 'bg-[#E9E9E5] text-[#0B0B0D]',
    mascotMode: 'sprint',
    title: 'Version allégée pendant un fort trafic',
    message:
      'Face à un pic d’audience ou à une opération de prévention, les pages d’articles sont servies en version statique rapide. La recherche et les formulaires reviendront sous peu.',
    windowLabel: 'Prévention activée par la rédaction',
    services: [
      {
        service: 'Articles & Enquêtes',
        detail: 'Pages statiques en cache rapide',
        status: 'Mode lecture seule',
      },
      {
        service: 'Podcasts & Audio',
        detail: 'Écoute directe et flux RSS',
        status: 'Disponible',
      },
      {
        service: 'Recherche',
        detail: 'Suspendue temporairement pour préserver la charge',
        status: 'Maintenance',
      },
      {
        service: 'Espace Soutien',
        detail: 'Lien de don externe maintenu',
        status: 'Mode lecture seule',
      },
      {
        service: 'Rédaction / CMS',
        detail: 'Publication prioritaire des alertes',
        status: 'Disponible',
      },
    ],
  },
};

function getStatusPillClass(status: ServiceState): string {
  switch (status) {
    case 'Disponible':
      return 'bg-[#0B0B0D] text-[#FAF9F6]';
    case 'Mode lecture seule':
      return 'bg-[#EDEBE4] text-[#0B0B0D]';
    case 'Maintenance':
      return 'bg-[#E9E9E5] text-[#45454B]';
    case 'Perturbé':
      return 'bg-[#FF1E00] text-[#FAF9F6]';
  }
}

const MODE_ORDER: MaintenanceMode[] = ['maintenance', 'incident', 'degrade'];

export function FinalMaintenancePage() {
  const [mode, setMode] = useState<MaintenanceMode>('maintenance');
  const current = MODES[mode];

  return (
    <div className="min-h-screen flex flex-col bg-[#FAF9F6] text-[#0B0B0D] font-body antialiased">
      {/* Bandeau minimal autonome (sans le header complet) */}
      <header className="w-full border-b border-[#0B0B0D]/15 bg-[#EDEBE4]">
        <div className="max-w-[1160px] mx-auto px-5 sm:px-8 py-4 flex flex-wrap items-center justify-between gap-4">
          <Link
            href="/da-preview/final"
            aria-label="Retour à la Une de L'Assez"
            className="inline-flex items-center"
          >
            <LassezStandaloneLogo height={26} />
          </Link>

          <Link
            href="/da-preview/final"
            className="inline-flex items-center gap-1.5 text-xs font-bold text-[#0B0B0D] hover:text-[#FF1E00] transition-[color] duration-150"
          >
            <IconArrowLeft size={15} />
            <span>Retour à l’aperçu du site</span>
          </Link>
        </div>
      </header>

      <main id="contenu-principal" className="flex-1 w-full">
        <div className="max-w-[1160px] mx-auto px-5 sm:px-8 py-10 sm:py-16 space-y-12">
          {/* Sélecteur de prévisualisation des 3 scénarios */}
          <div className="space-y-2.5">
            <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#45454B]">
              Aperçu des modes pilotables
            </p>
            <div className="flex flex-wrap gap-2">
              {MODE_ORDER.map((id) => {
                const cfg = MODES[id];
                const active = id === mode;
                return (
                  <button
                    key={id}
                    type="button"
                    onClick={() => setMode(id)}
                    className={`px-4 py-2 text-xs sm:text-sm font-bold transition-[background-color,color] duration-150 cursor-pointer focus-visible:outline-2 focus-visible:outline-[#FF1E00] ${
                      active
                        ? id === 'incident'
                          ? 'bg-[#FF1E00] text-[#FAF9F6]'
                          : 'bg-[#0B0B0D] text-[#FAF9F6]'
                        : 'bg-[#E9E9E5] text-[#0B0B0D] hover:bg-[#0B0B0D] hover:text-[#FAF9F6]'
                    }`}
                    style={{
                      clipPath:
                        'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                    }}
                  >
                    {cfg.tabLabel}
                  </button>
                );
              })}
            </div>
          </div>

          {/* Panneau principal */}
          <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start border-b border-[#0B0B0D]/15 pb-12">
            <div className="lg:col-span-8 space-y-5">
              <span
                className={`inline-flex items-center px-3 py-1 text-xs font-bold uppercase tracking-[0.06em] ${current.badgeClass}`}
              >
                {current.badge}
              </span>

              <h1 className="font-display font-black text-4xl sm:text-5xl leading-[1.02] tracking-[-0.035em] text-[#0B0B0D]">
                {current.title}
              </h1>

              <p className="text-base sm:text-lg leading-relaxed text-[#45454B] max-w-2xl">
                {current.message}
              </p>

              <p className="text-sm font-bold text-[#0B0B0D]">
                {current.windowLabel}
              </p>
            </div>

            <div className="lg:col-span-4 flex items-center lg:justify-end">
              <div
                className="bg-[#EDEBE4] p-8 flex items-center justify-center w-full max-w-[260px]"
                style={{
                  clipPath:
                    'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
                }}
              >
                <LassezApostropheWalker
                  size={112}
                  mode={current.mascotMode}
                />
              </div>
            </div>
          </section>

          {/* Tableau d'état par service / catégorie */}
          <section className="space-y-4">
            <h2 className="font-display font-black text-2xl tracking-[-0.025em] text-[#0B0B0D]">
              État par service et catégorie
            </h2>

            <div className="divide-y divide-[#0B0B0D]/15 border-y border-[#0B0B0D]/15">
              {current.services.map((row) => (
                <div
                  key={row.service}
                  className="py-4 flex flex-col sm:flex-row sm:items-center justify-between gap-2"
                >
                  <div>
                    <p className="font-display font-bold text-base text-[#0B0B0D]">
                      {row.service}
                    </p>
                    <p className="text-sm text-[#45454B]">{row.detail}</p>
                  </div>
                  <span
                    className={`inline-flex items-center self-start sm:self-center px-3 py-1 text-xs font-bold shrink-0 ${getStatusPillClass(
                      row.status
                    )}`}
                  >
                    {row.status}
                  </span>
                </div>
              ))}
            </div>
          </section>

          {/* Cartouche devise + canaux de secours */}
          <section
            className="bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-8 flex flex-col md:flex-row md:items-center justify-between gap-6 border-l-4 border-[#FF1E00]"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
            }}
          >
            <div className="space-y-1.5">
              <p className="font-display font-black text-xl sm:text-2xl tracking-[-0.02em] uppercase">
                L’avenir est antifasciste.
              </p>
              <p className="text-sm text-white/75">
                En attendant le retour complet, le flux des podcasts et notre contact rédaction restent ouverts.
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-3 shrink-0">
              <Link
                href="/da-preview/final/podcasts"
                className="inline-flex items-center gap-2 px-4 py-2.5 bg-white/10 hover:bg-[#FF1E00] text-xs font-bold text-[#FAF9F6] transition-[background-color] duration-150"
              >
                <IconRss size={15} />
                <span>Podcasts / RSS</span>
              </Link>
              <a
                href="mailto:redaction@lassez.fr"
                className="inline-flex items-center gap-2 px-4 py-2.5 bg-[#FAF9F6] hover:bg-[#FF1E00] text-[#0B0B0D] hover:text-[#FAF9F6] text-xs font-bold transition-[background-color,color] duration-150"
              >
                <IconMail size={15} />
                <span>redaction@lassez.fr</span>
              </a>
            </div>
          </section>
        </div>
      </main>

      <footer className="border-t border-[#0B0B0D]/15 py-5 text-xs text-[#45454B]">
        <div className="max-w-[1160px] mx-auto px-5 sm:px-8 flex flex-wrap items-center justify-between gap-2">
          <span>© 2026 L’Assez · Média indépendant</span>
          <span>Paris</span>
        </div>
      </footer>
    </div>
  );
}
