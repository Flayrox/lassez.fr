import type { Metadata } from 'next';
import { SnapHeaderLab } from '@/components/lassez-header-lab/SnapHeaderLab';

export const metadata: Metadata = {
  title: 'L’Assez : Banc d’essai du Header binaire',
  description:
    'Comparatif interactif de trois variations du header à saut binaire au défilement sans décalage de mise en page.',
};

export default function HeaderLabPage() {
  return <SnapHeaderLab />;
}
