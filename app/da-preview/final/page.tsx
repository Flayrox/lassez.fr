import type { Metadata } from 'next';
import { FinalDAPage } from '@/components/lassez-final/FinalDAPage';

export const metadata: Metadata = {
  title: 'L’Assez — Média indépendant : Enquêtes, Récit, Réel',
  description:
    'Journalisme d’enquête, récits documentés et décryptages indépendants. 0 % milliardaire, 0 % publicité, 100 % lecteurs.',
};

export default function FinalDirectionPage() {
  return <FinalDAPage />;
}
