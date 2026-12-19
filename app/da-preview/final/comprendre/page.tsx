import type { Metadata } from 'next';
import { FinalComprendrePage } from '@/components/lassez-final/FinalComprendrePage';

export const metadata: Metadata = {
  title: 'Comprendre · L’Assez',
  description:
    'Fiches et dossiers de fond pour comprendre les mécanismes publics, budgétaires et sociaux.',
};

export default function ComprendreRoute() {
  return <FinalComprendrePage />;
}
