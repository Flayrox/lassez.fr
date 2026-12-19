import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { FinalPodcastsPage } from '@/components/lassez-final/FinalPodcastsPage';

export const metadata: Metadata = {
  title: "Podcasts | L'Assez",
  description: "Écoutez les formats audio, entretiens et archives sonores de L'Assez.",
  alternates: {
    canonical: 'https://lassez.fr/podcasts',
  },
};

export default function PodcastsPage() {
  return (
    <Layout>
      <FinalPodcastsPage embedded defaultArticleHref="/enquetes" />
    </Layout>
  );
}
