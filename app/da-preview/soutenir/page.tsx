import type { Metadata } from 'next';
import { FinalSoutenirPage } from '@/components/lassez-final/FinalSoutenirPage';

export const metadata: Metadata = {
  title: 'Soutenir L’Assez — Média indépendant sans publicité',
  description:
    'Zéro milliardaire, zéro pub, 100 % lecteurs. Rejoignez les soutiens de L’Assez pour financer nos enquêtes indépendantes.',
};

export default function SoutenirPage() {
  return <FinalSoutenirPage />;
}
