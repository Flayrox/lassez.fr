import type { Metadata } from 'next';
import { FinalNotFoundPage } from '@/components/lassez-final/FinalNotFoundPage';

export const metadata: Metadata = {
  title: 'Page introuvable (404) · L’Assez',
  description: 'Cette page n’existe pas ou a été déplacée sur L’Assez.',
};

export default function NotFoundPreviewRoute() {
  return <FinalNotFoundPage />;
}
