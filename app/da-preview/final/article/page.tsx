import type { Metadata } from 'next';
import { FinalArticlePage } from '@/components/lassez-final/FinalArticlePage';

export const metadata: Metadata = {
  title: 'Trains de nuit : pourquoi la relance cale encore face à l’aérien — L’Assez',
  description:
    'Rames vieillissantes, péages ferroviaires en hausse et créneaux nocturnes absorbés par les travaux : enquête sur le retour du rail de nuit.',
};

export default function FinalArticleRoute() {
  return <FinalArticlePage />;
}
