import type { Metadata } from 'next';
import { FinalDAPage } from '@/components/lassez-final/FinalDAPage';

export const metadata: Metadata = {
  title: 'L’Assez : Page d’accueil et Boutons sur mesure',
  description:
    'Prototype de page d’accueil pour L’Assez avec header à saut binaire, carrousel de Une et quatre familles de boutons sans bord flou.',
};

export default function FinalDirectionPage() {
  return <FinalDAPage />;
}
