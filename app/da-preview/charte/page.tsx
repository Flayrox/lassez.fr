import type { Metadata } from 'next';
import { FinalChartePage } from '@/components/lassez-final/FinalChartePage';

export const metadata: Metadata = {
  title: 'L’Assez — Charte graphique & Kit Identitaire',
  description:
    'Système identitaire de L’Assez : Le Signe en Marche, favicons officiels, logos vivants, déclinaisons broadcast et familles de boutons.',
};

export default function ChartePage() {
  return <FinalChartePage />;
}
