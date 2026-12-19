import type { Metadata } from 'next';
import { FinalPodcastsPage } from '@/components/lassez-final/FinalPodcastsPage';

export const metadata: Metadata = {
  title: 'Podcasts · L’Assez',
  description:
    'Écoutez les enquêtes et entretiens sonores de la rédaction de L’Assez.',
};

export default function PodcastsRoute() {
  return <FinalPodcastsPage />;
}
