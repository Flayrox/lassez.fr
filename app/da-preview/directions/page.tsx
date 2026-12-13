import type { Metadata } from 'next';
import './directions.css';
import { DirectionsShowcase } from '@/components/lassez-directions/DirectionsShowcase';

export const metadata: Metadata = {
  title: 'L’Assez : Trois nouvelles directions visuelles',
  description:
    'Comparatif interactif de trois directions artistiques inédites pour le média indépendant L’Assez.',
};

export default function DirectionsPage() {
  return <DirectionsShowcase />;
}
